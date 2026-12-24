package common.attributes

import rego.v1
import data.parameters as params

# Every target describes exactly one top-level planned attribute, per type
# and rule. Invalid configuration makes the selected query undefined.
valid_targets if {
	object.keys(params) == {"targets"}
	is_object(params.targets)
	count(params.targets) > 0
	every kind, t in params.targets {
		regex.match("^[A-Za-z0-9_-]+$", kind)
		is_object(t)
		is_string(t.attribute)
		regex.match("^[A-Za-z0-9_-]+$", t.attribute)
	}
}

targets := [{"rc": rc, "t": t} |
	some rc in object.get(input, "resource_changes", [])
	rc.mode == "managed"
	rc.change.actions != ["delete"]
	not "forget" in rc.change.actions
	t := params.targets[rc.type]
]

hidden(rc, path) if {
	some field in {"after_unknown", "after_sensitive"}
	mask := object.get(rc.change, field, {})
	mask != false
	not is_object(mask)
}

hidden(rc, path) if {
	some field in {"after_unknown", "after_sensitive"}
	mask := object.get(rc.change, field, {})
	is_object(mask)
	some depth in numbers.range(1, count(path))
	v := object.get(mask, array.slice(path, 0, depth), false)
	v != false
	not is_object(v)
}

# Scalar checks cannot establish a type or value from a partially masked
# object. For maps of tags, inspect only the requested key.
partial(rc, path) if {
	some field in {"after_unknown", "after_sensitive"}
	mask := object.get(rc.change, field, {})
	is_object(mask)
	walk(object.get(mask, path, false), [_, true])
}

readable(rc, attr) if {
	is_object(rc.change.after)
	attr in object.keys(rc.change.after)
	not hidden(rc, [attr])
}

result(rc, attr, status, msg) := {"resource_address": rc.address, "attribute": attr, "status": status, "message": msg}

unknown(rc, attr) := result(rc, attr, "indeterminate", "The planned attribute is missing, unknown or sensitive.")

names := [name(x.rc, x.t) | some x in targets] if {
	valid_targets
	every _, t in params.targets {
		object.keys(t) == {"attribute", "prefix"}
		is_string(t.prefix)
		trim_space(t.prefix) != ""
	}
}

name(rc, t) := unknown(rc, t.attribute) if {
	not readable(rc, t.attribute)
} else := unknown(rc, t.attribute) if {
	partial(rc, [t.attribute])
} else := result(rc, t.attribute, "pass", "") if {
	v := rc.change.after[t.attribute]
	is_string(v)
	startswith(v, t.prefix)
} else := result(rc, t.attribute, "fail", "The planned name does not use the required prefix.")

tags := [tag(x.rc, x.t.attribute, k) |
	some x in targets
	some k in x.t.keys
] if {
	valid_targets
	every _, t in params.targets {
		object.keys(t) == {"attribute", "keys"}
		is_array(t.keys)
		count(t.keys) > 0
		every k in t.keys {
			is_string(k)
			regex.match("^[a-zA-Z0-9_.:/-]{1,128}$", k)
		}
	}
}

tag(rc, attr, k) := unknown(rc, concat(".", [attr, k])) if {
	not readable(rc, attr)
} else := unknown(rc, concat(".", [attr, k])) if {
	hidden(rc, [attr, k])
} else := unknown(rc, concat(".", [attr, k])) if {
	partial(rc, [attr, k])
} else := result(rc, concat(".", [attr, k]), "pass", "") if {
	v := rc.change.after[attr][k]
	is_string(v)
	trim_space(v) != ""
} else := result(rc, concat(".", [attr, k]), "fail", sprintf("Required tag %s is missing or empty.", [k]))

inputs := [sanctioned(x.rc, x.t) | some x in targets] if {
	valid_targets
	every _, t in params.targets {
		count(object.keys(t) - {"attribute", "type", "allow", "pattern"}) == 0
		t.type in {"string", "number", "boolean"}
		valid_allow(t)
		valid_pattern(t)
	}
}

valid_allow(t) if {
	not "allow" in object.keys(t)
}

valid_allow(t) if {
	is_array(t.allow)
	count(t.allow) > 0
	every v in t.allow { type_name(v) == t.type }
}

valid_pattern(t) if {
	not "pattern" in object.keys(t)
}

valid_pattern(t) if {
	t.type == "string"
	is_string(t.pattern)
	regex.is_valid(t.pattern)
}

sanctioned(rc, t) := unknown(rc, t.attribute) if {
	not readable(rc, t.attribute)
} else := unknown(rc, t.attribute) if {
	partial(rc, [t.attribute])
} else := result(rc, t.attribute, "pass", "") if {
	v := rc.change.after[t.attribute]
	type_name(v) == t.type
	v in object.get(t, "allow", [v])
	matches(t, v)
} else := result(rc, t.attribute, "fail", "The planned input violates the configured type, allowlist or pattern.")

matches(t, v) if {
	not "pattern" in object.keys(t)
}

matches(t, v) if {
	is_string(v)
	regex.match(t.pattern, v)
}
