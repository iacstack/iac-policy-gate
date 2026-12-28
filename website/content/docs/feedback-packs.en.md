---
title: Feedback and optional packs
description: Review a plan or IAM document and export SARIF with verifiable locations.
url: /feedback-packs/
weight: 20
---

Use the [verified v1.2.1 binary](../quickstart/#step-2) and matching checkout. Neither pack runs by default. No cloud account is required.

## Review a synthetic change

Run at the repository root. Keep reports private and use a new path for each export.

~~~bash
out=$(mktemp -d)
./bin/iac-policy-gate evaluate --plan examples/packs/review.plan.json \
  --config policies/common/policy-gate.yaml --profile basic \
  --format json --sarif "$out/common.sarif" > "$out/common.json"

./bin/iac-policy-gate evaluate --plan examples/packs/review.plan.json \
  --config policies/aws/iam/policy-gate.yaml --profile basic \
  --format json > "$out/iam.json"

./bin/iac-policy-gate evaluate-iam --policy examples/packs/identity.json \
  --kind identity --config policies/aws/iam/policy-gate.yaml \
  --format json --sarif "$out/identity.sarif" > "$out/identity.json"
~~~

* **Common 1.0.0** reports the bucket name and missing owner. In `policies/common/policy-gate.yaml`, set `parameters.targets` per type and attribute. Use a prefix for names, required keys for tags and a scalar type with an optional list or regular expression for inputs. For example, `example_service: {attribute: replicas, type: number, allow: [1, 2]}` limits the planned replica count. Set `approved` to exact Git or registry origins. A declared constraint cannot prove the installed version. The [module exercise](../approved-modules/) still works independently.
* **AWS IAM 1.0.0** reports seven findings. The attachment alone leaves five rules with unresolved observations. In `policies/aws/iam/policy-gate.yaml`, choose the `permissions` or `trust` profile, or both through `basic`. Set `services`, `blocked` and `scopable` for your organization. Only add actions with supported resource types to `scopable`. The checks describe planned statements. Effective access and comprehensive AWS grammar validation require separate review.
* **Standalone IAM** pinpoints a broad PassRole statement at line 4. Choose `--kind identity`, `trust` or `resource`. The result has a document digest and cannot authorize deployment.

## Read the evidence

Use `finding_id`, `rule_id`, `resource_address`, `attribute` when present, `reason`, `remediation` and `profile` to guide review. IAM evidence identifies a zero-based statement index. No policy is automatically changed.

Plan findings stay in JSON and SARIF with `source_mapping: unmapped`. Only verifiable locations can appear as GitHub alerts. Preserve the CI summary and review `summary.rules_indeterminate` even when there are no alerts. A technical error returns 2. Exit 0 still requires reading the [deployment decision](../decisions/) and following [pipeline controls](../pipelines/).

## Source provenance (v1.3.0) {#source-provenance-v130}

Version 1.3.0 supports optional, operator-supplied plan source locations with exact plan/file digest checks and mapped, partial and unknown outcomes. It does not infer HCL or change policy decisions, and is not available in v1.2.1. Use a verified v1.3.0 binary after publication. See the [source provenance guide](https://github.com/iacstack/iac-policy-gate/blob/main/docs/source-provenance.md).
