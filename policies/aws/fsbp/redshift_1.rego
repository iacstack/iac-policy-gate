package gate.aws.fsbp.redshift_1

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_redshift_cluster"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The Redshift cluster disables public access in the plan.") if {
	plan.value(rc, ["publicly_accessible"]) == false
} else := plan.obs(rc, "fail", "The Redshift cluster enables public access in the plan.") if {
	plan.value(rc, ["publicly_accessible"]) == true
} else := plan.obs(rc, "indeterminate", "The plan does not establish the Redshift cluster's public accessibility setting.")
