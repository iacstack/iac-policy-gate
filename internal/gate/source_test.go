package gate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func sourceFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func writeSourceMap(t *testing.T, plan []byte, entries []sourceEntry) string {
	t.Helper()
	b, err := json.Marshal(sourceManifest{"1", hash(plan), entries})
	if err != nil {
		t.Fatal(err)
	}
	return temporary(t, string(b))
}
func exampleEntry(t *testing.T) sourceEntry {
	t.Helper()
	const uri = "examples/source-map/main.tf"
	return sourceEntry{"aws_s3_bucket_public_access_block.example", "block_public_policy", uri, hash(sourceFile(t, rootPath(uri))), 4}
}
func TestSourceMapCLICompatibilityAndSARIF(t *testing.T) {
	config, plan := rootPath("policy-gate.yaml"), rootPath("testdata/plan-fail.json")
	mapPath := writeSourceMap(t, sourceFile(t, plan), []sourceEntry{exampleEntry(t)})
	export := filepath.Join(t.TempDir(), "mapped.sarif")
	decision := []string{"--decision-policy", rootPath("examples/production-decision.yaml"), "--deploy-policy", rootPath("examples/deployment/deploy.rego"), "--deploy-context", rootPath("examples/deployment/uat-apply.json")}
	code, baseline, _ := runJSON(t, config, plan, decision...)
	args := append(append([]string{}, decision...), "--source-map", mapPath, "--source-root", rootPath("."), "--sarif", export)
	code2, mapped, _ := runJSON(t, config, plan, args...)
	if code != 0 || code2 != 0 || len(mapped.Findings) != 1 || baseline.SourceMapDigest != "" || mapped.SourceMapDigest != hash(sourceFile(t, mapPath)) {
		t.Fatal(code, code2, mapped)
	}
	f := mapped.Findings[0]
	if f.Provenance == nil || *f.Provenance != (SourceProvenance{"mapped", "operator_supplied_attribute", "exact_metadata"}) || f.Mapping != "mapped" ||
		f.Location == nil || *f.Location != (Location{"examples/source-map/main.tf", 4}) {
		t.Fatal(f)
	}
	sarifRaw := sourceFile(t, export)
	var s struct {
		Runs []struct {
			Properties map[string]any
			Results    []struct {
				Locations []struct {
					PhysicalLocation struct {
						ArtifactLocation struct{ URI string }
						Region           struct{ StartLine int }
					}
				}
				Properties struct {
					Provenance SourceProvenance `json:"source_provenance"`
				}
			}
		}
	}
	if json.Unmarshal(sarifRaw, &s) != nil || len(s.Runs) != 1 || len(s.Runs[0].Results) != 1 {
		t.Fatal("invalid SARIF")
	}
	run, result := s.Runs[0], s.Runs[0].Results[0]
	if len(result.Locations) != 1 || result.Locations[0].PhysicalLocation.ArtifactLocation.URI != f.Location.URI ||
		result.Locations[0].PhysicalLocation.Region.StartLine != f.Location.StartLine || result.Properties.Provenance != *f.Provenance ||
		run.Properties["source_map_digest"] != mapped.SourceMapDigest || run.Properties["mapped"] != float64(1) {
		t.Fatal("SARIF and report differ")
	}
	mapped.SourceMapDigest = ""
	mapped.Findings[0].Provenance, mapped.Findings[0].Location, mapped.Findings[0].Mapping = nil, nil, "unmapped"
	if !reflect.DeepEqual(baseline, mapped) {
		t.Fatal("source metadata changed policy output")
	}
	var out, stderr bytes.Buffer
	if Run([]string{"evaluate", "--config", config, "--plan", plan, "--source-map", mapPath, "--source-root", rootPath(".")}, &out, &stderr) != 0 || !strings.Contains(out.String(), "examples/source-map/main.tf:4 (operator_supplied_attribute)") {
		t.Fatal("text output missing source")
	}
}

func TestSourceMapExactInstanceAndPartial(t *testing.T) {
	raw := sourceFile(t, rootPath("testdata/plan-fail.json"))
	plan, _ := parsePlan(raw)
	base := plan["resource_changes"].([]any)[0].(map[string]any)
	a := `module.env["blue"].module.storage.aws_s3_bucket_public_access_block.example[0]`
	b := `module.env["blue"].module.storage.aws_s3_bucket_public_access_block.example[1]`
	c := `module.env["green"].module.storage.aws_s3_bucket_public_access_block.example[0]`
	changes := []any{}
	for _, address := range []string{a, b, c} {
		dup := map[string]any{}
		for k, v := range base {
			dup[k] = v
		}
		dup["address"] = address
		changes = append(changes, dup)
	}
	plan["resource_changes"] = changes
	encoded, _ := json.Marshal(plan)
	planPath := temporary(t, string(encoded))
	uri := "examples/source-map/modules/storage/main.tf"
	digest := hash(sourceFile(t, rootPath(uri)))
	// The same block backs multiple instances, but each association must be
	// supplied explicitly; neither index nor module names are stripped.
	entries := []sourceEntry{
		{a, "block_public_policy", uri, digest, 5},
		{b, "", uri, digest, 2},
		{`module.env.module.storage.aws_s3_bucket_public_access_block.example`, "block_public_policy", uri, digest, 5},
	}
	mapPath := writeSourceMap(t, encoded, entries)
	export := filepath.Join(t.TempDir(), "nested.sarif")
	code, r, _ := runJSON(t, rootPath("policy-gate.yaml"), planPath, "--source-map", mapPath, "--source-root", rootPath("."), "--sarif", export)
	if code != 0 || len(r.Findings) != 3 {
		t.Fatal(code, r)
	}
	status := map[string]SourceProvenance{
		a: {"mapped", "operator_supplied_attribute", "exact_metadata"},
		b: {"partial", "", "resource_only"},
		c: {"unknown", "", "missing_metadata"},
	}
	for _, f := range r.Findings {
		expected := status[f.ResourceAddress]
		if f.Provenance == nil || *f.Provenance != expected || (f.Location != nil) != (expected.Status == "mapped") {
			t.Fatal(f)
		}
	}
	var s map[string]any
	json.Unmarshal(sourceFile(t, export), &s)
	run := s["runs"].([]any)[0].(map[string]any)
	locs := 0
	for _, result := range run["results"].([]any) {
		if _, exists := result.(map[string]any)["locations"]; exists {
			locs++
		}
	}
	if locs != 1 || run["properties"].(map[string]any)["unmapped"] != float64(2) {
		t.Fatal("partial or unlocated SARIF changed")
	}
}

func TestSourceMapRejectsAmbiguityAndBadInput(t *testing.T) {
	plan := rootPath("testdata/plan-fail.json")
	raw := sourceFile(t, plan)
	entry := exampleEntry(t)
	validBytes, _ := json.Marshal(sourceManifest{"1", hash(raw), []sourceEntry{entry}})
	duplicateBytes, _ := json.Marshal(sourceManifest{"1", hash(raw), []sourceEntry{entry, entry}})
	for name, input := range map[string]string{
		"duplicate entry":   string(duplicateBytes),
		"duplicate key":     strings.Replace(string(validBytes), `"schema_version":"1"`, `"schema_version":"1","schema_version":"1"`, 1),
		"case alias":        strings.Replace(string(validBytes), `"uri":`, `"URI":`, 1),
		"null attribute":    strings.Replace(string(validBytes), `"attribute":"block_public_policy"`, `"attribute":null`, 1),
		"stale plan digest": strings.Replace(string(validBytes), hash(raw), hash([]byte("other plan")), 1),
		"traversal":         strings.Replace(string(validBytes), entry.URI, "../outside.tf", 1),
		"absolute":          strings.Replace(string(validBytes), entry.URI, "/outside.tf", 1),
		"hidden":            strings.Replace(string(validBytes), entry.URI, ".terraform/x.tf", 1),
		"URI escape":        strings.Replace(string(validBytes), entry.URI, "x/%2e%2e/outside.tf", 1),
		"invalid line":      strings.Replace(string(validBytes), `"start_line":4`, `"start_line":0`, 1),
		"extra JSON":        string(validBytes) + "{}",
	} {
		t.Run(name, func(t *testing.T) {
			code, r, errText := runJSON(t, rootPath("policy-gate.yaml"), plan, "--source-map", temporary(t, input), "--source-root", rootPath("."))
			if code != 2 || r.EvaluationStatus != "error" || strings.Contains(r.Error+errText, "outside.tf") {
				t.Fatal(code, r)
			}
		})
	}
	for _, args := range [][]string{{"--source-map", temporary(t, string(validBytes))}, {"--source-root", rootPath(".")}, {"--source-map", "", "--source-root", rootPath(".")}} {
		code, r, _ := runJSON(t, rootPath("policy-gate.yaml"), plan, args...)
		if code != 2 || r.EvaluationStatus != "error" {
			t.Fatal(args, r)
		}
	}
}

func TestSourceMapUnverifiedFilesStayUnmapped(t *testing.T) {
	plan := rootPath("testdata/plan-fail.json")
	raw := sourceFile(t, plan)
	entry := exampleEntry(t)
	dir := t.TempDir()
	original := sourceFile(t, rootPath(entry.URI))
	if err := os.WriteFile(filepath.Join(dir, "current.tf"), original, 0600); err != nil {
		t.Fatal(err)
	}
	outside := temporary(t, string(original))
	if err := os.Symlink(outside, filepath.Join(dir, "link.tf")); err != nil {
		t.Fatal(err)
	}
	dirOutside := t.TempDir()
	if err := os.WriteFile(filepath.Join(dirOutside, "outside.tf"), original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dirOutside, filepath.Join(dir, "linkdir")); err != nil {
		t.Fatal(err)
	}
	for _, e := range []sourceEntry{
		{entry.ResourceAddress, entry.Attribute, "missing.tf", entry.SourceDigest, entry.StartLine},
		{entry.ResourceAddress, entry.Attribute, "current.tf", hash([]byte("stale source")), entry.StartLine},
		{entry.ResourceAddress, entry.Attribute, "current.tf", entry.SourceDigest, 1000},
		{entry.ResourceAddress, entry.Attribute, "link.tf", entry.SourceDigest, entry.StartLine},
		{entry.ResourceAddress, entry.Attribute, "linkdir/outside.tf", entry.SourceDigest, entry.StartLine},
	} {
		mapPath := writeSourceMap(t, raw, []sourceEntry{e})
		code, r, _ := runJSON(t, rootPath("policy-gate.yaml"), plan, "--source-map", mapPath, "--source-root", dir)
		if code != 0 || len(r.Findings) != 1 {
			t.Fatal(r)
		}
		f := r.Findings[0]
		if f.Provenance == nil || *f.Provenance != (SourceProvenance{"unknown", "", "source_unverified"}) || f.Mapping != "unmapped" || f.Location != nil {
			t.Fatal(f)
		}
	}
	// Duplicate plan addresses are not exact identities (for example, a
	// deposed object can share an address). Test report projection directly.
	p, _ := parsePlan(raw)
	p["resource_changes"] = []any{p["resource_changes"].([]any)[0], p["resource_changes"].([]any)[0]}
	mapPath := writeSourceMap(t, raw, []sourceEntry{entry})
	m, err := openSourceMap(mapPath, rootPath("."), hash(raw), p)
	if err != nil {
		t.Fatal(err)
	}
	defer m.root.Close()
	r := Report{Findings: []Finding{{Mapping: "unmapped", Observation: Observation{ResourceAddress: entry.ResourceAddress, Attribute: entry.Attribute}}}}
	m.enrich(&r)
	if *r.Findings[0].Provenance != (SourceProvenance{"unknown", "", "not_plan_resource"}) || r.Findings[0].Location != nil {
		t.Fatal(r)
	}
}

func TestSourceMapRealTerraformAndOpenTofuPlans(t *testing.T) {
	dir := t.TempDir()
	// Existing provider-free plans were generated by both actual engines.
	// An explicit test rule gives the same resource a finding on either engine.
	content := "resource \"terraform_data\" \"example\" {\n  input = \"safe local fixture\"\n}\n"
	files := map[string]string{
		"main.tf":     content,
		"config.yaml": "schema_version: \"1\"\npolicies:\n  test.input:\n    file: check.rego\n    query: data.test.check.value\n    severity: high\n    attribute: input\nprofiles:\n  basic:\n    include_rules: [test.input]\n",
		"check.rego": `package test.check
value := [{"resource_address": rc.address, "status": "fail", "message": "fixture input review"} | some rc in input.resource_changes; rc.type == "terraform_data"]`,
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	entry := sourceEntry{"terraform_data.example", "input", "main.tf", hash([]byte(content)), 2}
	for _, engine := range []string{"terraform-1.17.2", "opentofu-1.13.11"} {
		plan := rootPath("testdata/real/" + engine + ".json")
		mapPath := writeSourceMap(t, sourceFile(t, plan), []sourceEntry{entry})
		code, r, _ := runJSON(t, filepath.Join(dir, "config.yaml"), plan, "--source-map", mapPath, "--source-root", dir)
		if code != 0 || len(r.Findings) != 1 || r.Findings[0].Location == nil || r.Findings[0].Location.StartLine != 2 {
			t.Fatal(engine, r)
		}
	}
}

func TestSourceMapSanitizedIdentityCollision(t *testing.T) {
	// The legacy report cleans control/format characters for display. A
	// distinct valid resource may have the same resulting display address.
	// Do not resolve a location for the altered observation even if the
	// cleaned address is a unique valid plan resource with enrolled metadata.
	dir := t.TempDir()
	files := map[string]string{
		"config.yaml": "schema_version: \"1\"\npolicies:\n  test.input:\n    file: check.rego\n    query: data.test.check.value\n    severity: high\n    attribute: block_public_policy\nprofiles:\n  basic:\n    include_rules: [test.input]\n",
		"check.rego": `package test.check
value := [{"resource_address": rc.address, "status": "fail", "message": "review altered observation"} | some rc in input.resource_changes; rc.name == "dirty"]`,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	plan, _ := parsePlan(sourceFile(t, rootPath("testdata/plan-fail.json")))
	base := plan["resource_changes"].([]any)[0].(map[string]any)
	address := `module.env["a b"].aws_s3_bucket_public_access_block.example`
	for _, dirty := range []string{
		strings.Replace(address, "a b", "a\tb", 1),
		strings.Replace(address, "a b", "a\u200bb", 1),
	} {
		changes := []any{}
		for i, a := range []string{address, dirty} {
			rc := map[string]any{}
			for k, v := range base {
				rc[k] = v
			}
			rc["address"] = a
			rc["name"] = []string{"clean", "dirty"}[i]
			changes = append(changes, rc)
		}
		plan["resource_changes"] = changes
		raw, _ := json.Marshal(plan)
		planPath := temporary(t, string(raw))
		e := exampleEntry(t)
		e.ResourceAddress = address
		mapPath := writeSourceMap(t, raw, []sourceEntry{e})
		config := filepath.Join(dir, "config.yaml")
		code, baseline, _ := runJSON(t, config, planPath)
		code2, report, _ := runJSON(t, config, planPath, "--source-map", mapPath, "--source-root", rootPath("."))
		if code != 0 || code2 != 0 || len(baseline.Findings) != 1 || len(report.Findings) != 1 {
			t.Fatal(code, code2, report)
		}
		f := report.Findings[0]
		if f.ResourceAddress != address || f.ID != baseline.Findings[0].ID || f.Location != nil || f.Mapping != "unmapped" ||
			f.Provenance == nil || *f.Provenance != (SourceProvenance{"unknown", "", "not_plan_resource"}) {
			t.Fatalf("sanitized address selected source: %+v", f)
		}
		report.SourceMapDigest = ""
		report.Findings[0].Provenance = nil
		if !reflect.DeepEqual(baseline, report) {
			t.Fatal("legacy report changed")
		}
	}
}

func TestSourceMapDeposedInstanceStaysUnmapped(t *testing.T) {
	base := sourceFile(t, rootPath("testdata/plan-fail.json"))
	plan, _ := parsePlan(base)
	current := plan["resource_changes"].([]any)[0].(map[string]any)
	deposed := map[string]any{}
	for k, v := range current {
		deposed[k] = v
	}
	deposed["deposed"] = "bead1234"
	entry := exampleEntry(t)
	for _, tc := range []struct {
		name    string
		changes []any
	}{
		{"unique deposed", []any{deposed}},
		{"mixed current and deposed", []any{current, deposed}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan["resource_changes"] = tc.changes
			raw, _ := json.Marshal(plan)
			path := temporary(t, string(raw))
			mapPath := writeSourceMap(t, raw, []sourceEntry{entry})
			if len(tc.changes) == 1 {
				// The existing rule still reports the same finding, independently
				// of whether its current source association is available.
				code, report, _ := runJSON(t, rootPath("policy-gate.yaml"), path, "--source-map", mapPath, "--source-root", rootPath("."))
				if code != 0 || len(report.Findings) != 1 {
					t.Fatal(code, report)
				}
				f := report.Findings[0]
				if f.Location != nil || f.Mapping != "unmapped" || f.Provenance == nil || *f.Provenance != (SourceProvenance{"unknown", "", "not_plan_resource"}) {
					t.Fatal(f)
				}
			}
			// Check provenance separately for a duplicate address: normal
			// evaluation may reject duplicate observation identities.
			m, err := openSourceMap(mapPath, rootPath("."), hash(raw), plan)
			if err != nil {
				t.Fatal(err)
			}
			defer m.root.Close()
			report := Report{Findings: []Finding{{Mapping: "unmapped", Observation: Observation{ResourceAddress: entry.ResourceAddress, Attribute: entry.Attribute}}}}
			m.enrich(&report)
			f := report.Findings[0]
			if f.Location != nil || f.Mapping != "unmapped" || f.Provenance == nil || *f.Provenance != (SourceProvenance{"unknown", "", "not_plan_resource"}) {
				t.Fatal(f)
			}
		})
	}
}

func TestSourceMapPrivacyAndBounds(t *testing.T) {
	plan := rootPath("testdata/plan-fail.json")
	raw := sourceFile(t, plan)
	dir := t.TempDir()
	// Synthetic marker, not a real secret. Neither source snippets nor an
	// absolute checkout path should escape the report, SARIF or terminal output.
	const marker = "SYNTHETIC_SOURCE_MARKER_NOT_FOR_OUTPUT"
	content := "resource \"aws_s3_bucket_public_access_block\" \"example\" {\n  block_public_policy = false # " + marker + "\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	entry := exampleEntry(t)
	entry.URI, entry.SourceDigest, entry.StartLine = "main.tf", hash([]byte(content)), 2
	mapPath := writeSourceMap(t, raw, []sourceEntry{entry})
	export := filepath.Join(t.TempDir(), "private.sarif")
	var out, stderr bytes.Buffer
	args := []string{"evaluate", "--plan", plan, "--config", rootPath("policy-gate.yaml"), "--source-map", mapPath, "--source-root", dir, "--format", "json", "--sarif", export}
	if code := Run(args, &out, &stderr); code != 0 {
		t.Fatal(code, out.String(), stderr.String())
	}
	var report Report
	if json.Unmarshal(out.Bytes(), &report) != nil || len(report.Findings) != 1 || report.Findings[0].Location == nil {
		t.Fatal("expected mapped report")
	}
	all := out.String() + stderr.String() + string(sourceFile(t, export))
	if strings.Contains(all, marker) || strings.Contains(all, dir) {
		t.Fatal("report exposes raw source or absolute root")
	}
	var terminal, termErr bytes.Buffer
	if code := Run([]string{"evaluate", "--plan", plan, "--config", rootPath("policy-gate.yaml"), "--source-map", mapPath, "--source-root", dir}, &terminal, &termErr); code != 0 {
		t.Fatal(code, termErr.String())
	}
	if strings.Contains(terminal.String()+termErr.String(), marker) || strings.Contains(terminal.String()+termErr.String(), dir) {
		t.Fatal("terminal exposes private source")
	}
	// A correctly hashed oversized source still has no location.
	oversized := bytes.Repeat([]byte("a"), maxSourceBytes+1)
	if err := os.WriteFile(filepath.Join(dir, "large.tf"), oversized, 0600); err != nil {
		t.Fatal(err)
	}
	entry.URI, entry.SourceDigest, entry.StartLine = "large.tf", hash(oversized), 1
	code, r, _ := runJSON(t, rootPath("policy-gate.yaml"), plan, "--source-map", writeSourceMap(t, raw, []sourceEntry{entry}), "--source-root", dir)
	if code != 0 || len(r.Findings) != 1 || r.Findings[0].Location != nil || r.Findings[0].Provenance.Reason != "source_unverified" {
		t.Fatal(code, r)
	}

	entries := make([]sourceEntry, maxSourceEntries+1)
	for i := range entries {
		entries[i] = entry
		// Use printable digits to avoid invalid characters masking the count check.
		entries[i].ResourceAddress = fmt.Sprintf("%s[%d]", entry.ResourceAddress, i)
	}
	excess, _ := json.Marshal(sourceManifest{"1", hash(raw), entries})
	if len(excess) > maxSourceMapBytes {
		t.Fatal("test fixture exercises bytes rather than entry bound")
	}
	for _, path := range []string{
		temporary(t, string(excess)),
		temporary(t, string(bytes.Repeat([]byte(" "), maxSourceMapBytes+1))),
		temporary(t, `{"schema_version":"1","plan_digest":"`+hash(raw)+`","locations":`+strings.Repeat("[", 70)+"0"+strings.Repeat("]", 70)+"}"),
	} {
		code, r, _ := runJSON(t, rootPath("policy-gate.yaml"), plan, "--source-map", path, "--source-root", dir)
		if code != 2 || r.EvaluationStatus != "error" {
			t.Fatal(code, r)
		}
	}
	// Opt-in mapping rejects ambiguous plan JSON even when a digest matches.
	ambiguous := strings.Replace(string(raw), `"format_version": "1.2"`, `"format_version":"1.2","format_version":"1.2"`, 1)
	if ambiguous == string(raw) {
		t.Fatal("fixture changed")
	}
	code, r, _ = runJSON(t, rootPath("policy-gate.yaml"), temporary(t, ambiguous), "--source-map", writeSourceMap(t, []byte(ambiguous), []sourceEntry{}), "--source-root", dir)
	if code != 2 || r.EvaluationStatus != "error" || r.Error != "ambiguous plan JSON for source mapping" {
		t.Fatal(code, r)
	}
}
