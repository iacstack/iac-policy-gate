package gate.aws.fsbp.common

import rego.v1

aws_providers := {"registry.terraform.io/hashicorp/aws", "registry.opentofu.org/hashicorp/aws"}

managed(types) := managed_resources(types, aws_providers)

# Used only where the provider's delete handler disables a protective setting.
# State-only forget is not deletion; replacements use the planned after state.
managed_aws_deletions(types) := [rc |
	some rc in object.get(input, "resource_changes", [])
	rc.mode == "managed"
	object.get(rc, "provider_name", "") in aws_providers
	rc.type in types
	rc.change.actions == ["delete"]
]

# AWS Cloud Control uses different resource shapes from the standard AWS
# provider. Only rules that explicitly select that schema call this helper.
managed_awscc(types) := managed_resources(types, {"registry.terraform.io/hashicorp/awscc", "registry.opentofu.org/hashicorp/awscc"})

managed_resources(types, providers) := [rc |
	some rc in object.get(input, "resource_changes", [])
	rc.mode == "managed"
	object.get(rc, "provider_name", "") in providers
	rc.type in types
	rc.change.actions != ["delete"]
	not "forget" in rc.change.actions
]

subnet_id(value) if {
	is_string(value)
	regex.match("^(subnet-)([0-9a-f]{8}|[0-9a-f]{17})$", value)
}

# Terraform/OpenTofu mark unknown leaves or whole collections in after_unknown.
# Do not trust values under a true ancestor, even if after still contains one.
value(rc, path) := null if {
	unresolved(rc, path)
} else := object.get(after, path, null) if {
	after := object.get(rc.change, "after", null)
	is_object(after)
} else := null

unresolved(rc, path) if {
	object.get(rc.change, "after_unknown", {}) == true
}

unresolved(rc, path) if {
	mask := object.get(rc.change, "after_unknown", {})
	is_object(mask)
	some depth in numbers.range(1, count(path))
	seg := array.slice(path, 0, depth)
	object.get(mask, seg, false) == true
}

obs(rc, status, reason) := {"resource_address": rc.address, "status": status, "message": reason}

singleton(rc, path) if {
	values := value(rc, path)
	is_array(values)
	count(values) == 1
	is_object(values[0])
}

block_status(rc, path, keys) := "fail" if {
	singleton(rc, path)
	some key in keys
	value(rc, array.concat(path, [0, key])) == false
} else := "pass" if {
	singleton(rc, path)
	every key in keys {
		value(rc, array.concat(path, [0, key])) == true
	}
} else := "indeterminate"

public_block_keys := {"block_public_acls", "block_public_policy", "ignore_public_acls", "restrict_public_buckets"}

public_block(rc, path) := obs(rc, "fail", "One or more public-access blocking settings are disabled; this does not establish effective public access.") if {
	block_status(rc, path, public_block_keys) == "fail"
} else := obs(rc, "pass", "All four public-access blocking settings are enabled in the plan.") if {
	block_status(rc, path, public_block_keys) == "pass"
} else := obs(rc, "indeterminate", "The plan does not establish all four public-access blocking settings.")
