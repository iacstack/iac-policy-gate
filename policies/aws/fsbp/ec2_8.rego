package gate.aws.fsbp.ec2_8

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_instance"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The instance metadata options require IMDSv2 tokens.") if {
	plan.value(rc, ["metadata_options",0,"http_tokens"]) == "required"
} else := plan.obs(rc, "fail", "The instance metadata options allow requests without an IMDSv2 token.") if {
	plan.value(rc, ["metadata_options",0,"http_tokens"]) in {"optional"}
} else := plan.obs(rc, "indeterminate", "The plan does not establish the instance's effective IMDS token setting.")
