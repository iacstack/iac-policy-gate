# ADR 0004 — Versioned structured findings and truthful SARIF export

- Status: Accepted (retrospective record of the established design)
- Recorded (UTC): 2026-12-24; original decision date not asserted.
- Product: IaC Policy Gate.
- Baseline: [v1.2.1](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.1), [source commit `8f089017`](https://github.com/iacstack/iac-policy-gate/commit/8f089017af714b4181af9b10e01b05e517fa3ba3).
- Decision basis: maintainership direction and the published design and implementation referenced below. No separate RFC is asserted.

## Context and problem

Human reviewers and machine consumers (CI, portals and MCP integrations) need useful, stable remediation evidence without scraping human-readable logs. Plan JSON alone does not identify reliable HCL source lines.

## Options considered

- Text-only output or ad hoc new schemas: simple for a CLI, poor for integrations and compatibility.
- Fabricate source locations for plans: improves apparent annotation coverage at the cost of correctness.
- Extend the existing report additively with typed evidence and an optional standards-based export.

## Decision

Retain JSON schema version 1 and original meanings; add deterministic finding IDs, profile, reason, remediation, optional attribute/evidence and pack metadata. IDs derive from rule, address, attribute, document kind and statement index where available, with relative URI for mapped findings. Order results deterministically. Keep rule counts, finding counts and indeterminate observations separate; a failed rule can also have unresolved observations. Export SARIF 2.1.0 only when requested, as a sidecar to authoritative stdout. Use a new destination; export failure is technical failure. Preserve unlocated findings without fabricated locations; only map standalone JSON statements when paths and source offsets are trustworthy. Never include raw sensitive documents in evidence.

## Consequences and guarantees

- Existing JSON consumers retain field meanings and should tolerate additive properties. Finding IDs may change with renamed addresses or reordered statements; they are not lifetime resource IDs.
- SARIF results without locations remain visible in the artifact and counts even if a scanning platform cannot display them. No automatic upload occurs in validation.
- Hints guide review; the Gate never edits or remediates infrastructure automatically. MCP/agent consumers remain separate and may explain findings without making a policy decision on behalf of the evaluator.

## Validation

[Report and SARIF contract](../feedback-and-packs.md#json-and-sarif-contract), [feedback tests](../../internal/gate/feedback_test.go), [SARIF implementation](../../internal/gate/sarif.go), [pack smoke/schema validation](../../tests/packs-smoke.py), [roadmap qualification evidence](../roadmap.md#review-and-qualification). The documented development-branch synthetic IAM sample displayed a mapped alert on line 4; this does not establish mapping for plans. [Baseline CI](https://github.com/iacstack/iac-policy-gate/actions/runs/51507992538) succeeded.

## Related decisions

[ADR 0003](0003-pipeline-owned-enforcement.md), [ADR 0006](0006-offline-iam-analysis.md).
