package gate.aws.fsbp.autoscaling_5

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_launch_configuration"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The launch configuration disables public IP association.") if {
	plan.value(rc, ["associate_public_ip_address"]) == false
} else := plan.obs(rc, "fail", "The launch configuration assigns public IP addresses.") if {
	plan.value(rc, ["associate_public_ip_address"]) == true
} else := plan.obs(rc, "indeterminate", "The plan does not establish the launch configuration's public IP assignment setting.")
