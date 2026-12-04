# AWS FSBP control behavior on a plan

Run these checks before applying a Terraform or OpenTofu plan. The evaluation looks at resources and settings represented in that plan. A planned setting is not proof of live AWS compliance.

| AWS ID | Scope in the plan |
| --- | --- |
| [EC2.2](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-2) | Plan evidence depends on finding the default group and all applicable ingress and egress definitions. |
| [EC2.8](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-8) | Check the planned metadata settings; inherited or unknown inputs need special handling. |
| [EC2.9](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-9) | Effective addresses can depend on network interfaces, Elastic IP associations and subnet defaults. |
| [EC2.18](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-18) | Match AWS defaults separately from organization-specific exceptions; account for all Terraform rule resource forms. |
| [EC2.19](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-19) | Evaluate both IP families, port ranges, and all-protocol rules when the plan supplies them. |
| [EC2.23](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-23) | Check the planned option on the transit gateway. |
| [EC2.25](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-25) | Check the planned network-interface configuration, not a deployed instance address. |
| [EC2.182](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-182) | Check the explicit account/Region setting only when the plan manages it. |
| [ECS.2](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-2) | Checks explicitly planned public-IP assignment for an ECS service. |
| [ECS.3](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-3) | Checks whether a task definition shares the host PID namespace. |
| [ECS.4](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-4) | Checks privileged mode in each container definition. |
| [ECS.5](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-5) | Checks read-only root filesystem settings in container definitions. |
| [ECS.8](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-8) | Checks for AWS-designated credential variable names in inline container environments without printing values. |
| [ECS.9](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-9) | Checks the container logging configuration. |
| [EKS.1](https://docs.aws.amazon.com/securityhub/latest/userguide/eks-controls.html#eks-1) | Check the planned endpoint mode. A public endpoint remains public even if its CIDR allowlist is narrow. |
| [Lambda.1](https://docs.aws.amazon.com/securityhub/latest/userguide/lambda-controls.html#lambda-1) | Full evaluation needs the effective resource policy and conditions; one permission only provides partial evidence. |
| [RDS.2](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-2) | Checks the planned public accessibility setting of the DB instance. |
| [RDS.13](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-13) | Checks the automatic minor version upgrade setting. |
| [Redshift.1](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-1) | Checks the planned public accessibility setting of the cluster. |
| [S3.8](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-8) | Report evidence of the explicitly planned bucket-level settings; account-level state is outside the plan. |
| [S3.19](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-19) | Check explicit access point settings; do not treat unknown values as enabled. |
| [S3.24](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-24) | Check the access point block, without inferring live bucket policy effectiveness. |

See [the shipped control catalog](aws-fsbp-catalog.md) for coverage and severity, and [community references](aws-fsbp-sources.md) for implementation background.
