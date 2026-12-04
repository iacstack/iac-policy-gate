# IaC Policy Gate

**Policy-as-code for Terraform and OpenTofu plans, independent of the pipeline orchestrator.**

> **Status: design draft.** The Go CLI, policy packs, examples and result schema below are proposed, not released.

IaC Policy Gate is a standalone Go binary that evaluates an IaC plan with OPA and Rego. It selects versioned rules using a named profile, evaluates them in the CI runner, and emits a structured result. **The pipeline owns the next step:** continue, block, or request manual approval. IaC Stack Controller can call it as an optional step between plan and apply, without a controller change or dependency in either direction.

## How it works

```text
Terraform / OpenTofu plan (JSON) + profile + policy packs
                         |
                 Go CLI + OPA / Rego
                         |
             versioned decision + findings
                         |
               pipeline decides what to do
```

- **Packs** contain versioned Rego rules, metadata and tests. Use the official public pack when published, a team-owned public or private Git repo, a fork/copy, or a local checkout. A team can extend the official pack or create business rules without using it at all.
- **Profiles** select and enable or disable rules, configure their parameters, and choose whether findings warn or block. The pack declares each rule's default severity; profiles can override it. Keep these settings in configuration, not repeated in every pipeline.
- **The runner** uses existing CI Git authentication with read-only access for private packs. The MVP can read a checkout already prepared by CI; direct Git resolution is planned. Pin pack commits or controlled release refs for repeatable results. Teams can opt into updates to the shared pack without maintaining their own copy.
- **Evaluation** runs locally. Do not pass Git credentials as CLI flags, put them in profiles, upload the plan to a hosted evaluator, or copy raw plan content into the result. Treat plans and detailed reports as sensitive CI artifacts.

## Proposed CLI

```sh
iac-policy-gate evaluate --plan plan.json --profile aws-ci --config policy-gate.yaml --format json
```

Example profile (illustrative; exact schema TBD):

```yaml
profiles:
  aws-ci:
    packs: [aws-foundations, organization-rules]
    rules:
      aws.s3.public-access:
        enabled: true
        enforcement: block
      org.aws.approved-module:
        enabled: true
        severity: high
        enforcement: warn
```

## Proposed result contract

Severity describes impact, not enforcement. Suggested levels: **critical**, **high**, **medium**, **low**, and **info**. The same high-severity rule can warn during rollout and block in another profile without any change to pipeline code.

| Decision | Meaning |
| --- | --- |
| `approved` | Evaluation completed with no actionable findings. |
| `approved_with_alerts` | Findings exist, but none block under the selected profile. |
| `rejected` | At least one finding matched a blocking rule. |
| `error` | The evaluation could not complete reliably; do not treat it as approval. |

Example report (draft):

```json
{
  "schema_version": "1",
  "decision": "approved_with_alerts",
  "profile": "aws-ci",
  "summary": {
    "policies_evaluated": 8,
    "findings_by_severity": {"critical": 0, "high": 1, "medium": 0, "low": 0, "info": 0},
    "warnings": 1,
    "blocking": 0
  },
  "findings": [
    {
      "rule_id": "org.aws.approved-module",
      "resource_address": "aws_s3_bucket.example",
      "severity": "high",
      "enforcement": "warn",
      "message": "Use an approved organization module."
    }
  ]
}
```

Record resolved pack versions, the evaluated plan digest, and applicable benchmark control IDs for traceability. Missing packs, invalid profiles, unsupported input or Rego failures must be distinguishable from policy rejection. The exact exit-code mapping and JSON schema are open design decisions. A workflow can act on the decision, the counts, or specific rule IDs; it owns any approval step.

## First milestone

1. Build a Go CLI that evaluates a local JSON plan, named profile and policy pack with OPA.
2. Ship a small, tested set of high-severity AWS checks, starting with public S3 exposure and other controls observable in a plan. Use the [CIS AWS Foundations Benchmark](https://www.cisecurity.org/benchmark/amazon_web_services) as an initial mapping reference, not a claim of full coverage or certification. Record the benchmark version and control IDs as checks are added.
3. Test pass, warn, reject and error outcomes, including a custom business rule. Demonstrate both monitor-only and blocking profiles.
4. Document private checkout and generic CI usage. Keep the optional IaC Stack workflow example separate from the controller.

**Out of scope for the first version:** cloud inventory, runtime compliance scanning, automatic remediation and a hosted evaluation service.
