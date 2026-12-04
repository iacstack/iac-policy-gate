package gate.aws.fsbp.ec2_25

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_launch_template"})
	obs := result(rc)
]

target_is_default(rc) if {
	"create" in rc.change.actions
}

target_is_default(rc) if {
	plan.value(rc, ["update_default_version"]) == true
}

target_is_default(rc) if {
	rc.change.actions == ["no-op"]
	default_version := plan.value(rc, ["default_version"])
	is_number(default_version)
	default_version == plan.value(rc, ["latest_version"])
}

result(rc) := plan.obs(rc, "indeterminate", "The plan does not establish that the evaluated launch template version will be default.") if {
	not target_is_default(rc)
} else := plan.obs(rc, "fail", "The default launch template version assigns a public IP on a planned network interface.") if {
	interfaces := plan.value(rc, ["network_interfaces"])
	is_array(interfaces)
	some i, _ in interfaces
	plan.value(rc, ["network_interfaces", i, "associate_public_ip_address"]) in {true, "true"}
} else := plan.obs(rc, "pass", "The default launch template version explicitly disables public IP association on its network interfaces.") if {
	interfaces := plan.value(rc, ["network_interfaces"])
	is_array(interfaces)
	count(interfaces) > 0
	every i, _ in interfaces {
		plan.value(rc, ["network_interfaces", i, "associate_public_ip_address"]) in {false, "false"}
	}
} else := plan.obs(rc, "indeterminate", "The plan has no explicit public IP decision for every network interface in the default version.")
