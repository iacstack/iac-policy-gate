# ADR 0003 — Separate findings, recommendations, deployment decisions and authorization

- Status: Accepted (retrospective record of the established design)
- Recorded (UTC): 2026-12-24; original decision date not asserted.
- Product: IaC Policy Gate.
- Baseline: [v1.2.1](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.1), [source commit `8f089017`](https://github.com/iacstack/iac-policy-gate/commit/8f089017af714b4181af9b10e01b05e517fa3ba3).
- Decision basis: maintainership direction and the published design and implementation referenced below. No separate RFC is asserted.

## Context and problem

An evaluator may find a legitimate policy violation while executing correctly. The deployment system still needs to distinguish a technical failure, an actionable policy decision and a human approval bound to an exact plan.

## Options considered

- Exit nonzero for every finding: convenient in basic CI, but loses the distinction between evaluation failure and policy outcome.
- Make the Gate own approval and apply: couples policy checks to execution and duplicates workflow authorization.
- Publish separate typed decisions and retain enforcement in the caller.

## Decision

The report contains observations and findings independent of enforcement. An optional versioned YAML advisory recommends `pass`, `warn` or `deny`, prioritizes rule-ID overrides over severity actions, and handles indeterminate checks explicitly. An optional versioned Rego deployment policy consumes the original plan, completed report and trusted context (environment and apply/destroy operation), and returns exactly a typed `Allow`, `RequireApproval` or `Deny` action and reason. Preserve findings and record policy/context digests. Missing/malformed requested decision or technical evaluation failure stops the workflow; never fall back to an allow route.

A completed evaluation returns exit 0 even for Deny or RequireApproval; technical failures return 2. The caller evaluates both exit status and required schema/action. The pipeline or optional IaC Stack workflow owns enforcement, actual authorization, human approval and apply; it binds the decision to the evaluated JSON and the corresponding saved binary plan, verifies both before applying and retains mandatory controls. An Allow result alone is never authorization.

## Consequences and guarantees

- Consumers can use raw facts or optional interpretive policies; a profile remains a selection mechanism rather than a gate.
- The pipeline must explicitly route each typed outcome and protect evidence; treating exit 0 as authorization is incorrect.
- Independent Gate use does not require changes to the controller. No policy action executes infrastructure, alters source, or grants approvals.

## Validation

See [decision policy](../decision-policy.md), [deployment contract](../deployment-policy.md), [pipeline handoff](../pipeline-integration.md), [deployment tests](../../internal/gate/deployment_test.go) and [deployment smoke](../../tests/deployment-smoke.sh). The baseline [CI run](https://github.com/iacstack/iac-policy-gate/actions/runs/51507992538) succeeded; local examples do not establish production approval or secure artifact storage in an arbitrary pipeline.

## Related decisions

[ADR 0001](0001-local-deterministic-evaluator.md), [ADR 0004](0004-structured-feedback-sarif.md).
