---
title: Put the Gate between plan and apply
description: Store policies in Git, evaluate on the runner, and route the result in your pipeline.
url: /pipelines/
weight: 17
---

[Learning path](../guides/#learning-path) · **Step 5/5**

**Before you start:** Before running on GitHub, confirm the three decisions locally. Configure the protected Environment in the example to test approval.

## 1. Install the binary on the runner {#step-1}

Use the published Go binary for the runner architecture. Download the pinned release, verify its checksum and extract it into `./bin` in the job workspace. The runner does not need Go to run the binary.

~~~bash
set -e
case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "Unsupported Linux architecture" >&2; exit 1 ;;
esac

version=v1.2.1
archive="iac-policy-gate_${version}_linux_${arch}.tar.gz"
base="https://github.com/iacstack/iac-policy-gate/releases/download/$version"
bin_dir="$PWD/bin"
download_dir=$(mktemp -d)
mkdir -p "$bin_dir"
(
  cd "$download_dir"
  curl -fLO "$base/$archive"
  curl -fLO "$base/SHA256SUMS"
  sha256sum --ignore-missing -c SHA256SUMS &&
    tar -xzf "$archive" -C "$bin_dir"
)
./bin/iac-policy-gate --version
~~~

## 2. Check out the policy pack separately {#step-2}

Check out your fork or team-owned policy repository into `./policy-pack` at a pinned commit or tag. Use the CI system\'s authenticated checkout mechanism for private repositories. The Git URL belongs to the checkout step; each `evaluate` call takes a local `--config` and a named `--profile`. Do not pass a Git token to the Gate.

The example below assumes your team's deployment policy is saved at `policy-pack/deploy.rego`; place it there or adjust the path. Generate context from the resolved CI target, not from untrusted pull-request input.

~~~bash
# Set the repository URL and a pinned commit or tag in the CI job.
git clone "$POLICY_REPO_URL" ./policy-pack
git -C ./policy-pack checkout --detach "$POLICY_REVISION"
~~~

If your CI system has an authenticated checkout step, use it instead of these commands and keep the destination `./policy-pack`. Here is how the files sit in the same job workspace:

~~~bash
./
├── plan.json                      # from the application's Terraform
├── bin/iac-policy-gate            # verified release binary
└── policy-pack/                   # separate, pinned checkout
    ├── policy-gate.quickstart.yaml
    ├── policies/                  # shared AWS rules
    └── examples/quickstart/        # example team rule and advisory
~~~

Once `plan.json` exists, this command evaluates it using the demo profile from the other checkout:

~~~bash
./bin/iac-policy-gate evaluate \
  --plan ./plan.json \
  --config ./policy-pack/policy-gate.quickstart.yaml \
  --profile quickstart \
  --format json
~~~

The YAML registers rules and profiles. Rego file paths are resolved relative to that YAML. For a production pack, use its own YAML and profile; `quickstart` is just the demo profile. If planning and evaluation run in different jobs, check out the same revision again or transfer the pack internally, and transfer the plan as a private artifact of that run.

## 3. Generate the plan and route the decision {#step-3}

Generate the saved binary plan and the JSON representation in the same run. Check out a pinned policy pack. Generate trusted context from workflow configuration, not pull request text.

~~~bash
set -euo pipefail
umask 077
terraform plan -input=false -out=tfplan
terraform show -json tfplan > plan.json

./bin/iac-policy-gate evaluate \
  --plan plan.json --config ./policy-pack/policy-gate.yaml \
  --profile "$POLICY_PROFILE" --format json \
  --deploy-policy ./policy-pack/deploy.rego \
  --deploy-context ./resolved-deployment-context.json > policy-report.json

action=$(jq -er '
  select(.schema_version == "1" and .evaluation_status == "completed") |
  .deployment_decision.action |
  select(. == "Allow" or . == "RequireApproval" or . == "Deny")
' policy-report.json)

case "$action" in
  Allow) printf '%s\n' 'Allow' ;;
  RequireApproval) printf '%s\n' 'RequireApproval' ;;
  Deny) printf '%s\n' 'Deny' >&2; exit 1 ;;
esac
~~~

This fragment emits or blocks a route; it does not run `apply`. Wire the outputs to distinct jobs, protect manual approvals, and verify the saved plan and exported JSON digests before applying. A technical failure or missing requested decision must not unlock apply.

## 4. Protect plan artifacts {#step-4}

Plans and reports can contain sensitive data. Restrict their storage, access and retention. The Gate runs locally and does not need cloud credentials to evaluate an existing JSON plan.

[IaC Stack](https://iacstack.io/) can coordinate runs. The Gate works independently or as an evaluation step in that integration.

## From your fork to your first CI pipeline {#fork-to-ci}

In [Rules and profiles](../policies/), you evaluated the `owner` tag with the `ownership` profile. Now bring those same files to your runner. Test locally first, without AWS or `apply`, then use the same check in your project workflow.

### 1. What belongs in each repository {#fork-step-1}

~~~text
governance/                         # fork
├── policy-gate.team.yaml           # ownership profile
├── examples/team-pack/
│   ├── owner.rego                  # check
│   └── owner-deploy.rego           # deployment decision
└── testdata/plan-fail.json         # synthetic fixture

application/                        # separate repository
├── .github/workflows/…
└── …                               # Terraform or OpenTofu
~~~

<dl><dt><strong><code>policy-gate.team.yaml</code></strong></dt><dd>Registers the check, query, and severity. The <code>ownership</code> profile selects the check.</dd><dt><strong><code>examples/team-pack/owner.rego</code></strong></dt><dd>Checks the tag on each S3 bucket and explains the finding in <code>findings[].message</code>.</dd><dt><strong><code>examples/team-pack/owner-deploy.rego</code></strong></dt><dd>Uses the report and context to return a decision and reason. This is the only new file in this step.</dd><dt><strong><code>testdata/plan-fail.json</code></strong></dt><dd>A test fixture only. Real CI evaluates the plan generated by its own runner.</dd></dl>

### 2. Test all three decisions in your fork {#fork-step-2}

From your fork's root, save the Rego below to `examples/team-pack/owner-deploy.rego`. Use the config from the previous step. Check paths are relative to the YAML file; pass the deployment policy separately on the CLI.

<details><summary>Show the Rego deployment policy</summary><div class="code"><div><span>REGO</span><button type="button" class="copy"></button></div><pre><code>package deploy

import rego.v1

default decision := {"action": "Deny", "reason": "Missing or unsupported deployment context."}

decision := {"action": "Deny", "reason": "The owner tag is missing or could not be verified."} if {
    ownership_failed
} else := {"action": "Allow", "reason": "Only tagged S3 bucket creates in UAT."} if {
    input.context.environment == "uat"
    input.context.operation == "apply"
    count(changes) &gt; 0
    every rc in changes {
        rc.type == "aws_s3_bucket"
        rc.change.actions == ["create"]
        owner_confirmed(rc.address)
    }
} else := {"action": "RequireApproval", "reason": "This change needs a human review."} if {
    input.context.environment in {"uat", "production"}
    input.context.operation == "apply"
}

ownership_failed if {
    some finding in input.report.findings
    finding.rule_id == "demo.team.owner-tag"
}

ownership_failed if input.report.summary.rules_indeterminate &gt; 0

changes := [rc |
    some rc in object.get(input.plan, "resource_changes", [])
    rc.mode == "managed"
    rc.change.actions != ["no-op"]
]

owner_confirmed(address) if {
    some check in input.report.checks
    check.rule_id == "demo.team.owner-tag"
    some observation in check.observations
    observation.resource_address == address
    observation.status == "pass"
}</code></pre></div></details>

Run from the fork's root. The script isolates the bucket from the original fixture and makes a copy with the tag set. It fails if any decision differs from the expected result.

~~~bash
(
  set -euo pipefail
  lab=$(mktemp -d)
  trap 'rm -rf "$lab"' EXIT
  jq '.resource_changes |= map(select(.type == "aws_s3_bucket"))' \
    testdata/plan-fail.json > "$lab/missing.json"
  jq '.resource_changes[0].change.after.tags.owner = "finance"' \
    "$lab/missing.json" > "$lab/tagged.json"

  for scenario in 'missing uat Deny' 'tagged uat Allow' \
                  'tagged production RequireApproval'; do
    read -r fixture environment expected <<< "$scenario"
    jq -n --arg env "$environment" '{environment: $env, operation: "apply"}' \
      > "$lab/context.json"
    ./bin/iac-policy-gate evaluate \
      --plan "$lab/$fixture.json" \
      --config ./policy-gate.team.yaml \
      --profile ownership \
      --deploy-policy ./examples/team-pack/owner-deploy.rego \
      --deploy-context "$lab/context.json" --format json > "$lab/report.json"
    jq -e --arg expected "$expected" --arg env "$environment" '
      select(.evaluation_status == "completed" and .deployment_decision.action == $expected)
      | {environment: $env, action: .deployment_decision.action,
         reason: .deployment_decision.reason,
         findings: [.findings[] | {rule_id, resource_address, message}]}
    ' "$lab/report.json"
  done
)
~~~

-   No tag in UAT: `Deny`, with the check message.
-   Tagged bucket creation in UAT: `Allow`.
-   Same fixture with production context: `RequireApproval`.

These are the example Rego policy's choices, not Policy Gate defaults. A tag alone does not make a plan safe for production.

### 3. Use the same files in CI {#fork-step-3}

Commit the files to your fork. In the application repository, set `POLICY_REPOSITORY` to the fork and `POLICY_COMMIT` to the full commit SHA. Use the [workflow below](#github-actions) as a starting point: keep the second checkout in `policy-pack/`, binary installation, and decision routing. Point Terraform at the actual application directory and derive the context from trusted deployment settings, not a pull-request-controlled file or parameter.

In the evaluation step, replace the demo invocation with this one. The runner has already checked out the fork, so `--config` takes a local path, not a URL.

~~~bash
"$install_dir/iac-policy-gate" evaluate \
  --plan "$bundle/plan.json" \
  --config "$pack/policy-gate.team.yaml" \
  --profile ownership \
  --deploy-policy "$pack/examples/team-pack/owner-deploy.rego" \
  --deploy-context "$RUNNER_TEMP/context.json" \
  --format json > "$bundle/policy-report.json"
~~~

The next step still reads `.deployment_decision.action` and verifies the plan digest. `Allow` proceeds through other controls, `RequireApproval` waits for protected review, and `Deny` blocks. Errors or missing decisions also block. Any `apply` consumes the same saved binary plan, not the JSON. The complete workflow below still uses `terraform_data` and its own demo policy: without an S3 bucket, it does not exercise the `owner` tag.

## Other CI systems {#other-ci}

The CLI is independent of the CI provider. The exit code `0` means **evaluation completed**, including `Deny`; it is not permission to apply. The Gate does not return `1` on Deny.

Use these examples on any Linux runner with the verified binary, Bash, jq and sha256sum. Check out an approved policy pack locally; prepare trusted deploy context; export the plan JSON from the saved binary plan. Download [evaluate-decision.sh](../examples/ci/evaluate-decision.sh) and [route-decision.sh](../examples/ci/route-decision.sh) into the same `ci/` directory.

The first script checks the report's JSON plan digest and action and prints the valid action only. The second is a deliberately conservative validation-only wrapper: `0` for Allow, `1` for Deny, `2` for error/invalid report and `3` for review required. These are **wrapper** return codes, not new Gate exit codes.

### Generic shell runner

Run this from the root of the Policy Gate checkout using the supplied local fixtures:

~~~bash
bash ./ci/route-decision.sh testdata/plan-pass.json policy-gate.yaml basic \
  examples/deployment/deploy.rego examples/deployment/uat-apply.json policy-report.json
~~~

Run the same validation job on GitLab CI, Jenkins, Argo Workflows or another runner. For example, a GitLab job (syntax example, not a hosted GitLab lab):

```yaml
policy_check:
  stage: test
  script:
    - bash ./ci/route-decision.sh plan.json ./policy-pack/policy-gate.yaml basic ./policy-pack/deploy.rego deploy-context.json policy-report.json
  allow_failure: false
```

The job assumes your existing preparation stage provides those files, the two scripts and the verified binary. Keep the plan and report private. This job intentionally stops on RequireApproval; in a production pipeline that supports approvals, route the verified action to a separate protected review gate instead. Neither wrapper applies infrastructure.

[Use the Gate inside IaC Stack / Argo Workflows](../iacstack-integration/).

## Complete GitHub Actions workflow {#github-actions}

This demo uses only `terraform_data`, which changes local state. It needs no AWS account and provisions nothing in the cloud. Keep the security group in the Quickstart to see the policy finding; use this example to practice all three routes.

<figure style="margin:18px 0"><img alt="Validate, save a plan, then export JSON. The Gate sends Allow to apply, RequireApproval to a reviewer, or Deny to a failing job." src="../assets/github-actions-policy-gate-en.svg" width="1060" height="479" style="width:100%;height:auto;border-radius:14px"></figure>

### Prepare two repositories

1.  In the application repo, copy the [workflow, Terraform fixture, and instructions](https://github.com/iacstack/iac-policy-gate/tree/c5f7a61b9c70f6235e78a41b459be2a45c46326f/examples/github-actions). Put `policy-gate-demo.yml` in `.github/workflows/` and keep the fixture at `examples/github-actions/terraform/`.
2.  Fork the governance repo. In the application repo, configure `POLICY_REPOSITORY` as `owner/repo` and `POLICY_COMMIT` as a full SHA. A second `actions/checkout` installs the pack at `policy-pack/`. For private policies, use a read-only credential on that checkout.
3.  Create the `policy-gate-review` Environment, configure **Required reviewers**, then add `POLICY_GATE_REVIEW_ENABLED=true` **only at that environment level**. If your GitHub plan does not support the protection rule, do not treat this path as human approval. [GitHub environment setup](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments).

For a first run without a fork, use `POLICY_REPOSITORY=iacstack/iac-policy-gate` and tested commit `c5f7a61b9c70f6235e78a41b459be2a45c46326f`. Then switch to your fork and pin a commit there.

### Pass the decision to the next job

Terraform saves `tfplan` and exports `plan.json`. The Gate evaluates **the JSON**. The workflow reads the report, exports `action` via `GITHUB_OUTPUT`, and uses `needs.plan_policy.outputs.action` in the next job\'s `if`.

~~~bash
action=$(jq -er '
  .deployment_decision.action
  | select(. == "Allow" or . == "RequireApproval" or . == "Deny")
' policy-report.json)
printf 'action=%s\n' "$action" >> "$GITHUB_OUTPUT"
~~~

<dl><dt><code>Allow</code></dt><dd>Apply the exact saved plan.</dd><dt><code>RequireApproval</code></dt><dd>Wait for a reviewer in the protected Environment, then apply the same plan if approved.</dd><dt><code>Deny</code></dt><dd>Fail the blocking job; do not apply.</dd></dl>

Manually run on `main` with `development`, `production`, and `blocked-demo`. The workflow validates checksums and plan identity before applying. Keep real plans and reports in private artifacts for their individual runs.

<details><summary>Show and copy the full workflow YAML</summary><div class="code"><div><span>YAML</span><button type="button" class="copy"></button></div><pre><code>name: Policy Gate demo

on:
  workflow_dispatch:
    inputs:
      scenario:
        description: "Choose the routing behavior to try"
        type: choice
        required: true
        default: development
        options:
          - development
          - production
          - blocked-demo

permissions:
  contents: read

env:
  GATE_VERSION: v1.2.1
  TERRAFORM_VERSION: "1.17.2"
  TF_IN_AUTOMATION: "true"

jobs:
  plan_policy:
    name: Validate, plan and evaluate policies
    if: github.ref == 'refs/heads/main'
    runs-on: ubuntu-24.04
    outputs:
      action: ${{ steps.route.outputs.action }}
    steps:
      - uses: actions/checkout@de0fac2e4500dabe0009e67214ff5f5447ce83dd # v6.0.2
        with:
          ref: ${{ github.sha }}
          persist-credentials: false

      - uses: hashicorp/setup-terraform@dfe3c3f87815947d99a8997f908cb6525fc44e9e # v4.0.1
        with:
          terraform_version: ${{ env.TERRAFORM_VERSION }}
          terraform_wrapper: false

      - name: Validate and save the Terraform plan
        run: |
          set -euo pipefail
          umask 077
          bundle="$RUNNER_TEMP/plan-bundle"
          mkdir -p "$bundle"
          terraform -chdir=examples/github-actions/terraform init -backend=false -input=false
          terraform -chdir=examples/github-actions/terraform validate
          terraform -chdir=examples/github-actions/terraform plan -input=false -out="$bundle/tfplan"
          terraform -chdir=examples/github-actions/terraform show -json "$bundle/tfplan" &gt; "$bundle/plan.json"
          (cd "$bundle"; sha256sum tfplan plan.json &gt; SHA256SUMS)

      - name: Validate the governance source
        env:
          POLICY_REPOSITORY: ${{ vars.POLICY_REPOSITORY }}
          POLICY_COMMIT: ${{ vars.POLICY_COMMIT }}
        run: |
          set -euo pipefail
          [[ "$POLICY_REPOSITORY" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]]
          [[ "$POLICY_COMMIT" =~ ^[a-f0-9]{40}$ ]]

      - name: Check out the governance repository
        uses: actions/checkout@de0fac2e4500dabe0009e67214ff5f5447ce83dd # v6.0.2
        with:
          repository: ${{ vars.POLICY_REPOSITORY }}
          ref: ${{ vars.POLICY_COMMIT }}
          path: policy-pack
          token: ${{ secrets.POLICY_READ_TOKEN || github.token }}
          persist-credentials: false

      - name: Install the published Gate and evaluate the JSON plan
        env:
          SCENARIO: ${{ inputs.scenario }}
          POLICY_COMMIT: ${{ vars.POLICY_COMMIT }}
        run: |
          set -euo pipefail
          umask 077
          bundle="$RUNNER_TEMP/plan-bundle"
          pack="$GITHUB_WORKSPACE/policy-pack"
          [[ $(git -C "$pack" rev-parse HEAD) == "$POLICY_COMMIT" ]]
          install_dir=$(mktemp -d)
          base="https://github.com/iacstack/iac-policy-gate/releases/download/$GATE_VERSION"
          archive="iac-policy-gate_"$GATE_VERSION"_linux_amd64.tar.gz"
          (
            cd "$install_dir"
            curl -fsSLO "$base/$archive"
            curl -fsSLO "$base/SHA256SUMS"
            sha256sum --ignore-missing -c SHA256SUMS
            tar -xzf "$archive"
          )
          [[ $("$install_dir/iac-policy-gate" --version) == "$GATE_VERSION" ]]
          case "$SCENARIO" in development|production|blocked-demo) ;; *) exit 1 ;; esac
          jq -n --arg env "$SCENARIO" '{environment: $env, operation: "apply"}' &gt; "$RUNNER_TEMP/context.json"
          "$install_dir/iac-policy-gate" evaluate \
            --plan "$bundle/plan.json" \
            --config "$pack/policy-gate.quickstart.yaml" \
            --profile quickstart \
            --deploy-policy "$pack/examples/github-actions/deploy.rego" \
            --deploy-context "$RUNNER_TEMP/context.json" \
            --format json &gt; "$bundle/policy-report.json"

      - name: Validate the decision and export the job output
        id: route
        run: |
          set -euo pipefail
          bundle="$RUNNER_TEMP/plan-bundle"
          (cd "$bundle"; sha256sum -c SHA256SUMS)
          plan_sha=$(sha256sum "$bundle/plan.json" | cut -d' ' -f1)
          action=$(jq -er --arg digest "sha256:$plan_sha" '
            select(.schema_version == "1" and .evaluation_status == "completed" and .plan_digest == $digest)
            | .deployment_decision.action
            | select(. == "Allow" or . == "RequireApproval" or . == "Deny")
          ' "$bundle/policy-report.json")
          printf 'action=%s\n' "$action" &gt;&gt; "$GITHUB_OUTPUT"
          printf 'Policy Gate decision: %s\n' "$action" &gt;&gt; "$GITHUB_STEP_SUMMARY"

      - uses: actions/upload-artifact@b7c566a772e6b6bfb58ed0dc250532a479d7789f # v6.0.0
        with:
          name: plan-bundle-${{ github.run_attempt }}
          path: ${{ runner.temp }}/plan-bundle
          if-no-files-found: error
          retention-days: 1

  deny:
    name: Deny — stop
    needs: plan_policy
    if: needs.plan_policy.outputs.action == 'Deny'
    runs-on: ubuntu-24.04
    steps:
      - run: |
          echo "The deployment policy denied this plan." &gt;&amp;2
          exit 1

  review:
    name: RequireApproval — wait for a reviewer
    needs: plan_policy
    if: needs.plan_policy.outputs.action == 'RequireApproval'
    environment: policy-gate-review
    runs-on: ubuntu-24.04
    steps:
      - name: Confirm approval environment was configured
        env:
          REVIEW_CONFIGURED: ${{ vars.POLICY_GATE_REVIEW_ENABLED }}
        run: |
          test "$REVIEW_CONFIGURED" = true
          echo "The protected environment released this job."

  apply:
    name: Apply the exact saved demo plan
    needs: [plan_policy, review]
    if: &gt;-
      ${{ !cancelled() &amp;&amp; needs.plan_policy.result == 'success' &amp;&amp;
      (needs.plan_policy.outputs.action == 'Allow' ||
      (needs.plan_policy.outputs.action == 'RequireApproval' &amp;&amp; needs.review.result == 'success')) }}
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@de0fac2e4500dabe0009e67214ff5f5447ce83dd # v6.0.2
        with:
          ref: ${{ github.sha }}
          persist-credentials: false

      - uses: hashicorp/setup-terraform@dfe3c3f87815947d99a8997f908cb6525fc44e9e # v4.0.1
        with:
          terraform_version: ${{ env.TERRAFORM_VERSION }}
          terraform_wrapper: false

      - uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8.0.2
        with:
          name: plan-bundle-${{ github.run_attempt }}
          path: ${{ runner.temp }}/plan-bundle

      - name: Verify the saved plan, then apply locally
        env:
          EXPECTED_ACTION: ${{ needs.plan_policy.outputs.action }}
        run: |
          set -euo pipefail
          bundle="$RUNNER_TEMP/plan-bundle"
          (cd "$bundle"; sha256sum -c SHA256SUMS)
          plan_sha=$(sha256sum "$bundle/plan.json" | cut -d' ' -f1)
          jq -e --arg digest "sha256:$plan_sha" --arg action "$EXPECTED_ACTION" \
            '.plan_digest == $digest and .deployment_decision.action == $action' \
            "$bundle/policy-report.json" &gt;/dev/null
          terraform -chdir=examples/github-actions/terraform init -backend=false -input=false
          terraform -chdir=examples/github-actions/terraform apply -input=false "$bundle/tfplan"</code></pre></div></details>

<aside><strong>Before you move on:</strong> GitHub Actions reads the result and proceeds, waits for human approval, or blocks. The example uses <code>terraform_data</code> and does not require AWS.</aside>

<div class="pager"><a href="../approved-modules/">← Approved modules</a><a href="../cli/">CLI reference →</a></div>
