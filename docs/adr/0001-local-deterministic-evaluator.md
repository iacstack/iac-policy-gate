# ADR 0001 — Local deterministic evaluation in one Go CLI

- Status: Accepted (retrospective record of the established design)
- Recorded (UTC): 2026-12-24; original decision date not asserted.
- Product: IaC Policy Gate.
- Baseline: [v1.2.1](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.1), [source commit `8f089017`](https://github.com/iacstack/iac-policy-gate/commit/8f089017af714b4181af9b10e01b05e517fa3ba3).
- Decision basis: maintainership direction and the published design and implementation referenced below. No separate RFC is asserted.

## Context and problem

Infrastructure pipelines need independently repeatable pre-apply policy checks without adopting another control plane, changing the provisioning engine, or entrusting the decision to an AI model.

## Options considered

- Hosted evaluator or separately deployed OPA service: central operations, but network, availability and credential dependencies.
- Policy code embedded in each pipeline: convenient initially, but duplicate semantics and integration.
- One Go CLI embedding OPA/Rego: portable, locally executable and independently versioned.

## Decision

Use one runner-local Go CLI with embedded OPA to evaluate Terraform and OpenTofu plan JSON. Separate resolver, evaluator, optional decision logic and reporter. Keep decisions based on policy and input evidence, not an LLM. The evaluator needs neither Kubernetes, the IaC Stack Controller nor cloud API credentials. Do not introduce network-dependent policy lookup or execution. The policy checkout is already prepared by CI or the user.

## Consequences and guarantees

- Consumers deploy the CLI independently and can use the same policy model across existing pipelines and IaC Stack workflows.
- The Gate does not create a plan, provision resources, invoke cloud operations, or hold the execution lifecycle. Trusted policy content is code; offline evaluation is not a general sandbox for arbitrary hostile policy code.
- Reject unusable inputs, policy errors and runtime failures rather than presenting a successful evaluation. Resource discovery and post-apply compliance are outside the model.

## Validation

The baseline embeds OPA in [go.mod](../../go.mod); see [architecture](../architecture.md), [evaluator](../../internal/gate/evaluate.go), [CLI](../../internal/gate/cli.go) and [unit tests](../../internal/gate/cli_test.go). The [published validation run](https://github.com/iacstack/iac-policy-gate/actions/runs/51507992538) reports success for the baseline, including local smoke tests. This record does not rerun them or claim cloud/production qualification.

## Related decisions

[ADR 0002](0002-versioned-policy-packs.md), [ADR 0003](0003-pipeline-owned-enforcement.md).
