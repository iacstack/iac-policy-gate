package deploy

import rego.v1

default decision := {"action": "Deny", "reason": "This change is outside the local demo policy."}

decision := {"action": "Allow", "reason": "The local development demo can continue."} if {
    safe_demo_plan
    input.context.environment == "development"
}

decision := {"action": "RequireApproval", "reason": "The production demo requires a reviewer."} if {
    safe_demo_plan
    input.context.environment == "production"
}

safe_demo_plan if {
    input.context.operation == "apply"
    input.report.summary.rules_indeterminate == 0
    input.report.summary.findings_by_severity.high == 0
    input.report.summary.findings_by_severity.critical == 0
    count(input.plan.resource_changes) == 1
    rc := input.plan.resource_changes[0]
    rc.address == "terraform_data.policy_gate_demo"
    rc.change.actions == ["create"]
}
