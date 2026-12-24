# Development, qualification and release

This is the repository's operational entry point. See [architecture](architecture.md), [ADRs](adr/README.md), [deployment contract](deployment-policy.md), [feedback/pack contract](feedback-and-packs.md), [licensing/distribution](licensing.md) and [changelog](../CHANGELOG.md) for the underlying decisions and published support. The CLI is standalone; none of these tests needs an AWS account, Kind or EKS. Real integration testing belongs to the consumer's separately authorized scope.

## Development and regression

Work in an isolated feature branch based on the intended source SHA; keep the working tree clean for package/provenance tests. The minimum Go version is declared in [go.mod](../go.mod). Both package qualification and the official release build use the same pinned toolchain in [.go-version](../.go-version); record `go version` and actual SHA. Build dependencies may be downloaded on a first run. The application evaluates offline.

Prerequisites: Linux, Bash, Go, Python 3 with venv, jq, curl, GNU tar/coreutils and Git. For cross-architecture execution on x86-64, install `qemu-user` (provides `qemu-aarch64`); use a native ARM runner when available, or QEMU on ARM to exercise x86-64. Prefer isolated runners, no production credentials.

```bash
test -z "$(gofmt -l cmd internal)"
python3 scripts/check-license.py
python3 tests/licensing/test_source_inputs.py
python3 tests/licensing/test_license_scope.py
python3 tests/licensing/test_release_packet.py
go test -mod=readonly -cover ./...
go vet -mod=readonly ./...
python3 tests/check_aws_fsbp_catalog.py
python3 scripts/check-markdown-links.py

```

Do not compile a separate development binary merely to repeat package smoke. For a local diagnostic build, clearly label it as non-release; use package acceptance below for release-like tests.

Use `go test -mod=readonly -run 'TestName' -v ./internal/gate` for targeted diagnosis; never replace full regression with a selective success unless the release scope explicitly permits it. Re-run the original failure and affected regression. For exploratory contract investigations (not acceptance tests), run `IAC_POLICY_GATE_CONTRACT_PROBE=1 go test -mod=readonly -run '^TestContractProbes$' -count=1 -v ./internal/gate`: log behavior for ambiguous JSON and nondeterministic policy built-ins. A probe completing does not establish a safety guarantee; report observed output, classify the gap and obtain design approval before changing contract semantics.

Existing coverage includes valid/invalid profiles, observations, advisory, deployment outcomes and error 2, FSBP exact observation fixture, standalone IAM, Common and IAM packs, unmapped/mapped SARIF and real provider-free Terraform/OpenTofu plan snapshots. Synthetic AWS/IAM inputs establish static policy behavior, not live AWS permissions. Distinguish rule counts from findings/observations and tests from actual cloud actions.

## CI workflows

| Workflow | Trigger and scope |
| --- | --- |
| [Validation](../.github/workflows/ci.yml) | Pull requests, main pushes and manual runs. Go/static/licensing/catalog checks on each SHA. One extracted test-only package qualification on runtime/build/test/release-affecting changes or explicit manual validation; includes all CLI smoke, both advertised architectures and the offline source rebuild. Editorial-only changes skip package qualification and report it explicitly. The diagnostic contract probe is manual; it is not acceptance. No public binary artifacts, tags or releases. |
| [Documentation](../.github/workflows/documentation.yml) | Pull requests affecting site or repository docs; manual build. Hugo preview/link validation plus repo Markdown links. Production Pages deployment is a separate explicitly requested dispatch on main; never set publish merely to test docs. |
| [Release binaries](../.github/workflows/release-binaries.yml) | Single manual workflow on main, with `prepare` and `promote` phases. Prepare requires explicit source SHA, green main validation for that SHA and exact distribution approval, builds once, tests both extracted packages and offline source, stages private draft and verifies downloaded bytes. Promote requires version, same source SHA, official prepare run ID, draft ID and approved SHA-256 of SHA256SUMS. No build or full regression in promote. Only official promotion publishes Latest and validates anonymous downloads. No PAT or local upload. |

For site changes use [website/README.md](../website/README.md): from `website/`, `npm ci --ignore-scripts` then `hugo --gc --minify --panicOnWarning`; from root, `python3 website/scripts/check_links.py website/public`. Review EN and PT-BR content and all changed examples. Do not commit generated output.

## Package acceptance (no publication)

Build only from a clean committed revision and a fresh **outside-checkout** output location. For local technical qualification, use a reserved non-release version such as v0.0.0; do not create a tag. The following never creates a release, uploads an artifact, or changes review approval:

```bash
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
bash scripts/setup-sarif-check.sh "$work/sarif-check"
bash scripts/package-release.sh v0.0.0 "$work/dist"
SARIF_SCHEMA="$work/sarif-check/schema.json" \
  SARIF_PYTHON="$work/sarif-check/venv/bin/python" \
  bash scripts/verify-release-artifacts.sh v0.0.0 "$work/dist"
```

The verifier checks the hashes/files, source version and revision, notices, GOARCH, toolchain and version of each extracted CLI. It executes text/JSON, deployment, AWS FSBP, Common, IAM and SARIF smoke for every supported architecture. The CI job resolves the Ubuntu QEMU package version once, installs that exact version, checks the installed package and logs the emulator version (the package pin is per run, so security updates are not frozen indefinitely). The wrapper explicitly reports native vs QEMU execution; missing emulator/unsupported architecture fails, never counts as passed. The paired source archive is rebuilt offline once by the same verifier; check `SOURCE_BUILD_NOTES` for matching release toolchain and instructions. Use a clean checkout at the exact candidate SHA to verify actual release packages and their matching policy/example fixtures.

## Change scope and evidence reuse

The stable baseline always runs Go unit/static/licensing/catalog/link checks. On runtime, contract, policy/pack, dependency, test fixture, workflow/build or unclassified changes, package acceptance runs once against the selected committed candidate. It tests each architecture's exact extracted binary; an additional pre-tar or separately compiled amd64 smoke proves no additional guarantee. For editorial-only changes the packaging suite is SKIPPED, not passed. Diagnostic probes remain manually available. Consumer integrations involving Kubernetes or cloud are separate and must be explicitly authorized; do not launch Kind/EKS for this standalone CLI.

Record the exact source SHA, toolchain, policy/fixture revision, workflow ID, case and environment. Reuse a successful same-SHA main validation in release preparation, not an earlier branch, altered fixture, or failed/skipped test. The versioned release packet has different bytes from test-only v0.0.0, so the exact packet always receives acceptance. If a case fails, preserve the failed receipt, classify product vs harness/environment versus unknown, retest the affected case and dependent coverage. A product fix creates a new candidate. Unknown changes fail closed; do not reduce scope simply to pass.

## Upgrade / rollback and release promotion

The deployment unit is a binary plus independently pinned policy checkout, not a server, CRD, state migration or Helm release. Keep the currently used files available; get both candidate and previous archives from authorized distribution and verify each listed SHA256 before extraction. Retain the old pack revision and configuration. Before promotion, qualify the candidate against representative saved-plan fixtures and the old supported profile/config regression, including successful decisions, Deny, unresolved observations and technical error. The legacy schema fixture in [feedback tests](../internal/gate/feedback_test.go) checks the v1.1.0 report projection; additional new fields are allowed but existing field semantics must not change without an approved contract change. Compare the real previous binary with the candidate on the same compatible policy bytes/inputs when distribution rights permit, noting version-dependent provenance. Each binary should also pass its matching checkout smoke. Never label a test of source or synthetic fixture alone an installed-binary comparison.

For rollback, switch the caller back to the verified previous binary **and** previously approved compatible policy/config revision, rerun local policy/decision checks, and ensure authorized pipeline routing is intact. Do not modify state/apply anything during this acceptance. Never relabel or rebuild a historical release. [Historical licensing restrictions](licensing.md) apply to prior archives; use only permissible artifacts.

For a release, use one path: `release-binaries.yml` on `main`. Do not manually tag to trigger a build, build locally to ship, or upload through a personal session.

1. **Qualify and document.** Freeze the candidate at main, verify green main CI and record exact SHA/tree, coverage, failures and retests, clean-install and previous-version comparison/rollback evidence, changelog and bilingual docs. Changes to source, pack, fixtures, build inputs or reviewed documentation invalidate the corresponding evidence as described above.
2. **Distribution review.** Obtain current artifact-specific rights/distribution approval; `python3 scripts/check-license.py --release` must pass on the reviewed revision, including the full tracked-input digest. A documentation-only change can invalidate that digest. Do not rewrite the approval for CI convenience; record the maintainer's real decision. This step is separate from final release approval.
3. **Prepare one draft (no publication).** In GitHub Actions, choose Release binaries → Run workflow (main), phase `prepare`, version `vX.Y.Z`, source_sha = the exact frozen main SHA. Equivalent command for an authenticated authorized maintainer:

   ```bash
   gh workflow run release-binaries.yml --ref main \
     -f phase=prepare -f version=vX.Y.Z -f source_sha=FULL_40_CHARACTER_SHA
   ```

   The workflow checks the exact successful main validation, prepares amd64/arm64 binaries, notices and source once, runs full extracted CLI and offline source acceptance, stages the draft using the scoped GitHub Actions token and verifies draft readback. No package is uploaded to the public CI artifact store. Record the successful run ID, draft database ID, SHA-256 of SHA256SUMS and individual archive digests from its summary. Prepare also uploads a small sanitized provenance receipt (no binary, source archive, credential or plan), retained for 90 days; promotion requires the official successful run and matching receipt. The draft is the release storage; no separate locally generated package may replace it.
4. **Review exact draft and G2.** Download from the authorized draft and verify the recorded manifest and assets; compare previous binary/policy and rehearse rollback as above, record limitations and accepted documentation. If checks fail or inputs change, stop. Obtain explicit human signoff binding version, full SHA, prepare run ID, draft ID and manifest SHA-256 with the evidence and limitations. A green prepare alone is not G2.
5. **Promote the same draft.** Dispatch the same workflow on main, phase `promote`, with the reviewed version, source_sha, prepare_run_id, draft_id and manifest_sha256:

   ```bash
   gh workflow run release-binaries.yml --ref main \
     -f phase=promote -f version=vX.Y.Z -f source_sha=FULL_40_CHARACTER_SHA \
     -f prepare_run_id=SUCCESSFUL_PREPARE_RUN_ID \
     -f draft_id=REVIEWED_DRAFT_ID -f manifest_sha256=REVIEWED_64_CHARACTER_SHA256
   ```

   It revalidates the official prepare workflow's successful run/attempt and receipt, distribution rights on the source revision, tag/draft ID and the four downloaded files against the approved manifest before publishing the exact draft by ID. It does not rebuild, re-upload, or repeat functional tests. Verify Latest, tag source SHA and anonymous downloads; CI reports the readback. Never overwrite a published tag/release.

**Failure handling:** if prepare fails before staging, investigate the failure and only rerun the affected qualification/build when needed; a newly built packet requires fresh G2. If a draft already exists, prepare refuses to rebuild or replace it. Inspect the existing draft and take a fresh decision if incomplete, never delete/replace it routinely. A missing, expired or mismatched official prepare receipt blocks promotion; stop for a maintainer decision rather than manufacture provenance. If promotion fails before publication, validate the same draft, exact approved hashes, permissions and prior complete prepare evidence before retrying the promote phase. If publication already happened but verification failed, check the released ID/tag and public downloads, do not rerun prepare or overwrite it; report discrepancies. Never alter the version's bytes to make checks pass.
### Evidence

Record: exact SHA/tree and Go version; workflow run/job URL; case ID, command, input and pack revision/hash; expected vs actual outcome (PASS, FAIL, BLOCKED, SKIPPED, NOT_RUN); architecture and execution mode; checksum/source identity; original failure and retest. Record scope and unresolved gaps; no raw plan/state/credential or private log in public artifacts. Release review records distribution approval and artifact/evidence identity separately from validation success.
