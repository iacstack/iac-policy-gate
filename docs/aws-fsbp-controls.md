# AWS FSBP control behavior on a plan

Run these checks before applying a Terraform or OpenTofu plan. The evaluation looks at resources and settings represented in that plan. A planned setting is not proof of live AWS compliance.

| AWS ID | Scope in the plan |
| --- | --- |
| [APIGateway.10](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-10) | Checks TLS server-name verification on a VPC-link integration. |
| [APIGateway.2](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-2) | Checks the client certificate setting on a REST API stage. |
| [APIGateway.8](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-8) | Checks the planned authorization type on an API Gateway v2 route. |
| [APIGateway.9](https://docs.aws.amazon.com/securityhub/latest/userguide/apigateway-controls.html#apigateway-9) | Checks destination and format on an API Gateway v2 stage; does not verify log delivery. |
| [AutoScaling.3](https://docs.aws.amazon.com/securityhub/latest/userguide/autoscaling-controls.html#autoscaling-3) | Checks declared IMDSv2 tokens on an EC2 Auto Scaling launch configuration. |
| [Autoscaling.5](https://docs.aws.amazon.com/securityhub/latest/userguide/autoscaling-controls.html#autoscaling-5) | Checks planned public-IP assignment on an Auto Scaling launch configuration. |
| [CloudFront.1](https://docs.aws.amazon.com/securityhub/latest/userguide/cloudfront-controls.html#cloudfront-1) | Checks default root object when the plan establishes an S3 origin. |
| [DMS.1](https://docs.aws.amazon.com/securityhub/latest/userguide/dms-controls.html#dms-1) | Checks the declared public accessibility of the replication instance. |
| [DynamoDB.2](https://docs.aws.amazon.com/securityhub/latest/userguide/dynamodb-controls.html#dynamodb-2) | Checks planned point-in-time recovery on the table. |
| [DynamoDB.3](https://docs.aws.amazon.com/securityhub/latest/userguide/dynamodb-controls.html#dynamodb-3) | Checks the planned DAX encryption-at-rest setting. |
| [DynamoDB.6](https://docs.aws.amazon.com/securityhub/latest/userguide/dynamodb-controls.html#dynamodb-6) | Checks planned deletion protection on the table. |
| [DynamoDB.7](https://docs.aws.amazon.com/securityhub/latest/userguide/dynamodb-controls.html#dynamodb-7) | Checks the planned DAX endpoint encryption type. |
| [EC2.15](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-15) | Checks automatic public IPv4 assignment on the planned subnet. |
| [EC2.172](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-172) | Checks planned regional VPC Block Public Access for internet gateway traffic. |
| [EC2.18](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-18) | Match AWS defaults separately from organization-specific exceptions; account for all Terraform rule resource forms. |
| [EC2.182](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-182) | Check the explicit account/Region setting only when the plan manages it. |
| [EC2.19](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-19) | Evaluate both IP families, port ranges, and all-protocol rules when the plan supplies them. |
| [EC2.2](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-2) | Plan evidence depends on finding the default group and all applicable ingress and egress definitions. |
| [EC2.23](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-23) | Check the planned option on the transit gateway. |
| [EC2.25](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-25) | Check the planned network-interface configuration, not a deployed instance address. |
| [EC2.7](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-7) | Checks the planned regional EBS encryption default. |
| [EC2.8](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-8) | Check the planned metadata settings; inherited or unknown inputs need special handling. |
| [EC2.9](https://docs.aws.amazon.com/securityhub/latest/userguide/ec2-controls.html#ec2-9) | Effective addresses can depend on network interfaces, Elastic IP associations and subnet defaults. |
| [ECS.16](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-16) | Checks public-IP assignment for ECS task sets with a planned network configuration. |
| [ECS.2](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-2) | Checks explicitly planned public-IP assignment for an ECS service. |
| [ECS.3](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-3) | Checks whether a task definition shares the host PID namespace. |
| [ECS.4](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-4) | Checks privileged mode in each container definition. |
| [ECS.5](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-5) | Checks read-only root filesystem settings in container definitions. |
| [ECS.8](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-8) | Checks for AWS-designated credential variable names in inline container environments without printing values. |
| [ECS.9](https://docs.aws.amazon.com/securityhub/latest/userguide/ecs-controls.html#ecs-9) | Checks the container logging configuration. |
| [EKS.1](https://docs.aws.amazon.com/securityhub/latest/userguide/eks-controls.html#eks-1) | Check the planned endpoint mode. A public endpoint remains public even if its CIDR allowlist is narrow. |
| [ElastiCache.1](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticache-controls.html#elasticache-1) | Checks the Redis backup retention setting. |
| [ElastiCache.2](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticache-controls.html#elasticache-2) | Checks explicitly planned automatic minor version upgrades. |
| [ElastiCache.7](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticache-controls.html#elasticache-7) | Checks whether Redis uses an explicitly configured non-default subnet group. |
| [ElasticBeanstalk.2](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticbeanstalk-controls.html#elasticbeanstalk-2) | Checks the effective managed-platform update setting declared in the environment. |
| [ElasticBeanstalk.3](https://docs.aws.amazon.com/securityhub/latest/userguide/elasticbeanstalk-controls.html#elasticbeanstalk-3) | Checks the Terraform environment's configured CloudWatch log streaming option. |
| [Lambda.1](https://docs.aws.amazon.com/securityhub/latest/userguide/lambda-controls.html#lambda-1) | Full evaluation needs the effective resource policy and conditions; one permission only provides partial evidence. |
| [MSK.4](https://docs.aws.amazon.com/securityhub/latest/userguide/msk-controls.html#msk-4) | Checks the declared public access type in the broker connectivity settings. |
| [Opensearch.2](https://docs.aws.amazon.com/securityhub/latest/userguide/opensearch-controls.html#opensearch-2) | Checks whether the plan configures the domain for VPC access, not live routing. |
| [Opensearch.7](https://docs.aws.amazon.com/securityhub/latest/userguide/opensearch-controls.html#opensearch-7) | Checks the planned fine-grained access setting. |
| [RDS.13](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-13) | Checks the automatic minor version upgrade setting. |
| [RDS.2](https://docs.aws.amazon.com/securityhub/latest/userguide/rds-controls.html#rds-2) | Checks the planned public accessibility setting of the DB instance. |
| [Redshift.1](https://docs.aws.amazon.com/securityhub/latest/userguide/redshift-controls.html#redshift-1) | Checks the planned public accessibility setting of the cluster. |
| [RedshiftServerless.1](https://docs.aws.amazon.com/securityhub/latest/userguide/redshiftserverless-controls.html#redshiftserverless-1) | Checks the workgroup enhanced VPC routing setting. |
| [RedshiftServerless.3](https://docs.aws.amazon.com/securityhub/latest/userguide/redshiftserverless-controls.html#redshiftserverless-3) | Checks whether workgroup public access is disabled. |
| [S3.12](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-12) | Checks declared ownership mode and known risky canned ACLs; does not prove effective grants. |
| [S3.19](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-19) | Check explicit access point settings; do not treat unknown values as enabled. |
| [S3.24](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-24) | Check the access point block, without inferring live bucket policy effectiveness. |
| [S3.8](https://docs.aws.amazon.com/securityhub/latest/userguide/s3-controls.html#s3-8) | Report evidence of the explicitly planned bucket-level settings; account-level state is outside the plan. |
| [SageMaker.1](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-1) | Checks the notebook's direct internet access setting. |
| [SageMaker.2](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-2) | Checks the planned notebook VPC subnet. |
| [SageMaker.20](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-20) | Checks network isolation in AWS Cloud Control explainability jobs. |
| [SageMaker.25](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-25) | Checks network isolation in AWS Cloud Control model quality jobs. |
| [SageMaker.3](https://docs.aws.amazon.com/securityhub/latest/userguide/sagemaker-controls.html#sagemaker-3) | Checks the notebook's root-access setting. |

See [the shipped control catalog](aws-fsbp-catalog.md) for coverage and severity, and [community references](aws-fsbp-sources.md) for implementation background.
