package gate.aws.fsbp.autoscaling_3

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_launch_configuration"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The launch configuration requires IMDSv2 tokens.") if {
	plan.value(rc, ["metadata_options", 0, "http_tokens"]) == "required"
} else := plan.obs(rc, "fail", "The launch configuration permits requests without an IMDSv2 token or omits the token option.") if {
	no_token_requirement(rc)
} else := plan.obs(rc, "indeterminate", "The plan does not establish whether the launch configuration requires IMDSv2 tokens.")

no_token_requirement(rc) if {
	plan.value(rc, ["metadata_options", 0, "http_tokens"]) == "optional"
}

no_token_requirement(rc) if {
	is_object(object.get(rc.change, "after", null))
	not plan.unresolved(rc, ["metadata_options", 0, "http_tokens"])
	plan.value(rc, ["metadata_options"]) in {null, []}
}

no_token_requirement(rc) if {
	plan.singleton(rc, ["metadata_options"])
	not plan.unresolved(rc, ["metadata_options", 0, "http_tokens"])
	plan.value(rc, ["metadata_options", 0, "http_tokens"]) == null
}
