package common.modules

import rego.v1
import data.parameters as params

# Compare whole components. Never strip userinfo, decode percent escapes,
# follow redirects or merge arbitrary Git paths with registry addresses.
segment := `[A-Za-z0-9_-][A-Za-z0-9_.-]*`
host := `[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)+`
git_pattern := concat("", [`^(?:git::https://|git::ssh://git@)(`, host, `)/(`, segment, `)/(`, segment, `)(?:\?ref=([A-Za-z0-9_./-]+))?$`])
registry_pattern := concat("", [`^(`, host, `)/(`, segment, `)/(`, segment, `)/(`, segment, `)$`])

valid_config if {
	object.keys(params) == {"approved"}
	is_array(params.approved)
	count(params.approved) > 0
	every a in params.approved {
		is_object(a)
		regex.match(concat("", ["^", host, "$"]), a.host)
		a.host == lower(a.host)
		every k in {"org", "repo"} { regex.match(concat("", ["^", segment, "$"]), a[k]) }
		valid_pin(a)
	}
}

valid_pin(a) if {
	a.kind == "git"
	count(object.keys(a) - {"kind","host","org","repo","ref"}) == 0
	regex.match("^[A-Za-z0-9_./-]+$", object.get(a, "ref", "optional"))
}

valid_pin(a) if {
	a.kind == "registry"
	count(object.keys(a) - {"kind","host","org","repo","provider","constraint"}) == 0
	regex.match(concat("", ["^", segment, "$"]), a.provider)
	trim_space(object.get(a, "constraint", "optional")) != ""
}

source(call) := {"kind":"git","host":lower(m[1]),"org":m[2],"repo":trim_suffix(m[3], ".git"),"pin":m[4]} if {
	is_string(call.source)
	m := regex.find_all_string_submatch_n(git_pattern, call.source, 1)[0]
} else := {"kind":"registry","host":lower(m[1]),"org":m[2],"repo":m[3],"provider":m[4],"pin":object.get(call, "version_constraint", "")} if {
	is_string(call.source)
	m := regex.find_all_string_submatch_n(registry_pattern, call.source, 1)[0]
}

same(a, s) if {
	a.kind == s.kind
	a.host == s.host
	a.org == s.org
	a.repo == s.repo
	object.get(a, "provider", "") == object.get(s, "provider", "")
}

pin(a) := object.get(a, "ref", "") if a.kind == "git"
else := object.get(a, "constraint", "")

root := object.get(input, ["configuration", "root_module"], null)

# Only descend through module_calls.<name>.module, never arbitrary expressions.
module_path(path) if {
	count(path) % 3 == 0
	every i, k in path { valid_step(i, k) }
}

valid_step(i, k) if { i % 3 == 0; k == "module_calls" }
valid_step(i, k) if { i % 3 == 1; is_string(k) }
valid_step(i, k) if { i % 3 == 2; k == "module" }

calls := {address: call |
	walk(root, [path, block])
	module_path(path)
	is_object(block)
	is_object(block.module_calls)
	some name, call in block.module_calls
	parents := [sprintf("module.%s", [k]) | some i, k in path; i % 3 == 1]
	address := concat(".", array.concat(parents, [sprintf("module.%s", [name])]))
}

observation(addr, status, msg) := {"resource_address":addr, "attribute":"source", "status":status, "message":msg}

unresolved(addr) := observation(addr, "indeterminate", "Module source, child configuration or required revision evidence is unavailable or unsupported.")

unavailable(c) if {
	some key in {"source_sensitive","source_unknown","version_constraint_unknown","version_constraint_sensitive","sensitive","unknown"}
	object.get(c, key, false) != false
}

invalid_block(block) if { not is_object(block) }
invalid_block(block) if { is_object(block); not is_object(object.get(block, "module_calls", {})) }

evaluate(addr, c) := unresolved(addr) if {
	not is_object(c)
} else := unresolved(addr) if {
	unavailable(c)
} else := unresolved(addr) if {
	not source(c)
} else := observation(addr, "fail", "The declared module origin is outside the approved list.") if {
	count({a | some a in params.approved; same(a, source(c))}) == 0
} else := unresolved(addr) if {
	invalid_block(object.get(c, "module", null))
} else := observation(addr, "pass", "") if {
	some a in params.approved
	same(a, source(c))
	pin(a) == ""
} else := unresolved(addr) if {
	not known_pin(source(c))
} else := observation(addr, "pass", "") if {
	some a in params.approved
	same(a, source(c))
	pin(a) == source(c).pin
} else := observation(addr, "fail", "The declared version constraint or Git ref is outside the approved list.")

known_pin(s) if { is_string(s.pin); trim_space(s.pin) != "" }

# An address is evidence of a call even if its configuration is absent.
# Ignore count and for_each indices only in the lookup, never in source matching.
orphan := {addr |
	some rc in object.get(input, "resource_changes", [])
	is_string(rc.module_address)
	addr := regex.replace(rc.module_address, `\[(?:[0-9]+|"(?:[^"\\]|\\.)*")\]`, "")
	not addr in object.keys(calls)
}

check := [unresolved("(root module)")] if {
	valid_config
	invalid_block(root)
} else := array.concat([evaluate(addr, c) | some addr, c in calls], [unresolved(a) | some a in orphan]) if {
	valid_config
}
