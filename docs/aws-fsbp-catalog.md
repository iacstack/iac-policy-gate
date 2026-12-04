# AWS FSBP Terraform plan pack

This is the set of selectable controls shipped by IaC Policy Gate for Terraform and OpenTofu plans. It maps to [AWS Security Hub FSBP v1.0.0](https://docs.aws.amazon.com/securityhub/latest/userguide/fsbp-standard.html#fsbp-controls) and uses the [AWS control severities](https://docs.aws.amazon.com/securityhub/latest/userguide/securityhub-controls-reference.html). IDs open the official control reference. This is not a claim of live Security Hub coverage.

**22 checks:** 5 Critical and 17 High. 4 checks report partial plan evidence. Missing inputs do not count as a pass.

The [machine-readable catalog](../catalog/aws-fsbp-v1.0.0.json) and [profile configuration](../policy-gate.aws-fsbp.yaml) use the same control IDs.

## EC2

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [EC2.2](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-2) | high | Planned setting |
| [EC2.8](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-8) | high | Planned setting |
| [EC2.9](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-9) | high | Partial |
| [EC2.18](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-18) | high | Partial |
| [EC2.19](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-19) | critical | Partial |
| [EC2.23](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-23) | high | Planned setting |
| [EC2.25](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-25) | high | Planned setting |
| [EC2.182](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-182) | high | Planned setting |

## ECS

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [ECS.2](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-2) | high | Planned setting |
| [ECS.3](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-3) | high | Planned setting |
| [ECS.4](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-4) | high | Planned setting |
| [ECS.5](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-5) | high | Planned setting |
| [ECS.8](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-8) | high | Planned setting |
| [ECS.9](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-9) | high | Planned setting |

## EKS

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [EKS.1](https://docs.aws.amazon.com/securityhub/latest/userguide/eks-controls.html#eks-1) | high | Planned setting |

## Lambda

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [Lambda.1](https://docs.aws.amazon.com/securityhub/latest/userguide/lambda-controls.html#lambda-1) | critical | Partial |

## RDS

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [RDS.2](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-2) | critical | Planned setting |
| [RDS.13](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-13) | high | Planned setting |

## Redshift

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [Redshift.1](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-1) | critical | Planned setting |

## S3

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [S3.8](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-8) | high | Planned setting |
| [S3.19](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-19) | critical | Planned setting |
| [S3.24](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-24) | high | Planned setting |
