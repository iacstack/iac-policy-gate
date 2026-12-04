# Full AWS FSBP control inventory

Inventory of the [AWS Security Hub FSBP v1.0.0 standard](https://docs.aws.amazon.com/securityhub/latest/userguide/fsbp-standard.html#fsbp-controls), verified on 2026-12-04. [Official severity source](https://docs.aws.amazon.com/securityhub/latest/userguide/securityhub-controls-reference.html). Click each control for its canonical title, criteria and remediation. The same inventory is available as [JSON](../catalog/aws-fsbp-v1.0.0.json).

**368 controls:** 27 Critical, 65 High, 241 Medium and 35 Low.

This inventory is not an executable profile. The companion [pack](../policy-gate.aws-fsbp.yaml) contains **13 executable plan checks**: 9 check declared settings and 4 have partial support. Six initial controls need more evidence, 15 are outside Terraform scope, and 334 await plan-feasibility review or implementation. None of those 355 are counted as passing. See the [scope and exclusions](aws-fsbp-terraform-scope.md). See the [initial coverage and limitations](aws-fsbp-controls.md) for details.

Coverage is maintained by the IaC Policy Gate project, independently of AWS severity:

- **Plan check:** checks a declared planned setting; does not assert live compliance.
- **Partial:** uses the plan to find certain issues; incomplete evidence remains indeterminate.
- **Needs additional evidence:** reviewed, but not evaluable reliably from the current input alone.
- **Outside Terraform scope:** checks actual operational outcomes or root identity, not provisionable plan settings.
- **Not implemented:** catalog record only; plan feasibility still to be reviewed.

To add a control, establish which plan fields and resource types are evidence, report unknowns separately from passes, and include passing, failing, and indeterminate fixtures. Prioritize plan-verifiable Critical and High controls (92 across the standard), then Medium and Low. This pack does not ingest or collect live AWS evidence. A Terraform-managed account setting can still be in scope when the plan provides the necessary evidence; operational runtime guarantees are not.

## Account

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Account.1](https://docs.aws.amazon.com/securityhub/latest/userguide/account-controls.html#account-1) | medium | Not implemented |

## ACM

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [ACM.1](https://docs.aws.amazon.com/securityhub/latest/userguide/acm-controls.html#acm-1) | medium | Outside Terraform scope |
| [ACM.2](https://docs.aws.amazon.com/securityhub/latest/userguide/acm-controls.html#acm-2) | high | Not implemented |

## APIGateway

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [APIGateway.1](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-1) | medium | Not implemented |
| [APIGateway.2](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-2) | medium | Not implemented |
| [APIGateway.3](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-3) | low | Not implemented |
| [APIGateway.4](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-4) | medium | Not implemented |
| [APIGateway.5](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-5) | medium | Not implemented |
| [APIGateway.8](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-8) | medium | Not implemented |
| [APIGateway.9](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-9) | medium | Not implemented |
| [APIGateway.10](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-10) | medium | Not implemented |
| [APIGateway.11](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-11) | medium | Not implemented |

## AppSync

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [AppSync.2](https://docs.aws.amazon.com/securityhub/latest/userguide/appsync-controls.html#appsync-2) | medium | Not implemented |
| [AppSync.5](https://docs.aws.amazon.com/securityhub/latest/userguide/appsync-controls.html#appsync-5) | high | Not implemented |

## Athena

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Athena.4](https://docs.aws.amazon.com/securityhub/latest/userguide/athena-controls.html#athena-4) | medium | Not implemented |

## AutoScaling

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [AutoScaling.1](https://docs.aws.amazon.com/securityhub/latest/userguide/autoscaling-controls.html#autoscaling-1) | low | Not implemented |
| [AutoScaling.2](https://docs.aws.amazon.com/securityhub/latest/userguide/autoscaling-controls.html#autoscaling-2) | medium | Not implemented |
| [AutoScaling.3](https://docs.aws.amazon.com/securityhub/latest/userguide/autoscaling-controls.html#autoscaling-3) | high | Not implemented |
| [AutoScaling.6](https://docs.aws.amazon.com/securityhub/latest/userguide/autoscaling-controls.html#autoscaling-6) | medium | Not implemented |
| [AutoScaling.9](https://docs.aws.amazon.com/securityhub/latest/userguide/autoscaling-controls.html#autoscaling-9) | medium | Not implemented |

## Autoscaling

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Autoscaling.5](https://docs.aws.amazon.com/securityhub/latest/userguide/autoscaling-controls.html#autoscaling-5) | high | Not implemented |

## Backup

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Backup.1](https://docs.aws.amazon.com/securityhub/latest/userguide/backup-controls.html#backup-1) | medium | Not implemented |

## BedrockAgentCore

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [BedrockAgentCore.1](https://docs.aws.amazon.com/securityhub/latest/userguide/bedrockagentcore-controls.html#bedrockagentcore-1) | high | Not implemented |
| [BedrockAgentCore.2](https://docs.aws.amazon.com/securityhub/latest/userguide/bedrockagentcore-controls.html#bedrockagentcore-2) | high | Not implemented |
| [BedrockAgentCore.5](https://docs.aws.amazon.com/securityhub/latest/userguide/bedrockagentcore-controls.html#bedrockagentcore-5) | high | Not implemented |
| [BedrockAgentCore.6](https://docs.aws.amazon.com/securityhub/latest/userguide/bedrockagentcore-controls.html#bedrockagentcore-6) | medium | Not implemented |
| [BedrockAgentCore.7](https://docs.aws.amazon.com/securityhub/latest/userguide/bedrockagentcore-controls.html#bedrockagentcore-7) | high | Not implemented |

## CloudFormation

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [CloudFormation.3](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudformation-controls.html#cloudformation-3) | medium | Not implemented |
| [CloudFormation.4](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudformation-controls.html#cloudformation-4) | medium | Not implemented |

## CloudFront

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [CloudFront.1](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-1) | high | Not implemented |
| [CloudFront.3](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-3) | medium | Not implemented |
| [CloudFront.4](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-4) | low | Not implemented |
| [CloudFront.5](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-5) | medium | Not implemented |
| [CloudFront.6](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-6) | medium | Not implemented |
| [CloudFront.7](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-7) | low | Not implemented |
| [CloudFront.8](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-8) | low | Not implemented |
| [CloudFront.9](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-9) | medium | Not implemented |
| [CloudFront.10](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-10) | medium | Not implemented |
| [CloudFront.12](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-12) | high | Not implemented |
| [CloudFront.13](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-13) | medium | Not implemented |
| [CloudFront.15](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-15) | medium | Not implemented |
| [CloudFront.16](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-16) | medium | Not implemented |
| [CloudFront.17](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-17) | medium | Not implemented |

## CloudTrail

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [CloudTrail.1](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudtrail-controls.html#cloudtrail-1) | high | Not implemented |
| [CloudTrail.2](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudtrail-controls.html#cloudtrail-2) | medium | Not implemented |
| [CloudTrail.4](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudtrail-controls.html#cloudtrail-4) | low | Not implemented |
| [CloudTrail.5](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudtrail-controls.html#cloudtrail-5) | medium | Not implemented |

## CodeBuild

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [CodeBuild.1](https://docs.aws.amazon.com/securityhub/latest/userguide/codebuild-controls.html#codebuild-1) | critical | Not implemented |
| [CodeBuild.2](https://docs.aws.amazon.com/securityhub/latest/userguide/codebuild-controls.html#codebuild-2) | critical | Not implemented |
| [CodeBuild.3](https://docs.aws.amazon.com/securityhub/latest/userguide/codebuild-controls.html#codebuild-3) | low | Not implemented |
| [CodeBuild.4](https://docs.aws.amazon.com/securityhub/latest/userguide/codebuild-controls.html#codebuild-4) | medium | Not implemented |
| [CodeBuild.7](https://docs.aws.amazon.com/securityhub/latest/userguide/codebuild-controls.html#codebuild-7) | medium | Not implemented |

## Cognito

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Cognito.2](https://docs.aws.amazon.com/securityhub/latest/userguide/cognito-controls.html#cognito-2) | medium | Not implemented |
| [Cognito.3](https://docs.aws.amazon.com/securityhub/latest/userguide/cognito-controls.html#cognito-3) | medium | Not implemented |
| [Cognito.4](https://docs.aws.amazon.com/securityhub/latest/userguide/cognito-controls.html#cognito-4) | medium | Not implemented |
| [Cognito.5](https://docs.aws.amazon.com/securityhub/latest/userguide/cognito-controls.html#cognito-5) | medium | Not implemented |
| [Cognito.6](https://docs.aws.amazon.com/securityhub/latest/userguide/cognito-controls.html#cognito-6) | medium | Not implemented |

## Config

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Config.1](https://docs.aws.amazon.com/securityhub/latest/userguide/config-controls.html#config-1) | critical | Not implemented |

## Connect

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Connect.2](https://docs.aws.amazon.com/securityhub/latest/userguide/connect-controls.html#connect-2) | medium | Not implemented |

## DataFirehose

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [DataFirehose.1](https://docs.aws.amazon.com/securityhub/latest/userguide/datafirehose-controls.html#datafirehose-1) | medium | Not implemented |

## DataSync

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [DataSync.1](https://docs.aws.amazon.com/securityhub/latest/userguide/datasync-controls.html#datasync-1) | medium | Not implemented |

## DMS

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [DMS.1](https://docs.aws.amazon.com/securityhub/latest/userguide/dms-controls.html#dms-1) | critical | Not implemented |
| [DMS.6](https://docs.aws.amazon.com/securityhub/latest/userguide/dms-controls.html#dms-6) | medium | Not implemented |
| [DMS.7](https://docs.aws.amazon.com/securityhub/latest/userguide/dms-controls.html#dms-7) | medium | Not implemented |
| [DMS.8](https://docs.aws.amazon.com/securityhub/latest/userguide/dms-controls.html#dms-8) | medium | Not implemented |
| [DMS.9](https://docs.aws.amazon.com/securityhub/latest/userguide/dms-controls.html#dms-9) | medium | Not implemented |
| [DMS.10](https://docs.aws.amazon.com/securityhub/latest/userguide/dms-controls.html#dms-10) | medium | Not implemented |
| [DMS.11](https://docs.aws.amazon.com/securityhub/latest/userguide/dms-controls.html#dms-11) | medium | Not implemented |
| [DMS.12](https://docs.aws.amazon.com/securityhub/latest/userguide/dms-controls.html#dms-12) | medium | Not implemented |
| [DMS.13](https://docs.aws.amazon.com/securityhub/latest/userguide/dms-controls.html#dms-13) | medium | Not implemented |

## DocumentDB

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [DocumentDB.1](https://docs.aws.amazon.com/securityhub/latest/userguide/documentdb-controls.html#documentdb-1) | medium | Not implemented |
| [DocumentDB.2](https://docs.aws.amazon.com/securityhub/latest/userguide/documentdb-controls.html#documentdb-2) | medium | Not implemented |
| [DocumentDB.3](https://docs.aws.amazon.com/securityhub/latest/userguide/documentdb-controls.html#documentdb-3) | critical | Not implemented |
| [DocumentDB.4](https://docs.aws.amazon.com/securityhub/latest/userguide/documentdb-controls.html#documentdb-4) | medium | Not implemented |
| [DocumentDB.5](https://docs.aws.amazon.com/securityhub/latest/userguide/documentdb-controls.html#documentdb-5) | medium | Not implemented |
| [DocumentDB.6](https://docs.aws.amazon.com/securityhub/latest/userguide/documentdb-controls.html#documentdb-6) | medium | Not implemented |

## DynamoDB

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [DynamoDB.1](https://docs.aws.amazon.com/securityhub/latest/userguide/dynamodb-controls.html#dynamodb-1) | medium | Not implemented |
| [DynamoDB.2](https://docs.aws.amazon.com/securityhub/latest/userguide/dynamodb-controls.html#dynamodb-2) | medium | Not implemented |
| [DynamoDB.3](https://docs.aws.amazon.com/securityhub/latest/userguide/dynamodb-controls.html#dynamodb-3) | medium | Not implemented |
| [DynamoDB.6](https://docs.aws.amazon.com/securityhub/latest/userguide/dynamodb-controls.html#dynamodb-6) | medium | Not implemented |
| [DynamoDB.7](https://docs.aws.amazon.com/securityhub/latest/userguide/dynamodb-controls.html#dynamodb-7) | medium | Not implemented |

## EC2

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [EC2.1](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-1) | critical | Needs additional evidence |
| [EC2.2](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-2) | high | Plan check |
| [EC2.3](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-3) | medium | Not implemented |
| [EC2.4](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-4) | medium | Outside Terraform scope |
| [EC2.6](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-6) | medium | Not implemented |
| [EC2.7](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-7) | medium | Not implemented |
| [EC2.8](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-8) | high | Plan check |
| [EC2.9](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-9) | high | Partial |
| [EC2.10](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-10) | medium | Not implemented |
| [EC2.15](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-15) | medium | Not implemented |
| [EC2.16](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-16) | low | Outside Terraform scope |
| [EC2.17](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-17) | low | Not implemented |
| [EC2.18](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-18) | high | Partial |
| [EC2.19](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-19) | critical | Partial |
| [EC2.20](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-20) | medium | Outside Terraform scope |
| [EC2.21](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-21) | medium | Not implemented |
| [EC2.23](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-23) | high | Plan check |
| [EC2.24](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-24) | medium | Not implemented |
| [EC2.25](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-25) | high | Plan check |
| [EC2.51](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-51) | low | Not implemented |
| [EC2.55](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-55) | medium | Not implemented |
| [EC2.56](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-56) | medium | Not implemented |
| [EC2.57](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-57) | medium | Not implemented |
| [EC2.58](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-58) | medium | Not implemented |
| [EC2.60](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-60) | medium | Not implemented |
| [EC2.170](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-170) | low | Not implemented |
| [EC2.171](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-171) | medium | Not implemented |
| [EC2.172](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-172) | medium | Not implemented |
| [EC2.173](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-173) | medium | Not implemented |
| [EC2.180](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-180) | medium | Not implemented |
| [EC2.181](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-181) | medium | Not implemented |
| [EC2.182](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-182) | high | Plan check |
| [EC2.183](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-183) | medium | Not implemented |

## ECR

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [ECR.1](https://docs.aws.amazon.com/securityhub/latest/userguide/ecr-controls.html#ecr-1) | high | Not implemented |
| [ECR.2](https://docs.aws.amazon.com/securityhub/latest/userguide/ecr-controls.html#ecr-2) | medium | Not implemented |
| [ECR.3](https://docs.aws.amazon.com/securityhub/latest/userguide/ecr-controls.html#ecr-3) | medium | Not implemented |

## ECS

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [ECS.2](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-2) | high | Not implemented |
| [ECS.3](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-3) | high | Not implemented |
| [ECS.4](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-4) | high | Not implemented |
| [ECS.5](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-5) | high | Not implemented |
| [ECS.8](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-8) | high | Not implemented |
| [ECS.9](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-9) | high | Not implemented |
| [ECS.10](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-10) | medium | Not implemented |
| [ECS.12](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-12) | medium | Not implemented |
| [ECS.16](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-16) | high | Not implemented |
| [ECS.18](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-18) | medium | Not implemented |
| [ECS.19](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-19) | medium | Not implemented |
| [ECS.20](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-20) | medium | Not implemented |
| [ECS.21](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-21) | medium | Not implemented |

## EFS

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [EFS.1](https://docs.aws.amazon.com/securityhub/latest/userguide/efs-controls.html#efs-1) | medium | Not implemented |
| [EFS.2](https://docs.aws.amazon.com/securityhub/latest/userguide/efs-controls.html#efs-2) | medium | Not implemented |
| [EFS.3](https://docs.aws.amazon.com/securityhub/latest/userguide/efs-controls.html#efs-3) | medium | Not implemented |
| [EFS.4](https://docs.aws.amazon.com/securityhub/latest/userguide/efs-controls.html#efs-4) | medium | Not implemented |
| [EFS.7](https://docs.aws.amazon.com/securityhub/latest/userguide/efs-controls.html#efs-7) | medium | Not implemented |
| [EFS.8](https://docs.aws.amazon.com/securityhub/latest/userguide/efs-controls.html#efs-8) | medium | Not implemented |

## EKS

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [EKS.1](https://docs.aws.amazon.com/securityhub/latest/userguide/eks-controls.html#eks-1) | high | Plan check |
| [EKS.2](https://docs.aws.amazon.com/securityhub/latest/userguide/eks-controls.html#eks-2) | high | Needs additional evidence |
| [EKS.8](https://docs.aws.amazon.com/securityhub/latest/userguide/eks-controls.html#eks-8) | medium | Not implemented |
| [EKS.9](https://docs.aws.amazon.com/securityhub/latest/userguide/eks-controls.html#eks-9) | high | Needs additional evidence |

## ElastiCache

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [ElastiCache.1](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticache-controls.html#elasticache-1) | high | Not implemented |
| [ElastiCache.2](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticache-controls.html#elasticache-2) | high | Not implemented |
| [ElastiCache.3](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticache-controls.html#elasticache-3) | medium | Not implemented |
| [ElastiCache.4](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticache-controls.html#elasticache-4) | medium | Not implemented |
| [ElastiCache.5](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticache-controls.html#elasticache-5) | medium | Not implemented |
| [ElastiCache.6](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticache-controls.html#elasticache-6) | medium | Not implemented |
| [ElastiCache.7](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticache-controls.html#elasticache-7) | high | Not implemented |

## ElasticBeanstalk

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [ElasticBeanstalk.1](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticbeanstalk-controls.html#elasticbeanstalk-1) | low | Not implemented |
| [ElasticBeanstalk.2](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticbeanstalk-controls.html#elasticbeanstalk-2) | high | Not implemented |
| [ElasticBeanstalk.3](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticbeanstalk-controls.html#elasticbeanstalk-3) | high | Not implemented |

## ELB

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [ELB.1](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-1) | medium | Not implemented |
| [ELB.2](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-2) | medium | Not implemented |
| [ELB.3](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-3) | medium | Not implemented |
| [ELB.4](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-4) | medium | Not implemented |
| [ELB.5](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-5) | medium | Not implemented |
| [ELB.6](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-6) | medium | Not implemented |
| [ELB.7](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-7) | low | Not implemented |
| [ELB.8](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-8) | medium | Not implemented |
| [ELB.9](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-9) | medium | Not implemented |
| [ELB.10](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-10) | medium | Not implemented |
| [ELB.12](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-12) | medium | Not implemented |
| [ELB.13](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-13) | medium | Not implemented |
| [ELB.14](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-14) | medium | Not implemented |
| [ELB.17](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-17) | medium | Not implemented |
| [ELB.18](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-18) | medium | Not implemented |
| [ELB.21](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-21) | medium | Not implemented |
| [ELB.22](https://docs.aws.amazon.com/securityhub/latest/userguide/elb-controls.html#elb-22) | medium | Not implemented |

## EMR

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [EMR.1](https://docs.aws.amazon.com/securityhub/latest/userguide/emr-controls.html#emr-1) | high | Not implemented |
| [EMR.2](https://docs.aws.amazon.com/securityhub/latest/userguide/emr-controls.html#emr-2) | critical | Not implemented |
| [EMR.3](https://docs.aws.amazon.com/securityhub/latest/userguide/emr-controls.html#emr-3) | medium | Not implemented |
| [EMR.4](https://docs.aws.amazon.com/securityhub/latest/userguide/emr-controls.html#emr-4) | medium | Not implemented |

## ES

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [ES.1](https://docs.aws.amazon.com/securityhub/latest/userguide/es-controls.html#es-1) | medium | Not implemented |
| [ES.2](https://docs.aws.amazon.com/securityhub/latest/userguide/es-controls.html#es-2) | critical | Not implemented |
| [ES.3](https://docs.aws.amazon.com/securityhub/latest/userguide/es-controls.html#es-3) | medium | Not implemented |
| [ES.4](https://docs.aws.amazon.com/securityhub/latest/userguide/es-controls.html#es-4) | medium | Not implemented |
| [ES.5](https://docs.aws.amazon.com/securityhub/latest/userguide/es-controls.html#es-5) | medium | Not implemented |
| [ES.6](https://docs.aws.amazon.com/securityhub/latest/userguide/es-controls.html#es-6) | medium | Not implemented |
| [ES.7](https://docs.aws.amazon.com/securityhub/latest/userguide/es-controls.html#es-7) | medium | Not implemented |
| [ES.8](https://docs.aws.amazon.com/securityhub/latest/userguide/es-controls.html#es-8) | medium | Not implemented |

## EventBridge

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [EventBridge.3](https://docs.aws.amazon.com/securityhub/latest/userguide/eventbridge-controls.html#eventbridge-3) | low | Not implemented |

## FSx

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [FSx.1](https://docs.aws.amazon.com/securityhub/latest/userguide/fsx-controls.html#fsx-1) | low | Not implemented |
| [FSx.2](https://docs.aws.amazon.com/securityhub/latest/userguide/fsx-controls.html#fsx-2) | low | Not implemented |
| [FSx.3](https://docs.aws.amazon.com/securityhub/latest/userguide/fsx-controls.html#fsx-3) | medium | Not implemented |
| [FSx.4](https://docs.aws.amazon.com/securityhub/latest/userguide/fsx-controls.html#fsx-4) | medium | Not implemented |
| [FSx.5](https://docs.aws.amazon.com/securityhub/latest/userguide/fsx-controls.html#fsx-5) | medium | Not implemented |

## Glue

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Glue.3](https://docs.aws.amazon.com/securityhub/latest/userguide/glue-controls.html#glue-3) | medium | Not implemented |
| [Glue.4](https://docs.aws.amazon.com/securityhub/latest/userguide/glue-controls.html#glue-4) | medium | Not implemented |

## GuardDuty

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [GuardDuty.1](https://docs.aws.amazon.com/securityhub/latest/userguide/guardduty-controls.html#guardduty-1) | high | Not implemented |
| [GuardDuty.5](https://docs.aws.amazon.com/securityhub/latest/userguide/guardduty-controls.html#guardduty-5) | high | Not implemented |
| [GuardDuty.6](https://docs.aws.amazon.com/securityhub/latest/userguide/guardduty-controls.html#guardduty-6) | high | Not implemented |
| [GuardDuty.7](https://docs.aws.amazon.com/securityhub/latest/userguide/guardduty-controls.html#guardduty-7) | high | Not implemented |
| [GuardDuty.8](https://docs.aws.amazon.com/securityhub/latest/userguide/guardduty-controls.html#guardduty-8) | high | Not implemented |
| [GuardDuty.9](https://docs.aws.amazon.com/securityhub/latest/userguide/guardduty-controls.html#guardduty-9) | high | Not implemented |
| [GuardDuty.10](https://docs.aws.amazon.com/securityhub/latest/userguide/guardduty-controls.html#guardduty-10) | high | Not implemented |
| [GuardDuty.11](https://docs.aws.amazon.com/securityhub/latest/userguide/guardduty-controls.html#guardduty-11) | high | Not implemented |
| [GuardDuty.12](https://docs.aws.amazon.com/securityhub/latest/userguide/guardduty-controls.html#guardduty-12) | medium | Not implemented |
| [GuardDuty.13](https://docs.aws.amazon.com/securityhub/latest/userguide/guardduty-controls.html#guardduty-13) | medium | Not implemented |

## IAM

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [IAM.1](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-1) | high | Not implemented |
| [IAM.2](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-2) | low | Not implemented |
| [IAM.3](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-3) | medium | Outside Terraform scope |
| [IAM.4](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-4) | critical | Outside Terraform scope |
| [IAM.5](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-5) | medium | Outside Terraform scope |
| [IAM.6](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-6) | critical | Outside Terraform scope |
| [IAM.7](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-7) | medium | Not implemented |
| [IAM.8](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-8) | medium | Outside Terraform scope |
| [IAM.21](https://docs.aws.amazon.com/securityhub/latest/userguide/iam-controls.html#iam-21) | low | Not implemented |

## Inspector

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Inspector.1](https://docs.aws.amazon.com/securityhub/latest/userguide/inspector-controls.html#inspector-1) | high | Not implemented |
| [Inspector.2](https://docs.aws.amazon.com/securityhub/latest/userguide/inspector-controls.html#inspector-2) | high | Not implemented |
| [Inspector.3](https://docs.aws.amazon.com/securityhub/latest/userguide/inspector-controls.html#inspector-3) | high | Not implemented |
| [Inspector.4](https://docs.aws.amazon.com/securityhub/latest/userguide/inspector-controls.html#inspector-4) | high | Not implemented |

## Kinesis

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Kinesis.1](https://docs.aws.amazon.com/securityhub/latest/userguide/kinesis-controls.html#kinesis-1) | medium | Not implemented |
| [Kinesis.3](https://docs.aws.amazon.com/securityhub/latest/userguide/kinesis-controls.html#kinesis-3) | medium | Not implemented |

## KMS

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [KMS.1](https://docs.aws.amazon.com/securityhub/latest/userguide/kms-controls.html#kms-1) | medium | Not implemented |
| [KMS.2](https://docs.aws.amazon.com/securityhub/latest/userguide/kms-controls.html#kms-2) | medium | Not implemented |
| [KMS.3](https://docs.aws.amazon.com/securityhub/latest/userguide/kms-controls.html#kms-3) | critical | Not implemented |
| [KMS.5](https://docs.aws.amazon.com/securityhub/latest/userguide/kms-controls.html#kms-5) | critical | Not implemented |

## Lambda

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Lambda.1](https://docs.aws.amazon.com/securityhub/latest/userguide/lambda-controls.html#lambda-1) | critical | Partial |
| [Lambda.2](https://docs.aws.amazon.com/securityhub/latest/userguide/lambda-controls.html#lambda-2) | medium | Not implemented |
| [Lambda.5](https://docs.aws.amazon.com/securityhub/latest/userguide/lambda-controls.html#lambda-5) | medium | Not implemented |

## Macie

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Macie.1](https://docs.aws.amazon.com/securityhub/latest/userguide/macie-controls.html#macie-1) | medium | Not implemented |
| [Macie.2](https://docs.aws.amazon.com/securityhub/latest/userguide/macie-controls.html#macie-2) | high | Not implemented |

## MQ

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [MQ.2](https://docs.aws.amazon.com/securityhub/latest/userguide/mq-controls.html#mq-2) | medium | Not implemented |

## MSK

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [MSK.1](https://docs.aws.amazon.com/securityhub/latest/userguide/msk-controls.html#msk-1) | medium | Not implemented |
| [MSK.3](https://docs.aws.amazon.com/securityhub/latest/userguide/msk-controls.html#msk-3) | medium | Not implemented |
| [MSK.4](https://docs.aws.amazon.com/securityhub/latest/userguide/msk-controls.html#msk-4) | critical | Not implemented |
| [MSK.5](https://docs.aws.amazon.com/securityhub/latest/userguide/msk-controls.html#msk-5) | medium | Not implemented |
| [MSK.6](https://docs.aws.amazon.com/securityhub/latest/userguide/msk-controls.html#msk-6) | medium | Not implemented |

## Neptune

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Neptune.1](https://docs.aws.amazon.com/securityhub/latest/userguide/neptune-controls.html#neptune-1) | medium | Not implemented |
| [Neptune.2](https://docs.aws.amazon.com/securityhub/latest/userguide/neptune-controls.html#neptune-2) | medium | Not implemented |
| [Neptune.3](https://docs.aws.amazon.com/securityhub/latest/userguide/neptune-controls.html#neptune-3) | critical | Not implemented |
| [Neptune.4](https://docs.aws.amazon.com/securityhub/latest/userguide/neptune-controls.html#neptune-4) | low | Not implemented |
| [Neptune.5](https://docs.aws.amazon.com/securityhub/latest/userguide/neptune-controls.html#neptune-5) | medium | Not implemented |
| [Neptune.6](https://docs.aws.amazon.com/securityhub/latest/userguide/neptune-controls.html#neptune-6) | medium | Not implemented |
| [Neptune.7](https://docs.aws.amazon.com/securityhub/latest/userguide/neptune-controls.html#neptune-7) | medium | Not implemented |
| [Neptune.8](https://docs.aws.amazon.com/securityhub/latest/userguide/neptune-controls.html#neptune-8) | low | Not implemented |

## NetworkFirewall

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [NetworkFirewall.2](https://docs.aws.amazon.com/securityhub/latest/userguide/networkfirewall-controls.html#networkfirewall-2) | medium | Not implemented |
| [NetworkFirewall.3](https://docs.aws.amazon.com/securityhub/latest/userguide/networkfirewall-controls.html#networkfirewall-3) | medium | Not implemented |
| [NetworkFirewall.4](https://docs.aws.amazon.com/securityhub/latest/userguide/networkfirewall-controls.html#networkfirewall-4) | medium | Not implemented |
| [NetworkFirewall.5](https://docs.aws.amazon.com/securityhub/latest/userguide/networkfirewall-controls.html#networkfirewall-5) | medium | Not implemented |
| [NetworkFirewall.6](https://docs.aws.amazon.com/securityhub/latest/userguide/networkfirewall-controls.html#networkfirewall-6) | medium | Not implemented |
| [NetworkFirewall.9](https://docs.aws.amazon.com/securityhub/latest/userguide/networkfirewall-controls.html#networkfirewall-9) | medium | Not implemented |
| [NetworkFirewall.10](https://docs.aws.amazon.com/securityhub/latest/userguide/networkfirewall-controls.html#networkfirewall-10) | medium | Not implemented |

## Opensearch

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Opensearch.1](https://docs.aws.amazon.com/securityhub/latest/userguide/opensearch-controls.html#opensearch-1) | medium | Not implemented |
| [Opensearch.2](https://docs.aws.amazon.com/securityhub/latest/userguide/opensearch-controls.html#opensearch-2) | critical | Not implemented |
| [Opensearch.3](https://docs.aws.amazon.com/securityhub/latest/userguide/opensearch-controls.html#opensearch-3) | medium | Not implemented |
| [Opensearch.4](https://docs.aws.amazon.com/securityhub/latest/userguide/opensearch-controls.html#opensearch-4) | medium | Not implemented |
| [Opensearch.5](https://docs.aws.amazon.com/securityhub/latest/userguide/opensearch-controls.html#opensearch-5) | medium | Not implemented |
| [Opensearch.6](https://docs.aws.amazon.com/securityhub/latest/userguide/opensearch-controls.html#opensearch-6) | medium | Not implemented |
| [Opensearch.7](https://docs.aws.amazon.com/securityhub/latest/userguide/opensearch-controls.html#opensearch-7) | high | Not implemented |
| [Opensearch.8](https://docs.aws.amazon.com/securityhub/latest/userguide/opensearch-controls.html#opensearch-8) | medium | Not implemented |
| [Opensearch.10](https://docs.aws.amazon.com/securityhub/latest/userguide/opensearch-controls.html#opensearch-10) | medium | Not implemented |

## PCA

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [PCA.1](https://docs.aws.amazon.com/securityhub/latest/userguide/pca-controls.html#pca-1) | low | Not implemented |

## Route53

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Route53.2](https://docs.aws.amazon.com/securityhub/latest/userguide/route53-controls.html#route53-2) | medium | Not implemented |

## RDS

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [RDS.1](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-1) | critical | Not implemented |
| [RDS.2](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-2) | critical | Not implemented |
| [RDS.3](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-3) | medium | Not implemented |
| [RDS.4](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-4) | medium | Not implemented |
| [RDS.5](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-5) | medium | Not implemented |
| [RDS.6](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-6) | low | Not implemented |
| [RDS.7](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-7) | medium | Not implemented |
| [RDS.8](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-8) | low | Not implemented |
| [RDS.9](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-9) | medium | Not implemented |
| [RDS.10](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-10) | medium | Not implemented |
| [RDS.11](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-11) | medium | Not implemented |
| [RDS.12](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-12) | medium | Not implemented |
| [RDS.13](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-13) | high | Not implemented |
| [RDS.14](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-14) | medium | Not implemented |
| [RDS.15](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-15) | medium | Not implemented |
| [RDS.16](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-16) | low | Not implemented |
| [RDS.17](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-17) | low | Not implemented |
| [RDS.19](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-19) | low | Not implemented |
| [RDS.20](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-20) | low | Not implemented |
| [RDS.21](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-21) | low | Not implemented |
| [RDS.22](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-22) | low | Not implemented |
| [RDS.23](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-23) | low | Not implemented |
| [RDS.24](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-24) | medium | Not implemented |
| [RDS.25](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-25) | medium | Not implemented |
| [RDS.27](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-27) | medium | Not implemented |
| [RDS.34](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-34) | medium | Not implemented |
| [RDS.35](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-35) | medium | Not implemented |
| [RDS.36](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-36) | medium | Not implemented |
| [RDS.37](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-37) | medium | Not implemented |
| [RDS.40](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-40) | medium | Not implemented |
| [RDS.41](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-41) | medium | Not implemented |
| [RDS.42](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-42) | medium | Not implemented |
| [RDS.43](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-43) | medium | Not implemented |
| [RDS.44](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-44) | medium | Not implemented |
| [RDS.45](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-45) | medium | Not implemented |
| [RDS.46](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-46) | high | Not implemented |
| [RDS.47](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-47) | low | Not implemented |
| [RDS.48](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-48) | low | Not implemented |
| [RDS.50](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-50) | medium | Not implemented |
| [RDS.51](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-51) | high | Not implemented |

## Redshift

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Redshift.1](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-1) | critical | Not implemented |
| [Redshift.2](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-2) | medium | Not implemented |
| [Redshift.3](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-3) | medium | Not implemented |
| [Redshift.4](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-4) | medium | Not implemented |
| [Redshift.6](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-6) | medium | Not implemented |
| [Redshift.7](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-7) | medium | Not implemented |
| [Redshift.8](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-8) | medium | Not implemented |
| [Redshift.10](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-10) | medium | Not implemented |
| [Redshift.15](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-15) | high | Not implemented |
| [Redshift.18](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-18) | medium | Not implemented |

## RedshiftServerless

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [RedshiftServerless.1](https://docs.aws.amazon.com/securityhub/latest/userguide/redshiftserverless-controls.html#redshiftserverless-1) | high | Not implemented |
| [RedshiftServerless.2](https://docs.aws.amazon.com/securityhub/latest/userguide/redshiftserverless-controls.html#redshiftserverless-2) | medium | Not implemented |
| [RedshiftServerless.3](https://docs.aws.amazon.com/securityhub/latest/userguide/redshiftserverless-controls.html#redshiftserverless-3) | high | Not implemented |
| [RedshiftServerless.5](https://docs.aws.amazon.com/securityhub/latest/userguide/redshiftserverless-controls.html#redshiftserverless-5) | medium | Not implemented |
| [RedshiftServerless.6](https://docs.aws.amazon.com/securityhub/latest/userguide/redshiftserverless-controls.html#redshiftserverless-6) | medium | Not implemented |

## S3

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [S3.1](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-1) | medium | Not implemented |
| [S3.2](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-2) | critical | Needs additional evidence |
| [S3.3](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-3) | critical | Needs additional evidence |
| [S3.5](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-5) | medium | Not implemented |
| [S3.6](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-6) | high | Needs additional evidence |
| [S3.8](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-8) | high | Plan check |
| [S3.9](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-9) | medium | Not implemented |
| [S3.12](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-12) | medium | Not implemented |
| [S3.13](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-13) | low | Not implemented |
| [S3.19](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-19) | critical | Plan check |
| [S3.24](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-24) | high | Plan check |
| [S3.25](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-25) | low | Not implemented |

## SageMaker

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [SageMaker.1](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-1) | high | Not implemented |
| [SageMaker.2](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-2) | high | Not implemented |
| [SageMaker.3](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-3) | high | Not implemented |
| [SageMaker.4](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-4) | medium | Not implemented |
| [SageMaker.5](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-5) | medium | Not implemented |
| [SageMaker.8](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-8) | medium | Not implemented |
| [SageMaker.9](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-9) | medium | Not implemented |
| [SageMaker.10](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-10) | medium | Not implemented |
| [SageMaker.11](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-11) | medium | Not implemented |
| [SageMaker.12](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-12) | medium | Not implemented |
| [SageMaker.13](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-13) | medium | Not implemented |
| [SageMaker.14](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-14) | medium | Not implemented |
| [SageMaker.15](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-15) | medium | Not implemented |
| [SageMaker.16](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-16) | medium | Not implemented |
| [SageMaker.17](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-17) | medium | Not implemented |
| [SageMaker.19](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-19) | medium | Not implemented |
| [SageMaker.20](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-20) | high | Not implemented |
| [SageMaker.22](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-22) | medium | Not implemented |
| [SageMaker.25](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-25) | high | Not implemented |

## SecretsManager

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [SecretsManager.1](https://docs.aws.amazon.com/securityhub/latest/userguide/secretsmanager-controls.html#secretsmanager-1) | medium | Not implemented |
| [SecretsManager.2](https://docs.aws.amazon.com/securityhub/latest/userguide/secretsmanager-controls.html#secretsmanager-2) | medium | Outside Terraform scope |
| [SecretsManager.3](https://docs.aws.amazon.com/securityhub/latest/userguide/secretsmanager-controls.html#secretsmanager-3) | medium | Outside Terraform scope |
| [SecretsManager.4](https://docs.aws.amazon.com/securityhub/latest/userguide/secretsmanager-controls.html#secretsmanager-4) | medium | Outside Terraform scope |

## ServiceCatalog

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [ServiceCatalog.1](https://docs.aws.amazon.com/securityhub/latest/userguide/servicecatalog-controls.html#servicecatalog-1) | medium | Not implemented |

## SES

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [SES.3](https://docs.aws.amazon.com/securityhub/latest/userguide/ses-controls.html#ses-3) | medium | Not implemented |

## SNS

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [SNS.4](https://docs.aws.amazon.com/securityhub/latest/userguide/sns-controls.html#sns-4) | critical | Not implemented |

## SQS

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [SQS.1](https://docs.aws.amazon.com/securityhub/latest/userguide/sqs-controls.html#sqs-1) | medium | Not implemented |
| [SQS.3](https://docs.aws.amazon.com/securityhub/latest/userguide/sqs-controls.html#sqs-3) | critical | Not implemented |

## SSM

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [SSM.1](https://docs.aws.amazon.com/securityhub/latest/userguide/ssm-controls.html#ssm-1) | medium | Outside Terraform scope |
| [SSM.2](https://docs.aws.amazon.com/securityhub/latest/userguide/ssm-controls.html#ssm-2) | high | Outside Terraform scope |
| [SSM.3](https://docs.aws.amazon.com/securityhub/latest/userguide/ssm-controls.html#ssm-3) | low | Outside Terraform scope |
| [SSM.4](https://docs.aws.amazon.com/securityhub/latest/userguide/ssm-controls.html#ssm-4) | critical | Not implemented |
| [SSM.6](https://docs.aws.amazon.com/securityhub/latest/userguide/ssm-controls.html#ssm-6) | medium | Not implemented |
| [SSM.7](https://docs.aws.amazon.com/securityhub/latest/userguide/ssm-controls.html#ssm-7) | critical | Not implemented |

## StepFunctions

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [StepFunctions.1](https://docs.aws.amazon.com/securityhub/latest/userguide/stepfunctions-controls.html#stepfunctions-1) | medium | Not implemented |

## Transfer

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [Transfer.2](https://docs.aws.amazon.com/securityhub/latest/userguide/transfer-controls.html#transfer-2) | medium | Not implemented |
| [Transfer.3](https://docs.aws.amazon.com/securityhub/latest/userguide/transfer-controls.html#transfer-3) | medium | Not implemented |

## WAF

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [WAF.1](https://docs.aws.amazon.com/securityhub/latest/userguide/waf-controls.html#waf-1) | medium | Not implemented |
| [WAF.2](https://docs.aws.amazon.com/securityhub/latest/userguide/waf-controls.html#waf-2) | medium | Not implemented |
| [WAF.3](https://docs.aws.amazon.com/securityhub/latest/userguide/waf-controls.html#waf-3) | medium | Not implemented |
| [WAF.4](https://docs.aws.amazon.com/securityhub/latest/userguide/waf-controls.html#waf-4) | medium | Not implemented |
| [WAF.6](https://docs.aws.amazon.com/securityhub/latest/userguide/waf-controls.html#waf-6) | medium | Not implemented |
| [WAF.7](https://docs.aws.amazon.com/securityhub/latest/userguide/waf-controls.html#waf-7) | medium | Not implemented |
| [WAF.8](https://docs.aws.amazon.com/securityhub/latest/userguide/waf-controls.html#waf-8) | medium | Not implemented |
| [WAF.10](https://docs.aws.amazon.com/securityhub/latest/userguide/waf-controls.html#waf-10) | medium | Not implemented |
| [WAF.12](https://docs.aws.amazon.com/securityhub/latest/userguide/waf-controls.html#waf-12) | medium | Not implemented |

## WorkSpaces

| AWS ID | AWS severity | Coverage |
| --- | --- | --- |
| [WorkSpaces.1](https://docs.aws.amazon.com/securityhub/latest/userguide/workspaces-controls.html#workspaces-1) | medium | Not implemented |
| [WorkSpaces.2](https://docs.aws.amazon.com/securityhub/latest/userguide/workspaces-controls.html#workspaces-2) | medium | Not implemented |

