package iam.grants

import rego.v1
import data.iam.documents as doc
import data.parameters as params

items := doc.items({"identity", "resource"})

# Each rule reports at most one deterministic match per statement.
# Evidence comes from the rule vocabulary or configured patterns, never
# from arbitrary text in the policy.
actions(s) := {lower(a) | some a in doc.values(s.Action)}

valid_list(key, pattern) if {
	object.keys(params) == {key}
	is_array(params[key])
	count(params[key]) > 0
	every v in params[key] { is_string(v); regex.match(pattern, lower(v)) }
}

wildcards := [wildcard(i) | some i in items] if {
	valid_list("services", "^[a-z0-9-]{1,64}$")
}

wildcard(i) := doc.unknown(i) if { not doc.valid(i) }
else := doc.fail(i, "Allow includes every action.", "*") if {
	i.s.Effect == "Allow"
	"*" in actions(i.s)
} else := doc.fail(i, "Allow includes all operations for a selected service.", matches[0]) if {
	i.s.Effect == "Allow"
	matches := sort({a |
		some service in params.services
		a := concat("", [lower(service), ":*"])
		a in actions(i.s)
	})
	count(matches) > 0
} else := doc.ok(i)

# Only flag exact actions whose service authorization table was reviewed.
# Wildcards required by list/describe APIs are not generic violations.
resources := [resource(i) | some i in items] if {
	valid_list("scopable", "^[a-z0-9-]{1,64}:[a-z0-9]{1,128}$")
}

resource(i) := doc.unknown(i) if { not doc.valid(i) }
else := doc.fail(i, "Allow uses Resource * for a configured resource-scopable action.", matches[0]) if {
	i.s.Effect == "Allow"
	"*" in doc.values(i.s.Resource)
	matches := sort(actions(i.s) & {lower(a) | some a in params.scopable})
	count(matches) > 0
} else := doc.ok(i)

# Inputs are restricted to IAM action tokens before glob evaluation.
covers(pattern, literal) if glob.match(pattern, [], literal)

pass_role := [pass(i) | some i in items]

pass(i) := doc.unknown(i) if { not doc.valid(i) }
else := doc.fail(i, "Allow covers iam:PassRole with a wildcard resource.", "iam:passrole") if {
	i.s.Effect == "Allow"
	some a in actions(i.s)
	covers(a, "iam:passrole")
	some resource in doc.values(i.s.Resource)
	broad_role(resource)
} else := doc.ok(i)

broad_role(resource) if resource == "*"
broad_role(resource) if {
	regex.match(`^arn:[^:]+:iam::[^:]+:role/`, resource)
	regex.match("[?*]", resource)
}

negative := [complement(i) | some i in items]

complement(i) := doc.unknown(i) if { not doc.valid(i) }
else := doc.fail(i, "Allow uses NotAction or NotResource and needs an explicit scope review.", "") if {
	i.s.Effect == "Allow"
	count(object.keys(i.s) & {"NotAction", "NotResource"}) > 0
} else := doc.ok(i)

restricted := [restriction(i) | some i in items] if {
	valid_list("blocked", "^[a-z0-9-]{1,64}:[a-z0-9*?]{1,128}$")
}

restriction(i) := doc.unknown(i) if { not doc.valid(i) }
else := doc.fail(i, "Allow matches an organization-restricted action pattern.", matches[0]) if {
	i.s.Effect == "Allow"
	matches := sort({pattern |
		some p in params.blocked
		pattern := lower(p)
		some a in actions(i.s)
		overlap(a, pattern)
	})
	count(matches) > 0
} else := doc.ok(i)

overlap(a, pattern) if covers(pattern, a)
overlap(a, pattern) if covers(a, pattern)
