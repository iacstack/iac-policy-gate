# ADR 0008 — One release workflow, evidence-based qualification and unchanged promotion

- Status: Accepted
- Recorded (UTC): 2026-12-24
- Product: IaC Policy Gate
- Baseline: v1.2.1 and the existing standalone Go/OPA CLI.
- Scope: CI/CD only; no change to policy semantics, published artifacts or historical tags.

## Context

The previous CI built and smoke-tested a standalone amd64 binary, repeated its smoke before packaging, and repeated the same checks on the extracted archive. Release preparation again executed already-green unit/static tests and packaged separately. Preview releases required a manual publication step after qualification. Those paths increase runtime and make it easier to confuse a local test binary with the real distributed package.

## Decision

Retain the baseline Go/static/license/catalog/contract checks. Consolidate runtime/package acceptance into the extracted two-architecture packet (amd64 native and arm64 native or emulated as available) once per qualifying candidate, including CLI, deployment, FSBP, Common/IAM, SARIF, source and notices. Rebuild corresponding source offline once as a distinct portability test. Explicitly editorial-only changes skip that expensive package rehearsal; unknown and runtime/build/test changes default to qualification. Diagnostic probes remain available by manual validation, not a gate. No standalone cloud or cluster test unless a separate consumer integration is approved.

Publish through [one official workflow](../../.github/workflows/release-binaries.yml), manually dispatched from main. Prepare reuses exact successful main validation, checks artifact-specific distribution rights, builds the versioned output once, qualifies those exact archives, and stores them in an unpublished GitHub draft. This avoids exposing candidate bytes as public Actions artifacts. The recorded successful prepare run ID, release ID, source SHA and SHA-256 manifest identify the packet for human G2. A sanitized provenance receipt (no archive bytes) binds those inputs to the completed official prepare workflow. Promote verifies the exact successful prepare run and receipt, same draft ID, source/tag and checksums and releases the unchanged bytes as Latest with anonymous download verification. It never builds. Never use locally built binaries, personal token upload or a separate tag/publication workflow as a shortcut.

## Consequences and guarantees

- Baseline checks are not removed. Exact versioned packet acceptance always remains mandatory; test-only builds do not authorize release.
- Source/fixture/build input changes invalidate affected evidence; a failed, skipped or unrun test is never counted as passed.
- Distribution-rights approval and final artifact publication approval are distinct and fail closed. No prior version's approval is reused.
- The authorized maintainer must record G2 for the exact release version, source, official prepare run, draft ID, manifest/digests, evidence and accepted documentation in the review process before dispatching promote. GitHub actor identity and permissions govern dispatch. Do not impersonate external or additional reviewers. Existing repository branch, tag and organization controls still apply.
- A failed or incomplete draft is inspected rather than blindly rebuilt. Do not overwrite existing drafts or released bytes. The prepare workflow refuses existing tags/drafts; published state and anonymous readback are checked after promotion.

## Validation

[CI/CD runbook](../ci-cd.md), [validation workflow](../../.github/workflows/ci.yml), [release workflow](../../.github/workflows/release-binaries.yml), [packet verifier](../../scripts/check-release-packet.py), [prepare provenance verifier](../../scripts/check-release-receipt.py), [packet regressions](../../tests/licensing/test_release_packet.py), [licensing gate](../../scripts/check-license.py). Routine CI tests synthetic packet integrity (including tamper and wrong source cases); checking this process change does not publish or create a new release.

## Related decisions

[ADR 0001](0001-local-deterministic-evaluator.md), [ADR 0007](0007-apache-2-and-release-provenance.md).
