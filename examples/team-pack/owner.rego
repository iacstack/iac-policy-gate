package gate.team.owner

import rego.v1

# Example business policy only; not a shipped framework control.
check := [item |
	some rc in input.resource_changes
	rc.type == "aws_s3_bucket"
	rc.mode == "managed"
	rc.change.actions != ["delete"]
	item := outcome(rc)
]

outcome(rc) := {
	"resource_address": rc.address,
	"status": "indeterminate",
	"message": "The plan does not establish the owner tag.",
} if {
	unknown_owner(rc.change)
} else := {
	"resource_address": rc.address,
	"status": "pass",
} if {
	after := object.get(rc.change, "after", {})
	is_object(after)
	tags := object.get(after, "tags", {})
	is_object(tags)
	owner := object.get(tags, "owner", "")
	is_string(owner)
	trim_space(owner) != ""
} else := {
	"resource_address": rc.address,
	"status": "fail",
	"attribute": "tags.owner",
	"remediation": "Supply a non-empty owner tag and re-evaluate the plan.",
	"message": "Add a non-empty owner tag to the planned bucket.",
}

unknown_owner(change) if {
	object.get(change, "after_unknown", {}) == true
}

unknown_owner(change) if {
	unknown := object.get(change, "after_unknown", {})
	is_object(unknown)
	tags := object.get(unknown, "tags", false)
	tags == true
}

unknown_owner(change) if {
	unknown := object.get(change, "after_unknown", {})
	is_object(unknown)
	tags := object.get(unknown, "tags", {})
	is_object(tags)
	object.get(tags, "owner", false) == true
}
