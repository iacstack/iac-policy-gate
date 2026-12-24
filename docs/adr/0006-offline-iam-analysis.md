# ADR 0006 — Analyze rendered IAM documents offline without claiming effective permissions

- Status: Accepted (retrospective record of the established design)
- Recorded (UTC): 2026-12-24; original decision date not asserted.
- Product: IaC Policy Gate.
- Baseline: [v1.2.1](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.1), [source commit `8f089017`](https://github.com/iacstack/iac-policy-gate/commit/8f089017af714b4181af9b10e01b05e517fa3ba3).
- Decision basis: maintainership direction and the published design and implementation referenced below. No separate RFC is asserted.

## Context and problem

IAM policy changes are easy to review poorly in large plans, and plan evidence often lacks rendered policy documents. Existing specialist analyzers offer broader validation, but the Gate needs explainable, organization-configurable results under the same pre-apply contract.

## Options considered

- Call AWS services for effective permissions analysis: richer account context, but external credentials/network and a different responsibility.
- Embed a separate broad IAM analyzer or assert complete IAM grammar/permission coverage: expansive scope with complex equivalence and dependency risks.
- Extract supported rendered documents and evaluate a deliberately bounded, useful subset offline.

## Decision

For the AWS IAM pack, Go owns input boundaries, duplicate-key detection, nesting bounds and the extraction/source-mapping adapter; Rego owns applicability, policy statement checks and condition classification. Cover selected managed HashiCorp AWS identity, trust and resource policy attributes. Detect configured action wildcards, scopable resource wildcards, broad PassRole, complement selectors, organization-restricted actions and broad trust. Reference-only attachments, unknown/masked/malformed content and unsupported conditions remain indeterminate; do not invent evidence from an ARN. A well-shaped Deny does not produce a grant finding. Standalone `evaluate-iam` accepts a supported JSON document kind and reports a document digest with no deployment path or deployment flags.

## Consequences and guarantees

- Outputs identify a resource/attribute and zero-based statement index when available, with a representative normalized match and condition classification; omit raw policy, principal, ARN and condition contents.
- AWS Access Analyzer and other IAM linting/least-privilege tools remain complementary. The Gate does not compute effective permissions, analyze principal graphs, certify compliance or inspect a live account. Do not infer an explicit deny or condition's full effect from a narrow statement check.
- Rego stays configurable while the Go adapter provides controlled input structures.

## Validation

[IAM policy guide](../iam-policy-pack.md), [configuration](../../policies/aws/iam/policy-gate.yaml), [adapter](../../internal/gate/iam.go), [pack tests](../../internal/gate/packs_test.go), [synthetic plan](../../examples/packs/review.plan.json) and [standalone example](../../examples/packs/identity.json). Baseline [CI](https://github.com/iacstack/iac-policy-gate/actions/runs/51507992538) succeeded. The documented limits are intentional; no live AWS evaluation is claimed.

## Related decisions

[ADR 0004](0004-structured-feedback-sarif.md), [ADR 0005](0005-opt-in-packs-and-evidence-limits.md).
