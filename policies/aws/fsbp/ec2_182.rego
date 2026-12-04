package gate.aws.fsbp.ec2_182

import rego.v1
import data.gate.aws.fsbp.common as plan

check := array.concat([obs |
	some rc in plan.managed({"aws_ebs_snapshot_block_public_access"})
	obs := result(rc)
], [obs |
	some rc in object.get(input, "resource_changes", [])
	rc.mode == "managed"
	rc.type == "aws_ebs_snapshot_block_public_access"
	object.get(rc, "provider_name", "") in {"registry.terraform.io/hashicorp/aws", "registry.opentofu.org/hashicorp/aws"}
	rc.change.actions == ["delete"]
	# Guard against conflating provider delete with a Terraform state-only forget.
	obs := plan.obs(rc, "fail", "Destroying this resource disables regional EBS snapshot public-access blocking.")
])

result(rc) := plan.obs(rc, "pass", "All public sharing is blocked for EBS snapshots in the configured region.") if {
	plan.value(rc, ["state"]) == "block-all-sharing"
} else := plan.obs(rc, "fail", "The regional setting does not block all public sharing of EBS snapshots.") if {
	plan.value(rc, ["state"]) in {"block-new-sharing", "unblocked"}
} else := plan.obs(rc, "indeterminate", "The plan does not establish the regional EBS snapshot block mode.")
