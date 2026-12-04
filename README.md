# IaC Policy Gate

**Evaluate Terraform and OpenTofu plans with OPA. Choose what to check in a profile and decide what to do in the pipeline.**

> **Status: design draft.** The Go CLI, packs, profiles and report format below are proposals, not released features.

IaC Policy Gate is a standalone Go binary that reads a JSON plan and evaluates it with OPA/Rego. It always reports check results and finding severities. An optional, separate decision policy can add a `pass`, `warn`, or `deny` recommendation. The binary does **not** approve a deployment, stop the workflow on a finding, or open an approval gate. The pipeline owns those actions. No IaC Stack Controller dependency is required.

![IaC Policy Gate flow: plan, profile and versioned policy pack feed the Go evaluator, which reports findings with an optional recommendation; the pipeline owns the next action.](docs/diagrams/evaluation-flow.svg)

## Core evaluation layers

| Layer | Responsibility |
| --- | --- |
| **Policy modules** | Define reusable checks by domain, for example S3 exposure, EC2 security groups, database settings, or an organization's approved modules. A rule has a stable ID, severity, evaluation logic and tests. |
| **Profiles** | Compose modules and individual rules into a named set of checks. A team can create a basic baseline with selected high-severity checks, a medium-coverage profile, or a critical-environment profile spanning S3, EC2 and databases. Profile names describe coverage, not enforcement. |
| **Evaluation engine** | The Go CLI resolves the profile, loads the modules, supplies the Terraform or OpenTofu JSON plan to OPA, and produces the same report format regardless of where the policies came from. |

The workflow wraps these layers: **plan → evaluate → report (with or without a recommendation) → pipeline action → apply if allowed**. For example, one team may alert on a high finding; another may block or require approval for the same finding, without changing the rule or the profile.

## Bring your own policies

Profiles and policy modules can live together in a versioned repository: use an official public pack when published, extend a fork or copy, or use a team-owned public or private repository. Teams are not required to use the official pack. The MVP can read a local Git checkout that CI authenticates and prepares; direct Git source resolution is a later option. For reproducible results, pin the resolved policy revision. Do not put credentials in profiles or CLI flags, or send plans to a hosted evaluator. Treat plans and detailed findings as sensitive CI artifacts.

## Policy versions and gradual rollout

Pin the policy pack independently for each pipeline. For example, keep production on `v1.2.0`, try `v1.3.0` in a pilot pipeline, then promote that same revision after comparing the reports. To roll back, revert the pin without rebuilding the CLI. The official default should resolve to a known release, not a moving branch. For a team-owned checkout, CI can pin the commit.

Record the policy source, requested release or ref when known, and resolved commit for each pack in the report. Policy pack, CLI, and report schema versions are separate. The resolved commit makes evaluations reproducible even if a branch or tag changes.

## Proposed CLI and profiles

```sh
iac-policy-gate evaluate --plan plan.json --profile critical --config policy-gate.yaml --format json
```

Example profile configuration. Names and keys are illustrative:

```yaml
profiles:
  basic:
    include_rules:
      - aws.s3.public-access
      - aws.ec2.unrestricted-ssh
  medium:
    include_modules: [aws.s3, aws.ec2]
  critical:
    include_modules: [aws.s3, aws.ec2, aws.database]
    include_rules: [org.aws.approved-module]
```

The critical profile checks more, but it doesn't set a block threshold or mean all findings are critical. Rule severity describes impact; each pipeline chooses its own response.

## Proposed report

A human-readable summary should make failures easy to scan, like a Terraform plan summary: how many rules passed, failed or did not apply, the number of findings by severity, and the rule and resource behind each failure. The JSON form carries the same facts for automation. Passing checks can be shown in the detailed output; a skipped or indeterminate check is **not** a pass.

```json
{
  "schema_version": "1",
  "evaluation_status": "completed",
  "profile": "basic",
  "summary": {
    "rules_evaluated": 2,
    "rules_passed": 1,
    "rules_failed": 1,
    "rules_not_applicable": 0,
    "rules_indeterminate": 0,
    "findings_by_severity": {"critical": 0, "high": 1, "medium": 0, "low": 0, "info": 0}
  },
  "checks": [
    {"rule_id": "aws.ec2.unrestricted-ssh", "status": "pass"},
    {"rule_id": "aws.s3.public-access", "status": "fail", "finding_count": 1}
  ],
  "findings": [
    {
      "rule_id": "aws.s3.public-access",
      "resource_address": "aws_s3_bucket.example",
      "severity": "high",
      "message": "The plan allows public access."
    }
  ]
}
```

Rule totals and finding totals are separate: one rule can flag several resources. For traceability, include the plan digest, resolved policy revisions and benchmark control IDs where applicable. Errors loading packs, compiling Rego or parsing a plan must be distinguishable from a completed run with findings. A completed run should not fail the job just because it found violations; reserve CLI execution errors for failures that prevent a reliable evaluation. The precise schema and exit codes are still open.

## Optional decision policy

A profile answers **what to check**. A separate, versioned decision policy answers **what to recommend given the findings**. The same profile and plan can recommend `warn` in a monitoring workflow and `deny` in production. The evidence does not change.

Without a decision policy, the report has no `advisory` field. The consumer can implement its own logic using the same JSON. With one configured, the CLI adds a recommendation and reasons, without changing findings, severities, or technical exit behavior. An incomplete technical evaluation never produces a favorable recommendation. See [the proposed contract and sample policies](docs/decision-policy.md).

## Design guides

- [Architecture and responsibilities](docs/architecture.md): how the resolver, evaluator and reporter fit in one binary.
- [Pipeline walkthrough](docs/pipeline-integration.md): prerequisites and examples for native recommendations or pipeline-owned logic.

## First milestone

1. Build a Go CLI that evaluates a local JSON plan with a named profile and OPA modules.
2. Ship a small set of tested AWS checks for plan-observable risks, starting with public S3 exposure and other high-severity controls. Map checks to the [CIS AWS Foundations Benchmark](https://www.cisecurity.org/benchmark/amazon_web_services) where applicable; do not claim full coverage or certification.
3. Demonstrate a basic and a broader profile, a team-owned rule, and both terminal and JSON output. Test pass, fail, not applicable, indeterminate and execution-error cases.
4. Add the optional decision-policy layer: severity defaults, rule-ID overrides, and machine-readable reasons. Demonstrate the same findings with and without an advisory; a pipeline can monitor, block, or hand off for approval. Keep IaC Stack as an optional integration.

**Out of scope for the initial release:** cloud inventory, runtime compliance scanning, automatic remediation, hosted evaluation and built-in approvals.
