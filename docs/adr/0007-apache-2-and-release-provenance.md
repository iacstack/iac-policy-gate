# ADR 0007 — Apache-2.0 project source and artifact-specific distribution review

- Status: Accepted (retrospective record of the established design)
- Recorded (UTC): 2026-12-24; original decision date not asserted.
- Product: IaC Policy Gate.
- Baseline: [v1.2.1](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.1), [source commit `8f089017`](https://github.com/iacstack/iac-policy-gate/commit/8f089017af714b4181af9b10e01b05e517fa3ba3).
- Decision basis: maintainership direction and the published design and implementation referenced below. No separate RFC is asserted.

## Context and problem

The project aims for broad reuse while preserving historical and upstream rights, distribution traceability and reproducible source builds. License choice is distinct from approval of a specific binary.

## Options considered

- Continue the earlier AGPL-only current-source policy: stronger network-source obligations but different adoption/distribution trade-offs.
- Apply a permissive license to all historical artifacts indiscriminately: simple messaging but unverified rights and incorrect historical scope.
- Offer Apache-2.0 prospectively for project-owned source, maintain upstream terms and review exact distribution inputs.

## Decision

Use Apache-2.0 for current project-authored source and documentation. Preserve earlier AGPL grants for copies received and actual third-party terms; do not rewrite old tags or presume a license for previous binary archives. Keep a paired source archive and checksums for reproducibility, not as an asserted Apache source-disclosure requirement. Review source/linked-component/toolchain notices and bind distribution approval to the exact reviewed inputs. Release verification checks version, source revision, checksums, notices and packaged binaries before promoting a draft to Latest.

## Consequences and guarantees

- Adoption and redistribution are governed by actual artifact terms; the current-source decision does not itself authorize redistributing a historical binary or approve a new artifact.
- Preserve project and third-party notice material without adding unrelated licensing restrictions. Existing release gates and publication controls remain separate from functional tests.
- A release checksum or successful test alone is not license approval. This is an engineering record, not a legal opinion or complete audit.

## Validation

[Current license](../../LICENSE), [licensing scope](../licensing.md), [historical source record](../../licensing/historical-snapshots.json), [distribution review](../../licensing/release-review.json), [release workflow](../../.github/workflows/release-binaries.yml) and [license validation](../../scripts/check-license.py). The [v1.2.1 release workflow](https://github.com/iacstack/iac-policy-gate/actions/runs/51508218192) succeeded and [v1.2.1](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.1) was published. That does not establish approval for this documentation branch or any later binary.

## Related decisions

[ADR 0001](0001-local-deterministic-evaluator.md).
