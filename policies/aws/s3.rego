package gate.aws.s3

import rego.v1

block_public_policy := [item |
	some rc in input.resource_changes
	rc.type == "aws_s3_bucket_public_access_block"
	rc.mode == "managed"
	rc.change.actions != ["delete"]
	item := outcome(rc)
]

outcome(rc) := {
	"resource_address": rc.address,
	"status": "indeterminate",
	"message": "The plan does not establish the bucket-level block_public_policy setting.",
} if {
	not is_boolean(known_setting(rc.change))
} else := {
	"resource_address": rc.address,
	"status": "pass",
} if {
	known_setting(rc.change) == true
} else := {
	"resource_address": rc.address,
	"status": "fail",
	"attribute": "block_public_policy",
	"remediation": "Enable block_public_policy on the bucket public access block and review the regenerated plan.",
	"message": "Bucket-level block_public_policy is false in the plan; this does not establish live public exposure.",
}

known_setting(change) := null if {
	object.get(change, "after_unknown", {}) == true
} else := null if {
	unknown := object.get(change, "after_unknown", {})
	is_object(unknown)
	object.get(unknown, "block_public_policy", false) == true
} else := object.get(after, "block_public_policy", null) if {
	after := object.get(change, "after", null)
	is_object(after)
} else := null
