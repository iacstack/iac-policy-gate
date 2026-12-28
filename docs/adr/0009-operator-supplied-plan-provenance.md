# ADR 0009 — Optional operator-supplied plan source provenance

- Status: Accepted for v1.3.0 scope (separate release qualification required).
- Extends [ADR 0004](0004-structured-feedback-sarif.md).
- Product: IaC Policy Gate.

## Context and options

Plan JSON gives exact resource instance addresses and planned attributes, not source code line positions. Guessing lines by resource names or removing indices can misidentify nested, repeated, deposed or remote modules. Introducing an HCL parser alone still cannot establish a plan's original source checkout, remote resolution or variable provenance.

Options: continue only with unmapped plan results; infer lines heuristically (rejected); accept explicit metadata from the operator or trusted mapping tool, validate exact source/plan bytes and label its asserted association; invest in a separately designed HCL-aware source-mapping producer. This version implements the third option without new dependencies, policy rules, packs or engine invocation. The last remains future work and requires its own evidence contract.

## Decision

The optional plan-only map binds exact plan bytes, full resource instance address and selected attribute (or resource declaration) to a repository-relative HCL URI, one-based line and exact source file digest. Validate bounded JSON shape, duplicate keys, path containment and non-symlink sources. Distinguish mapped (byte-verified operator claim), partial (verified declaration only), and unknown. Do not infer HCL semantics or assert an independently verified address-to-line association. A stale/missing source does not change a policy result. Malformed metadata and plan identity mismatch are technical errors.

Add source_map_digest and source_provenance to existing schema 1 reporting only; preserve plan IDs, check outcomes, rule counts, Rego evaluation, advisory and deployment decisions, and existing standalone IAM source mapping. Extend optional SARIF with provenance and only exact metadata's physical locations. No uploads or expansion of filesystem authority. Operator chooses an authorized, protected checkout and may use the included offline helper to bind already-reviewed locations to bytes. The helper is not a source locator.

## Consequences and validation

This narrows the review gap without introducing false precision or automatic HCL attribution. Consumers can preserve unmapped findings and clearly label operator claims. No runtime dependencies or changes to pack versions. Tests exercise exact instance matching, nested/repeated modules, ambiguous and stale metadata, source paths, legacy report parity, real Terraform and OpenTofu plan fixtures and SARIF parity. See [contract and example](../source-provenance.md), [CLI tests](../../internal/gate/source_test.go) and [package smoke](../../tests/packs-smoke.py). Exact release-package qualification and G2 publication approval remain separate.
