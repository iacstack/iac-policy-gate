# Optional Rego deployment policy

Checks report what the Terraform or OpenTofu plan contains and what was found. The optional YAML [decision policy](decision-policy.md) produces an advisory from findings. An optional **deployment policy** answers a different question: should this change proceed, wait for approval, or stop in this environment?

The compiled binary is unchanged when a team edits its deployment criteria. Keep the Rego file in a versioned repository, and have CI check out a pinned revision. A single trusted Rego module supplies the deployment decision. It does not modify the checks or advisory.

## Run locally without AWS

From the root of the repository after building the binary:

```sh
./bin/iac-policy-gate evaluate \
  --plan testdata/plan-pass.json \
  --deploy-policy examples/deployment/deploy.rego \
  --deploy-context examples/deployment/uat-apply.json \
  --format json
```

With the same plan, changing only the context to `examples/deployment/production-apply.json` changes the example's decision from `Allow` to `RequireApproval`. Using `testdata/plan-fail.json` results in `Deny`. The example auto-allows only the explicitly checked creation of an S3 bucket public-access-block resource in UAT. Outside that narrow path it asks for review; critical/high findings, a blocking advisory and inconclusive checks block. Delete and replacement require review unless already blocked. This is an example, not blanket approval for S3 or a production baseline.

## Contract

Supply both `--deploy-policy` and `--deploy-context`, or neither. The context JSON has exactly two fields: a non-empty `environment` string and `operation` set to `apply` or `destroy`. Generate it from trusted pipeline configuration and the resolved execution target, not PR text or untrusted app metadata. The policy should inspect the actual plan for delete and replacement actions even when the operation says `apply`.

The binary evaluates `data.deploy.decision` after the checks and optional advisory. Its input contains:

- `input.plan`: the parsed Terraform or OpenTofu plan JSON.
- `input.report`: the completed report including checks, findings, summary and, when configured, `advisory`.
- `input.context.environment` and `input.context.operation`: the workflow context above.

Return exactly an object with `action` (one of `Allow`, `RequireApproval`, `Deny`) and a short, non-empty single-line `reason`. Do not include plan values or credentials in the reason. Treat plan and report artifacts as sensitive. The JSON report adds `deployment_decision` with the action, reason and SHA-256 digests of the Rego file and context bytes; `plan_digest` still identifies the evaluated JSON plan. No deployment flags means no new output field and no change to the existing behavior.

A completed evaluation exits **0**, including `Deny` or `RequireApproval`. An invalid context, policy error, timeout, undefined result or invalid action exits **2** without a usable decision. When the deployment feature is enabled, a missing or invalid action must stop the workflow; never fall back to the legacy path on failure.

- **Allow:** proceed only through the existing authorization and saved-plan integrity checks.
- **RequireApproval:** pause at the pipeline's protected gate. Apply only after explicit approval of that same saved plan.
- **Deny:** stop. Do not treat a deny as a request for approval.

The Policy Gate never grants approval or runs Terraform. The workflow binds the JSON report to the binary plan, applies that exact plan when authorized, and independently enforces mandatory controls.
