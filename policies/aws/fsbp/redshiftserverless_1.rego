package gate.aws.fsbp.redshiftserverless_1

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_redshiftserverless_workgroup"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The workgroup enables enhanced VPC routing.") if {
	plan.value(rc, ["enhanced_vpc_routing"]) == true
} else := plan.obs(rc, "fail", "The workgroup disables enhanced VPC routing.") if {
	plan.value(rc, ["enhanced_vpc_routing"]) == false
} else := plan.obs(rc, "indeterminate", "The plan does not establish the workgroup's enhanced VPC routing setting.")
