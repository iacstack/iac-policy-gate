---
title: CLI reference
description: Commands, flags, and exit codes for IaC Policy Gate v1.1.0.
url: /cli/
weight: 19
---

## Commands {#commands}

**Development preview.** See [structured feedback and optional packs](../feedback-packs/) for SARIF and standalone IAM commands built from source. The reference below covers v1.1.0.

<dl>
<dt><code>iac-policy-gate evaluate --plan PATH</code></dt><dd>Evaluate a plan with the selected policy pack.</dd>
<dt><code>iac-policy-gate --version</code> / <code>iac-policy-gate version</code></dt><dd>Print the binary version.</dd>
<dt><code>iac-policy-gate --help</code> / <code>iac-policy-gate evaluate --help</code></dt><dd>Show usage. The <code>-h</code> shorthand also works.</dd></dl>

## Flags for evaluate {#flags}

<dl><dt><code>--plan PATH</code></dt><dd><strong>Required.</strong> Path to the JSON plan exported with <code>terraform show -json tfplan</code> or <code>tofu show -json tfplan</code>. Do not pass the binary <code>tfplan</code>.</dd>
<dt><code>--config PATH</code></dt><dd><strong>Default: <code>policy-gate.yaml</code>.</strong> Local YAML configuration for the policy pack. CI checks out the pack before evaluation; the flag does not accept a URL. Rego paths are relative to the configuration file.</dd>
<dt><code>--profile NAME</code></dt><dd><strong>Default: <code>basic</code>.</strong> Name of a profile in the YAML. Selects which checks to evaluate, not whether deployment is approved.</dd>
<dt><code>--format text|json</code></dt><dd><strong>Default: <code>text</code>.</strong> Use <code>text</code> for terminal output; use <code>json</code> for jq, reports, and CI.</dd>
<dt><code>--decision-policy PATH</code></dt><dd><strong>Optional.</strong> YAML that interprets findings and produces an advisory of <code>pass</code>, <code>warn</code>, or <code>deny</code>. Without it, the report omits <code>advisory</code>.</dd>
<dt><code>--deploy-policy PATH</code></dt><dd><strong>Optional, paired with <code>--deploy-context</code>.</strong> Rego file exposing <code>data.deploy.decision</code>. Returns <code>Allow</code>, <code>RequireApproval</code>, or <code>Deny</code> with a reason.</dd>
<dt><code>--deploy-context PATH</code></dt><dd><strong>Optional, paired with <code>--deploy-policy</code>.</strong> JSON with a non-empty <code>environment</code> string and <code>operation</code> set to <code>apply</code> or <code>destroy</code>. Build it from trusted workflow inputs.</dd></dl>

## Output and exit codes {#exit-codes}

`0` means evaluation completed. It can still return `Deny` or `RequireApproval`. `2` means invalid arguments or an evaluation error. Do not apply if the expected decision is missing or invalid.

The Gate does not return exit code `1` for `Deny`. A pipeline wrapper can return `1` to fail a job after reading the decision; that is the wrapper’s exit code, not the Gate’s.

In JSON, `.findings[].message` explains a finding, and `.deployment_decision.reason` explains a deployment decision. For errors included in the report, read `.error`. CLI usage errors may go to stderr.

See the [quickstart](../quickstart/) or [how to consume output in CI](../pipelines/).
