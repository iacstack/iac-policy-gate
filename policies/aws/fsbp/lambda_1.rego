package gate.aws.fsbp.lambda_1

import rego.v1
import data.gate.aws.fsbp.common as plan

check := array.concat([obs |
	some rc in plan.managed({"aws_lambda_function"})
	obs := plan.obs(rc, "indeterminate", "A function plan does not establish its complete effective Lambda resource policy.")
], [obs |
	some rc in plan.managed({"aws_lambda_permission"})
	obs := permission(rc)
])

permission(rc) := plan.obs(rc, "fail", "The planned invocation permission grants access to any principal without a visible limiting condition.") if {
	plan.value(rc, ["principal"]) == "*"
	plan.value(rc, ["action"]) in {"lambda:InvokeFunction", "lambda:*", "*"}
	every key in {"source_account", "source_arn", "principal_org_id", "function_url_auth_type", "event_source_token", "invoked_via_function_url"} {
		not plan.unresolved(rc, [key])
		plan.value(rc, [key]) in {null, "", false}
	}
} else := plan.obs(rc, "indeterminate", "This statement does not establish the complete effective Lambda resource policy.")
