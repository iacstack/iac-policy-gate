# GitHub Actions Policy Gate demo

This example uses only local `terraform_data`. It does not create or access AWS or any cloud resources. The workflow is a template, not active in this repository.

1. In the **application repo**, copy `policy-gate-demo.yml` into `.github/workflows/` and copy `terraform/main.tf` to `examples/github-actions/terraform/main.tf`. Use the `main` branch.
2. In the **governance repo**, fork the Policy Gate repo. Use a commit containing `policy-gate.quickstart.yaml`, its Rego files, and `examples/github-actions/deploy.rego`.
3. In the application repo's **Settings → Secrets and variables → Actions → Variables**, add `POLICY_REPOSITORY` (GitHub `owner/repo` for your governance fork) and `POLICY_COMMIT` (full commit SHA). For a private policy repository, configure an appropriately scoped read-only credential as `POLICY_READ_TOKEN`; the checkout action uses it, not the Gate.
4. In **Settings → Environments**, create `policy-gate-review` and configure **Required reviewers**. After verifying the rule, define the environment-level variable `POLICY_GATE_REVIEW_ENABLED=true` there only. Do not define this variable at repository or organization level. If your GitHub plan or repository visibility does not support Required reviewers, do not use the approval scenario as a gated deployment.
5. Open **Actions → Policy Gate demo → Run workflow** on `main`. Try `development` (Allow), `production` (RequireApproval), and `blocked-demo` (Deny).

The Gate reads the JSON from `terraform show -json tfplan`. The pipeline retains the binary plan. The JSON paths are `.advisory.recommendation` for an optional advisory and `.deployment_decision.action` for routing. This workflow validates the second path and exports it via `GITHUB_OUTPUT`. Errors or an invalid result fail closed. When allowed, the apply job verifies the downloaded bundle and applies the same `tfplan`, never a new plan.

The demo only uploads generated test data. For a real project, restrict raw plan and report artifacts, use trusted workflow context and a protected policy revision, and add an appropriate remote state backend, cloud identity and environment controls.

[Full guide](https://iacstack.github.io/iac-policy-gate/pipelines/#github-actions) · [GitHub deployment protection](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments)
