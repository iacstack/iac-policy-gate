package gate.aws.fsbp.ec2_2

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_default_security_group"})
	obs := result(rc)
]

directions := {"ingress", "egress"}

result(rc) := plan.obs(rc, "fail", "The managed VPC default security group keeps planned inbound or outbound rules.") if {
	some direction in directions
	rules := plan.value(rc, [direction])
	is_array(rules)
	count(rules) > 0
} else := plan.obs(rc, "pass", "The managed VPC default security group plans no inbound or outbound rules.") if {
	every direction in directions {
		plan.value(rc, [direction]) == []
	}
} else := plan.obs(rc, "indeterminate", "The plan does not establish that both ingress and egress are empty.")
