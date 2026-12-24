package gate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

type iamFile struct {
	document  map[string]any
	kind, uri string
	lines     []int
}

func iamKind(kind string) bool {
	return kind == "identity" || kind == "trust" || kind == "resource"
}

// Token offsets refer to the original UTF-8 bytes. Capture only top-level
// Statement objects, never a nested field or a matching piece of text.
// Reject duplicate keys before encoding/json can discard evidence.
func decodeIAM(raw []byte) (map[string]any, []int) {
	if !utf8.Valid(raw) {
		return nil, nil
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	line, last := 1, 0
	var lines []int
	var visit func(int, bool) bool
	visit = func(depth int, statement bool) bool {
		if depth > 64 {
			return false
		}
		token, err := d.Token()
		if err != nil {
			return false
		}
		switch token {
		case json.Delim('{'):
			if statement {
				end := int(d.InputOffset())
				line += bytes.Count(raw[last:end], []byte{'\n'})
				last = end
				lines = append(lines, line)
			}
			keys := map[string]bool{}
			for d.More() {
				k, err := d.Token()
				name, ok := k.(string)
				if err != nil || !ok || keys[name] {
					return false
				}
				keys[name] = true
				if !visit(depth+1, depth == 0 && name == "Statement") {
					return false
				}
			}
		case json.Delim('['):
			for d.More() {
				if !visit(depth+1, statement && depth == 1) {
					return false
				}
			}
		default:
			return true
		}
		_, err = d.Token()
		return err == nil
	}
	if !visit(0, false) {
		return nil, nil
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, nil
	}
	var doc map[string]any
	d = json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if d.Decode(&doc) != nil || doc == nil {
		return nil, nil
	}
	if list, ok := doc["Statement"].([]any); ok && len(lines) != len(list) {
		lines = nil
	}
	return doc, lines
}

func standaloneIAM(raw []byte, path, kind string) *iamFile {
	doc, lines := decodeIAM(raw)
	if doc == nil {
		return nil
	}
	file := &iamFile{kind: kind, lines: lines, document: map[string]any{"address": "iam.document", "attribute": "Statement", "kind": kind, "policy": doc}}
	// Publish only unambiguous repository-relative paths. Run at checkout root.
	cwd, err := os.Getwd()
	abs, absErr := filepath.Abs(path)
	resolved, resolveErr := filepath.EvalSymlinks(abs)
	rel, relErr := filepath.Rel(cwd, abs)
	if err == nil && absErr == nil && resolveErr == nil && relErr == nil && abs == resolved && filepath.IsLocal(rel) && clean(rel) == rel {
		name := filepath.ToSlash(rel)
		if !strings.ContainsAny(name, ":\\") {
			file.uri = (&url.URL{Path: name}).EscapedPath()
		}
	}
	return file
}

// A mask can cover the entire resource, a collection, or one leaf.
// Treat unexpected mask shapes as unavailable evidence.
func masked(change map[string]any, path ...any) bool {
	for _, key := range []string{"after_unknown", "after_sensitive"} {
		v := change[key]
		for _, part := range path {
			if v == nil || v == false {
				break
			}
			if v == true {
				return true
			}
			switch k := part.(type) {
			case string:
				m, ok := v.(map[string]any)
				if !ok {
					return true
				}
				v = m[k]
			case int:
				a, ok := v.([]any)
				if !ok || k >= len(a) {
					return true
				}
				v = a[k]
			}
		}
		if v != nil && v != false {
			return true
		}
	}
	return false
}

func iamDocuments(plan map[string]any) []any {
	docs := []any{}
	changes, _ := plan["resource_changes"].([]any)
	for _, change := range changes {
		rc := change.(map[string]any)
		if rc["mode"] != "managed" || (rc["provider_name"] != "registry.terraform.io/hashicorp/aws" && rc["provider_name"] != "registry.opentofu.org/hashicorp/aws") {
			continue
		}
		c := rc["change"].(map[string]any)
		actions := c["actions"].([]any)
		if len(actions) == 1 && actions[0] == "delete" || slices.Contains(actions, any("forget")) {
			continue
		}
		after, _ := c["after"].(map[string]any)
		add := func(kind, attribute string, value any, hidden bool) {
			var policy map[string]any
			if text, ok := value.(string); ok && !hidden {
				policy, _ = decodeIAM([]byte(text))
			}
			docs = append(docs, map[string]any{"address": rc["address"], "attribute": attribute, "kind": kind, "policy": policy})
		}
		switch rc["type"] {
		case "aws_iam_policy", "aws_iam_user_policy", "aws_iam_group_policy", "aws_iam_role_policy":
			add("identity", "policy", after["policy"], masked(c, "policy"))
		case "aws_s3_bucket_policy", "aws_sqs_queue_policy", "aws_sns_topic_policy":
			add("resource", "policy", after["policy"], masked(c, "policy"))
		case "aws_iam_policy_attachment", "aws_iam_role_policy_attachment", "aws_iam_user_policy_attachment", "aws_iam_group_policy_attachment":
			add("identity", "policy_arn", nil, true)
		case "aws_iam_role":
			add("trust", "assume_role_policy", after["assume_role_policy"], masked(c, "assume_role_policy"))
			if values, ok := after["inline_policy"].([]any); ok && len(values) > 0 {
				for i, v := range values {
					block, _ := v.(map[string]any)
					add("identity", fmt.Sprintf("inline_policy[%d].policy", i), block["policy"], masked(c, "inline_policy", i, "policy"))
				}
			} else if (!ok && after["inline_policy"] != nil) || collectionMasked(c, "inline_policy") {
				add("identity", "inline_policy", nil, true)
			}
			if arns, ok := after["managed_policy_arns"].([]any); len(arns) > 0 || (!ok && after["managed_policy_arns"] != nil) || collectionMasked(c, "managed_policy_arns") {
				add("identity", "managed_policy_arns", nil, true)
			}
		}
	}
	return docs
}

func collectionMasked(change map[string]any, key string) bool {
	for _, field := range []string{"after_unknown", "after_sensitive"} {
		if change[field] == true {
			return true
		}
		m, _ := change[field].(map[string]any)
		if m[key] == true {
			return true
		}
		if a, ok := m[key].([]any); ok && len(a) > 0 {
			return true
		}
	}
	return false
}
