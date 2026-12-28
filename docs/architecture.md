# Architecture and responsibility boundaries

> **Architecture boundaries.** The published local evaluator implements these boundaries. Remote pack resolution remains out of scope. See the [pipeline walkthrough](pipeline-integration.md) for integration and the [release notes](../CHANGELOG.md) for version-specific availability. [Architecture decision records](adr/README.md) explain the durable trade-offs.

The product is **one Go binary in the runner**, not a hosted service or a controller. The public policy model is **modules → profiles → evaluation**. Inside the binary, separate resolution, evaluation, optional advisory and reporting so a change to Git or output formatting does not change rule semantics.

```mermaid
flowchart LR
  Src["Versioned modules + named profile"] --> Resolve["Resolver"]
  Plan["Terraform / OpenTofu plan JSON"] --> Eval["Evaluator · OPA/Rego"]
  Resolve -->|Resolved modules and revision| Eval
  Eval -->|Raw findings unchanged| Rep["Reporter"]
  Eval -->|Only when configured| Advisory["Advisor · optional"]
  Decision["Versioned decision policy"] --> Advisory
  Advisory -->|Recommendation and reasons| Rep
  Resolve -->|Source and revision metadata| Rep
  Rep -->|Terminal summary or versioned JSON| Pipe["Pipeline · owns the decision"]

  classDef input fill:#E6F0FB,stroke:#A2BCD6,color:#173354
  classDef engine fill:#173354,stroke:#254E77,color:#FFFFFF
  classDef output fill:#E8F6F2,stroke:#9DCBC1,color:#0B6C60
  class Src,Plan,Decision input
  class Resolve,Eval,Advisory,Rep engine
  class Pipe output
```

| Component | Owns | Does not own |
| --- | --- | --- |
| **Policy modules** | Stable rule IDs, default severity, applicability, findings and Rego tests. Organize by domain (S3, EC2, database) or business rule. | Git credentials, rollout policy, approvals or exit codes. |
| **Profiles** | Compose modules and individual rules into a named check set; supply policy inputs if needed. | Blocking thresholds or the next pipeline stage. |
| **Resolver** | Read the profile, resolve inputs from a local checkout, validate missing or conflicting rule IDs, and record the exact policy revision. | Cloud scans, apply, and user authentication; CI checks out private repos. |
| **Evaluator** | Validate the plan input and evaluate selected rules through OPA, producing typed outcomes for pass, fail, not applicable and indeterminate. A value that is still unknown in the plan is not a pass. | Git setup, UI rendering, and deployment decisions. |
| **Advisor (optional)** | Reduce the completed evaluation to a recommendation using a separate versioned policy. Record the matched rules, actions and policy provenance. | Choosing what to evaluate, changing the underlying evidence, invoking CI gates or acting on infrastructure. |
| **Reporter** | Produce terminal and machine-readable views from one result. Keep rule totals separate from finding totals. Record rule, resource, severity, explanation, policy provenance and plan digest. Include an advisory only when requested. | Re-evaluating rules or deciding whether findings are allowed. |
| **Pipeline** | Generate the plan, choose profile and pinned policies, protect artifacts, optionally select a decision policy, and decide whether to monitor, block, open an approval, or apply the same saved plan. | Implementing Rego rule evaluation. |

## Evidence and reporting in v1.2.1

Policy metadata can name a versioned pack, supply a remediation hint, or bind rule-specific YAML parameters to an isolated OPA store. The original plan input remains unchanged for existing rules. The optional IAM adapter extracts rendered, unmasked documents once per evaluation. Go owns input boundaries, duplicate-key detection and source offsets. Rego owns applicability, statement checks and the interpretation of conditions.

The evaluator distinguishes observations by address, attribute, document kind and statement index. It orders the results before computing the summary. The CLI renders the same completed report as text or JSON and optionally writes SARIF. Standalone IAM has a distinct input digest and no deployment path. See [the report contract](feedback-and-packs.md) and [IAM analysis](iam-policy-pack.md).

## Candidate source provenance

[ADR 0009](adr/0009-operator-supplied-plan-provenance.md) proposes a report-only extension: a trusted operator or tool supplies the plan-bound source association, and the reporter checks local bytes and marks mapped, partial or unknown. It does not interpret HCL or change the evaluator or decision policy.

## Product boundaries

- Use a local policy checkout, a named profile and one evaluation command. Official packs are opt-in as documented; private and custom checkouts remain first-class. No remote registry, backend or credential abstraction is required.
- Keep a single typed result contract, with a schema version independent of the binary and policy-pack versions. Missing policies, malformed input, and OPA failures are execution errors, not passes or ordinary findings.
- Give a failed check enough context to act: stable rule ID, affected address, severity, and a short reason. Keep raw plan JSON and secret values out of logs and reports.
- Exercise the boundaries separately: resolver tests for pinned revisions and invalid profiles; policy fixtures for applicable, unknown and failing inputs; report fixtures for schema and counts; advisor tests for severity, overrides and inconclusive checks; pipeline examples consuming results with and without an advisory.
- The local [decision policy](decision-policy.md) does not add another process. CI can bypass it and consume raw facts directly. Execution errors cannot silently yield a passing advisory.
- IaC Stack is one optional consumer. It does not become a dependency and its controller does not change.
