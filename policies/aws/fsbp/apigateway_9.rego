package gate.aws.fsbp.apigateway_9

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_apigatewayv2_stage"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The planned stage specifies an access-log destination and format; delivery is not verified.") if {
	plan.singleton(rc, ["access_log_settings"])
	dest := plan.value(rc, ["access_log_settings", 0, "destination_arn"])
	format := plan.value(rc, ["access_log_settings", 0, "format"])
	is_string(dest)
	regex.match("^arn:[a-z0-9-]+:logs:[a-z0-9-]+:[0-9]{12}:log-group:.+", dest)
	is_string(format)
	trim_space(format) != ""
} else := plan.obs(rc, "fail", "The planned stage has no access-log settings.") if {
	is_object(object.get(rc.change, "after", null))
	not plan.unresolved(rc, ["access_log_settings"])
	plan.value(rc, ["access_log_settings"]) in {null, []}
} else := plan.obs(rc, "indeterminate", "The plan does not establish complete access-log settings for the stage.")
