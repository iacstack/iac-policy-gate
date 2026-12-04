package gate.aws.fsbp.redshiftserverless_3

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_redshiftserverless_workgroup"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The workgroup disables public access.") if {
	plan.value(rc, ["publicly_accessible"]) == false
} else := plan.obs(rc, "fail", "The workgroup enables public access.") if {
	plan.value(rc, ["publicly_accessible"]) == true
} else := plan.obs(rc, "indeterminate", "The plan does not establish whether the workgroup allows public access.")
