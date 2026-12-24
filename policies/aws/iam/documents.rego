package iam.documents

import rego.v1

# This is the supported statement subset, not the AWS policy grammar.
# A malformed sibling must not hide an observable violation.
statements(doc) := doc.policy.Statement if {
	valid_envelope(doc.policy)
	is_array(doc.policy.Statement)
	count(doc.policy.Statement) > 0
} else := [doc.policy.Statement] if {
	valid_envelope(doc.policy)
	is_object(doc.policy.Statement)
} else := []

valid_envelope(p) if {
	is_object(p)
	count(object.keys(p) - {"Statement", "Version", "Id"}) == 0
	object.get(p, "Version", "2012-10-17") in {"2012-10-17", "2008-10-17"}
	is_string(object.get(p, "Id", ""))
}

items(kinds) := array.concat(known, missing) if {
	is_array(input.documents)
	known := [{"doc":doc, "index":i, "s":s} |
		some doc in input.documents
		doc.kind in kinds
		some i, s in statements(doc)
	]
	missing := [{"doc":doc, "index":null, "s":null} |
		some doc in input.documents
		doc.kind in kinds
		count(statements(doc)) == 0
	]
}

values(v) := v if is_array(v)
else := [v]

strings(v) if {
	count(values(v)) > 0
	every item in values(v) {
		is_string(item)
		trim_space(item) != ""
	}
}

valid(item) if {
	s := item.s
	is_object(s)
	count(object.keys(s) - {"Sid", "Effect", "Action", "NotAction", "Resource", "NotResource", "Principal", "Condition"}) == 0
	is_string(object.get(s, "Sid", ""))
	s.Effect in {"Allow", "Deny"}
	count(object.keys(s) & {"Action", "NotAction"}) == 1
	actions := object.get(s, "Action", object.get(s, "NotAction", null))
	strings(actions)
	every a in values(actions) {
		regex.match(`^(\*|[a-zA-Z0-9-]{1,64}:[a-zA-Z0-9*?]{1,128})$`, a)
	}
	valid_scope(item.doc.kind, s)
	valid_condition(s)
}

valid_scope(kind, s) if {
	kind == "trust"
	count(object.keys(s) & {"Resource", "NotResource", "NotAction"}) == 0
	principal(s.Principal)
	every action in values(s.Action) {
		lower(action) in {"sts:assumerole", "sts:assumerolewithsaml", "sts:assumerolewithwebidentity", "sts:tagsession", "sts:setsourceidentity"}
	}
}

valid_scope(kind, s) if {
	kind in {"identity", "resource"}
	count(object.keys(s) & {"Resource", "NotResource"}) == 1
	strings(object.get(s, "Resource", object.get(s, "NotResource", null)))
	valid_principal(kind, s)
}

valid_principal(kind, s) if { kind == "identity"; not "Principal" in object.keys(s) }
valid_principal(kind, s) if { kind == "resource"; principal(s.Principal) }

principal(v) if v == "*"
principal(v) if {
	is_object(v)
	count(v) > 0
	every k, p in v {
		k in {"AWS", "Service", "Federated", "CanonicalUser"}
		strings(p)
	}
}

valid_condition(s) if { not "Condition" in object.keys(s) }
valid_condition(s) if {
	is_object(s.Condition)
	count(s.Condition) > 0
	every op, clauses in s.Condition {
		trim_space(op) != ""
		is_object(clauses)
		count(clauses) > 0
		every key, v in clauses {
			trim_space(key) != ""
			count(values(v)) > 0
			every x in values(v) { type_name(x) in {"string", "number", "boolean"} }
		}
	}
}

condition(s) := "present" if s.Condition
else := "absent"

result(item, status, message, action, class) := {
	"resource_address":item.doc.address,
	"attribute":item.doc.attribute,
	"status":status,
	"message":message,
	"evidence":{"document_type":item.doc.kind, "statement_index":item.index, "action":action, "condition":class},
}

unknown(item) := result(item, "indeterminate", "A rendered document or supported statement is unavailable, masked or malformed.", "", "unclassified")
ok(item) := result(item, "pass", "", "", condition(item.s))
fail(item, msg, action) := result(item, "fail", msg, action, condition(item.s))
