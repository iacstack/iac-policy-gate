package gate

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeDeploymentTestFile(t *testing.T, name, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDeploymentExample(t *testing.T) {
	config := rootPath("policy-gate.yaml")
	policy := rootPath("examples/deployment/deploy.rego")
	pass := rootPath("testdata/plan-pass.json")
	raw, err := os.ReadFile(pass)
	if err != nil {
		t.Fatal(err)
	}
	replace := writeDeploymentTestFile(t, "replace.json", strings.Replace(string(raw), `"create"`, `"create","delete"`, 1))
	reverseReplace := writeDeploymentTestFile(t, "reverse-replace.json", strings.Replace(string(raw), `"create"`, `"delete","create"`, 1))
	destroy := writeDeploymentTestFile(t, "destroy.json", strings.Replace(string(raw), `"create"`, `"delete"`, 1))
	unknownType := writeDeploymentTestFile(t, "unknown-type.json", strings.ReplaceAll(string(raw), "aws_s3_bucket_public_access_block", "custom_bucket"))
	uat := rootPath("examples/deployment/uat-apply.json")
	prod := rootPath("examples/deployment/production-apply.json")
	destroyCtx := writeDeploymentTestFile(t, "context.json", `{"environment":"uat","operation":"destroy"}`)
	type testCase struct{ name, plan, context, want string }
	for _, tc := range []testCase{
		{"uat", pass, uat, "Allow"},
		{"production", pass, prod, "RequireApproval"},
		{"replace create then delete", replace, uat, "RequireApproval"},
		{"replace delete then create", reverseReplace, uat, "RequireApproval"},
		{"delete", destroy, destroyCtx, "RequireApproval"},
		{"destroy-context", pass, destroyCtx, "RequireApproval"},
		{"uncatalogued resource", unknownType, uat, "RequireApproval"},
		{"hard violation", rootPath("testdata/plan-fail.json"), uat, "Deny"},
		{"indeterminate", rootPath("testdata/plan-unknown.json"), uat, "Deny"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			legacyCode, legacy, _ := runJSON(t, config, tc.plan)
			code, out, _ := runJSON(t, config, tc.plan, "--deploy-policy", policy, "--deploy-context", tc.context)
			d := out.DeploymentDecision
			if legacyCode != 0 || code != 0 || legacy.DeploymentDecision != nil || d == nil || d.Action != tc.want || d.Reason == "" ||
				!strings.HasPrefix(d.PolicyDigest, "sha256:") || len(d.PolicyDigest) != 71 ||
				!strings.HasPrefix(d.ContextDigest, "sha256:") || len(d.ContextDigest) != 71 {
				t.Fatalf("legacy %d; exit %d, decision %+v, error %s", legacyCode, code, d, out.Error)
			}
			out.DeploymentDecision = nil
			if !reflect.DeepEqual(legacy, out) {
				t.Fatal("deploy extension changed the existing evaluation")
			}
		})
	}
}

func TestDeploymentCanUseExistingAdvisoryAndContext(t *testing.T) {
	policy := writeDeploymentTestFile(t, "deploy.rego", `package deploy
decision := {"action": "RequireApproval", "reason": "Review production change."} if {
	input.context.environment == "production"
	input.context.operation == "apply"
	input.report.advisory.recommendation == "pass"
	input.report.summary.findings_by_severity.high == 0
}
`)
	code, out, _ := runJSON(t, rootPath("policy-gate.yaml"), rootPath("testdata/plan-pass.json"),
		"--decision-policy", rootPath("examples/production-decision.yaml"), "--deploy-policy", policy,
		"--deploy-context", rootPath("examples/deployment/production-apply.json"))
	if code != 0 || out.Advisory == nil || out.Advisory.Recommendation != "pass" ||
		out.DeploymentDecision == nil || out.DeploymentDecision.Action != "RequireApproval" {
		t.Fatalf("exit %d, report %+v", code, out)
	}
}

func TestConfiguredDeploymentFailureNeverEmitsAnAction(t *testing.T) {
	ctx := rootPath("examples/deployment/uat-apply.json")
	good := rootPath("examples/deployment/deploy.rego")
	config := rootPath("policy-gate.yaml")
	plan := rootPath("testdata/plan-pass.json")
	cases := map[string][]string{
		"only policy":  {"--deploy-policy", good},
		"only context": {"--deploy-context", ctx},
		"empty flags":  {"--deploy-policy=", "--deploy-context="},
		"missing file": {"--deploy-policy", filepath.Join(t.TempDir(), "missing.rego"), "--deploy-context", ctx},
	}
	for name, input := range map[string]string{
		"missing environment":   `{"operation":"apply"}`,
		"invalid operation":     `{"environment":"uat","operation":"typo"}`,
		"trailing JSON":         `{"environment":"uat","operation":"apply"}{}`,
		"duplicate environment": `{"environment":"production","environment":"uat","operation":"apply"}`,
		"unknown field":         `{"environment":"uat","operation":"apply","approved":true}`,
	} {
		cases[name] = []string{"--deploy-policy", good, "--deploy-context", writeDeploymentTestFile(t, "context.json", input)}
	}
	for name, source := range map[string]string{
		"syntax":         "package deploy\ndecision :=",
		"undefined":      "package deploy\ndecision := {} if {false}",
		"conflicting":    "package deploy\ndecision := {\"action\":\"Allow\",\"reason\":\"One.\"}\ndecision := {\"action\":\"Deny\",\"reason\":\"Two.\"}",
		"invalid action": "package deploy\ndecision := {\"action\":\"Approve\",\"reason\":\"Unsupported.\"}",
		"empty reason":   "package deploy\ndecision := {\"action\":\"Allow\",\"reason\":\"\"}",
		"extra field":    "package deploy\ndecision := {\"action\":\"Allow\",\"reason\":\"OK\",\"unknown\":true}",
		"network":        "package deploy\ndecision := http.send({\"method\":\"GET\",\"url\":\"https://example.invalid\"})",
	} {
		cases[name] = []string{"--deploy-policy", writeDeploymentTestFile(t, "deploy.rego", source), "--deploy-context", ctx}
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			code, out, _ := runJSON(t, config, plan, args...)
			if code != 2 || out.EvaluationStatus != "error" || out.DeploymentDecision != nil || out.Error == "" {
				t.Fatalf("exit %d, report %+v", code, out)
			}
		})
	}
}
