package gate.aws.fsbp.ec2_7

import rego.v1
import data.gate.aws.fsbp.common as plan

check := array.concat([obs |
	some rc in plan.managed({"aws_ebs_encryption_by_default"})
	obs := result(rc)
], [obs |
	some rc in plan.managed_aws_deletions({"aws_ebs_encryption_by_default"})
	obs := plan.obs(rc, "fail", "Destroying this Terraform resource disables regional default EBS encryption.")
])

result(rc) := plan.obs(rc, "pass", "The plan enables regional default EBS encryption.") if {
	plan.value(rc, ["enabled"]) == true
} else := plan.obs(rc, "fail", "The plan disables regional default EBS encryption.") if {
	plan.value(rc, ["enabled"]) == false
} else := plan.obs(rc, "indeterminate", "The plan does not establish whether default EBS encryption is enabled for the configured region.")
