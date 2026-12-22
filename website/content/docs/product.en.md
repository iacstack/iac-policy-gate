---
title: What is IaC Policy Gate?
description: Govern infrastructure before apply, in the CI you already use.
url: /product/
weight: 12
---

IaC Policy Gate is a Go CLI with Open Policy Agent (OPA) embedded. It evaluates Terraform and OpenTofu plans against your organization's versioned rules. Run the binary on your CI runner, without a separate OPA service, Kubernetes, or the IaC Stack Controller.

<nav aria-label="On this page"><ul><li><a href="#problem">The problem</a></li><li><a href="#solution">The solution</a></li><li><a href="#architecture">Architecture</a></li><li><a href="#boundaries">What the Gate does not do</a></li></ul></nav>

## The problem: the code follows the standard. Does the change? {#problem}

<dl><dt><strong>Where did the module come from?</strong></dt><dd>A team-owned rule can compare the declared source and version against an allowlist. A <code>module.*</code> address alone does not establish provenance.</dd><dt><strong>What will the plan create or change?</strong></dt><dd>An approved module does not prevent a team from declaring another resource alongside it. One check can detect a root-level security group; another can flag unrestricted SSH in the same plan.</dd><dt><strong>Who decides what can proceed in each environment?</strong></dt><dd>The platform team versions criteria once. The same change might proceed in UAT, require review in production, or be blocked for a violation, without duplicating those criteria across pipelines.</dd></dl>

## The solution: centralize rules, not execution {#solution}

Keep rules in Git, choose the checks with a profile, and check out a pinned revision on the runner. The Gate returns a consistent report to different teams and pipelines. When configured, the deployment decision follows the Rego criteria you wrote.

## Architecture: from plan to decision {#architecture}

<figure><img src="../assets/policy-gate-overview.webp" width="1672" height="941" loading="lazy" alt="The runner supplies plan JSON and versioned policies to the Gate. The report and optional decision return to CI." style="max-width:100%;height:auto"><figcaption>The Gate evaluates and explains. CI routes the result.</figcaption></figure>

1.  **JSON plan reader.** Reads a plan exported with `terraform show -json` or `tofu show -json`. The original binary plan stays with CI for any subsequent apply.

2.  **Local configuration and profile.** The YAML points to Rego files and registers each rule's ID, query, and severity. The profile selects rules or groups. The CLI does not fetch remote policies itself.

3.  **Embedded OPA evaluation.** Runs Rego queries against the plan. A check can pass, fail, be not applicable, or be indeterminate when evidence is missing.

4.  **Evidence report.** Contains checks, counters, and findings. Each finding includes a rule, severity, resource address, and `message`. The report identifies the policy content loaded and the evaluated JSON plan digest.

5.  **Optional advisory and deployment decision.** An advisory YAML yields `pass`, `warn`, or `deny`. Separately, deployment Rego reads the plan, the report, and trusted environment and operation context, and returns `Allow`, `RequireApproval`, or `Deny` with a reason.

6.  **CI controls the next step.** CI interprets the decision, protects the human approval step, and applies only the matching binary plan. A `Deny` can exit with code `0`: evaluation completed, but the policy blocked the change.

See which repository owns each file and how it moves from a local test to the runner: [From your fork to your first CI pipeline](../pipelines/#fork-to-ci).

## What the Gate does not do {#boundaries}

The Gate does not run `apply`, grant human approval, or monitor live infrastructure. The [AWS FSBP rule pack](../aws/) covers selected controls visible in a plan; it does not replace Security Hub or prove overall compliance. The approved-module rule is an organization-specific example, not a built-in AWS pack control.

<div class="pager"><a href="../quickstart/">Read your first report →</a><a href="../guides/#learning-path">Follow the learning path →</a><a href="../cli/">Look up CLI flags →</a></div>
