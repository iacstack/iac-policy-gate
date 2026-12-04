package gate.aws.fsbp.ecs_support

import rego.v1
import data.gate.aws.fsbp.common as plan

# This provider argument is a JSON string, not an HCL nested block. An
# unknown or malformed argument is not a compliant empty list. Returned
# messages never include container names, image tags or environment values.
definitions(rc) := containers if {
	raw := plan.value(rc, ["container_definitions"])
	is_string(raw)
	json.is_valid(raw)
	containers := json.unmarshal(raw)
	is_array(containers)
	count(containers) > 0
	every definition in containers {
		is_object(definition)
	}
}
