# AWS FSBP Terraform plan pack

This is the set of selectable controls shipped by IaC Policy Gate for Terraform and OpenTofu plans. It maps to [AWS Security Hub FSBP v1.0.0](https://docs.aws.amazon.com/securityhub/latest/userguide/fsbp-standard.html#fsbp-controls) and uses the [AWS control severities](https://docs.aws.amazon.com/securityhub/latest/userguide/securityhub-controls-reference.html). IDs open the official control reference. This is not a claim of live Security Hub coverage.

**54 checks:** 8 Critical, 34 High and 12 Medium. Six checks report partial plan evidence. Missing inputs do not count as a pass.

The [machine-readable catalog](../catalog/aws-fsbp-v1.0.0.json) and [profile configuration](../policy-gate.aws-fsbp.yaml) use the same control IDs.

## APIGateway

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [APIGateway.10](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-10) | medium | Planned setting |
| [APIGateway.2](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-2) | medium | Planned setting |
| [APIGateway.8](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-8) | medium | Planned setting |
| [APIGateway.9](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-9) | medium | Planned setting |

## AutoScaling

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [AutoScaling.3](https://docs.aws.amazon.com/securityhub/latest/userguide/autoscaling-controls.html#autoscaling-3) | high | Planned setting |

## Autoscaling

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [Autoscaling.5](https://docs.aws.amazon.com/securityhub/latest/userguide/autoscaling-controls.html#autoscaling-5) | high | Planned setting |

## CloudFront

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [CloudFront.1](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-1) | high | Partial plan evidence |

## DMS

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [DMS.1](https://docs.aws.amazon.com/securityhub/latest/userguide/dms-controls.html#dms-1) | critical | Planned setting |

## DynamoDB

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [DynamoDB.2](https://docs.aws.amazon.com/securityhub/latest/userguide/dynamodb-controls.html#dynamodb-2) | medium | Planned setting |
| [DynamoDB.3](https://docs.aws.amazon.com/securityhub/latest/userguide/dynamodb-controls.html#dynamodb-3) | medium | Planned setting |
| [DynamoDB.6](https://docs.aws.amazon.com/securityhub/latest/userguide/dynamodb-controls.html#dynamodb-6) | medium | Planned setting |
| [DynamoDB.7](https://docs.aws.amazon.com/securityhub/latest/userguide/dynamodb-controls.html#dynamodb-7) | medium | Planned setting |

## EC2

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [EC2.15](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-15) | medium | Planned setting |
| [EC2.172](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-172) | medium | Planned setting |
| [EC2.18](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-18) | high | Partial plan evidence |
| [EC2.182](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-182) | high | Planned setting |
| [EC2.19](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-19) | critical | Partial plan evidence |
| [EC2.2](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-2) | high | Planned setting |
| [EC2.23](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-23) | high | Planned setting |
| [EC2.25](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-25) | high | Planned setting |
| [EC2.7](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-7) | medium | Planned setting |
| [EC2.8](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-8) | high | Planned setting |
| [EC2.9](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-9) | high | Partial plan evidence |

## ECS

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [ECS.16](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-16) | high | Planned setting |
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

## ElastiCache

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [ElastiCache.1](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticache-controls.html#elasticache-1) | high | Planned setting |
| [ElastiCache.2](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticache-controls.html#elasticache-2) | high | Planned setting |
| [ElastiCache.7](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticache-controls.html#elasticache-7) | high | Planned setting |

## ElasticBeanstalk

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [ElasticBeanstalk.2](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticbeanstalk-controls.html#elasticbeanstalk-2) | high | Planned setting |
| [ElasticBeanstalk.3](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticbeanstalk-controls.html#elasticbeanstalk-3) | high | Planned setting |

## Lambda

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [Lambda.1](https://docs.aws.amazon.com/securityhub/latest/userguide/lambda-controls.html#lambda-1) | critical | Partial plan evidence |

## MSK

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [MSK.4](https://docs.aws.amazon.com/securityhub/latest/userguide/msk-controls.html#msk-4) | critical | Planned setting |

## Opensearch

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [Opensearch.2](https://docs.aws.amazon.com/securityhub/latest/userguide/opensearch-controls.html#opensearch-2) | critical | Planned setting |
| [Opensearch.7](https://docs.aws.amazon.com/securityhub/latest/userguide/opensearch-controls.html#opensearch-7) | high | Planned setting |

## RDS

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [RDS.13](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-13) | high | Planned setting |
| [RDS.2](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-2) | critical | Planned setting |

## Redshift

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [Redshift.1](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-1) | critical | Planned setting |

## RedshiftServerless

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [RedshiftServerless.1](https://docs.aws.amazon.com/securityhub/latest/userguide/redshiftserverless-controls.html#redshiftserverless-1) | high | Planned setting |
| [RedshiftServerless.3](https://docs.aws.amazon.com/securityhub/latest/userguide/redshiftserverless-controls.html#redshiftserverless-3) | high | Planned setting |

## S3

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [S3.12](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-12) | medium | Partial plan evidence |
| [S3.19](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-19) | critical | Planned setting |
| [S3.24](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-24) | high | Planned setting |
| [S3.8](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-8) | high | Planned setting |

## SageMaker

| AWS ID | Severity | Plan coverage |
| --- | --- | --- |
| [SageMaker.1](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-1) | high | Planned setting |
| [SageMaker.2](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-2) | high | Planned setting |
| [SageMaker.20](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-20) | high | Planned setting |
| [SageMaker.25](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-25) | high | Planned setting |
| [SageMaker.3](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-3) | high | Planned setting |
