package gate.aws.fsbp.ecs_8

import rego.v1
import data.gate.aws.fsbp.common as plan
import data.gate.aws.fsbp.ecs_support as ecs

check := [obs |
	some rc in plan.managed({"aws_ecs_task_definition"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "fail", "At least one planned container passes a restricted credential variable through inline environment configuration; use a secrets reference instead.") if {
	some container in ecs.definitions(rc)
	noncompliant(container)
} else := plan.obs(rc, "pass", "No AWS-designated secret variable names appear in inline container environment settings.") if {
	every container in ecs.definitions(rc) {
		compliant(container)
	}
} else := plan.obs(rc, "indeterminate", "The plan does not establish the inline environment variable names for every container.")

noncompliant(container) if {
	entries := object.get(container, "environment", [])
	is_array(entries)
	some item in entries
	is_object(item)
	object.get(item, "name", null) in restricted_names
}

compliant(container) if {
	entries := object.get(container, "environment", [])
	is_array(entries)
	every item in entries {
		is_object(item)
		name := object.get(item, "name", null)
		is_string(name)
		not name in restricted_names
	}
}

restricted_names := {"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "ECS_ENGINE_AUTH_DATA"}
