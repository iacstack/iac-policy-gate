package gate.aws.fsbp.ec2_23

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_ec2_transit_gateway"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "Shared VPC attachments require explicit acceptance.") if {
	plan.value(rc, ["auto_accept_shared_attachments"]) == "disable"
} else := plan.obs(rc, "fail", "The transit gateway automatically accepts shared attachments.") if {
	plan.value(rc, ["auto_accept_shared_attachments"]) in {"enable"}
} else := plan.obs(rc, "indeterminate", "The plan does not establish automatic acceptance of shared attachments.")
