# ADR 0005 — Opt-in policy packs and evidence-bounded coverage

- Status: Accepted (retrospective record of the established design)
- Recorded (UTC): 2026-12-24; original decision date not asserted.
- Product: IaC Policy Gate.
- Baseline: [v1.2.1](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.1), [source commit `8f089017`](https://github.com/iacstack/iac-policy-gate/commit/8f089017af714b4181af9b10e01b05e517fa3ba3).
- Decision basis: maintainership direction and the published design and implementation referenced below. No separate RFC is asserted.

## Context and problem

Teams need reusable baseline checks and organization-specific restrictions, but a static plan cannot prove a live account's effective configuration or every control in a compliance framework.

## Options considered

- Mandate one universal baseline: convenient centrally, but mismatched policy and false coverage across environments.
- Expand framework and provider catalogs rapidly: wider apparent coverage, but difficult to verify and maintain.
- Maintain small opt-in packs with stable rules, explicit inputs, evidence limits and documented mappings.

## Decision

Maintain independently selectable, versioned packs; preserve existing default/demo profiles. The baseline FSBP catalog keeps 54 checks (42 Critical/High, 12 Medium), mapped to relevant AWS controls, not a claim of certification or runtime compliance. Common 1.0.0 provides configurable checks for naming, required ownership attributes, sanctioned scalar inputs and declared module origins. AWS IAM 1.0.0 is a separate opt-in pack (see ADR 0006). Composition is from trusted local content and explicit rule profiles. Rule quality, coverage boundaries and reproducible fixtures are required before expanding catalogs. The current delivery does not expand the gradual-control catalog beyond the explicitly scoped packs; future expansion is a candidate, not an approved release commitment.

## Consequences and guarantees

- Teams choose checks for their organization without editing shared rules, and independently choose what happens after finding a violation.
- Common checks target configured managed resources and planned values; unknown or sensitive masks take precedence. Module origins use component-aware exact matching; a declared pin or constraint is not proof of resolved code provenance.
- Distinguish plan-observable, additional-metadata and runtime-only controls and partial versus full mapping. Do not count unobservable checks as passes or present the Gate as a Security Hub substitute.

## Validation

[Common pack configuration](../feedback-and-packs.md#configure-the-common-pack), [Common manifest](../../policies/common/policy-gate.yaml), [FSBP coverage](../aws-fsbp-controls.md), [catalog](../aws-fsbp-catalog.md), [catalog validation](../../tests/check_aws_fsbp_catalog.py), [pack tests](../../internal/gate/packs_test.go), [roadmap](../roadmap.md). [Changelog](../../CHANGELOG.md) identifies Common/IAM as opt-in v1.2.1 features and unchanged FSBP coverage. Baseline [CI](https://github.com/iacstack/iac-policy-gate/actions/runs/51507992538) succeeded; independent external adoption feedback remains open.

## Related decisions

[ADR 0002](0002-versioned-policy-packs.md), [ADR 0006](0006-offline-iam-analysis.md).
