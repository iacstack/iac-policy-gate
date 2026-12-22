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

The v1.1.0 downloads are Linux amd64/arm64. Windows can use WSL; on macOS use a Linux environment or [build from source](../build/).

## Can I use my own rules?

Yes. Register your Rego rules and select them in a profile. See [Rules and profiles](../policies/) or the [local quickstart](../quickstart/).
