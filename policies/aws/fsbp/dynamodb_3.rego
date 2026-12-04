package gate.aws.fsbp.dynamodb_3

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_dax_cluster"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The planned DAX cluster enables encryption at rest.") if {
	plan.value(rc, ["server_side_encryption",0,"enabled"]) == true
} else := plan.obs(rc, "fail", "The planned DAX cluster disables encryption at rest.") if {
	plan.value(rc, ["server_side_encryption",0,"enabled"]) == false
} else := plan.obs(rc, "indeterminate", "The plan does not establish whether the DAX cluster encrypts data at rest.")
