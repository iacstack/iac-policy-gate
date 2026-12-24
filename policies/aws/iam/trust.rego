package iam.trust

import rego.v1
import data.iam.documents as doc

check := [assess(i) | some i in doc.items({"trust"})]

broad(s) if s.Principal == "*"
broad(s) if "*" in doc.values(s.Principal.AWS)

# A positive equality on a fixed organization or principal ARN limits the
# wildcard. Do not treat IfExists, negative operators or arbitrary condition
# keys as equivalent. No condition values enter evidence.
restricted(s) if {
	some op, clauses in s.Condition
	some key, value in clauses
	positive(op, lower(key), doc.values(value))
}

positive(op, key, vs) if {
	op == "StringEquals"
	key == "aws:principalorgid"
	every v in vs { is_string(v); regex.match("^o-[a-z0-9]{10,32}$", v) }
}

positive(op, key, vs) if {
	op in {"ArnEquals", "StringEquals"}
	key == "aws:principalarn"
	every v in vs {
		is_string(v)
		regex.match(`^arn:aws[a-z-]*:iam::[0-9]{12}:(root|(role|user)/[A-Za-z0-9+=,.@_/-]+)$`, v)
	}
}

unrestricted(s) if {
	count(s.Condition) == 1
	some op, clauses in s.Condition
	op in {"StringLike", "ArnLike"}
	count(clauses) == 1
	some k, v in clauses
	lower(k) == "aws:principalarn"
	"*" in doc.values(v)
}

assess(i) := doc.unknown(i) if { not doc.valid(i) }
else := doc.ok(i) if { i.s.Effect == "Deny" }
else := doc.ok(i) if { not broad(i.s) }
else := doc.result(i, "fail", "Wildcard trust principal has no condition.", "", "absent") if {
	not i.s.Condition
} else := doc.result(i, "fail", "Wildcard trust principal has only a wildcard principal ARN test.", "", "unrestricted") if {
	unrestricted(i.s)
} else := doc.result(i, "pass", "", "", "restricted") if {
	restricted(i.s)
} else := doc.result(i, "indeterminate", "The effect of the trust conditions on the wildcard principal is unclassified.", "", "unclassified")
