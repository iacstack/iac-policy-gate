---
title: "Frequently asked questions"
description: "Answers for teams evaluating IaC Policy Gate."
url: /faq/
weight: 21
---

## Does it need Kubernetes, Argo or an OPA service?

No. The Gate is a Go CLI with OPA embedded. Run the release binary on your CI runner. [IaC Stack integration](../iacstack-integration/) is optional.

## Does it prevent every noncompliant resource?

It evaluates the supplied plan using the selected profile and policy. Unknown or unsupported evidence is not a pass. [AWS FSBP](../aws/) covers selected plan-visible controls, not live AWS compliance or every resource.

## Who approves or applies?

The pipeline owns both. The optional deployment decision returns an action and a reason; it does not grant approval or call Terraform.

## Does the Gate download policies?

No. Check out the policy pack at an approved Git revision and pass a local configuration file and profile. Paths to Rego files are relative to that config.

## What platforms can run the published binary?

The v1.2.1 downloads are Linux amd64/arm64. Windows can use WSL; on macOS use a Linux environment or [build from source](../build/).

## Can I use my own rules?

Yes. Register your Rego rules and select them in a profile. See [Rules and profiles](../policies/) or the [local quickstart](../quickstart/).

## Can we use the Gate internally under Apache-2.0? {#license-faq}

The current project-owned source is Apache-2.0. Commercial use is allowed; running an unchanged independent CLI does not by itself require publishing your Terraform modules or pipeline code. Check the actual release's terms, distribution obligations and your company's policy. See the [practical license FAQ](../legal/#license-faq).

## Compare approaches {#compare-approaches}

| Approach | When to consider it |
| --- | --- |
| [Checkov](https://www.checkov.io/7.Scan%20Examples/Terraform%20Plan%20Scanning.html) | Scan IaC configurations and Terraform plans for misconfigurations using its checks. |
| [Trivy](https://trivy.dev/docs/latest/guide/coverage/iac/terraform/) | Scan Terraform configuration and plans as part of a broader security-scanning workflow. |
| [OPA directly](https://www.openpolicyagent.org/docs/terraform) | Build the policy evaluation and decision contract yourself with a general-purpose policy engine and Rego. |
| **IaC Policy Gate** | Evaluate the plan with a versioned Rego rule catalog and profiles, check approved modules, and return a structured report and optional deployment decision for the pipeline. |

These tools can coexist. The Gate embeds OPA; it does not replace general security scanners or live cloud compliance. It does not run Terraform apply or grant approval. The [IaC Stack integration](../iacstack-integration/) is optional.
