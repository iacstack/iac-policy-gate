# MVP and policy-pack roadmap

> **MVP progress.** The local evaluator, examples and fixture tests are available on the MVP branch. The broader policy packs below are planning, not coverage or compliance claims.

## Milestone 0 · Prove the five-minute experience

Start with **one end-to-end AWS rule**, two example profiles, and two ways to consume an evaluation. The first demo must not require a cloud account.

| Deliverable | Acceptance criterion |
| --- | --- |
| One testable rule | Check a specific bucket-level S3 Block Public Access setting. A known disabled setting is a finding about that setting, not proof the bucket is reachable. A missing resource is not applicable; an unknown setting is indeterminate. |
| Two named profiles | One selects the shipped demo rule; the other adds a fixture-only rule from a sample team pack. Changing the profile changes only which checks run, not enforcement. |
| One reliable evaluator | Use checked-in, sanitized Terraform and OpenTofu JSON fixtures for real input compatibility. Synthetic S3 inputs cover true, false, unknown and mixed evidence. Cover not applicable and technical failure separately. Invalid input, failed or undefined selected policy evaluation, and runtime errors must not appear as a clean pass. |
| Two pipeline examples | Consume the same findings in monitor-only mode and with the optional advisory to block or route for approval. The evaluation report is available either way; the pipeline owns the action. |
| Versioned packs | Record the revision used and demonstrate moving a pilot pipeline to a newer demo-pack revision while leaving another pinned. |
| First-time test | A reader who did not work on the tool can follow the local quickstart and identify the first failed rule, its resource, and the reason without help. |

## Milestone 1 · Ship two small, independently versioned packs

### AWS Foundations

Start where an IaC plan can provide solid evidence: S3 Block Public Access settings and EC2 security-group ingress checks, with additional services added incrementally. Candidate references:

- [CIS AWS Foundations Benchmark](https://www.cisecurity.org/benchmark/amazon_web_services).
- [AWS Foundational Security Best Practices](https://docs.aws.amazon.com/securityhub/latest/userguide/fsbp-standard.html) (FSBP).

Use those references to **map**, not duplicate, rules. One check can map to multiple standards, and a mapping can be partial. For example, a planned S3 bucket setting is not evidence of account-wide controls or the effective exposure of a live bucket. We do not reproduce benchmark text, claim certification, or count unsupported controls as passes.

### IaC Governance

Start with recurring problems that aren't tied to a security benchmark:

- **Approved modules:** allowlist module sources or registries supplied by the consuming team. Decide separately whether to require a particular revision. A plan or configuration may not prove the exact provenance required; cases without evidence are indeterminate or use explicit supplemental metadata. See the [Terraform JSON format](https://developer.hashicorp.com/terraform/internals/json-format).
- **Required ownership tags:** validate configurable keys on selected resource types; do not assume every resource is taggable or every value is known before apply.
- **Naming and sanctioned inputs:** allow the team to set prefixes, required variables or approved sources without editing the shared rule. Define what is checked before extending to broader organization conventions.

Ship rule configuration and fixtures alongside each pack. A team can consume either official pack, combine services in a profile, or add a private pack. Rules describe findings; optional decision policies remain a separate, team-owned choice.

## Catalog quality bar and expansion

Each rule needs a stable ID, scope, default severity, structured output, evidence limits, relevant framework mappings with reference version and control ID, and reproducible fixtures. Track different levels of evidence explicitly: **plan-observable**, **needs additional metadata**, or **runtime-only**. For mapped controls, record full versus partial mapping and avoid adding the same underlying check twice.

Expand only after the first two packs demonstrate coverage quality and a clean upgrade experience. Evaluate other frameworks and cloud providers by user demand, data available in plans, and how much of a real control we can verify. Do not turn the first catalog into a runtime compliance scanner.
