# ADR 0002 — Evaluate the whole plan with versioned composable policies

- Status: Accepted (retrospective record of the established design)
- Recorded (UTC): 2026-12-24; original decision date not asserted.
- Product: IaC Policy Gate.
- Baseline: [v1.2.1](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.1), [source commit `8f089017`](https://github.com/iacstack/iac-policy-gate/commit/8f089017af714b4181af9b10e01b05e517fa3ba3).
- Decision basis: maintainership direction and the published design and implementation referenced below. No separate RFC is asserted.

## Context and problem

An approved Terraform module does not prevent additional resources from being declared beside it. Rules need reuse across environments while the evaluator must not silently change which policy was evaluated.

## Options considered

- Trust approved module membership alone: simpler, but misses other resources and settings.
- Hard-code checks and deployment thresholds in a binary: predictable compilation, costly policy rollout.
- Review the whole plan using independently versioned rules, packs and named profiles.

## Decision

Evaluate the whole provided plan JSON against the selected local configuration and profile. Profiles select modules or individual rules; they do not decide severity thresholds or deployment authorization. Rego rules describe observations using stable IDs, declared/default severities and applicability; optional parameters belong to the selected rule. Git/CI checks out pinned public or private policy revisions; the CLI does not clone a remote repository or manage its credentials. Keep the original plan input unchanged for existing rules. Record revision/source metadata, content digests and declared pack versions independently of the binary and report schema.

## Consequences and guarantees

- Organizations can add private rules, combine official packs and promote a pinned revision between pipelines without rebuilding the binary.
- Missing/conflicting policy definitions or invalid configuration fail technically. Unknown or masked evidence remains indeterminate; absence of an applicable resource is not applicable, not proof of compliance.
- Findings and policy identity survive optional downstream interpretation. Treat plan, policy and report artifacts as sensitive.

## Validation

Baseline [architecture](../architecture.md), [custom policy walkthrough](../custom-policy-walkthrough.md), [pack composition](../feedback-and-packs.md#combine-or-pin-packs) and [config resolver](../../internal/gate/config.go). The baseline [CI workflow](../../.github/workflows/ci.yml) tests evaluator and pack fixtures. See the [successful baseline validation run](https://github.com/iacstack/iac-policy-gate/actions/runs/51507992538).

## Related decisions

[ADR 0001](0001-local-deterministic-evaluator.md), [ADR 0005](0005-opt-in-packs-and-evidence-limits.md).
