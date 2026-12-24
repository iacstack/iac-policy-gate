---
title: Decide what can reach apply
description: Write the criteria in Rego and share the same policy revision across pipelines.
url: /decisions/
weight: 15
---

[Learning path](../guides/#learning-path) · **Step 3/5**

**Before you start:** Use the Quickstart binary and checkout. This step compares decisions and does not run apply.

## Try the three decisions {#test-decisions}

`Allow` proceeds through existing controls; `RequireApproval` waits for approval of the saved plan; `Deny` stops. The `data.deploy.decision` rule receives the plan, report and trusted environment and operation. The Gate neither executes Terraform nor grants approval.

~~~bash
(
set -euo pipefail
for pair in 'plan-pass uat-apply' 'plan-pass production-apply' 'plan-fail uat-apply'; do
  read -r plan context <<< "$pair"
  ./bin/iac-policy-gate evaluate \
    --plan "testdata/$plan.json" --format json \
    --deploy-policy examples/deployment/deploy.rego \
    --deploy-context "examples/deployment/$context.json" |
    jq -e --arg plan "$plan" --arg context "$context" '
      if .evaluation_status == "completed" and .deployment_decision then
        {plan: $plan, context: $context,
         decision: (.deployment_decision | {action, reason}),
         findings: [.findings[] | {rule_id, severity, resource_address, message}]}
      else error(.error // "Missing deployment decision") end'
done
)
~~~

The sample plan passes in UAT but needs approval in production. The third case uses a different plan with a violation and returns `Deny`. These are synthetic fixtures, not a suggestion to reuse a real UAT plan in production.

## Write your own decision

This example denies on the owner-tag finding and otherwise asks for review. Save it as `owner-deploy.rego`, use it in place of `examples/deployment/deploy.rego` and add `--profile expanded` to the `plan-fail` case.

~~~rego
package deploy

import rego.v1

decision := {"action": "Deny", "reason": "Required checks were inconclusive."} if {
    input.report.summary.rules_indeterminate > 0
} else := {"action": "Deny", "reason": "The bucket is missing an owner tag."} if {
    some finding in input.report.findings
    finding.rule_id == "demo.team.owner-tag"
} else := {"action": "RequireApproval", "reason": "This example does not auto-approve changes."}
~~~

To route the three decisions in CI, see the [complete GitHub Actions example](../pipelines/#github-actions).

<aside>The optional YAML advisory (<code>pass</code>, <code>warn</code>, <code>deny</code>) is a separate feature. <a href="https://github.com/iacstack/iac-policy-gate/blob/v1.2.0/docs/decision-policy.md">Read the advisory contract</a>.</aside>

<aside><strong>Before you move on:</strong> The same plan returns <code>Allow</code> in UAT and <code>RequireApproval</code> in production. A plan with a violation returns <code>Deny</code>.</aside>

<div class="pager"><a href="../policies/">← Rules and profiles</a><a href="../approved-modules/">Approved modules →</a></div>
