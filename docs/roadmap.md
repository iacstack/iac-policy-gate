# IaC Policy Gate roadmap

> **Status.** Published v1.3.0 adds [operator-supplied plan source provenance](source-provenance.md), building on v1.2.1 [structured feedback, SARIF and Common](feedback-and-packs.md) and [AWS IAM Policy](iam-policy-pack.md). Each optional pack declares its own version. Publication does not establish integration compatibility or runtime qualification.

## Next evolution — contextual, evidence-driven governance

**Proposed v1.4.0:** trusted extensible Policy Context; machine-readable capability/profile and catalog discovery; actionable safe feedback; coordinated Controller, Backstage, CLI and verified Policy Gate MCP integration, preserving the standalone evaluator and existing contracts. Design the next Policy Contract V2 input adapter model. Later milestones may evaluate Kubernetes manifests and platform intent, Ansible Check Mode, Helm and authorized Day-2/drift evidence, with explicit applicability and support boundaries. Do not expand unrelated active product releases or claim every input kind is already supported.

See the [detailed roadmap: contextual and evidence-driven governance](roadmap-contextual-governance.md) for priorities, responsibilities, acceptance and future candidates. The earlier roadmap below remains relevant as design history and pack-expansion backlog.

## Review and qualification

- [x] Preserve schema 1, independent deployment decisions and unresolved evidence. Add deterministic guidance and optional SARIF output with explicit mapping status.
- [x] Test a source-backed standalone JSON statement and unmapped plans against the SARIF schema and GitHub location requirements. Keep counts for CI.
- [x] Supply configurable Common and IAM rules, plan fixtures and a standalone IAM review path.
- [x] Confirm the synthetic iam.pass-role alert in GitHub code scanning on the development branch at examples/packs/identity.json, line 4. The validation workflow performs no upload.
- [ ] Qualify the [opt-in plan source provenance (v1.3.0)](source-provenance.md) and keep operator-supplied associations distinct from future automatic HCL mapping. Coordinate a separately reviewed MCP consumer.
- [ ] Collect external feedback on remediation, onboarding and policy configuration before expanding the policy packs.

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

## Milestone 1 · Build independently versioned policy packs

### AWS Foundations

Start where an IaC plan can provide solid evidence: S3 Block Public Access settings and EC2 security-group ingress checks, with additional services added incrementally. Candidate references:

- [CIS AWS Foundations Benchmark](https://www.cisecurity.org/benchmark/amazon_web_services).
- [AWS Foundational Security Best Practices](https://docs.aws.amazon.com/securityhub/latest/userguide/fsbp-standard.html) (FSBP).

Use those references to **map**, not duplicate, rules. One check can map to multiple standards, and a mapping can be partial. For example, a planned S3 bucket setting is not evidence of account-wide controls or the effective exposure of a live bucket. We do not reproduce benchmark text, claim certification, or count unsupported controls as passes.

### AWS IAM Policy

The [six-rule pack](iam-policy-pack.md) supports selected identity, trust and resource policy documents in Terraform/OpenTofu plans and an opt-in standalone JSON command. Keep the following scope when reviewing extensions.

- **Action wildcards:** flag broad grants such as `*`, `iam:*`, `dynamodb:*`, or `ec2:*` for services selected by the organization. Keep action wildcards distinct from resource wildcards and account for policy statements where a resource wildcard is required.
- **Organization-defined restrictions:** allow teams to configure disallowed actions or service patterns, for example actions under `organizations:`. Consider rule-specific constraints on conditions in trust or permission policies; do not ban all `Condition` clauses or treat them all as equivalent.
- **Evidence and scope:** test allow versus deny, wildcard and case handling, `NotAction`, trust principals, and JSON that is malformed, unknown, or only partly available. Missing evidence must not pass. Report the rule, policy or resource, statement (where available), and the matching action or condition without printing the full policy. This is a preventive check, not an effective-permissions analysis or a substitute for permission boundaries or SCPs.

The pack uses shared Rego helpers and team-owned YAML parameters. Profiles continue to select checks. The report and optional plan decision policy use the existing pipeline contract.

### Common (provider-agnostic)

The [four Common rules](feedback-and-packs.md#configure-the-common-pack) cover selected resource attributes and module declarations. Keep these evidence boundaries when reviewing additional targets.

- **Approved modules:** allowlist approved Git organizations, repositories or registries supplied by the consuming team. Compare normalized host and organization boundaries, not substring matches. Decide separately whether to require a particular revision. A plan or configuration may not prove the exact provenance required; cases without evidence are indeterminate or use explicit supplemental metadata. See the [Terraform JSON format](https://developer.hashicorp.com/terraform/internals/json-format).
- **Required ownership tags:** validate configurable keys on selected resource types; do not assume every resource is taggable or every value is known before apply.
- **Naming and sanctioned inputs:** allow the team to set prefixes, required variables or approved sources without editing the shared rule. Define what is checked before extending to broader organization conventions.

Ship rule configuration and fixtures alongside each pack. A team can consume any official pack, combine services in a profile, or add a private pack. Rules describe findings; optional decision policies remain a separate, team-owned choice.

## Catalog quality bar and expansion

Each rule needs a stable ID, scope, default severity, structured output, evidence limits, relevant framework mappings with reference version and control ID, and reproducible fixtures. Track different levels of evidence explicitly: **plan-observable**, **needs additional metadata**, or **runtime-only**. For mapped controls, record full versus partial mapping and avoid adding the same underlying check twice.

Expand incrementally after validating each pack's coverage quality and upgrade experience. Evaluate other frameworks and cloud providers by user demand, data available in plans, and how much of a real control we can verify. Do not turn the first catalog into a runtime compliance scanner.
