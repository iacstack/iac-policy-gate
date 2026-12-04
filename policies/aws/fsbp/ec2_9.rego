package gate.aws.fsbp.ec2_9

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_instance"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "fail", "The plan explicitly requests a public IP address for the instance.") if {
	plan.value(rc, ["associate_public_ip_address"]) == true
} else := plan.obs(rc, "fail", "A public IPv4 address is recorded for the planned instance.") if {
	ip := plan.value(rc, ["public_ip"])
	is_string(ip)
	net.cidr_is_valid(sprintf("%s/32", [ip]))
	not contains(ip, ":")
} else := plan.obs(rc, "indeterminate", "The plan does not establish effective public IPv4 assignment from subnets, network interfaces or elastic IP associations.")
