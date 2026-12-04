package gate.aws.fsbp.beanstalk_support

import rego.v1
import data.gate.aws.fsbp.common as plan

# Consider only settings explicitly represented in the Terraform plan, not
# inherited application bundle, config template or platform option settings.
option(rc, namespace, name) := value if {
	settings := plan.value(rc, ["setting"])
	is_array(settings)
	indexes := [i |
		some i, _ in settings
		plan.value(rc, ["setting", i, "namespace"]) == namespace
		plan.value(rc, ["setting", i, "name"]) == name
		not plan.unresolved(rc, ["setting", i, "resource"])
		plan.value(rc, ["setting", i, "resource"]) in {null, ""}
	]
	count(indexes) == 1
	value := plan.value(rc, ["setting", indexes[0], "value"])
	is_string(value)
} else := null
