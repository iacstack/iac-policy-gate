package gate.aws.fsbp.msk_4

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_msk_cluster"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "Provisioned broker nodes explicitly disable public access.") if {
	plan.value(rc, ["broker_node_group_info",0,"connectivity_info",0,"public_access",0,"type"]) == "DISABLED"
} else := plan.obs(rc, "fail", "The planned broker configuration enables public access through service-provided public IP addresses.") if {
	plan.value(rc, ["broker_node_group_info",0,"connectivity_info",0,"public_access",0,"type"]) == "SERVICE_PROVIDED_EIPS"
} else := plan.obs(rc, "indeterminate", "The plan does not establish the provisioned cluster's public access mode.")
