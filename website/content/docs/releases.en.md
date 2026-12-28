---
title: "Release notes"
description: "Published IaC Policy Gate versions and download references."
url: /releases/
weight: 23
---

## v1.3.0

Opt-in plan source provenance with operator-reviewed locations, byte-level plan/source digests, and mapped, partial and unknown results in schema 1 JSON and SARIF. No new policy checks or packs; existing decisions and exit codes are unchanged. See [source provenance](../feedback-packs/#source-provenance-v130) and confirm availability at the [official Releases page](https://github.com/iacstack/iac-policy-gate/releases) before downloading.

## v1.2.1 · December 24, 2026

Version 1.2.1 is the first published release in this series. The source check stopped packaging for the v1.2.0 tag before publication. The corrected workflow stages binaries outside the checkout.

- Review deterministic feedback and export SARIF alongside schema 1 JSON. Plan findings retain their unmapped status.
- Choose the [Common and AWS IAM packs](../feedback-packs/) or review standalone IAM JSON with statement locations. The existing decisions, exit codes and 54 FSBP checks are preserved.
- Download the verified Linux amd64 or arm64 archive and matching source. Project-owned material uses Apache-2.0. See [third-party terms](../legal/).

[Release and checksums](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.1) · [Changelog](https://github.com/iacstack/iac-policy-gate/blob/v1.2.1/CHANGELOG.md)

## v1.1.0 · December 18, 2026

- Updated embedded OPA to v1.23.3.
- Added the local security-group quickstart using the verified release binary, with two sample findings and monitor advisory.
- Published Linux amd64 and arm64 archives with SHA256SUMS.

[Download and release notes](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.1.0) · [Changes since v1.0.0](https://github.com/iacstack/iac-policy-gate/compare/v1.0.0...v1.1.0)

## v1.0.0 · December 16, 2026 (UTC)

- First published v1 release with the Go CLI, embedded OPA, versioned profiles, plan evaluation and optional Rego deployment policy.
- Linux amd64 and arm64 release archives with SHA256SUMS.

[Release v1.0.0](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.0.0)

Pin the binary and policy-pack revision independently. Review release notes and test policies and decision routing on representative plans before upgrading. Retain the verified previous binary and its compatible policy/config checkout. If a rollout fails, restore both pins and re-run the policy/decision smoke before allowing apply. The Gate has no cluster or state migration.

[All releases](https://github.com/iacstack/iac-policy-gate/releases)
