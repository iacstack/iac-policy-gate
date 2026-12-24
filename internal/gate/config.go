package gate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const maxFile = 32 << 20

var ruleID = regexp.MustCompile(`^[a-z][a-z0-9]*(?:[._-][a-z0-9]+)*$`)
var frameworkRuleID = regexp.MustCompile(`^[A-Z][A-Za-z0-9]+\.[1-9][0-9]*$`)
var queryName = regexp.MustCompile(`^data(?:\.[A-Za-z_][A-Za-z_0-9]*){2,}$`)
var revisionPattern = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

type Policy struct {
	File        string         `yaml:"file"`
	Query       string         `yaml:"query"`
	Severity    string         `yaml:"severity"`
	Pack        string         `yaml:"pack,omitempty"`
	Adapter     string         `yaml:"adapter,omitempty"`
	Parameters  map[string]any `yaml:"parameters,omitempty"`
	Remediation string         `yaml:"remediation,omitempty"`
	Attribute   string         `yaml:"attribute,omitempty"`
}
type Profile struct {
	IncludeModules []string `yaml:"include_modules"`
	IncludeRules   []string `yaml:"include_rules"`
}
type Config struct {
	Packs         map[string]string   `yaml:"packs,omitempty"`
	SchemaVersion string              `yaml:"schema_version"`
	SupportFiles  []string            `yaml:"support_files,omitempty"`
	Policies      map[string]Policy   `yaml:"policies"`
	Modules       map[string][]string `yaml:"modules"`
	Profiles      map[string]Profile  `yaml:"profiles"`
}
type Resolved struct {
	Root     string
	Config   Config
	Selected []string
	Sources  map[string][]byte
	Digest   string
	Revision string
}

func read(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		return nil, errors.New("expected a regular file")
	}
	b, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxFile {
		return nil, errors.New("file exceeds size limit")
	}
	return b, nil
}
func decodeYAML[T any](b []byte, dst *T) error {
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return errors.New("expected exactly one YAML document")
	}
	return nil
}
func hash(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}
func packFile(root, name string) (string, error) {
	if !filepath.IsLocal(name) || filepath.Ext(name) != ".rego" {
		return "", errors.New("policy file must be a relative .rego path")
	}
	p, err := filepath.EvalSymlinks(filepath.Join(root, name))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, p)
	if err != nil || !filepath.IsLocal(rel) {
		return "", errors.New("policy file is outside the checkout")
	}
	return p, nil
}
func resolve(ctx context.Context, path, name string) (Resolved, error) {
	var x Resolved
	abs, err := filepath.Abs(path)
	if err != nil {
		return x, err
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return x, fmt.Errorf("cannot locate policy configuration")
	}
	x.Root = filepath.Dir(abs)
	b, err := read(abs)
	if err != nil {
		return x, fmt.Errorf("cannot read policy configuration")
	}
	if err = decodeYAML(b, &x.Config); err != nil {
		return x, fmt.Errorf("invalid policy configuration: %w", err)
	}
	if x.Config.SchemaVersion != "1" {
		return x, errors.New("unsupported policy configuration schema")
	}
	p, ok := x.Config.Profiles[name]
	if !ok {
		return x, fmt.Errorf("profile %q was not found", name)
	}
	for id, rule := range x.Config.Policies {
		if rule.Pack != "" && (!ruleID.MatchString(rule.Pack) || !packVersion.MatchString(x.Config.Packs[rule.Pack])) {
			return x, fmt.Errorf("invalid or missing pack version for policy %q", id)
		}
		if (rule.Adapter != "" && rule.Adapter != "aws-iam") || len(rule.Remediation) > 1024 || len(rule.Attribute) > 256 || clean(rule.Remediation) != rule.Remediation || clean(rule.Attribute) != rule.Attribute {
			return x, fmt.Errorf("invalid policy options for %q", id)
		}
		if (!ruleID.MatchString(id) && !frameworkRuleID.MatchString(id)) || !queryName.MatchString(rule.Query) || !isSeverity(rule.Severity) {
			return x, fmt.Errorf("invalid metadata for policy %q", id)
		}
	}
	set := map[string]bool{}
	for _, mod := range p.IncludeModules {
		ids, ok := x.Config.Modules[mod]
		if !ok {
			return x, fmt.Errorf("module %q was not found", mod)
		}
		for _, id := range ids {
			set[id] = true
		}
	}
	for _, id := range p.IncludeRules {
		set[id] = true
	}
	if len(set) == 0 {
		return x, errors.New("profile does not select any policies")
	}
	for id := range set {
		x.Selected = append(x.Selected, id)
	}
	sort.Strings(x.Selected)
	x.Sources = map[string][]byte{}
	loadSource := func(name string) error {
		if _, ok := x.Sources[name]; ok {
			return nil
		}
		f, err := packFile(x.Root, name)
		if err != nil {
			return errors.New("cannot resolve module")
		}
		data, err := read(f)
		if err != nil {
			return errors.New("cannot read module")
		}
		x.Sources[name] = data
		return nil
	}
	for _, id := range x.Selected {
		r, ok := x.Config.Policies[id]
		if !ok {
			return x, fmt.Errorf("profile selects unknown policy %q", id)
		}
		if err := loadSource(r.File); err != nil {
			return x, fmt.Errorf("policy %q: %w", id, err)
		}
	}
	for _, name := range x.Config.SupportFiles {
		if err := loadSource(name); err != nil {
			return x, fmt.Errorf("policy support file: %w", err)
		}
	}
	paths := make([]string, 0, len(x.Sources))
	for p := range x.Sources {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	h := sha256.New()
	fmt.Fprintln(h, hash(b))
	for _, p := range paths {
		fmt.Fprintf(h, "%q %s\n", p, hash(x.Sources[p]))
	}
	x.Digest = "sha256:" + hex.EncodeToString(h.Sum(nil))
	gctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	out, err := exec.CommandContext(gctx, "git", "-C", x.Root, "rev-parse", "HEAD").Output()
	if rev := strings.TrimSpace(string(out)); err == nil && revisionPattern.MatchString(rev) {
		x.Revision = rev
	}
	return x, nil
}

var packVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
