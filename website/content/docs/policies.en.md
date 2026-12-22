---
title: Write your first Rego check
description: Turn a custom rule into a selectable check before adding it to CI.
url: /policies/
weight: 14
---

[Learning path](../guides/#learning-path) · **Step 2/5**

**Before you start:** Already installed the binary in the Quickstart? Use the same checkout.

## 1. Write the check {#step-1}

This example reads `input.resource_changes` and requires the `owner` tag on managed S3 buckets. It distinguishes unknown values from failures and ignores pure deletes. Use the structure for your own criteria.

<details><summary>Show the full Rego check</summary><div class="code"><div><span>REGO</span><button type="button" class="copy"></button></div><pre><code>package gate.team.owner

import rego.v1

# Example business policy only; not a shipped framework control.
check := [item |
	some rc in input.resource_changes
	rc.type == "aws_s3_bucket"
	rc.mode == "managed"
	rc.change.actions != ["delete"]
	item := outcome(rc)
]

outcome(rc) := {
	"resource_address": rc.address,
	"status": "indeterminate",
	"message": "The plan does not establish the owner tag.",
} if {
	unknown_owner(rc.change)
} else := {
	"resource_address": rc.address,
	"status": "pass",
} if {
	after := object.get(rc.change, "after", {})
	is_object(after)
	tags := object.get(after, "tags", {})
	is_object(tags)
	owner := object.get(tags, "owner", "")
	is_string(owner)
	trim_space(owner) != ""
} else := {
	"resource_address": rc.address,
	"status": "fail",
	"message": "Add a non-empty owner tag to the planned bucket.",
}

unknown_owner(change) if {
	object.get(change, "after_unknown", {}) == true
}

unknown_owner(change) if {
	unknown := object.get(change, "after_unknown", {})
	is_object(unknown)
	tags := object.get(unknown, "tags", false)
	tags == true
}

unknown_owner(change) if {
	unknown := object.get(change, "after_unknown", {})
	is_object(unknown)
	tags := object.get(unknown, "tags", {})
	is_object(tags)
	object.get(tags, "owner", false) == true
}</code></pre></div></details>

## 2. Register and select it {#step-2}

Save this as `policy-gate.team.yaml` at the root of the v1.1.0 checkout. The query names the Rego package and exported rule. The file path is relative to the config. A policy module here is a reusable group of checks, not a Terraform module.

~~~bash
(set -o noclobber; cat > policy-gate.team.yaml <<'YAML'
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
YAML
)
~~~

Paste the Bash block to create the file. If it already exists, review its contents instead of overwriting it.

## 3. Run the rule {#step-3}

~~~bash
./bin/iac-policy-gate evaluate \
  --plan testdata/plan-fail.json --config policy-gate.team.yaml \
  --profile ownership --format json |
  jq -e 'if .evaluation_status == "completed" then
    {profile, findings: [.findings[] | {rule_id, severity, resource_address, message}]}
  else error(.error // "Policy Gate evaluation did not complete") end'
~~~

~~~text
{
  "profile": "ownership",
  "findings": [
    {
      "rule_id": "demo.team.owner-tag",
      "severity": "medium",
      "resource_address": "aws_s3_bucket.example",
      "message": "Add a non-empty owner tag to the planned bucket."
    }
  ]
}
~~~

Expect a `demo.team.owner-tag` finding with `medium` severity. To customize the example, copy the Rego, change the criterion and give it a stable ID. Test passing, failing and unknown inputs.

<aside>A profile selects <strong>what to check</strong>. A deployment policy specifies <strong>how to act on the result</strong>.</aside>

When you reach CI integration, take this same YAML file and `ownership` profile to the runner: [From your fork to your first CI pipeline](../pipelines/#fork-to-ci).

## Optional exercise: write your own Rego rule {#custom-rego}

After you run the `owner` check, write a `cost-center` rule and compare the plan with and without the tag.

<details><summary>Open the exercise</summary><h3>Write a check and register it in the profile</h3><p>This example requires a <code>cost-center</code> tag on new or changed buckets. The first file defines the observation. The YAML selects the Rego query in a profile. The last file denies violations or inconclusive evidence and asks for review otherwise.</p><div class="code"><div><span>BASH</span><button type="button" class="copy"></button></div><pre><code>lab=$(mktemp -d)
cat &gt; "$lab/cost-center.rego" &lt;&lt;'REGO'
package demo.tags

import rego.v1

check := [observation |
    some rc in input.resource_changes
    rc.mode == "managed"
    rc.type == "aws_s3_bucket"
    some action in rc.change.actions
    action in {"create", "update"}
    observation := assess(rc)
]

unknown(change) if object.get(change, "after_unknown", {}) == true
unknown(change) if object.get(change, ["after_unknown", "tags"], false) == true
unknown(change) if object.get(change, ["after_unknown", "tags", "cost-center"], false) == true

assess(rc) := finding(rc, "indeterminate", "The cost-center tag is unknown in the plan.") if {
    unknown(rc.change)
} else := finding(rc, "pass", "The bucket has a non-empty cost-center tag.") if {
    value := object.get(rc.change, ["after", "tags", "cost-center"], "")
    is_string(value)
    trim_space(value) != ""
} else := finding(rc, "fail", "Add a non-empty cost-center tag to the bucket.")

finding(rc, status, message) := {
    "resource_address": rc.address, "status": status, "message": message
}
REGO

cat &gt; "$lab/policy-gate.yaml" &lt;&lt;'YAML'
schema_version: "1"
policies:
  demo.team.cost-center:
    file: cost-center.rego
    query: data.demo.tags.check
    severity: medium
profiles:
  cost-center:
    include_rules: [demo.team.cost-center]
YAML

cat &gt; "$lab/deploy.rego" &lt;&lt;'REGO'
package deploy

import rego.v1

decision := {"action": "Deny", "reason": "The cost-center check was inconclusive."} if {
    input.report.summary.rules_indeterminate &gt; 0
} else := {"action": "Deny", "reason": "A bucket is missing the cost-center tag."} if {
    some finding in input.report.findings
    finding.rule_id == "demo.team.cost-center"
} else := {"action": "RequireApproval", "reason": "No tag violation; this lab still requires review."}
REGO</code></pre></div><h3>Compare a bucket with and without the tag</h3><div class="code"><div><span>BASH</span><button type="button" class="copy"></button></div><pre><code>(
  set -euo pipefail
  cp testdata/plan-fail.json "$lab/missing-tag.json"
  jq '(.resource_changes[] | select(.type == "aws_s3_bucket") |
       .change.after.tags["cost-center"]) = "finance"' \
    "$lab/missing-tag.json" &gt; "$lab/with-tag.json"

  for scenario in missing-tag with-tag; do
    printf '\n%s\n' "$scenario"
    ./bin/iac-policy-gate evaluate \
      --plan "$lab/$scenario.json" --config "$lab/policy-gate.yaml" \
      --profile cost-center --deploy-policy "$lab/deploy.rego" \
      --deploy-context examples/deployment/uat-apply.json --format json \
      &gt; "$lab/$scenario.report.json"
    jq '{findings: [.findings[] | {rule_id, resource_address, message}],
         decision: (.deployment_decision | {action, reason})}' \
      "$lab/$scenario.report.json"
  done
)</code></pre></div><p><strong>Result:</strong> without the tag, the report explains the finding and returns <code>Deny</code>. With the tag, this rule emits no finding, and the example returns <code>RequireApproval</code>. Only the <code>cost-center</code> profile is evaluated. See <a href="../pipelines/#github-actions">the GitHub Actions example</a> to consume the result.</p></details>

<aside><strong>Before you move on:</strong> The <code>ownership</code> profile runs only the tag check and explains why the bucket failed. Writing the <code>cost-center</code> check is an optional exercise.</aside>

<div class="pager"><a href="../quickstart/">← Quickstart</a><a href="../decisions/">Deployment decisions →</a></div>
