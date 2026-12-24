# Apache-2.0 transition matrix

> Historical record of the migration on 2026-12-23. For the subsequent artifact review, see [v1.2.0](v1.2.0.md) and [the bound status](release-review.json).

Current project-owned source/documentation is offered under Apache-2.0. Prior AGPL grants and upstream terms remain valid. No tags, binaries or historical downloads are rewritten.

| Area | Change | Preserved boundary / remaining condition |
| --- | --- | --- |
| Root LICENSE / NOTICE | Official unchanged Apache-2.0 text and current project scope | Previous AGPL source revision recorded; old Gate tag terms remain NOT_ESTABLISHED |
| Own script SPDX / README / contributing | Apache-2.0 current-source metadata | Go, policies, fixtures and dependencies unchanged |
| Site EN/PT / FAQ / npm metadata | Current source Apache-2.0 and practical section-4 guidance | Existing paths, UI and upstream license fields preserved |
| Third-party notices | Current project scope corrected | All module/theme notice bytes and original terms preserved |
| Own source archive | Retained as provenance/reproducibility policy | No blanket Apache requirement to publish own source; actual upstream obligations still apply |
| Legal checks | Official Apache hash/project identity | Blocked rights/notice/redistribution review and reviewed-input digest remain mandatory |
| CI artifact transport | Upload binaries only after authoritative distribution approval | Tests still run; blocked assets stay on ephemeral runner, without a persistence promise |
| Release publication | Existing authoritative release check retained | No new tag, release, OCI publisher, permission or security exception |

The removed public-Corresponding-Source review item was specific to the prior project's AGPL terms. Its removal is an explicit scope correction, not approval of upstream redistribution or a statement that every dependency is Apache. The maintainer has explicitly authorized the current own-source Apache choice; known third-party exclusions are retained. Current review remains blocked on the actual final binary archive and generated site notice/redistribution review, not a generic unanswered choice of project license. Visible sole-author metadata is supporting provenance, not a legal audit of external works.

## Validation

Run `python3 scripts/check-license.py`, `python3 tests/licensing/test_source_inputs.py`, and `python3 tests/licensing/test_license_scope.py`. The release check must remain blocked against the actual review record. Build Hugo EN/PT and check local links. CI retains normal Go/vet/functional smoke and release package checks; metadata-only local validation does not claim a new binary or native arm64 test.

Historical Gate permission: a future rightsholder grant must identify the exact tag/source/archive hashes and their owned scope, preserving upstream conditions. It must not pretend a license was present in the original tag.
