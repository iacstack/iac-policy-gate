# AWS Foundations: source and reuse decisions

The reference is [AWS Foundational Security Best Practices v1.0.0 (FSBP)](https://docs.aws.amazon.com/securityhub/latest/userguide/fsbp-standard.html), a Security Hub CSPM standard. CIS AWS Foundations is a separate standard; some controls overlap. Official IDs and AWS severity identify the source control, not a claim that this pack reproduces Security Hub's runtime evaluation.

| Upstream | Useful for | Decision |
| --- | --- | --- |
| [AWS Samples: preventive AWS controls with Terraform and OPA](https://github.com/aws-samples/aws-infra-policy-as-code-with-terraform) | Raw plan JSON, service-specific Rego, fixtures | Best reference for test cases; its rule IDs and output contract differ. No runtime dependency. |
| [HashiCorp pre-written Terraform policy library](https://github.com/hashicorp/prewritten-terraform-policy-library) | Cross-checking the breadth of FSBP mappings | Reference only; different runner and license. No copied policies. |
| [Regula](https://github.com/fugue/regula) and [Terrascan](https://github.com/tenable/terrascan) | Historical examples of plan normalization and edge cases | Archived; not dependencies. |
| [KICS](https://github.com/Checkmarx/kics) | Maintained comparator for AWS checks | Its normalized input differs from raw plan JSON. Cross-check only. |
| [Conftest](https://github.com/open-policy-agent/conftest) | Running custom Rego in CI and comparing integration patterns | Tool, not a maintained AWS FSBP pack. |

Author the checks against the AWS control definitions and the evidence supplied by the plan. Check incoming plans before apply; use Security Hub separately for deployed resources, organization controls, unmanaged resources, and signals available only at runtime. Keep records of scope limitations and use fixture-backed tests. An omitted or unknown field is not evidence of compliance.
