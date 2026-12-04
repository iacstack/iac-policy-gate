package gate.aws.fsbp.dynamodb_2

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_dynamodb_table"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The planned DynamoDB table enables point-in-time recovery.") if {
	plan.value(rc, ["point_in_time_recovery",0,"enabled"]) == true
} else := plan.obs(rc, "fail", "The planned DynamoDB table disables point-in-time recovery.") if {
	plan.value(rc, ["point_in_time_recovery",0,"enabled"]) == false
} else := plan.obs(rc, "indeterminate", "The plan does not establish point-in-time recovery for the table; replica settings are not inferred.")
