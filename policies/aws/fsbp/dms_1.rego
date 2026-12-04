package gate.aws.fsbp.dms_1

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_dms_replication_instance"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The planned replication instance disables public access.") if {
	plan.value(rc, ["publicly_accessible"]) == false
} else := plan.obs(rc, "fail", "The planned replication instance enables public access.") if {
	plan.value(rc, ["publicly_accessible"]) == true
} else := plan.obs(rc, "indeterminate", "The plan does not establish whether the replication instance is publicly accessible.")
