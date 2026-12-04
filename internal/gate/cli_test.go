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

func rootPath(p string) string { return filepath.Join("..", "..", p) }

func runJSON(t *testing.T, config, plan string, extras ...string) (int, Report, string) {
	t.Helper()
	args := []string{"evaluate", "--config", config, "--plan", plan, "--format", "json"}
	args = append(args, extras...)
	var buf, errs bytes.Buffer
	code := Run(args, &buf, &errs)
	var out Report
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid report: %v / %s / %s", err, buf.String(), errs.String())
	}
	return code, out, errs.String()
}

func TestAWSPlanScenarios(t *testing.T) {
	for _, tc := range []struct {
		name, status     string
		high, unresolved int
	}{
		{"pass", "pass", 0, 0}, {"fail", "fail", 1, 0}, {"unknown", "indeterminate", 0, 1},
		{"nothing", "not_applicable", 0, 0}, {"mixed", "fail", 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, r, _ := runJSON(t, rootPath("policy-gate.yaml"), rootPath("testdata/plan-"+tc.name+".json"))
			if code != 0 || r.EvaluationStatus != "completed" || r.Advisory != nil || len(r.Checks) != 1 || r.Checks[0].Status != tc.status ||
				r.PlanDigest == "" || r.PolicySource.ContentDigest == "" || r.Summary.BySeverity["high"] != tc.high || r.Summary.Indeterminate != tc.unresolved {
				t.Fatalf("code=%d report=%+v", code, r)
			}
		})
	}
}

func TestSameEvidenceWithOptionalAdvisory(t *testing.T) {
	config := rootPath("policy-gate.yaml")
	plan := rootPath("testdata/plan-fail.json")
	code, a, _ := runJSON(t, config, plan)
	code2, b, _ := runJSON(t, config, plan, "--decision-policy", rootPath("examples/production-decision.yaml"))
	if code != 0 || code2 != 0 || a.Advisory != nil || b.Advisory == nil || b.Advisory.Recommendation != "deny" {
		t.Fatalf("code=%d,%d advisory=%+v", code, code2, b.Advisory)
	}
	b.Advisory = nil
	if !reflect.DeepEqual(a, b) {
		t.Fatal("advisory changed the evidence")
	}
	_, c, _ := runJSON(t, config, plan, "--profile", "expanded")
	if len(c.Checks) != 2 || c.Summary.BySeverity["medium"] != 1 {
		t.Fatalf("custom rule not evaluated: %+v", c)
	}
	_, u, _ := runJSON(t, config, rootPath("testdata/plan-unknown.json"), "--decision-policy", rootPath("examples/production-decision.yaml"))
	if u.Advisory == nil || u.Advisory.Recommendation != "deny" || len(u.Advisory.Reasons) != 1 || u.Advisory.Reasons[0].MatchedBy != "indeterminate" {
		t.Fatalf("unresolved result was not routed: %+v", u)
	}
}

func TestTechnicalErrorsAreNotPass(t *testing.T) {
	for _, tc := range []struct{ name, rego string }{
		{"syntax", "package test.bad\nbroken :="},
		{"undefined", "package test.bad\nvalue := [] if { false }"},
		{"runtime", "package test.bad\nvalue := [to_number(input.bad)]"},
		{"bad-contract", "package test.bad\nvalue := [{\"resource_address\":\"a\",\"status\":\"bogus\"}]"},
		{"network-disabled", "package test.bad\nvalue := [http.send({\"method\":\"get\",\"url\":\"https://example.invalid\"})]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			config := filepath.Join(dir, "config.yaml")
			write := func(p, s string) {
				t.Helper()
				if err := os.WriteFile(p, []byte(s), 0600); err != nil {
					t.Fatal(err)
				}
			}
			write(config, "schema_version: \"1\"\npolicies:\n  test.bad:\n    file: bad.rego\n    query: data.test.bad.value\n    severity: high\nprofiles:\n  basic:\n    include_rules: [test.bad]\n")
			write(filepath.Join(dir, "bad.rego"), tc.rego)
			plan := filepath.Join(dir, "plan.json")
			write(plan, `{"format_version":"1.2","planned_values":{},"bad":"secret-in-input","resource_changes":[]}`)
			code, out, errText := runJSON(t, config, plan)
			if code != 2 || out.EvaluationStatus != "error" || out.Advisory != nil || out.Summary != nil || out.Error == "" ||
				strings.Contains(out.Error+errText, "secret-in-input") {
				t.Fatalf("unexpected result: code=%d report=%+v", code, out)
			}
		})
	}
}

func TestBadPlanAndProfile(t *testing.T) {
	dir := t.TempDir()
	for _, input := range []string{`{}`, `{"format_version":"2.0","planned_values":{}}`, `{"format_version":"1.2","planned_values":{},"complete":false}`, `{"format_version":"1.2","planned_values":{},"resource_changes":[{}]}`} {
		plan := filepath.Join(dir, "plan.json")
		if err := os.WriteFile(plan, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		code, r, _ := runJSON(t, rootPath("policy-gate.yaml"), plan)
		if code != 2 || r.EvaluationStatus != "error" {
			t.Fatal(input)
		}
	}
	code, r, _ := runJSON(t, rootPath("policy-gate.yaml"), rootPath("testdata/plan-fail.json"), "--profile", "missing")
	if code != 2 || r.EvaluationStatus != "error" {
		t.Fatal(r)
	}
}

func TestPackFileDoesNotEscapeRoot(t *testing.T) {
	root := t.TempDir()
	external := filepath.Join(t.TempDir(), "outside.rego")
	if err := os.WriteFile(external, []byte("package test"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, filepath.Join(root, "link.rego")); err != nil {
		t.Skip(err)
	}
	for _, p := range []string{"../outside.rego", "link.rego", external} {
		if _, err := packFile(root, p); err == nil {
			t.Fatalf("accepted %s", p)
		}
	}
}

func TestDecisionRuleOverrideDoesNotChangeSeverity(t *testing.T) {
	p := filepath.Join(t.TempDir(), "decision.yaml")
	body := "schema_version: \"1\"\nname: rollout\nseverity: {critical: deny, high: deny, medium: warn, low: warn, info: pass}\non_indeterminate: deny\noverrides: {aws.s3.block-public-policy: warn}\n"
	if err := os.WriteFile(p, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	code, r, _ := runJSON(t, rootPath("policy-gate.yaml"), rootPath("testdata/plan-fail.json"), "--decision-policy", p)
	if code != 0 || r.Advisory == nil || r.Advisory.Recommendation != "warn" || r.Findings[0].Severity != "high" || r.Advisory.Reasons[0].MatchedBy != "rule_override" {
		t.Fatalf("unexpected result: %+v", r)
	}
}

func TestEngineGeneratedPlans(t *testing.T) {
	for _, name := range []string{"terraform-1.17.2.json", "opentofu-1.13.11.json"} {
		t.Run(name, func(t *testing.T) {
			code, r, _ := runJSON(t, rootPath("policy-gate.yaml"), rootPath("testdata/real/"+name))
			if code != 0 || len(r.Checks) != 1 || r.Checks[0].Status != "not_applicable" {
				t.Fatalf("unexpected real plan result: code=%d report=%+v", code, r)
			}
		})
	}
}
