package gate.aws.fsbp.apigateway_10

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_apigatewayv2_integration"})
	plan.value(rc, ["connection_type"]) != "INTERNET"
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The planned VPC-link integration specifies TLS with a backend name to verify.") if {
	plan.value(rc, ["connection_type"]) == "VPC_LINK"
	plan.singleton(rc, ["tls_config"])
	server := plan.value(rc, ["tls_config", 0, "server_name_to_verify"])
	is_string(server)
	trim_space(server) != ""
} else := plan.obs(rc, "fail", "The planned VPC-link integration omits TLS configuration.") if {
	plan.value(rc, ["connection_type"]) == "VPC_LINK"
	not plan.unresolved(rc, ["tls_config"])
	plan.value(rc, ["tls_config"]) in {null, []}
} else := plan.obs(rc, "indeterminate", "The plan does not establish whether this integration is private and has complete backend TLS settings.")
