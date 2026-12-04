package gate.aws.fsbp.dynamodb_7

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_dax_cluster"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The planned DAX endpoint requires TLS.") if {
	plan.value(rc, ["cluster_endpoint_encryption_type"]) == "TLS"
} else := plan.obs(rc, "fail", "The planned DAX endpoint disables encryption in transit.") if {
	plan.value(rc, ["cluster_endpoint_encryption_type"]) == "NONE"
} else := plan.obs(rc, "indeterminate", "The plan does not establish the DAX endpoint's encryption mode.")
