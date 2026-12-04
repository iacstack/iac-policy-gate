package gate.aws.fsbp.rds_2

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_db_instance", "aws_rds_cluster_instance"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The database instance disables public access in the plan.") if {
	plan.value(rc, ["publicly_accessible"]) == false
} else := plan.obs(rc, "fail", "The database instance enables public access in the plan.") if {
	plan.value(rc, ["publicly_accessible"]) == true
} else := plan.obs(rc, "indeterminate", "The plan does not establish the database instance's public accessibility setting.")
