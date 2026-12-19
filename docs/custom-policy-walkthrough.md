# Create a team policy pack: Rego → profile → pipeline

This walkthrough uses synthetic plans, so you can run it without Terraform credentials, AWS or Kubernetes. Use the repository root with the binary at `./bin/iac-policy-gate`, as in the [quickstart](../README.md#quickstart-no-aws-account-or-kubernetes-required). The examples use Bash and jq.

## 1. Write a Rego check

Open [the sample owner check](../examples/team-pack/owner.rego). It reads the plan through `input.resource_changes`, selects managed S3 buckets and ignores pure deletes. It returns one observation per selected resource. Each observation has a resource address and a status: `pass`, `fail` or `indeterminate`. A failure or inconclusive status includes a reason. No applicable resources means an empty list.

- Only assert a pass when the information is present in the plan. For example, the owner check looks at `after_unknown` before interpreting missing tag values.
- To write your own version, copy the sample to your policy repository and change the required tag from `owner` to `cost-center` in the tag lookup and the unknown-value check. Update the messages and use a distinct Rego package name, rule ID and test fixtures.
- A Terraform resource address identifies the planned object; it is not proof that a module came from an approved source. An approved-module policy needs trusted module provenance or must treat missing evidence as inconclusive.

## 2. Register the check and select it through a profile

The bundled [policy-gate.yaml](../policy-gate.yaml) wires the working example together:

```yaml
schema_version: "1"
policies:
  demo.team.owner-tag:
    file: examples/team-pack/owner.rego
    query: data.gate.team.owner.check
    severity: medium
modules:
  team.ownership: [demo.team.owner-tag]
profiles:
  ownership:
    include_modules: [team.ownership]
```

That excerpt can also be saved as `policy-gate.team.yaml` at the repository root and run with `--config policy-gate.team.yaml --profile ownership`. The file is resolved relative to the config. The query combines the Rego package with the exported rule. Group rule IDs under `modules`, use `include_modules` to reuse a group, or use `include_rules` to select individual checks. Keep stable IDs so a deployment policy can refer to a specific finding.

Try the **bundled** config first. Compare the `basic` and `expanded` profiles, using the same plan:

```bash
for profile in basic expanded; do
  ./bin/iac-policy-gate evaluate \
    --plan testdata/plan-fail.json --config policy-gate.yaml \
    --profile "$profile" --format json |
    jq -e 'if .evaluation_status == "completed" then
      {profile, findings: [.findings[] | {rule_id, severity, resource_address, message}]}
    else error(.error // "Policy Gate evaluation did not complete") end'
done
```

Expected: `basic` reports the S3 high-severity finding. `expanded` also reports a medium-severity finding with the ID `demo.team.owner-tag`. The `message` field explains each finding on its resource. A broader profile doesn't, by itself, make a pipeline block.

## 3. Define your own deployment decision

The profile decides which checks run. Your deployment policy decides what to do with their evidence. Save this **example for a synthetic fixture**, which intentionally never auto-allows, as `owner-deploy.rego`:

```rego
package deploy

import rego.v1

decision := {"action": "Deny", "reason": "Required checks were inconclusive."} if {
    input.report.summary.rules_indeterminate > 0
} else := {"action": "Deny", "reason": "The bucket is missing an owner tag."} if {
    some finding in input.report.findings
    finding.rule_id == "demo.team.owner-tag"
} else := {"action": "RequireApproval", "reason": "This example does not auto-approve changes."}
```

```bash
./bin/iac-policy-gate evaluate \
  --plan testdata/plan-fail.json --config policy-gate.yaml --profile expanded \
  --deploy-policy owner-deploy.rego \
  --deploy-context examples/deployment/uat-apply.json --format json |
  jq '{decision: (.deployment_decision | {action, reason}),
       findings: [.findings[] | {rule_id, severity, resource_address, message}]}'
```

Expected: `Deny` with the owner-tag reason. Run with `basic` instead of `expanded` to see the fallback `RequireApproval`: the ownership rule was not selected. This is not a production policy; it deliberately illustrates one finding, not every blocking control. The [bundled deployment policy](deployment-policy.md) demonstrates all three actions using plan changes, report evidence and trusted workflow context.

## 4. Consume it in the pipeline

Keep the pack and deployment Rego in a versioned repository your CI can check out at a pinned revision. Your pipeline supplies the environment and operation from trusted workflow configuration. If you opt into deployment decisions, route the typed action explicitly: `Allow` continues to existing controls, `RequireApproval` waits for approval of the same saved plan, and `Deny` stops. A completed evaluation can exit zero even when it returns `Deny`; a missing or invalid decision must never unlock apply.

See [the pipeline routing example](pipeline-integration.md#path-c-route-by-a-versioned-rego-deployment-decision) for the shell flow. The [optional YAML advisory](decision-policy.md) is a separate feature and does not return `RequireApproval`.
