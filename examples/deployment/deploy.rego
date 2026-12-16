package deploy

# Denials take precedence over requests for review. A JSON plan that
# replaces an object includes "delete", regardless of action order.
decision := {"action": "Deny", "reason": "Critical or high finding, or blocking advisory."} if {
	blocking_finding
} else := {"action": "Deny", "reason": "At least one required check could not be evaluated conclusively."} if {
	input.report.summary.rules_indeterminate > 0
} else := {"action": "RequireApproval", "reason": "Destruction or replacement requires explicit review."} if {
	destructive
} else := {"action": "Allow", "reason": "The covered, low-risk UAT change may proceed."} if {
	input.context.environment == "uat"
	input.context.operation == "apply"
	count(changes) > 0
	every change in changes {
		change.type == "aws_s3_bucket_public_access_block"
		change.change.actions == ["create"]
		covered(change.address)
	}
	input.report.summary.findings_by_severity.medium == 0
	object.get(input.report, ["advisory", "recommendation"], "pass") == "pass"
} else := {"action": "RequireApproval", "reason": "Change falls outside the automatic UAT path."}

blocking_finding if {
	input.report.summary.findings_by_severity.critical > 0
}
blocking_finding if {
	input.report.summary.findings_by_severity.high > 0
}
blocking_finding if {
	input.report.advisory.recommendation == "deny"
}

changes := [change |
	some change in object.get(input.plan, "resource_changes", [])
	object.get(change, "mode", "managed") == "managed"
	change.change.actions != ["no-op"]
]

destructive if {
	input.context.operation == "destroy"
}
destructive if {
	some change in changes
	"delete" in change.change.actions
}

covered(address) if {
	some check in input.report.checks
	check.rule_id == "aws.s3.block-public-policy"
	some observation in check.observations
	observation.resource_address == address
	observation.status == "pass"
}
