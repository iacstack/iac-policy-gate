# AWS IAM Policy Pack 1.0.0

This optional development pack evaluates rendered policy documents offline. Start with the [CLI examples](feedback-and-packs.md) and [configuration](../policies/aws/iam/policy-gate.yaml). Use profile `basic` for all six rules, `permissions` for grants or `trust` for role trust only. No AWS API, credentials, account inventory or access to Terraform state is required.

## What the plan proves

The [Terraform](https://developer.hashicorp.com/terraform/internals/json-format) and [OpenTofu](https://opentofu.org/docs/internals/json-format/) plan formats distinguish after-values and unknown or sensitive masks. The adapter reads `resource_changes` for managed HashiCorp AWS resources under the Terraform or OpenTofu registry provider addresses. It skips pure deletions and forget operations and evaluates replacements from their planned values.

| Document | Observable locations |
| --- | --- |
| Identity | `aws_iam_policy.policy`, `aws_iam_{role,user,group}_policy.policy`, `aws_iam_role.inline_policy[i].policy` |
| Trust | `aws_iam_role.assume_role_policy` |
| Resource | `policy` on `aws_s3_bucket_policy`, `aws_sqs_queue_policy` and `aws_sns_topic_policy` |
| Reference only | `aws_iam_policy_attachment`, role/user/group policy attachments and role `managed_policy_arns` stay indeterminate. An ARN alone cannot prove contents, even if a separately declared policy is also examined. |

Other providers and resource shapes are outside this profile. A policy must be a rendered JSON string at the supported path. Missing, masked, malformed or ambiguous documents are indeterminate. Each usable statement is checked separately, so an unsupported sibling can coexist with a finding. The adapter rejects duplicate JSON keys and bounds nesting to 64 levels. The standalone command receives a JSON object directly. It cannot accept deployment flags.

The Rego helpers normalize singleton and array statements, string and array actions and resources, and [case-insensitive action names](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_elements_action.html). `Effect` must be `Allow` or `Deny`. A well-shaped Deny never produces a grant finding. The supported subset checks shapes, mutually exclusive fields, principal presence by document type and condition structure. It does not validate every AWS action, ARN, operator, policy variable or service-specific combination. Unsupported forms such as NotPrincipal remain unresolved.

## Why these six rules

Choose checks whose triggering evidence is small, explainable from the planned statement and useful before a deployment decision. The examples are starting values for organization review. None adds a Security Hub control.

| Rule and severity | Trigger and interpretation | Reference |
| --- | --- | --- |
| `iam.wildcard` high | Allow with Action `*` or exact `service:*` for configured `services`. Partial operation globs are outside this rule. | [Action wildcards](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_elements_action.html) |
| `iam.resource` medium | Exact `Resource: "*"` with an explicit action in `scopable`. The sample includes S3 GetObject, PutObject and DeleteObject. Verify resource support before adding actions. EC2 DescribeInstances has no resource type to narrow. | [S3 authorization table](https://docs.aws.amazon.com/service-authorization/latest/reference/list_amazons3.html) and [EC2 authorization table](https://docs.aws.amazon.com/service-authorization/latest/reference/list_amazonec2.html) |
| `iam.pass-role` high | An Allow action token covers `iam:PassRole` and a resource is `*` or an IAM role ARN with a wildcard. Review the role set and destination service even if conditions exist. | [Passing a role](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_passrole.html) and [PASS_ROLE_WITH_STAR_IN_RESOURCE](https://docs.aws.amazon.com/IAM/latest/UserGuide/access-analyzer-reference-policy-checks.html) |
| `iam.negative` high | Allow with a complement selector requires review. Bounds depend on applicable actions and resources. | [NotAction](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_elements_notaction.html) and [NotResource](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_elements_notresource.html) |
| `iam.restricted` high | `blocked` contains exact actions or patterns such as `organizations:*`. Match a declared token against a blocked glob or the reverse. No general intersection of two partial globs or expansion against a live action catalog. | [Organization-defined examples](../policies/aws/iam/policy-gate.yaml) |
| `iam.trust` high | Wildcard Principal or AWS principal in an Allow trust statement, with no condition or only a wildcard PrincipalArn Like test. Other condition shapes follow the classification below. | [Principal](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_elements_principal.html) and [condition operators](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_elements_condition_operators.html) |

A fixed `StringEquals` on `aws:PrincipalOrgID` or `ArnEquals` / `StringEquals` with fixed supported `aws:PrincipalArn` values provides evidence of a restriction for this narrow trust rule. Every value in the chosen clause must match the supported form. The rule does not verify which organization or account owns that value. A different condition, including IfExists, stays indeterminate for a broad principal. A positive result only describes the syntax observed. Permission rules record condition presence and still flag the selected scope. They do not claim a condition is ineffective.

One observation per rule, resource attribute and statement keeps results deterministic. Evidence contains a zero-based statement index, document type and, as applicable, a representative normalized action or blocked pattern and condition class. It omits SID values, principals, resource ARNs, raw condition values and documents. A wildcard can match several rules. Count findings separately from distinct statements.

## Comparison and limits

* [IAM Access Analyzer policy validation](https://docs.aws.amazon.com/IAM/latest/UserGuide/access-analyzer-checks-validating-policies.html) evaluates AWS grammar and best practices with a much broader [check reference](https://docs.aws.amazon.com/IAM/latest/UserGuide/access-analyzer-reference-policy-checks.html). Keep AWS validation and custom policy checks where available. Gate adds plan-specific unknowns, organization choices, pack provenance and a reusable review contract before apply.
* [Parliament](https://github.com/duo-labs/parliament) focuses on static IAM linting. [Cloudsplaining](https://github.com/salesforce/cloudsplaining) prioritizes least-privilege review. They are complementary technical references. This implementation neither embeds their code nor assumes their findings are equivalent.
* [AWS evaluation logic](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html) considers applicable identity and resource policies, explicit denies, permissions boundaries and organization controls. A rendered statement alone cannot establish effective permissions. The pack performs no principal graph analysis, exhaustive privilege escalation detection, certification or live compliance assessment.

Use [the synthetic plan](../examples/packs/review.plan.json) to exercise multiple document types and an unresolved attachment. The [tests](../internal/gate/packs_test.go) also cover malformed and partially known documents, masked nested values, resource policies, Deny and condition cases.
