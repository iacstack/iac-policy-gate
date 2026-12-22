---
title: "Integrate with IaC Stack Controller"
description: "Use IaC Policy Gate after Terraform or OpenTofu plan in a custom Argo Workflow."
url: /iacstack-integration/
weight: 18
---

**Two independent tools, one governed workflow.** [IaC Stack Controller](https://iacstack.io/) observes the declared IaCStack and coordinates execution. Argo Workflows executes the team's recipe. Policy Gate evaluates the saved plan in the runner before apply.

## Reference flow {#flow}

<div class="gate-stack-flow" aria-label="Workflow flow">
  <div><strong>1. Intent</strong><span>IaCStack (Kubernetes API)</span></div>
  <div><strong>2. Coordinate</strong><span>Controller → Argo Workflow</span></div>
  <div><strong>3. Plan</strong><span>Terraform / OpenTofu → binary plan + JSON</span></div>
  <div class="gate-stack-focus"><strong>4. Policy Gate</strong><span>Versioned Rego + trusted context → report and action</span></div>
  <div><strong>5. Route</strong><span>Allow → mandatory controls; RequireApproval → protected review; Deny → stop</span></div>
  <div><strong>6. Apply and observe</strong><span>Authorized exact saved plan → workflow result → IaCStack status</span></div>
</div>

The Gate does not require IaC Stack; the controller does not read or interpret this report automatically. The workflow owns decision routing, approval and apply. You can integrate the Gate without changing the controller or CRD.

## Implement the policy step {#step}

Start with your own [registered workflow](https://iacstack.io/docs/tutorials/bring-your-own/). Choose a runner with the verified Policy Gate binary, Bash, jq and sha256sum. Check out the policy pack at a trusted, pinned revision. The plan, report and context stay in the protected workflow workspace or private artifact store.

After `terraform plan -out=tfplan` (or the OpenTofu equivalent), export the JSON from that exact saved plan. The following reference step assumes the previous prepare/plan stage supplied `tfplan`, `policy-pack/`, the verified binary, and `deploy-context.json` derived from the trusted execution target.

~~~bash
set -euo pipefail
terraform show -json tfplan > plan.json
bash ./ci/evaluate-decision.sh plan.json \
  policy-pack/policy-gate.yaml basic policy-pack/deploy.rego \
  deploy-context.json policy-report.json > decision.txt
~~~

[Download the evaluation script](../examples/ci/evaluate-decision.sh). Its output is a validated action, not authorization. As a template wiring example, publish it as an Argo output parameter:

~~~yaml
outputs:
  parameters:
    - name: action
      valueFrom:
        path: /workspace/decision.txt
~~~

Use the workspace path configured in your template. The example is a reference for adapting your own WorkflowTemplate, not an included ready-to-install workflow.

## Route the action {#routing}

| Action | Workflow behavior |
| --- | --- |
| Allow | Continue through the existing policy-independent controls and technical authorization. |
| RequireApproval | Wait for an authorized reviewer to approve that same saved plan. Rejection stops the attempt. |
| Deny | End the attempt without apply. Never turn a Deny into a request for approval. |
| Error or missing action | Stop; do not fall back to the legacy apply path. |

**When adapting the v0.4.0 composable example:** `/workspace/policy-input.json` is a reduced input for that example's OPA rule, not the full JSON accepted by Policy Gate. Export the full saved plan as shown above. The existing combined template routes `AutoApply`, `RequireApproval` and `Deny`: map Gate `Allow` to `AutoApply` only after validating the action; preserve the other two. Keep the existing `NoChanges` branch when no changes are planned, and retain the plan-bound approval and authorization steps.

[Composable example: plan script](https://github.com/iacstack/iac-stack-controller/blob/v0.4.0/examples/composable-pipeline/scripts/plan.sh) · [Combined workflow](https://github.com/iacstack/iac-stack-controller/blob/v0.4.0/examples/composable-pipeline/combined/workflow.yaml)

Preserve your existing backend, locking, plan-integrity and authorization rules. Bind the evaluated JSON to the saved plan and protect both artifacts; verify them again before apply. Drift reconciliation uses the same workflow policy, including approval when required. A new attempt needs its own plan evaluation.

See [IaC Stack execution contract](https://iacstack.io/docs/reference/execution-contract/) and [approval options](https://iacstack.io/docs/operations/approval/).
