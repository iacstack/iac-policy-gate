package gate

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func temporary(t *testing.T, s string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input.json")
	if err := os.WriteFile(path, []byte(s), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLegacyReportGolden(t *testing.T) {
	// Snapshot from the unmodified v1.1.0 evaluator on the same pack bytes.
	// Remove only new optional fields and the checkout-specific revision.
	code, r, _ := runJSON(t, rootPath("policy-gate.yaml"), rootPath("testdata/plan-mixed.json"))
	if code != 0 || len(r.Findings) != 1 {
		t.Fatal(r)
	}
	f := r.Findings[0]
	if f.Attribute != "block_public_policy" || f.Reason != f.Message || f.Remediation == "" || f.Profile != "basic" || f.Mapping != "unmapped" || f.Location != nil || !strings.HasPrefix(f.ID, "sha256:") {
		t.Fatal(f)
	}
	_, other, _ := runJSON(t, rootPath("policy-gate.yaml"), rootPath("testdata/plan-mixed.json"), "--profile", "expanded")
	if other.Findings[0].ID != f.ID {
		t.Fatal("profile changed identity")
	}
	r.PolicySource.GitRevision = ""
	raw, _ := json.Marshal(r)
	var actual, want map[string]any
	golden, err := os.ReadFile(rootPath("testdata/report-v1.golden.json"))
	if err != nil || json.Unmarshal(golden, &want) != nil || json.Unmarshal(raw, &actual) != nil {
		t.Fatal("invalid snapshot")
	}
	for _, item := range actual["findings"].([]any) {
		for _, key := range []string{"finding_id", "reason", "profile", "remediation", "attribute", "source_mapping"} {
			delete(item.(map[string]any), key)
		}
	}
	for _, c := range actual["checks"].([]any) {
		for _, o := range c.(map[string]any)["observations"].([]any) {
			delete(o.(map[string]any), "attribute")
			delete(o.(map[string]any), "remediation")
		}
	}
	if !reflect.DeepEqual(actual, want) {
		t.Fatalf("legacy projection changed: %+v", actual)
	}
}

func TestSARIFSidecar(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.sarif")
	config, plan := rootPath("policy-gate.yaml"), rootPath("testdata/plan-mixed.json")
	code, r, _ := runJSON(t, config, plan, "--sarif", path)
	raw, err := os.ReadFile(path)
	if code != 0 || err != nil || !json.Valid(raw) || bytes.Contains(raw, []byte("locations")) || !bytes.Contains(raw, []byte(r.Findings[0].ID)) || r.Summary.Indeterminate != 1 {
		t.Fatalf("unexpected export %s", raw)
	}
	code, r, _ = runJSON(t, config, plan, "--sarif", path)
	again, _ := os.ReadFile(path)
	if code != 2 || r.EvaluationStatus != "error" || r.Summary != nil || !bytes.Equal(raw, again) {
		t.Fatal("clobbered an existing file")
	}
	code, r, _ = runJSON(t, config, plan, "--sarif", "")
	if code != 2 || r.EvaluationStatus != "error" {
		t.Fatal("empty export path accepted")
	}
}

func TestIAMSource(t *testing.T) {
	for _, tc := range []struct {
		policy string
		lines  []int
	}{
		{`{"Statement":{"Sid":"{ ["}}`, []int{1}},
		{"{\r\n\"Statement\":[\r\n {},\r\n { \"x\": {\"Statement\":{}} } ]}", []int{3, 4}},
		{`{"Statement":[null,{}]}`, nil},
	} {
		doc, lines := decodeIAM([]byte(tc.policy))
		if doc == nil || !reflect.DeepEqual(lines, tc.lines) {
			t.Fatal(tc, lines)
		}
	}
	for _, s := range []string{`null`, `[]`, `{"a":1,"a":2}`, `{"Statement":{"Action":"*","\u0041ction":"x"}}`, `{}{}`, `{"Statement":[}`, strings.Repeat("[", 70) + strings.Repeat("]", 70)} {
		if d, _ := decodeIAM([]byte(s)); d != nil {
			t.Fatal("accepted ambiguous JSON", s)
		}
	}
	if f := standaloneIAM([]byte(`{"Statement":{}}`), temporary(t, "{}"), "trust"); f.uri != "" {
		t.Fatal("absolute path outside repository exposed")
	}
}

func TestObservationDetails(t *testing.T) {
	base := map[string]any{"resource_address": "a", "status": "fail", "message": "reason"}
	for _, field := range []map[string]any{
		{"attribute": false}, {"attribute": "x\ny"}, {"remediation": "a\nb"},
		{"evidence": map[string]any{"document_type": "trust", "policy": "secret"}},
		{"evidence": map[string]any{"document_type": "identity", "statement_index": -1}},
		{"evidence": map[string]any{"document_type": "resource", "condition": "secret"}},
		{"evidence": map[string]any{"document_type": "resource", "action": "secret"}},
	} {
		for k, v := range base {
			field[k] = v
		}
		if new(Check).readObservations([]any{field}, "") == nil {
			t.Fatal("invalid observation accepted")
		}
	}
	if new(Check).readObservations([]any{base, base}, "") == nil {
		t.Fatal("duplicate identity accepted")
	}
	explicit := map[string]any{"resource_address": "a", "status": "fail", "message": "reason", "attribute": "name"}
	if new(Check).readObservations([]any{base, explicit}, "name") == nil {
		t.Fatal("default and explicit attributes produced the same finding twice")
	}
}

func TestStandaloneErrors(t *testing.T) {
	for _, args := range [][]string{
		{"--profile", "trust"},
		{"--kind", "other"}, {"--policy", temporary(t, "{} {}")}, {"--config", rootPath("policy-gate.yaml")}, {"--deploy-policy", "deploy.rego"}, {"--deploy-context", "a"},
	} {
		var out, errs bytes.Buffer
		command := []string{"evaluate-iam", "--kind", "identity", "--policy", rootPath("examples/packs/identity.json"), "--config", rootPath("policies/aws/iam/policy-gate.yaml"), "--format", "json"}
		code := Run(append(command, args...), &out, &errs)
		var r Report
		if code != 2 || json.Unmarshal(out.Bytes(), &r) != nil || r.EvaluationStatus != "error" || r.DeploymentDecision != nil {
			t.Fatalf("%v: %s", args, out.String())
		}
	}
}
