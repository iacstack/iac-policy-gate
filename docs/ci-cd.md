# Development, qualification and release

This is the repository's operational entry point. See [architecture](architecture.md), [ADRs](adr/README.md), [deployment contract](deployment-policy.md), [feedback/pack contract](feedback-and-packs.md), [licensing/distribution](licensing.md) and [changelog](../CHANGELOG.md) for the underlying decisions and published support. The CLI is standalone; none of these tests needs an AWS account, Kind or EKS. Real integration testing belongs to the consumer's separately authorized scope.

## Development and regression

Work in an isolated feature branch based on the intended source SHA; keep the working tree clean for package/provenance tests. The minimum Go version is declared in [go.mod](../go.mod). Both official validation and release build use the same pinned toolchain in [.go-version](../.go-version); record `go version` and actual SHA. Build dependencies may be downloaded on a first run. The application evaluates offline.

Prerequisites: Linux, Bash, Go, Python 3 with venv, jq, curl, GNU tar/coreutils and Git. For cross-architecture execution on x86-64, install `qemu-user` (provides `qemu-aarch64`); use a native ARM runner when available, or QEMU on ARM to exercise x86-64. Prefer isolated runners, no production credentials.

```bash
test -z "$(gofmt -l cmd internal)"
python3 scripts/check-license.py
python3 tests/licensing/test_source_inputs.py
python3 tests/licensing/test_license_scope.py
go test -mod=readonly -cover ./...
go vet -mod=readonly ./...
python3 tests/check_aws_fsbp_catalog.py
python3 scripts/check-markdown-links.py
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
CGO_ENABLED=0 go build -buildvcs=false -mod=readonly -trimpath -o "$work/iac-policy-gate" ./cmd/iac-policy-gate
export IAC_POLICY_GATE_BIN="$work/iac-policy-gate"
for smoke in smoke aws-fsbp-smoke deployment-smoke; do
  bash "tests/$smoke.sh"
done
bash scripts/setup-sarif-check.sh "$work/sarif-check"
SARIF_SCHEMA="$work/sarif-check/schema.json" "$work/sarif-check/venv/bin/python" tests/packs-smoke.py
```

Use `go test -mod=readonly -run 'TestName' -v ./internal/gate` for targeted diagnosis; never replace full regression with a selective success unless the release scope explicitly permits it. Re-run the original failure and affected regression. For exploratory contract investigations (not acceptance tests), run `IAC_POLICY_GATE_CONTRACT_PROBE=1 go test -mod=readonly -run '^TestContractProbes$' -count=1 -v ./internal/gate`: log behavior for ambiguous JSON and nondeterministic policy built-ins. A probe completing does not establish a safety guarantee; report observed output, classify the gap and obtain design approval before changing contract semantics.

Existing coverage includes valid/invalid profiles, observations, advisory, deployment outcomes and error 2, FSBP exact observation fixture, standalone IAM, Common and IAM packs, unmapped/mapped SARIF and real provider-free Terraform/OpenTofu plan snapshots. Synthetic AWS/IAM inputs establish static policy behavior, not live AWS permissions. Distinguish rule counts from findings/observations and tests from actual cloud actions.

## CI workflows

| Workflow | Trigger and scope |
| --- | --- |
| [Validation](../.github/workflows/ci.yml) | Pull requests, configured pushes and manual runs. Go/static/licensing/catalog checks; actual Linux binary smoke; offline source rebuild; separate package acceptance exercises extracted archives on both advertised architectures (native or emulated) on runtime/build/test/release-affecting changes or explicit manual validation. Editorial-only changes skip package acceptance and report that skip; baseline CI still runs on every eligible SHA, and a release always qualifies its exact packages. Technical validation does not confer distribution approval. Existing public binary upload remains guarded by the artifact-specific review; without it, upload is skipped. |
| [Documentation](../.github/workflows/documentation.yml) | Pull requests affecting site or repository docs; manual build. Hugo preview/link validation plus repo Markdown links. Production Pages deployment is a separate explicitly requested dispatch on main; never set publish merely to test docs. |
| [Release binaries](../.github/workflows/release-binaries.yml) | Stable version tag or explicitly requested manual dispatch from main. Verify commit/tag and current distribution approval first, build exact reviewed source, verify archives and run extracted artifact acceptance before upload and draft staging. This workflow does not promote Latest. Do not trigger during ordinary validation. |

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

The verifier checks the hashes/files, source version and revision, notices, GOARCH, toolchain and version of each extracted CLI. It executes text/JSON, deployment, AWS FSBP, Common, IAM and SARIF smoke for every supported architecture. The CI job resolves the Ubuntu QEMU package version once, installs that exact version, checks the installed package and logs the emulator version (the package pin is per run, so security updates are not frozen indefinitely). The wrapper explicitly reports native vs QEMU execution; missing emulator/unsupported architecture fails, never counts as passed. A source archive is also rebuilt offline by PR CI; check `SOURCE_BUILD_NOTES` for matching release toolchain and instructions. Use a clean checkout at the exact candidate SHA to verify actual release packages and their matching policy/example fixtures.

## Upgrade / rollback and release promotion

The deployment unit is a binary plus independently pinned policy checkout, not a server, CRD, state migration or Helm release. Keep the currently used files available; get both candidate and previous archives from authorized distribution and verify each listed SHA256 before extraction. Retain the old pack revision and configuration. Before promotion, qualify the candidate against representative saved-plan fixtures and the old supported profile/config regression, including successful decisions, Deny, unresolved observations and technical error. The legacy schema fixture in [feedback tests](../internal/gate/feedback_test.go) checks the v1.1.0 report projection; additional new fields are allowed but existing field semantics must not change without an approved contract change. Compare the real previous binary with the candidate on the same compatible policy bytes/inputs when distribution rights permit, noting version-dependent provenance. Each binary should also pass its matching checkout smoke. Never label a test of source or synthetic fixture alone an installed-binary comparison.

For rollback, switch the caller back to the verified previous binary **and** previously approved compatible policy/config revision, rerun local policy/decision checks, and ensure authorized pipeline routing is intact. Do not modify state/apply anything during this acceptance. Never relabel or rebuild a historical release. [Historical licensing restrictions](licensing.md) apply to prior archives; use only permissible artifacts.

For a release:

1. Freeze the candidate commit, complete qualification and documentation/change review. Check the precise release version, no tag collision, and source/notice inventory. Record exact SHA, product and test inputs, workflow results, native/emulated evidence, failures and retests.
2. Obtain current artifact-specific rights/distribution approval; `python3 scripts/check-license.py --release` must pass on the reviewed revision, including the tracked-input digest. A documentation-only change can invalidate that digest. Do not rewrite the approval for CI convenience.
3. With authorization to prepare a release, run the official workflow on that exact main revision. It stages a **draft**, not Latest. Verify the draft assets downloaded unchanged: SHA256SUMS, source revision/version/toolchain and notices, actual extracted CLI on both supported architectures and the previous-version/rollback rehearsal. Keep evidence for exact assets; if anything changes, requalify.
4. Obtain explicit maintainer signoff for the version, SHA, artifacts/digests and qualified limitations before promotion (release approval). Then publish the verified draft unchanged, check downloads and Latest, and verify the corresponding docs only when authorized. Never overwrite a published tag/release. If the evidence no longer matches, do not publish.

### Evidence

Record: exact SHA/tree and Go version; workflow run/job URL; case ID, command, input and pack revision/hash; expected vs actual outcome (PASS, FAIL, BLOCKED, SKIPPED, NOT_RUN); architecture and execution mode; checksum/source identity; original failure and retest. Record scope and unresolved gaps; no raw plan/state/credential or private log in public artifacts. Release review records distribution approval and artifact/evidence identity separately from validation success.
