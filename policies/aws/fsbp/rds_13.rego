package gate.aws.fsbp.rds_13

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_db_instance", "aws_rds_cluster_instance"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The database instance enables automatic minor upgrades in the plan.") if {
	plan.value(rc, ["auto_minor_version_upgrade"]) == true
} else := plan.obs(rc, "fail", "The database instance disables automatic minor upgrades in the plan.") if {
	plan.value(rc, ["auto_minor_version_upgrade"]) == false
} else := plan.obs(rc, "indeterminate", "The plan does not establish the database instance's minor upgrade setting.")
