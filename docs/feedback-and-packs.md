# Reviewing a change with Policy Gate

Use the [v1.2.1 binary](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.1) with this checkout. Neither new pack is enabled by default.

## Run a review

Run from the checkout root with the [verified binary](../README.md#download-a-release). The examples use synthetic data. Each SARIF destination must be new. Keep reports in a private directory outside the checkout.

```sh
out=$(mktemp -d)
gate=./bin/iac-policy-gate
"$gate" evaluate --plan examples/packs/review.plan.json \
  --config policies/common/policy-gate.yaml --profile basic \
  --format json --sarif "$out/common.sarif" > "$out/common.json"
"$gate" evaluate --plan examples/packs/review.plan.json \
  --config policies/aws/iam/policy-gate.yaml --profile basic \
  --format json --sarif "$out/iam.sarif" > "$out/iam.json"
"$gate" evaluate-iam --policy examples/packs/identity.json --kind identity \
  --config policies/aws/iam/policy-gate.yaml --format json \
  --sarif "$out/identity.sarif" > "$out/identity.json"
```

Expect two Common findings for a bucket name and missing owner. IAM returns seven findings and five rules with unresolved observations because one attachment has no rendered document. The standalone example returns one `iam.pass-role` finding at [line 4](../examples/packs/identity.json#L4). Its second statement uses a supported wildcard for EC2 DescribeInstances.

1. An engineer or agent proposes a change. Generate a full, saved plan and its JSON representation on a trusted runner. Keep the plan private.
2. Pin a reviewed checkout. Run `evaluate` with the desired profile. For enforcement, supply the [deployment policy and trusted context](deployment-policy.md). Check exit status before reading any artifact. Code 2 means stop. Code 0 means evaluation completed, including when the decision is Deny.
3. Present the report, unresolved observations and decision to the reviewer. For a failed check, inspect the specific attribute, evidence and remediation. Edit the source under review and generate a fresh plan for any change. The CLI never edits code.
4. The pipeline or optional IaC Stack workflow handles `Allow`, `RequireApproval` or `Deny`. Preserve authorization, the binding to the reviewed plan digest and any mandatory approvals. Only execute the same saved plan. Standalone IAM cannot authorize deployment.

## JSON and SARIF contract

Schema `"1"` retains the original names, types, statuses, message and summary. A finding is still a failed observation. Read `checks[].observations[]` for unresolved evidence. A failing rule can also increment `summary.rules_indeterminate`. No advisory or deployment decision is implied by a severity.

| Optional field | Interpretation |
| --- | --- |
| `finding_id` | SHA-256 over the rule, address, attribute, document kind and zero-based statement index when present. A mapped standalone IAM JSON statement also contributes its relative URI. Reordering statements or renaming resources can change identity. Profile, message and severity changes alone do not. |
| `reason`, `remediation`, `profile` | Reason mirrors the legacy message. A configured hint takes precedence over a Rego hint. Without one the CLI directs the reader to the pinned rule and resource. |
| `attribute`, `evidence` | Optional affected attribute and, for IAM, document type, statement index, a representative normalized match and condition classification. No inferred SID, original policy or condition value. |
| `source_mapping`, `location` | `unmapped` for plans by default. A mapped standalone JSON statement has a relative URI and one-based start line. Run at repository root. Paths outside that directory, symlinks or ambiguous offsets are left unmapped. |
| `policy_source.packs` | Selected pack names and declared versions. Verify Git revision and content digest separately. |
| `document_digest`, `document_kind` | Standalone-only input identity in place of `plan_digest`. Kinds are `identity`, `trust` and `resource`. Use a matching IAM profile. Invalid JSON, duplicate keys or a non-object are technical errors. Unsupported statement shapes are indeterminate. |

`--sarif NEW_PATH` writes a [SARIF 2.1.0](https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/schemas/sarif-schema-2.1.0.json) sidecar in addition to stdout. It refuses existing files. Export failure is a technical error. Keep stdout JSON as the authoritative evaluation artifact. The run includes aggregate counts and the rule registry. Results carry rule IDs, severity, remediation and evidence. Critical/high map to error, medium to warning, low/info to note. An empty result array alone cannot establish a pass.

[GitHub code scanning](https://docs.github.com/en/code-security/reference/code-scanning/sarif-files/sarif-support) requires a location to display a result. A plan alone provides no reliable HCL source line. Preserve all unlocated findings in SARIF without `locations`, and keep the full JSON and CI summary. Only submit mapped results from files in the analyzed commit through an authorized integration. This repo's validation checks the schema, paths and actual lines locally and never uploads analysis. A separate GitHub code scanning upload on the development branch displayed the synthetic `iam.pass-role` alert at `examples/packs/identity.json:4`.

Example for a protected GitHub Actions step after successful evaluation. This limits the public summary to counts. Restrict access to full JSON, SARIF and plans, including addresses and any messages supplied by private packs.

```sh
jq -r '"Policy Gate — \(.findings | length) findings, " +
  "\([.findings[] | select(.source_mapping == "unmapped")] | length) unmapped, " +
  "\(.summary.rules_indeterminate) rules with unresolved evidence"' \
  "$out/iam.json" >> "$GITHUB_STEP_SUMMARY"
```

## Candidate plan source provenance

The additive [source-map candidate](source-provenance.md) accepts explicit operator-reviewed locations alongside a plan, verifies file digests and distinguishes mapped, partial and unknown. It never infers HCL associations. This feature is not available in the published v1.2.1 binary used above.

## Configure the Common pack

Start with [Common 1.0.0](../policies/common/policy-gate.yaml). Edit the YAML in your pinned copy. Profiles `basic`, `inputs` and `modules` select all four rules, only planned inputs or only module declarations. The example uses imaginary domains and a synthetic resource. Replace them with your reviewed targets.

| Rule | Default | Scope and parameters |
| --- | --- | --- |
| `common.name` | medium | One top-level string attribute per configured type. Case-sensitive `prefix`. |
| `common.ownership` | high | Set the map attribute and required `keys`. Each key requires a nonblank string. A visible empty map fails. A missing attribute or masked key is unresolved. |
| `common.input` | medium | Top-level planned scalar of `type` string, number or boolean. Optional typed `allow` and optional string `pattern` both apply. Anchor regexes for full-string matching. |
| `common.module` | high | Compare configuration calls including nested calls with the organization's `approved` origins. Missing configuration and orphaned module addresses remain unresolved. |

```yaml
# parameters of common.input
parameters:
  targets:
    example_service: {attribute: replicas, type: number, allow: [1, 2]}
    terraform_data: {attribute: input, type: string, pattern: "^(dev|prod)$"}
```

Only listed managed resource types with a planned state are checked. Deletion-only and forget changes are skipped. No universal tag support, variable provenance or expression evaluation is assumed. For example, a literal in the input field of `terraform_data` is evidence of that value only. The pack does not expose variable contents. Unknown and sensitive masks take precedence over visible values.

**Modules.** Use explicit `host/org/repo/provider` registry addresses, `git::https://host/org/repo.git?ref=v2` or `git::ssh://git@host/org/repo.git?ref=v2`. Compare whole components with lowercase DNS host and case-sensitive paths. Only the terminal Git `.git` suffix is stripped. Each approval selects an exact repository. Pin a Git `ref` or registry `constraint` optionally. Missing required pins are unresolved and different declarations fail. The registry comparison is textual against `version_constraint`. Neither a constraint nor a Git ref establishes resolved code. Local paths, omitted registry hosts, unrecognized transports, extra query parameters, subdirectories and ambiguous URLs remain indeterminate. Unavailable child configuration prevents a clean pass. See [module sources](https://developer.hashicorp.com/terraform/language/modules/sources).

## Combine or pin packs

Try the [combined review profile](../policy-gate.packs.yaml) from the repository root. Its input pattern accepts `dev` and `prod`. Its IAM allow-statement restriction checks `organizations:*`. The sample returns one finding plus one unresolved rule. The two queries receive separate parameters and share the same deployment decision.

```sh
./bin/iac-policy-gate evaluate --config policy-gate.packs.yaml --profile review \
  --plan examples/packs/review.plan.json --format json \
  --deploy-policy examples/deployment/deploy.rego \
  --deploy-context examples/deployment/uat-apply.json
```

Each directory contains a self-contained config and Rego files. Pin the source revision for each pack independently in your own checkout. Copy both trees below one trusted config root to compose them. Merge their `packs`, `policies`, `support_files` and `modules`, prefixing Rego paths with the appropriate subdirectories. Define an explicit profile such as `include_rules: [common.ownership, iam.pass-role]`. Keep the IAM document helper in `support_files`. Test the resulting content digest before promotion. No automatic fetch, registry or default policy selection is added.

The evaluator exposes only the selected rule's YAML `parameters` as OPA `data.parameters`. Existing checks still receive the unmodified plan as `input`. The optional `adapter: aws-iam` provides a typed document list to IAM Rego. The deployment policy always receives the original plan and report. The content digest covers the raw config, selected rules and support files. Treat all policy sources as trusted code. See the [IAM rule guide and technical comparison](iam-policy-pack.md).
