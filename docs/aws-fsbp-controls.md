# AWS FSBP High and Critical control inventory

Reference: [AWS Foundational Security Best Practices v1.0.0](https://docs.aws.amazon.com/securityhub/latest/userguide/fsbp-standard.html) in AWS Security Hub CSPM. Inventory reviewed 2026-12-04 against the [Security Hub control reference](https://docs.aws.amazon.com/securityhub/latest/userguide/securityhub-controls-reference.html). This is not the CIS benchmark or an assertion of compliance. Follow each ID for the official title, control definition and remediation. The short summaries below describe what to evaluate, not an assertion that a particular plan exposes a live resource.

| AWS ID | Severity | Focus | Evidence considerations |
| --- | --- | --- | --- |
| [EC2.1](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-1) | Critical | Public restore permission on EBS snapshots | Needs the effective snapshot restore permissions or sufficient complete snapshot-permission configuration. |
| [EC2.2](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-2) | High | Traffic rules on default VPC security groups | Plan evidence depends on finding the default group and all applicable ingress and egress definitions. |
| [EC2.8](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-8) | High | IMDSv2 on EC2 instances | Check the planned metadata settings; inherited or unknown inputs need special handling. |
| [EC2.9](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-9) | High | Public IPv4 on EC2 instances | Effective addresses can depend on network interfaces, Elastic IP associations and subnet defaults. |
| [EC2.18](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-18) | High | Authorized ports for unrestricted security-group ingress | Match AWS defaults separately from organization-specific exceptions; account for all Terraform rule resource forms. |
| [EC2.19](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-19) | Critical | Unrestricted ingress to high-risk ports | Evaluate both IP families, port ranges, and all-protocol rules when the plan supplies them. |
| [EC2.23](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-23) | High | Automatic acceptance of Transit Gateway VPC attachments | Check the planned option on the transit gateway. |
| [EC2.25](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-25) | High | Public IP settings in EC2 launch templates | Check the planned network-interface configuration, not a deployed instance address. |
| [EC2.182](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-182) | High | Blocking public access to EBS snapshots | Check the explicit account/Region setting only when the plan manages it. |
| [S3.2](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-2) | Critical | Public read access on general-purpose buckets | Live exposure depends on the effective policy, ACL and public-access settings; cannot be inferred from one flag. |
| [S3.3](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-3) | Critical | Public write access on general-purpose buckets | Live exposure depends on the effective policy, ACL and public-access settings; cannot be inferred from one flag. |
| [S3.6](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-6) | High | Restrictions on cross-account bucket access | Needs effective policy interpretation and account or organization context. |
| [S3.8](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-8) | High | Public access block on general-purpose buckets | Report evidence of the explicitly planned bucket-level settings; account-level state is outside the plan. |
| [S3.19](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-19) | Critical | Public access block on S3 access points | Check explicit access point settings; do not treat unknown values as enabled. |
| [S3.24](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-24) | High | Public access block on S3 Multi-Region Access Points | Check the access point block, without inferring live bucket policy effectiveness. |
| [Lambda.1](https://docs.aws.amazon.com/securityhub/latest/userguide/lambda-controls.html#lambda-1) | Critical | Public access to Lambda functions | Full evaluation needs the effective resource policy and conditions; one permission only provides partial evidence. |
| [EKS.1](https://docs.aws.amazon.com/securityhub/latest/userguide/eks-controls.html#eks-1) | High | Public access to the EKS API endpoint | Check the planned endpoint mode. A public endpoint remains public even if its CIDR allowlist is narrow. |
| [EKS.2](https://docs.aws.amazon.com/securityhub/latest/userguide/eks-controls.html#eks-2) | High | Supported version for the EKS cluster | Requires an up-to-date supported-version matrix and a known planned version. |
| [EKS.9](https://docs.aws.amazon.com/securityhub/latest/userguide/eks-controls.html#eks-9) | High | Supported versions for EKS node groups | Requires an up-to-date supported-version matrix and resolved node-group versions. |

There are no **High** or **Critical** FSBP controls for DynamoDB or API Gateway in this inventory. NAT and Internet gateways do not get separate rules merely to fill a service row: `EC2.39` and `EC2.40` are Low under the Resource Tagging Standard, and the FSBP VPC Block Public Access control `EC2.172` is Medium. Some High security-group controls in the combined reference belong to other standards and are intentionally not included.

When published, the executable pack config is the authority for selectable rules. Entries that cannot be evaluated reliably are tracked here, not silently converted into passing checks.

[Community references and reuse decisions](aws-fsbp-sources.md).
