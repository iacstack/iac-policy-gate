package gate.aws.fsbp.ecs_9

import rego.v1
import data.gate.aws.fsbp.common as plan
import data.gate.aws.fsbp.ecs_support as ecs

check := [obs |
	some rc in plan.managed({"aws_ecs_task_definition"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "fail", "At least one planned container has no log driver configured.") if {
	some container in ecs.definitions(rc)
	noncompliant(container)
} else := plan.obs(rc, "pass", "All planned containers specify a log driver.") if {
	every container in ecs.definitions(rc) {
		compliant(container)
	}
} else := plan.obs(rc, "indeterminate", "The plan does not establish a log driver for every container.")

noncompliant(container) if {
	object.get(container, ["logConfiguration", "logDriver"], null) in {null, ""}
}

compliant(container) if {
	driver := object.get(container, ["logConfiguration", "logDriver"], null)
	is_string(driver)
	driver != ""
}
