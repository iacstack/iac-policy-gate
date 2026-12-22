---
title: AWS FSBP rule pack
description: Plan checks based on AWS Security Hub Foundational Security Best Practices.
url: /aws/
weight: 17
---

## Choose your coverage

The pack maps checks to AWS Security Hub Foundational Security Best Practices (FSBP). `fsbp-plan` selects 54 checks; `fsbp-critical-high` selects 42; and `fsbp-medium` selects 12. Critical-only and EKS profiles are also available.

~~~bash
./bin/iac-policy-gate evaluate \
  --plan plan.json --config policy-gate.aws-fsbp.yaml \
  --profile fsbp-critical-high --format json
~~~

The Gate checks what can be established from the plan. It does not replace runtime compliance monitoring or prove full compliance.

## Examples and limits

Network checks can detect sensitive ports open to any source where the relevant configuration is represented in the plan. Restricting module provenance requires organization-specific rules and trusted evidence; it is not a stock AWS pack check.

[Executable check catalog](https://github.com/iacstack/iac-policy-gate/blob/v1.1.0/docs/aws-fsbp-catalog.md) · [Scope and limitations](https://github.com/iacstack/iac-policy-gate/blob/v1.1.0/docs/aws-fsbp-controls.md)

See the [AWS FSBP standard](https://docs.aws.amazon.com/securityhub/latest/userguide/fsbp-standard.html) for control definitions. The Gate pack is a pre-apply selection based on the standard, not the full Security Hub implementation.

## Control catalog {#catalog}

Filter by service, control ID or severity. Partial evidence means the plan is not sufficient to establish the entire control; missing evidence is not a pass.

{{< fsbp-catalog >}}

<div class="pager"><a href="../pipelines/">← CI integration</a></div>
