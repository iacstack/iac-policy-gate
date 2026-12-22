---
title: Hands-on labs
description: Practice the Policy Gate workflow locally with synthetic plans, then integrate the same decision into CI.
url: /labs/
weight: 14
---

Start with the **quickstart**. No AWS account, Kubernetes cluster, or separate OPA service is required. The local exercises use the release binary and a checkout of the example repository.

| I want to… | Exercise |
| --- | --- |
| Evaluate my first plan | [Read the report and its findings](../quickstart/) |
| Write a policy | [Create a Rego check and a profile](../policies/) |
| Control the next pipeline step | [Try Allow, RequireApproval and Deny](../decisions/#test-decisions) |
| Check approved modules | [Compare four synthetic plans](../approved-modules/) |
| Integrate CI | [Route the result with GitHub Actions](../pipelines/) |

For the entire sequence and prerequisites, follow the [learning path](../guides/#learning-path).
