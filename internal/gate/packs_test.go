package gate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type obj = map[string]any

func runPack(t *testing.T, pack string, changes []obj, config any) Report {
	t.Helper()
	plan := obj{"format_version": "1.2", "planned_values": obj{}, "configuration": config}
	if changes != nil {
		plan["resource_changes"] = changes
	}
	raw, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	code, r, stderr := runJSON(t, rootPath("policies/"+pack+"/policy-gate.yaml"), temporary(t, string(raw)))
	output, _ := json.Marshal(r)
	if code != 0 || r.Summary == nil || len(r.PolicySource.Packs) != 1 || strings.Contains(string(output)+stderr, "NEVER_PRINT") {
		t.Fatalf("unexpected result %s %s", output, stderr)
	}
	return r
}

func resource(kind, name string, after obj) obj {
	return obj{"mode": "managed", "provider_name": "registry.terraform.io/hashicorp/aws", "type": kind, "address": kind + "." + name, "change": obj{"actions": []string{"create"}, "after": after}}
}

func expectStatuses(t *testing.T, r Report, rule string, expected ...string) {
	t.Helper()
	for _, c := range r.Checks {
		if c.RuleID != rule {
			continue
		}
		if len(c.Observations) != len(expected) {
			t.Fatalf("%s expected %v, got %+v", rule, expected, c.Observations)
		}
		for i, s := range expected {
			if c.Observations[i].Status != s {
				t.Errorf("%s observation %d expected %s, got %+v", rule, i, s, c.Observations[i])
			}
		}
		return
	}
	t.Fatal("missing rule", rule)
}

func TestTargets(t *testing.T) {
	changes := []obj{}
	for n, v := range []any{1, 3, "1", true, 2, 2} {
		rc := resource("example_service", fmt.Sprint(n), obj{"replicas": v, "name": "svc-web", "labels": obj{"owner": "team"}})
		change := rc["change"].(obj)
		switch n {
		case 1:
			change["after"].(obj)["name"] = "test"
			change["after"].(obj)["labels"] = obj{}
		case 2:
			change["after"].(obj)["labels"] = obj{"owner": "  "}
		case 3:
			change["after_sensitive"] = obj{"labels": obj{"owner": true}, "name": true}
		case 4:
			change["after_unknown"] = true
		case 5:
			change["after_sensitive"] = obj{"replicas": true}
			change["after_unknown"] = obj{"labels": true}
		}
		changes = append(changes, rc)
	}
	ignored := resource("example_service", "ignored", obj{})
	ignored["change"].(obj)["actions"] = []string{"delete"}
	changes = append(changes, ignored, resource("other", "untagged", obj{}))
	r := runPack(t, "common", changes, nil)
	expectStatuses(t, r, "common.input", "pass", "fail", "fail", "fail", "indeterminate", "indeterminate")
	expectStatuses(t, r, "common.name", "pass", "fail", "pass", "indeterminate", "indeterminate", "pass")
	expectStatuses(t, r, "common.ownership", "pass", "fail", "fail", "indeterminate", "indeterminate", "indeterminate")
	expectStatuses(t, r, "common.module", "indeterminate")
}

func TestModuleOrigins(t *testing.T) {
	calls := obj{}
	statuses := []string{}
	for n, tc := range []struct{ source, version, status string }{
		{"registry.example.org/platform/network/aws", "1.2.3", "pass"},
		{"registry.example.org.evil.com/platform/network/aws", "1.2.3", "fail"},
		{"registry.example.org/platform-extra/network/aws", "1.2.3", "fail"},
		{"registry.example.org/platform/network/aws", "~> 1.2", "fail"},
		{"registry.example.org/platform/network/aws", "", "indeterminate"},
		{"git::ssh://git@GIT.example.org/platform/storage.git?ref=v2", "", "pass"},
		{"git::https://git.example.org/platform/storage?ref=v1", "", "fail"},
		{"git::https://git.example.org/platform/storage.git", "", "indeterminate"},
		{"git::https://git.example.org@evil.com/platform/storage.git?ref=v2", "", "indeterminate"},
		{"git::https://git.example.org/platform/storage.git?ref=v2&ref=v1", "", "indeterminate"},
		{"git::https://git.example.org/platform%2fother/storage?ref=v2", "", "indeterminate"},
		{"git::https://git.example.org/platform/storage-NEVER_PRINT?ref=v2", "", "fail"},
		{"./local", "", "indeterminate"},
		{"registry.example.org/platform/network/aws", "1.2.3", "indeterminate"},
		{"registry.example.org/platform/network/aws", "1.2.3", "indeterminate"},
	} {
		call := obj{"source": tc.source, "version_constraint": tc.version, "module": obj{}}
		if n == 13 {
			call["source_sensitive"] = true
		}
		if n == 14 {
			call["source_unknown"] = true
		}
		calls[fmt.Sprintf("m%02d", n)] = call
		statuses = append(statuses, tc.status)
	}
	calls["parent"] = obj{"source": "registry.example.org/platform/network/aws", "version_constraint": "1.2.3", "module": obj{"module_calls": obj{"missing": obj{}}}}
	rc := resource("other", "nested", obj{})
	rc["module_address"] = "module.parent[0].module.unknown"
	r := runPack(t, "common", []obj{rc}, obj{"root_module": obj{"module_calls": calls}})
	expectStatuses(t, r, "common.module", append(statuses, "pass", "indeterminate", "indeterminate")...)
}

func TestIAMGrantMatrix(t *testing.T) {
	policy := `{"Statement":[
 {"Effect":"Deny","Action":"*","Resource":"*"},
 {"Effect":"Allow","Action":"*","Resource":"*"},
 {"Effect":"Allow","Action":["s3:GetObject","IAM:pAssRoLe"],"Resource":["*"]},
 {"Effect":"Allow","Action":"iam:Pass*","Resource":"arn:aws:iam::123456789012:role/*","Condition":{"StringEquals":{"iam:PassedToService":"NEVER_PRINT"}}},
 {"Effect":"Allow","Action":"ec2:DescribeInstances","Resource":"*"},
 {"Effect":"Allow","Action":"OrGanIzations:ListRoots","Resource":"*"},
 {"Effect":"Allow","NotAction":["s3:*"],"Resource":"*"},
 {"Effect":"Allow","Action":"s3:GetObject","NotResource":"*"},
 {"Effect":"Allow","Action":"iam:passrole","Resource":"arn:aws:iam::123456789012:role/NEVER_PRINT"},
 {"Effect":"Allow","Action":["s3:*",null],"Resource":"*"},
 {"Effect":"allow","Action":"*","Resource":"*"},
 {"Effect":"Allow","Action":"iam:*","NotAction":"*","Resource":"*"},
 {"Effect":"Allow","Action":"S3:*","Resource":"*"},
 {"Effect":"Allow","Action":"iam:CreateAccessKey","Resource":"*"}
 ]}`
	r := runPack(t, "aws/iam", []obj{resource("aws_iam_policy", "matrix", obj{"policy": policy})}, nil)
	for rule, failures := range map[string][]int{
		"iam.wildcard": {1, 12}, "iam.resource": {2}, "iam.pass-role": {1, 2, 3}, "iam.negative": {6, 7}, "iam.restricted": {1, 5, 13},
	} {
		expected := strings.Fields(strings.Repeat("pass ", 14))
		for _, i := range []int{9, 10, 11} {
			expected[i] = "indeterminate"
		}
		for _, i := range failures {
			expected[i] = "fail"
		}
		expectStatuses(t, r, rule, expected...)
	}
	expectStatuses(t, r, "iam.trust")
	seen := map[string]bool{}
	for _, f := range r.Findings {
		if seen[f.ID] || f.Location != nil || f.Evidence == nil || f.index() < 0 || f.Evidence.DocumentType != "identity" {
			t.Fatal(f)
		}
		seen[f.ID] = true
	}
}

func TestTrustMatrix(t *testing.T) {
	changes := []obj{}
	expected := []string{}
	for i, tc := range []struct{ principal, condition, status string }{
		{`"*"`, "", "fail"},
		{`{"AWS":["*"]}`, `{"ArnLike":{"aws:PrincipalArn":"*"}}`, "fail"},
		{`"*"`, `{"StringEquals":{"aws:PrincipalOrgID":"o-1234567890"}}`, "pass"},
		{`"*"`, `{"ArnEquals":{"aws:PrincipalArn":"arn:aws:iam::123456789012:role/NEVER_PRINT"}}`, "pass"},
		{`"*"`, `{"StringEqualsIfExists":{"aws:PrincipalOrgID":"o-1234567890"}}`, "indeterminate"},
		{`"*"`, `{"StringEquals":{"aws:PrincipalOrgID":["o-1234567890","*"]}}`, "indeterminate"},
		{`"*"`, `{}`, "indeterminate"},
		{`{"Service":"ec2.amazonaws.com"}`, "", "pass"},
		{`null`, "", "indeterminate"},
	} {
		extra := ""
		if tc.condition != "" {
			extra = `,"Condition":` + tc.condition
		}
		doc := `{"Statement":{"Effect":"Allow","Action":"sts:AssumeRole","Principal":` + tc.principal + extra + `}}`
		changes = append(changes, resource("aws_iam_role", fmt.Sprint(i), obj{"assume_role_policy": doc}))
		expected = append(expected, tc.status)
	}
	r := runPack(t, "aws/iam", changes, nil)
	expectStatuses(t, r, "iam.trust", expected...)
	expectStatuses(t, r, "iam.wildcard")
}

func TestRenderedDocuments(t *testing.T) {
	policy := `{"Statement":{"Effect":"Allow","Action":"*","Resource":"*"}}`
	changes := []obj{}
	for i, p := range []any{policy, policy, "{NEVER_PRINT", nil, `{"Statement":[]}`, `{"Statement":{"Effect":"Deny","Effect":"Allow"}}`, policy} {
		rc := resource("aws_iam_group_policy", fmt.Sprint(i), obj{"policy": p})
		c := rc["change"].(obj)
		if i == 0 {
			c["after_unknown"] = obj{"policy": true}
		}
		if i == 1 {
			c["after_sensitive"] = true
		}
		if i == 6 {
			rc["provider_name"] = "other/aws"
		}
		changes = append(changes, rc)
	}
	inline := resource("aws_iam_role", "inline", obj{"inline_policy": []obj{{"policy": policy}, {"policy": policy}}})
	inline["change"].(obj)["after_sensitive"] = obj{"inline_policy": []obj{{}, {"policy": true}}}
	bucket := resource("aws_s3_bucket_policy", "test", obj{"policy": strings.Replace(policy, `"Effect"`, `"Principal":"*","Effect"`, 1)})
	bucket["provider_name"] = "registry.opentofu.org/hashicorp/aws"
	r := runPack(t, "aws/iam", append(changes, inline, resource("aws_iam_role_policy_attachment", "external", obj{"policy_arn": "NEVER_PRINT"}), bucket), nil)
	expectStatuses(t, r, "iam.wildcard", "indeterminate", "indeterminate", "indeterminate", "indeterminate", "indeterminate", "indeterminate", "fail", "indeterminate", "indeterminate", "fail")
	expectStatuses(t, r, "iam.trust", "indeterminate")
}

func TestInvalidPackConfiguration(t *testing.T) {
	dir := t.TempDir()
	for _, file := range []string{"policy-gate.yaml", "attributes.rego", "modules.rego"} {
		b, err := os.ReadFile(rootPath("policies/common/" + file))
		if err != nil {
			t.Fatal(err)
		}
		if file == "policy-gate.yaml" {
			b = []byte(strings.Replace(string(b), "^[a-z ]+$", "[", 1))
		}
		if err := os.WriteFile(filepath.Join(dir, file), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	code, r, _ := runJSON(t, filepath.Join(dir, "policy-gate.yaml"), rootPath("testdata/plan-nothing.json"))
	if code != 2 || r.EvaluationStatus != "error" || r.Summary != nil {
		t.Fatal("invalid pattern silently accepted", r)
	}
}

func TestCombinedProfile(t *testing.T) {
	config := rootPath("policy-gate.packs.yaml")
	code, r, _ := runJSON(t, config, rootPath("examples/packs/review.plan.json"), "--profile", "review", "--deploy-policy", rootPath("examples/deployment/deploy.rego"), "--deploy-context", rootPath("examples/deployment/uat-apply.json"))
	if code != 0 || r.Summary.Evaluated != 2 || r.PolicySource.Packs["common"] != "1.0.0" || r.PolicySource.Packs["aws-iam"] != "1.0.0" || r.DeploymentDecision.Action != "Deny" {
		t.Fatalf("combined profile: %+v", r)
	}
	expectStatuses(t, r, "common.input", "pass")
	if len(r.Findings) != 1 || r.Findings[0].RuleID != "iam.restricted" || r.Findings[0].Evidence.Action != "organizations:*" || r.Summary.Indeterminate != 1 {
		t.Fatal("wrong policy parameters or adapter input", r)
	}
	// Only the consumer's pattern applies here. The full Common example
	// allows this fixture string, so changing packs must change the result.
	code, r, _ = runJSON(t, config, rootPath("testdata/real/opentofu-1.13.11.json"), "--profile", "review")
	if code != 0 {
		t.Fatal(r)
	}
	expectStatuses(t, r, "common.input", "fail")
	expectStatuses(t, r, "iam.restricted")
}
