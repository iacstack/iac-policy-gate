package gate.aws.fsbp.ecs_16

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_ecs_task_set"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The task set disables automatic public IP assignment.") if {
	plan.value(rc, ["network_configuration",0,"assign_public_ip"]) == false
} else := plan.obs(rc, "fail", "The task set enables automatic public IP assignment.") if {
	plan.value(rc, ["network_configuration",0,"assign_public_ip"]) == true
} else := plan.obs(rc, "indeterminate", "The plan does not establish the task set's automatic public IP assignment setting.")
