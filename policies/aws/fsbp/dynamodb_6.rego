package gate.aws.fsbp.dynamodb_6

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_dynamodb_table"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The planned DynamoDB table enables deletion protection.") if {
	plan.value(rc, ["deletion_protection_enabled"]) == true
} else := plan.obs(rc, "fail", "The planned DynamoDB table disables deletion protection.") if {
	plan.value(rc, ["deletion_protection_enabled"]) == false
} else := plan.obs(rc, "indeterminate", "The plan does not establish deletion protection for the table.")
