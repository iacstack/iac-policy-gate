# IaC Policy Gate

**Documentation:** [English](https://policygate.iacstack.io/) · [Português](https://policygate.iacstack.io/pt/)

**Centralize your infrastructure policies. Evaluate Terraform and OpenTofu plans in the pipelines you already use.**

Using an approved Terraform module doesn't prevent a team from declaring another resource alongside it. IaC Policy Gate checks the **whole plan before apply**. Keep the rules in a versioned repository, choose which checks run with a profile, and decide whether a change can proceed in its target environment.

![Plan plus versioned policies enter IaC Policy Gate. The evaluator returns a report and, optionally, a deployment decision. The pipeline acts on it.](docs/diagrams/policy-gate-overview.webp)

IaC Policy Gate is a public Go CLI with OPA embedded. It runs on your runner, without a hosted evaluator, a separate OPA service, Kubernetes or the IaC Stack Controller.

| I want to… | Start here |
| --- | --- |
| See an actual result in five minutes | [Run the quickstart](#quickstart-no-aws-account-or-kubernetes-required) |
| Apply a ready-to-use AWS baseline | [AWS Foundations policy pack](#aws-foundations-policy-pack) |
| Write my own check and add it to a profile | [Create a team policy pack](docs/custom-policy-walkthrough.md) |
| Return `Allow`, `RequireApproval` or `Deny` from my own rules | [Write a deployment policy](docs/deployment-policy.md) |
| Use the result in CI | [Route the result in your pipeline](docs/pipeline-integration.md#path-c-route-by-a-versioned-rego-deployment-decision) |

## New in v1.2.1

Export SARIF 2.1.0 alongside JSON with `--sarif NEW_PATH`. Review structured findings from the optional [Common](policies/common/policy-gate.yaml) and [AWS IAM](docs/iam-policy-pack.md) packs or check standalone IAM JSON with `evaluate-iam`. See the [worked examples](docs/feedback-and-packs.md), [combined profile](policy-gate.packs.yaml) and [changelog](CHANGELOG.md).

## Plan source provenance (v1.3.0)

The [worked source-map example](docs/source-provenance.md) adds exact operator-supplied location metadata to findings without changing policy outcomes. It requires a verified v1.3.0 binary and matching checkout; choose that version in the download steps once the [official release](https://github.com/iacstack/iac-policy-gate/releases) is published. The v1.2.1 Quickstart below remains valid.

## Quickstart (no AWS account or Kubernetes required)

1. **Fork or import this repository** on your Git host. Check out your copy and open a terminal at its root.
2. **Install the verified release binary into `bin/` in that checkout.** A fork contains the repository files, not a guaranteed copy of the release downloads. Follow [Download a release](#download-a-release); no Go build is needed.
3. **Evaluate the sample plan.** The profile reports both unrestricted SSH and a security group declared outside a module. Its example advisory recommends `warn` for both.

```bash
./bin/iac-policy-gate evaluate \
  --plan examples/quickstart/security-group.plan.json \
  --config ./policy-gate.quickstart.yaml \
  --profile quickstart \
  --decision-policy ./examples/quickstart/monitor.yaml \
  --format json > policy-report.json

jq '{recommendation: .advisory.recommendation,
     findings: [.findings[] | {rule_id, severity, resource_address, message}],
     reasons: [.advisory.reasons[] | {rule_id, action}]}' policy-report.json
```

The Gate reads the local YAML at `--config` and selects a named `--profile` from it. Git or your CI checks out any remote policy repo before evaluation. The Gate does not accept a policy-repository URL; without `--config`, it looks for `policy-gate.yaml` in the current working directory.

[Quickstart walkthrough](https://policygate.iacstack.io/quickstart/) · [CI integration](https://policygate.iacstack.io/pipelines/) · [Optional local build](https://policygate.iacstack.io/build/)

## Download a release

Download the Linux archive for your architecture and the matching `SHA256SUMS` from [Releases](https://github.com/iacstack/iac-policy-gate/releases). On Windows, run the Linux binary in WSL. In the download directory, verify the archive before extracting:

```bash
case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "Unsupported Linux architecture" >&2; exit 1 ;;
esac

version=v1.2.1
archive="iac-policy-gate_${version}_linux_${arch}.tar.gz"
base="https://github.com/iacstack/iac-policy-gate/releases/download/$version"

curl -fLO "$base/$archive"
curl -fLO "$base/SHA256SUMS"
sha256sum --ignore-missing -c SHA256SUMS &&
  mkdir -p bin &&
  tar -xzf "$archive" -C bin &&
  ./bin/iac-policy-gate --version
```

## Build from source (optional)

Use this only if you want to build the code instead of downloading the released binary. Use the Go version declared in the checked-out revision's [go.mod](go.mod).

```bash
mkdir -p bin
go build -mod=readonly -trimpath -o bin/iac-policy-gate ./cmd/iac-policy-gate
```

## AWS Foundations policy pack

This optional pack maps Terraform and OpenTofu plan checks to the official [AWS Security Hub Foundational Security Best Practices (FSBP) control IDs](docs/aws-fsbp-controls.md). It is a pre-apply check, not a replacement for Security Hub CSPM. The original `basic` and `expanded` demo profiles are unchanged.

```sh
./bin/iac-policy-gate evaluate \
  --plan plan.json \
  --config policy-gate.aws-fsbp.yaml \
  --profile fsbp-critical-high \
  --format json
```

Use `fsbp-plan` for all 54 checks, `fsbp-critical-high` for the 42 Critical and High checks, or `fsbp-medium` for the 12 Medium checks. Use `fsbp-critical` for Critical only, or `fsbp-eks` for the EKS checks shipped in this pack. Add a profile with `include_rules: [EC2.8, S3.8, EKS.1]` to select exact controls. The [Terraform plan catalog](docs/aws-fsbp-catalog.md) lists the executable rules. The [coverage guide](docs/aws-fsbp-controls.md) explains what each rule can prove before apply. The [sources](docs/aws-fsbp-sources.md) record what we considered for reuse.

The CLI gives the rule, resource and reason for each finding. An indeterminate result is not a pass. The pipeline decides how to alert, stop, or require approval; the pack does not apply infrastructure.

## How the pieces fit

| Piece | What you control |
| --- | --- |
| **Rego check** | What a change must satisfy. A check reports its observations. |
| **Policy pack and profile** | Register each check's file, query and severity in YAML, then select rules or modules in a profile. A profile does not enforce an approval threshold. |
| **JSON report** | Review evidence, findings, severity counts and inconclusive checks. The pipeline can act directly on the report. |
| **Optional YAML advisory** | Recommend `pass`, `warn` or `deny` from findings. This is not approval or an execution instruction. |
| **Optional Rego deployment policy** | Return a typed action and reason from the plan, report and trusted environment/operation. |
| **Pipeline** | Stop, wait for human approval, or continue and apply the same saved plan after mandatory controls. The Gate never approves or applies. |

Keep the policy pack at a pinned Git revision. CI prepares that checkout and points the CLI at its config; the CLI does not fetch private Git packs. You can review one change, try it in a pilot pipeline, then promote the same revision to other pipelines without rebuilding the binary. Treat plan and report artifacts as sensitive.

## More details

- [Architecture and responsibilities](docs/architecture.md) · [Architecture decision records](docs/adr/README.md)
- [Development, CI/CD and release qualification](docs/ci-cd.md)
- [Optional YAML advisory](docs/decision-policy.md)
- [Roadmap and coverage boundaries](docs/roadmap.md). The Common pack checks declared module origins against your own allowlist.
- [CI validation](.github/workflows/ci.yml): `go test ./...` plus local smoke scripts for the evaluator, AWS pack and deployment routing.

## License

Project-authored source in this revision is licensed under [Apache-2.0](LICENSE). Earlier AGPL source grants remain valid. This does not assign a license retroactively to earlier Gate tags/binaries. Upstream components and marked adaptations retain their licenses. See [NOTICE](NOTICE), [third-party notices](THIRD_PARTY_NOTICES.md) and [licensing scope/source distribution](docs/licensing.md).
