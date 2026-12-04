package gate.aws.fsbp.apigateway_8

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_apigatewayv2_route"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The planned route specifies an authorization type.") if {
	plan.value(rc, ["authorization_type"]) in {"AWS_IAM", "CUSTOM", "JWT"}
} else := plan.obs(rc, "fail", "The planned route explicitly specifies no route-level authorization.") if {
	plan.value(rc, ["authorization_type"]) == "NONE"
} else := plan.obs(rc, "indeterminate", "The plan does not establish the route's authorization type.")
