# IaC Policy Gate

**Evaluate Terraform and OpenTofu plans with OPA. Choose what to check in a profile and decide what to do in the pipeline.**

> **Distribution:** [GitHub Releases](https://github.com/iacstack/iac-policy-gate/releases) provides versioned Linux amd64 and arm64 archives, with SHA-256 checksums. The binary runs locally, without a hosted service. The AWS Foundations pack is included in the repository. The IaC Governance pack and broader coverage remain outside the current scope.

IaC Policy Gate is a standalone Go binary that reads a JSON plan and evaluates it with OPA/Rego. It always reports check results and finding severities. An optional, separate decision policy can add a `pass`, `warn`, or `deny` recommendation. An optional [Rego deployment policy](docs/deployment-policy.md) can also return a deployment decision from the evidence and workflow context. The binary does **not** approve a deployment, stop the workflow on a finding, or open an approval gate. The pipeline owns those actions. No IaC Stack Controller dependency is required.

![IaC Policy Gate flow: plan, profile and versioned policy pack feed the Go evaluator, which reports findings with an optional recommendation; the pipeline owns the next action.](docs/diagrams/evaluation-flow.svg)

## Download a release

Download the Linux archive for your architecture and the matching `SHA256SUMS` from
[Releases](https://github.com/iacstack/iac-policy-gate/releases). In the download
directory, run `sha256sum --ignore-missing -c SHA256SUMS` before extracting the archive.
Run `./iac-policy-gate --version` to verify the tag. Check out the same tag for
the sample profiles and policies. Do not send real plan files to a hosted service.

Maintain a release by dispatching **Release binaries** on `main` with a new
`vMAJOR.MINOR.PATCH`, or by pushing that tag from `main`. Release jobs build and
validate new binaries for each tag and refuse to replace an existing release.

## Quickstart (no AWS account or Kubernetes required)

From a checkout with Go 1.25+ and Git:

```bash
mkdir -p bin
go build -mod=readonly -trimpath -o bin/iac-policy-gate ./cmd/iac-policy-gate
./bin/iac-policy-gate evaluate --plan testdata/plan-fail.json
./bin/iac-policy-gate evaluate --plan testdata/plan-fail.json --profile expanded --format json
```

The first evaluation reports a known false bucket-level `block_public_policy` setting, **not** live public exposure. The expanded profile adds a sample team-owned check for the `owner` tag. The built-in profile and config defaults are `basic` and `policy-gate.yaml` in the working directory. For a private pack, let CI check it out, then pass its config path. The binary does not fetch remote packs itself.

When a successful [MVP validation run](https://github.com/iacstack/iac-policy-gate/actions/workflows/ci.yml) has an artifact, download the Linux amd64 archive and verify it with `sha256sum -c SHA256SUMS` before using it with the checked-out config and policies. For a complete local check, run `go test ./...` and `bash tests/smoke.sh` (the smoke test uses jq).

## AWS Foundations policy pack

This optional pack maps Terraform and OpenTofu plan checks to the official [AWS Security Hub FSBP control IDs](docs/aws-fsbp-controls.md). It is a pre-apply check, not a replacement for Security Hub CSPM. The original `basic` and `expanded` demo profiles are unchanged.

```sh
./bin/iac-policy-gate evaluate \
  --plan plan.json \
  --config policy-gate.aws-fsbp.yaml \
  --profile fsbp-critical-high \
  --format json
```

Use `fsbp-plan` for all 54 checks, `fsbp-critical-high` for the 42 Critical and High checks, or `fsbp-medium` for the 12 Medium checks. Use `fsbp-critical` for Critical only, or `fsbp-eks` for the EKS checks shipped in this pack. Add a profile with `include_rules: [EC2.8, S3.8, EKS.1]` to select exact controls. The [Terraform plan catalog](docs/aws-fsbp-catalog.md) lists the executable rules. The [coverage guide](docs/aws-fsbp-controls.md) explains what each rule can prove before apply. The [sources](docs/aws-fsbp-sources.md) record what we considered for reuse.

The CLI gives the rule, resource and reason for each finding. An indeterminate result is not a pass. The pipeline decides how to alert, stop, or require approval; the pack does not apply infrastructure.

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

## CLI and profiles

```sh
iac-policy-gate evaluate --plan plan.json --profile critical --config policy-gate.yaml --format json
```

Illustrative future catalog composition; the current [pack configuration](policy-gate.yaml) is runnable and uses the same profile keys:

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

## MVP report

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

Rule totals and finding totals are separate: one rule can flag several resources. For traceability, include the plan digest, resolved policy revisions and benchmark control IDs where applicable. Errors loading packs, compiling Rego or parsing a plan must be distinguishable from a completed run with findings. A completed run should not fail the job just because it found violations; reserve CLI execution errors for failures that prevent a reliable evaluation. The MVP exits `0` for a completed evaluation (including findings or advisory deny) and `2` for a technical/usage error. JSON mode keeps the full report on stdout. `rules_indeterminate` counts rules with unresolved observations, even when the same rule also found a failure. The schema is experimental.

## Optional decision policy

A profile answers **what to check**. A separate, versioned decision policy answers **what to recommend given the findings**. The same profile and plan can recommend `warn` in a monitoring workflow and `deny` in production. The evidence does not change.

Without a decision policy, the report has no `advisory` field. The consumer can implement its own logic using the same JSON. With one configured, the CLI adds a recommendation and reasons, without changing findings, severities, or technical exit behavior. An incomplete technical evaluation never produces a favorable recommendation. See [the proposed contract and sample policies](docs/decision-policy.md).

## Design guides

- [Architecture and responsibilities](docs/architecture.md): how the resolver, evaluator and reporter fit in one binary.
- [Optional deployment policy](docs/deployment-policy.md): version deployment criteria separately, including environment and operation.
- [Pipeline walkthrough](docs/pipeline-integration.md): prerequisites and examples for native recommendations or pipeline-owned logic.

## MVP and roadmap

The first milestone proves the local five-minute experience: one S3 rule, two profiles, and two pipeline examples. After that, build two packs users can actually consume: **AWS Foundations** and **IaC Governance**. See the [roadmap](docs/roadmap.md) for acceptance criteria, initial rules, framework mappings, and coverage limits.

**Out of scope for the MVP:** cloud inventory, runtime compliance scanning, automatic remediation, hosted evaluation and granting or executing approvals.
