package gate.aws.fsbp.apigateway_2

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_api_gateway_stage"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The planned REST stage specifies a client certificate for backend authentication.") if {
	cert := plan.value(rc, ["client_certificate_id"])
	is_string(cert)
	trim_space(cert) != ""
} else := plan.obs(rc, "fail", "The planned REST stage does not specify a client certificate for backend authentication.") if {
	is_object(object.get(rc.change, "after", null))
	not plan.unresolved(rc, ["client_certificate_id"])
	plan.value(rc, ["client_certificate_id"]) in {null, ""}
} else := plan.obs(rc, "indeterminate", "The plan does not establish the REST stage's backend client certificate.")
