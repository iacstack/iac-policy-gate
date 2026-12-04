package gate.aws.fsbp.ec2_15

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_subnet", "aws_default_subnet"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The planned subnet disables automatic public IPv4 assignment.") if {
	plan.value(rc, ["map_public_ip_on_launch"]) == false
} else := plan.obs(rc, "fail", "The planned subnet enables automatic public IPv4 assignment.") if {
	plan.value(rc, ["map_public_ip_on_launch"]) == true
} else := plan.obs(rc, "indeterminate", "The plan does not establish the subnet's automatic public IPv4 assignment setting.")
