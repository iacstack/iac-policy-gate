# Licensing scope and future distribution

## Current project choice

Project-authored source and documentation in this revision use **Apache License 2.0**, SPDX **Apache-2.0**. [LICENSE](../LICENSE) is the complete, unmodified Apache text; [NOTICE](../NOTICE) identifies the project and scope. No extra restriction or license clause is added. Dependencies and identified upstream adaptations retain their actual terms.

This is a prospective offer for the current revision. Earlier AGPL-3.0-only grants remain valid for copies received under those terms, and third-party Apache/MIT/BSD and other grants are preserved. No tags, old release notes, binaries or downloads are rewritten. The [historical record](../licensing/historical-snapshots.json) distinguishes earlier licensed source from tags whose project terms were not established.

The audited Gate tags v1.0.0 and v1.1.0 did not contain a project LICENSE/NOTICE or explicit project license claim. Do not infer an Apache license for those binary archives from today's source. A maintainer can establish a new permission for material they own, but its exact artifact/source identity and scope must be recorded separately; this migration does not presume rights to third-party material. The Docsy-derived `website/layouts/_partials/head.html` remains Apache-2.0 under its existing upstream notice.

## Ownership and third-party review

The maintainer selected Apache-2.0 for project-owned material. Visible Git authorship is provenance evidence, not proof of every right. Preserve external-file exclusions and obtain any permission needed for copied or adapted material. This is a bounded engineering record, not a complete legal audit or a guarantee about a particular distribution.

The [linked module inventory](../licensing/go-modules.json) identifies 22 linked Go modules and the hashes of their root and nested notices, including embedded OPA. `licenseConcluded: NOASSERTION` is not a legal conclusion. [Frontend metadata](../licensing/frontend-components.json) separates locked build inputs from shipped assets. Preserve the actual Go toolchain notices and all applicable module/theme/font/library notices. See [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md).

## What Apache-2.0 requires and what this project packages

Apache-2.0 permits commercial use and distribution subject to its terms. Section 4 covers the license copy, prominent notices of modified files, relevant notices in distributed source, and applicable NOTICE attribution. It does not impose a general requirement to publish the project's own source when distributing its binary, and it has no AGPL-style network-source provision. Upstream components may have their own requirements; do not replace their licenses with the project SPDX identifier.

The project keeps a **paired source archive as a reproducibility and provenance policy**, rather than claiming it is an Apache-2.0 source-publication requirement. `scripts/collect-licenses.sh` preserves project, Go and nested module notices. The legacy-named `scripts/package-corresponding-source.sh OUTPUT_DIR [VERSION]` packages the exact committed project source, vendor, complete linked-module ZIPs, notices and SOURCE_REVISION/SOURCE_VERSION/SOURCE_TOOLCHAIN/SOURCE_BUILD_NOTES. The filename is retained for existing tooling. Follow the project-specific offline build instructions and verify the archive before claiming a successful rebuild. This archive does not relicense dependencies or establish complete artifact-specific compliance by itself.

Future Gate binary archives preserve their top-level executable, LICENSE, NOTICE, THIRD_PARTY_NOTICES.md, LICENSES/, third-party notices and module/toolchain metadata. The source archive remains listed in SHA256SUMS. Existing binary names, CLI contracts and artifact-specific approval requirements are preserved. No official Gate OCI image or chart publisher is introduced by this change.

## Review and publication controls

`python3 scripts/check-license.py` checks official Apache text, scope, inventory freshness and preserved notices. `--release` continues to refuse publication while real rights/attribution/redistribution review is blocked or unresolved; approval must bind current tracked inputs through `reviewedInputsSHA256`. Choosing Apache-2.0 does not approve an artifact. The AGPL-only blanket public Corresponding Source condition is removed from the review record because it no longer applies to current project-owned Apache source; component-specific obligations remain within the third-party review.

CI can build and test on its ephemeral runner while publication is blocked. Ordinary validation no longer uploads binary or source artifacts. The existing `--artifact-upload-check` retains its fail-closed semantics for policy/refusal validation (only a valid refusal returns reserved exit 3). The official release workflow checks `--release`, which must pass for the exact tracked source/legal/build inputs, before preparing an unpublished draft and again before promotion. No public CI binary or source archive upload or new tag-driven route is introduced; only a sanitized prepare provenance receipt containing version/SHA/draft/run/hash may be retained in Actions. Final publication requires separate human G2 approval for the exact packet.

Historical Gate archive permission remains separate from current-source licensing. Before redistributing an old archive, record the exact tag/commit, archive and binary hashes, the grant from the actual rightsholder for their material, and preserved third-party notices. A new current-source license, checksum match or successful functional test is not that historical permission.

## Final release check

The official release workflow's prepare phase builds once, checks source revision, version, toolchain, notices and module inventories, runs the packaged executables on both target architectures (native or emulated), and stages a draft after the checks. It compares downloaded draft bytes to the exact SHA256SUMS manifest. Before promotion, review the exact successful prepare run/receipt, draft ID, source SHA and manifest digest with the candidate's evidence. The separate promote phase rechecks the official prepare run and receipt, those inputs and all downloaded archive hashes, then publishes the verified draft unchanged. It verifies Latest and anonymous downloads without rebuilding. If a pre-publication check fails, keep the draft unpublished. See the [CI/CD runbook](ci-cd.md) for the only supported publisher path.

## Primary references

- [Official Apache License 2.0](https://www.apache.org/licenses/LICENSE-2.0), especially sections 2-4 and 6.
- [SPDX Apache-2.0](https://spdx.org/licenses/Apache-2.0.html).
- [Apache license FAQ](https://www.apache.org/foundation/license-faq.html).

Use the actual license and notices of the source or artifact you deploy. No new runtime enforcement or product behavior is added.
