---
title: "Troubleshooting"
description: "Diagnose evaluation errors, policy findings and pipeline routing."
url: /troubleshooting/
weight: 22
---

| Symptom | Check first |
| --- | --- |
| Binary does not run | Confirm Linux architecture and verified archive; use WSL on Windows. See [installation](../quickstart/). |
| Invalid plan | Use JSON from `terraform show -json tfplan` or `tofu show -json tfplan`, not the binary plan. |
| Missing config or rule | Pass the local YAML with `--config`; Rego paths are relative to that file. Confirm the profile exists. |
| Exit code 2 | Evaluation or usage error. Read stderr and, when available, the report's `.error`. Stop the pipeline. |
| Deny with exit 0 | Normal result. Evaluation completed; read `.deployment_decision.reason` and stop the apply route. |
| No decision field | The deployment-policy and context flags must be supplied together. If a decision is required, fail closed. |
| Indeterminate check | Inspect whether the plan contains the required evidence; don't silently count it as a pass. |

## Evidence to share

Collect the Gate version, selected policy revision and profile, exit code, and relevant check ID plus the redacted error. Do not post raw plans, reports containing secrets, credentials or unredacted workflow logs.

See the [CLI contract](../cli/#exit-codes) and [CI routing guide](../pipelines/).
