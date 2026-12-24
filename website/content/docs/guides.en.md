---
title: Guides
description: Use the same v1.2.1 binary and checkout throughout. The first four steps run locally with synthetic plans and no AWS credentials. The last step runs GitHub Actions in a test repository without provisioning cloud infrastructure.
url: /guides/
weight: 11
---

## Recommended learning path {#learning-path}

1.  [**Quickstart**](../quickstart/) · Start here.\
    Run the binary without AWS and read your first report.\
    **Before you move on:** The security group plan shows both findings with messages and a `warn` advisory. The `Deny` decision at the end is an optional preview.

2.  [**Rules and profiles**](../policies/)\
    See how a finding comes from a Rego check, its YAML configuration, and a profile.\
    **Before you move on:** The `ownership` profile runs only the tag check and explains why the bucket failed. Writing the `cost-center` check is an optional exercise.

3.  [**Deployment decisions**](../decisions/)\
    Separate what the check found from the decision CI will use.\
    **Before you move on:** The same plan returns `Allow` in UAT and `RequireApproval` in production. A plan with a violation returns `Deny`.

4.  [**Approved modules**](../approved-modules/)\
    Put both pieces together: source checks and a deployment decision.\
    **Before you move on:** The approved module passes the check but still requires review in this example. An external source, an unapproved version, and a missing source return `Deny`.

5.  [**CI integration**](../pipelines/)\
    Move from a local run to a CI workflow that checks out policies and routes each decision. [From your fork to your first CI pipeline](../pipelines/#fork-to-ci).\
    **Before you move on:** GitHub Actions reads the result and proceeds, waits for human approval, or blocks. The example uses `terraform_data` and does not require AWS.

## Outside the learning path {#optional}

[Build from source](../build/). Use this only if you want to change or rebuild the tool. None of the five steps requires Go.

## Reference {#reference}

<div class="cards docs-cards"><a href="../cli/"><span>REFERENCE <i>↗</i></span><h3>CLI reference</h3><p>Commands, parameters, defaults, and exit codes.</p></a><a href="../aws/"><span>REFERENCE <i>↗</i></span><h3>AWS FSBP rule pack</h3><p>Plan checks based on AWS Security Hub Foundational Security Best Practices.</p></a></div>

## Integrations and operations

- [IaC Stack integration](../iacstack-integration/)
- [Other CI systems](../pipelines/#other-ci)
- [Troubleshooting](../troubleshooting/)
