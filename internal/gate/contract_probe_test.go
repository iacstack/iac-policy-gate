package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestContractProbes records existing behavior without blessing ambiguous input
// or nondeterministic custom policy decisions as part of the supported contract.
func TestContractProbes(t *testing.T) {
	if os.Getenv("IAC_POLICY_GATE_CONTRACT_PROBE") != "1" {
		t.Skip("optional contract investigation; not release acceptance")
	}
	config := rootPath("policy-gate.yaml")
	for _, tc := range []struct{ name, input string }{
		{"duplicate-format", `{"format_version":"2.0","format_version":"1.2","planned_values":{},"resource_changes":[]}`},
		{"duplicate-complete", `{"format_version":"1.2","complete":false,"complete":true,"planned_values":{},"resource_changes":[]}`},
		{"nonboolean-complete", `{"format_version":"1.2","complete":null,"planned_values":{},"resource_changes":[]}`},
		{"nonboolean-errored", `{"format_version":"1.2","errored":"true","planned_values":{},"resource_changes":[]}`},
		{"unknown-action", `{"format_version":"1.2","planned_values":{},"resource_changes":[{"address":"terraform_data.probe","type":"terraform_data","mode":"managed","change":{"actions":["invalid"],"after":{}}}]}`},
	} {
		code, report, _ := runJSON(t, config, temporary(t, tc.input))
		t.Logf("INPUT %s: exit=%d evaluation_status=%s (diagnostic)", tc.name, code, report.EvaluationStatus)
	}
	for _, expression := range []string{`time.now_ns()`, `rand.intn("probe", 1000000000)`, `uuid.rfc4122("probe")`} {
		dir := t.TempDir()
		configFile := filepath.Join(dir, "config.yaml")
		configBody := "schema_version: \"1\"\npolicies:\n  probe.rule:\n    file: probe.rego\n    query: data.probe.value\n    severity: high\nprofiles:\n  basic:\n    include_rules: [probe.rule]\n"
		if err := os.WriteFile(configFile, []byte(configBody), 0600); err != nil {
			t.Fatal(err)
		}
		rule := fmt.Sprintf("package probe\nvalue := [{\"resource_address\":\"probe\",\"status\":\"fail\",\"message\":sprintf(\"%%v\", [%s])}]\n", expression)
		if err := os.WriteFile(filepath.Join(dir, "probe.rego"), []byte(rule), 0600); err != nil {
			t.Fatal(err)
		}
		deployment := fmt.Sprintf("package deploy\ndecision := {\"action\":\"RequireApproval\",\"reason\":sprintf(\"%%v\", [%s])}\n", expression)
		deployFile := writeDeploymentTestFile(t, "probe-deploy.rego", deployment)
		ruleValues, decisionValues := map[string]bool{}, map[string]bool{}
		var ruleExit, decisionExit int
		for i := 0; i < 3; i++ {
			code, report, _ := runJSON(t, configFile, rootPath("testdata/plan-pass.json"))
			ruleExit = code
			if code == 0 && len(report.Findings) == 1 {
				ruleValues[report.Findings[0].Message] = true
			}
			code, report, _ = runJSON(t, config, rootPath("testdata/plan-pass.json"), "--deploy-policy", deployFile, "--deploy-context", rootPath("examples/deployment/uat-apply.json"))
			decisionExit = code
			if code == 0 && report.DeploymentDecision != nil {
				decisionValues[report.DeploymentDecision.Reason] = true
			}
		}
		t.Logf("REGO %s: check exit=%d distinct_values=%d; deployment exit=%d distinct_values=%d (diagnostic)", expression, ruleExit, len(ruleValues), decisionExit, len(decisionValues))
	}
}
