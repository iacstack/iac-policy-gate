package gate.aws.fsbp.ecs_3

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_ecs_task_definition"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "fail", "The planned task definition uses the host process namespace.") if {
	plan.value(rc, ["pid_mode"]) == "host"
} else := plan.obs(rc, "pass", "The planned task definition does not opt into the host process namespace.") if {
	not plan.unresolved(rc, ["pid_mode"])
	is_object(object.get(rc.change, "after", null))
	plan.value(rc, ["pid_mode"]) in {null, "", "task"}
} else := plan.obs(rc, "indeterminate", "The plan does not establish which process namespace this task uses.")
