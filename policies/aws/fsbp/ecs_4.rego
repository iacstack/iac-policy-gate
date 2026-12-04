package gate.aws.fsbp.ecs_4

import rego.v1
import data.gate.aws.fsbp.common as plan
import data.gate.aws.fsbp.ecs_support as ecs

check := [obs |
	some rc in plan.managed({"aws_ecs_task_definition"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "fail", "At least one planned container requests privileged execution.") if {
	some container in ecs.definitions(rc)
	noncompliant(container)
} else := plan.obs(rc, "pass", "No planned container requests privileged execution.") if {
	every container in ecs.definitions(rc) {
		compliant(container)
	}
} else := plan.obs(rc, "indeterminate", "The plan does not establish privileged execution settings for every container.")

noncompliant(container) if {
	object.get(container, "privileged", null) == true
}

compliant(container) if {
	object.get(container, "privileged", null) in {false, null}
}
