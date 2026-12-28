# Changelog

## v1.3.0

Release availability is confirmed by the [official Releases page](https://github.com/iacstack/iac-policy-gate/releases).

- Opt-in plan source provenance with `--source-map` and `--source-root`: operator-reviewed exact locations, plan/source digests, explicit partial and unknown results, and SARIF/text/JSON reporting. The association is operator-supplied, not inferred. Existing schema 1, standalone IAM mapping, decisions, policy checks and pack versions are unchanged. See the [source provenance guide](docs/source-provenance.md).

## [v1.2.1](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.1) · 2026-12-24

Version 1.2.1 is the first published release in this minor series. The v1.2.0 tag was preserved after the source-integrity check stopped packaging before publication. Binary outputs now go to the runner's temporary directory. The integrity check and evaluated product code are unchanged.

### Added

- Deterministic finding IDs, profile, reason, remediation and optional attribute and evidence fields in schema 1 JSON.
- Native SARIF 2.1.0 sidecar via `--sarif NEW_PATH`. A plan retains unlocated findings without fabricated HCL lines. The separate `evaluate-iam` command maps statements to their JSON source, with no deployment action.
- [Common 1.0.0](policies/common/policy-gate.yaml) checks names, ownership, allowed scalar inputs and declared module origins.
- [AWS IAM Policy 1.0.0](docs/iam-policy-pack.md) checks selected identity, trust and resource policies before apply. A document reference alone is unresolved.
- [Configuration examples](docs/feedback-and-packs.md) including a combined profile, schema tests and bilingual guides.

### Upgrade from v1.1.0

Use the matching checkout for these examples. Both packs are opt-in. Existing plans, v1 report fields, deployment decisions and exit codes retain their meaning. Consumers should tolerate additional properties. Treat incomplete evidence separately from a pass. The FSBP catalog remains at 54 controls. New pack metadata and CLI options require v1.2.1.

Linux amd64 and arm64 downloads include license notices. Verify `SHA256SUMS` before extraction. The matching source archive includes vendor sources, complete linked module ZIPs and offline build instructions. Project-authored material in this release uses Apache-2.0. [Upstream and historical terms](docs/licensing.md) remain distinct.

## [v1.1.0](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.1.0) · 2026-12-18

Embedded OPA v1.23.3 and the security group quickstart.

## [v1.0.0](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.0.0) · 2026-12-16

Initial v1 CLI with versioned profiles, plan evaluation and an optional deployment decision.
