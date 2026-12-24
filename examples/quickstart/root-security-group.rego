package gate.team.security_group

import rego.v1

# Demo convention: new security groups cannot be declared in the root module.
# A child module address does not prove that the source is approved.
check := [{
    "resource_address": rc.address,
    "status": "fail",
    "remediation": "Move the security group declaration into an approved module and inspect the replacement plan.",
    "message": "Declare this security group through the organization's approved module, not as a root resource.",
} |
    some rc in input.resource_changes
    rc.mode == "managed"
    rc.type == "aws_security_group"
    "create" in rc.change.actions
    object.get(rc, "module_address", "") == ""
    not startswith(rc.address, "module.")
]
