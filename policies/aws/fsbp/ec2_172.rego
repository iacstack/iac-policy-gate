package gate.aws.fsbp.ec2_172

import rego.v1
import data.gate.aws.fsbp.common as plan

check := array.concat([obs |
	some rc in plan.managed({"aws_vpc_block_public_access_options"})
	obs := result(rc)
], [obs |
	some rc in plan.managed_aws_deletions({"aws_vpc_block_public_access_options"})
	obs := plan.obs(rc, "fail", "Destroying this Terraform resource turns the regional VPC public-access block mode off.")
])

result(rc) := plan.obs(rc, "pass", "The plan enables regional VPC public-access blocking for internet gateway traffic.") if {
	plan.value(rc, ["internet_gateway_block_mode"]) in {"block-bidirectional", "block-ingress"}
} else := plan.obs(rc, "fail", "The plan turns off regional VPC public-access blocking for internet gateway traffic.") if {
	plan.value(rc, ["internet_gateway_block_mode"]) == "off"
} else := plan.obs(rc, "indeterminate", "The plan does not establish the configured regional VPC blocking mode.")
