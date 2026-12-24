# Pipeline integration walkthrough

For a complete, local-only GitHub Actions example, see the [governed workflow template](../examples/github-actions/README.md). It uses official GitHub Actions for checkout and artifacts, HashiCorp’s setup action, a pinned governance checkout, and three separate deployment routes.

> The CLI and local fixture examples are available; consult the [changelog](../CHANGELOG.md) for version-specific support. The production integration below is illustrative; it must be adapted to your runner, cloud credentials for plan/apply, and approval system. The [monitor](../examples/ci/monitor.sh) and [enforce](../examples/ci/enforce.sh) smoke examples use fixtures and never apply.

```text
checkout source and pinned policies
           ↓
plan → save binary plan + export JSON
           ↓
IaC Policy Gate → JSON report (+ optional recommendation)
           ↓
your workflow → alert / block / ask for approval
           ↓
if allowed, apply the same saved binary plan
```

## Prerequisites

- A CI runner with Terraform or OpenTofu initialized for the target workspace, and its normal permissions to produce a plan. The evaluator itself uses the plan file, not cloud credentials.
- A pinned IaC Policy Gate binary for the runner, built from a known commit or downloaded from a verified workflow artifact. The Go binary embeds OPA; no separate OPA service is needed.
- A versioned policy checkout (official or owned by the team) with a config/profile in it. For a private repo, have CI check it out with scoped read access before evaluation. Avoid passing tokens on the command line. Example: checkout the policy repo under `./policy-pack` at an exact commit or release ref, and reference the config in that checkout.
- A way to route the output. The sample uses jq in a Bash runner, but the eventual JSON contract can be consumed in any orchestrator. Keep plan files and detailed findings in restricted storage; do not print the raw plan in CI.

## 1. Generate and evaluate once

Run in the initialized IaC working directory. Save the binary plan for the apply stage, and pass its JSON representation to the evaluator. For OpenTofu, replace `terraform` with `tofu`. Both tools can expose sensitive values in JSON output; see [OpenTofu's `show` reference](https://opentofu.org/docs/cli/commands/show/).

```bash
set -euo pipefail
umask 077

terraform plan -input=false -out=tfplan
terraform show -json tfplan > plan.json

# Policies were already checked out at the selected revision.
iac-policy-gate evaluate \
  --plan plan.json \
  --profile basic \
  --config ./policy-pack/policy-gate.yaml \
  --format json > policy-report.json
```

A reliable evaluation with findings produces a report. A technical failure (bad input, missing policy, OPA error) is not a successful evaluation and should not reach the deployment. The pipeline checks both the command and the report. When moving across jobs, associate the report with both files in the same trusted pipeline run: the evaluator identifies the JSON it read, and CI records the digest of the saved binary plan from which that JSON was exported. Verify both digests before applying the saved binary plan; a JSON digest alone does not authenticate the binary plan.

## 2. Validate the report before acting

The shape below is the version 1 JSON report contract. Reject missing or incompatible fields instead of assuming zero findings. A completed evaluation can still contain indeterminate rules; the examples handle those explicitly.

```bash
jq -e '
  def count: type == "number" and . >= 0 and . == floor;
  .schema_version == "1" and .evaluation_status == "completed"
  and (.summary.rules_indeterminate | count)
  and (.summary.findings_by_severity as $severity
       | all(["critical", "high", "medium", "low", "info"][];
             . as $key | ($severity[$key] | count)))
' policy-report.json >/dev/null
```

### Path A: decide in the pipeline from the raw report

#### Monitor only

Keep recording successful evaluations without blocking on findings. Print counts rather than dumping sensitive details. An inconclusive check is visible even when the team is still in monitor mode.

```bash
jq -r '
  .summary as $s |
  "Policy findings: \($s.findings_by_severity | tojson); indeterminate rules: \($s.rules_indeterminate)"
' policy-report.json
```

#### Block or ask for approval

After validating the same report, the pipeline can block based on project rules. In this example, the deployment requires zero high or critical findings and zero inconclusive checks. In this path the check lives in the pipeline, not in the profile.

```bash
if ! jq -e '
  .summary as $s |
  $s.findings_by_severity.critical == 0
  and $s.findings_by_severity.high == 0
  and $s.rules_indeterminate == 0
' policy-report.json >/dev/null; then
  echo "Pipeline policy requires review before apply." >&2
  exit 1
fi
```

For a human review path, route the same condition to your CI platform's protected approval step instead of exiting. Attach or link the private report, include the rule IDs and policy revision, require an explicit decision, and only then let an authorized job apply the same saved plan. A separate pipeline can use the very same evaluator and profile yet choose only to alert.

### Path B: consume the optional recommendation

As an alternative to Path A, request the recommendation on the **same** evaluation call by adding the `--decision-policy` flag. The policy is a separate file; see the [sample](decision-policy.md). Do not run another plan or evaluation just to obtain an advisory.

```bash
set -euo pipefail
umask 077
iac-policy-gate evaluate \
  --plan plan.json \
  --profile basic \
  --config ./policy-pack/policy-gate.yaml \
  --decision-policy ./ci/production-decision.yaml \
  --format json > policy-report.json
```

Run the common report validation above, then check the recommendation explicitly. A missing or unrecognized recommendation is an error **for a pipeline that requested one**, not an approval.

```bash
set -euo pipefail
recommendation=$(jq -er '
  .advisory.recommendation | select(. == "pass" or . == "warn" or . == "deny")
' policy-report.json)
case "$recommendation" in
  pass) echo "Continue under the pipeline rules." ;;
  warn) echo "Continue and surface the policy warnings." ;;
  deny) echo "Stop here or route to protected approval." >&2; exit 1 ;;
esac
```

This shell example stops on `deny`. For human review, use the CI platform's protected approval stage with the same report and saved plan. The binary does not trigger a gate. The same raw facts remain available in this path.

## What teams can do with the result

- Print a readable summary in a job, register metrics or attach a sanitized report to a pull request.
- Route by severity, named rule ID, or the number of inconclusive checks to monitor, block, or require approval.
- Record the policy revision and plan identity for audit and compare pilot runs with production. Promote an identical pack revision pipeline by pipeline, independent of the binary release.

The evaluator does not grant approvals, run apply, or require any changes to the IaC Stack Controller. In an IaC Stack workflow, add this regular step between plan and the pipeline's existing decision point.

## Path C: Route by a versioned Rego deployment decision

Use this path if the organization keeps deployment criteria in Rego. Run one evaluation with the matching policy and context. Generate the context JSON from the trusted, resolved execution target and operation; do not copy it from pull-request content.

```bash
set -euo pipefail
umask 077
iac-policy-gate evaluate \
  --plan plan.json \
  --config ./policy-pack/policy-gate.yaml \
  --profile "$POLICY_PROFILE" \
  --deploy-policy ./policy-pack/deploy.rego \
  --deploy-context ./resolved-deployment-context.json \
  --format json > policy-report.json
action=$(jq -er '
  select(.evaluation_status == "completed" and .schema_version == "1") |
  .deployment_decision.action |
  select(. == "Allow" or . == "RequireApproval" or . == "Deny")
' policy-report.json)

case "$action" in
  Allow)           echo "Route through the existing apply controls." ;;
  RequireApproval) echo "Route to a protected approval job for this saved plan." ;;
  Deny)            echo "Stop: deployment policy denied this plan." >&2; exit 1 ;;
esac
```

This diagnostic fragment shows the routes and **does not itself authorize or run apply**. Explicitly wire the output to distinct downstream jobs; do not attach an unconditional apply after this script. Continue only once the respective route's controls have passed. An unrecognized or missing action makes `jq -e` fail and must not reach apply. Verify plan identity and the authorized actor in the pipeline. See the [deployment policy contract](deployment-policy.md) for input fields, exit codes and synthetic examples.
