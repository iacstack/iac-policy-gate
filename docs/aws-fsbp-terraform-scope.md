# AWS FSBP: Terraform pack scope

Include controls that evaluate resources or settings people provision with Terraform and for which Terraform/OpenTofu plan JSON can supply useful pre-apply evidence. A setting that happens to apply account-wide is not automatically excluded: for example, Terraform can declare the EBS snapshot public-access block evaluated by EC2.182. Planned versions, declared associations, and policies stay under consideration where their evidence can be interpreted without auditing live AWS.

Exclude checks of root identity, historical activity, and runtime health or successful operation. The following **15 reviewed exclusions** remain in the full inventory for traceability but are not selected by any profile. Unreviewed controls are marked separately; they are not silently included or reported as passing.

| AWS ID | Why it is outside the Terraform pack |
| --- | --- |
| [ACM.1](https://docs.aws.amazon.com/securityhub/latest/userguide/acm-controls.html#acm-1) | Checks the expiry and renewal window of issued or imported ACM certificates in AWS. |
| [EC2.4](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-4) | Requires the duration of a stopped instance state in AWS. |
| [EC2.16](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-16) | Requires determining whether a deployed network ACL is in use in the VPC. |
| [EC2.20](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-20) | Checks live VPN tunnel health, not the declared VPN configuration. |
| [IAM.3](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-3) | Uses the age of existing IAM access keys; a new plan does not establish rotation history. |
| [IAM.4](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-4) | Checks whether AWS account root has access keys; the root identity is not a Terraform-provisioned workload. |
| [IAM.5](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-5) | Checks whether a real IAM user who can sign in has completed MFA enrollment. |
| [IAM.6](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-6) | Checks the real MFA device on the AWS root identity, not an IaC configuration. |
| [IAM.8](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-8) | Uses observed usage history of deployed IAM credentials. |
| [SecretsManager.2](https://docs.aws.amazon.com/securityhub/latest/userguide/secretsmanager-controls.html#secretsmanager-2) | Checks whether a scheduled rotation actually succeeded. |
| [SecretsManager.3](https://docs.aws.amazon.com/securityhub/latest/userguide/secretsmanager-controls.html#secretsmanager-3) | Uses observed access history to identify unused secrets. |
| [SecretsManager.4](https://docs.aws.amazon.com/securityhub/latest/userguide/secretsmanager-controls.html#secretsmanager-4) | Uses the timestamp of an actual secret rotation rather than its Terraform schedule. |
| [SSM.1](https://docs.aws.amazon.com/securityhub/latest/userguide/ssm-controls.html#ssm-1) | Requires the instance to actually register as a managed Systems Manager node. |
| [SSM.2](https://docs.aws.amazon.com/securityhub/latest/userguide/ssm-controls.html#ssm-2) | Checks the deployed instance's observed patch compliance. |
| [SSM.3](https://docs.aws.amazon.com/securityhub/latest/userguide/ssm-controls.html#ssm-3) | Checks the reported result of Systems Manager association execution. |

Examples of similar checks with different outcomes: validating a configured secret rotation schedule is not the same as validating a successful recorded rotation; checking a declared VPN configuration is not the same as checking whether a deployed tunnel is up. AWS Security Hub CSPM is still the right place for these operational checks.

The optional runtime prototype is not a dependency and will not be integrated into this pack.
