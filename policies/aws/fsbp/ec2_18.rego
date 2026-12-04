package gate.aws.fsbp.ec2_18

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_security_group", "aws_default_security_group", "aws_security_group_rule", "aws_vpc_security_group_ingress_rule"})
	not egress_only(rc)
	sources := ingress_paths(rc)
	obs := result(rc, sources)
]

egress_only(rc) if {
	rc.type == "aws_security_group_rule"
	plan.value(rc, ["type"]) == "egress"
}

# Match inline, legacy standalone and VPC standalone rule representations. An
# individual group/rule in a plan cannot establish the deployed group’s full ingress.
ingress_paths(rc) := [["ingress", i] |
	blocks := plan.value(rc, ["ingress"])
	is_array(blocks)
	some i, _ in blocks
] if {
	rc.type in {"aws_security_group", "aws_default_security_group"}
} else := [[]] if {
	rc.type == "aws_security_group_rule"
	plan.value(rc, ["type"]) == "ingress"
} else := [[]] if {
	rc.type == "aws_vpc_security_group_ingress_rule"
} else := []

cidrs(rc, path) := {cidr |
	some key in {"cidr_blocks", "ipv6_cidr_blocks"}
	values := plan.value(rc, array.concat(path, [key]))
	is_array(values)
	some i, _ in values
	cidr := plan.value(rc, array.concat(path, [key, i]))
} | {cidr |
	some key in {"cidr_ipv4", "cidr_ipv6"}
	cidr := plan.value(rc, array.concat(path, [key]))
}

unrestricted(rc, path) if {
	some cidr in cidrs(rc, path)
	is_string(cidr)
	net.cidr_is_valid(cidr)
	some unrestricted_range in {"0.0.0.0/0", "::/0"}
	net.cidr_contains(cidr, unrestricted_range)
}

protocol(rc, path) := plan.value(rc, array.concat(path, ["ip_protocol"])) if {
	rc.type == "aws_vpc_security_group_ingress_rule"
} else := plan.value(rc, array.concat(path, ["protocol"]))

result(rc, sources) := plan.obs(rc, "fail", "A planned unrestricted TCP ingress rule permits ports outside the default 80/443 allowlist.") if {
	some path in sources
	unrestricted(rc, path)
	disallowed(rc, path)
} else := plan.obs(rc, "indeterminate", "No matching violation was proven; the plan does not establish all effective security group ingress.")

disallowed(rc, path) if {
	protocol(rc, path) in {"-1", -1, "all"}
}

disallowed(rc, path) if {
	protocol(rc, path) in {"tcp", "6", 6}
	from := plan.value(rc, array.concat(path, ["from_port"]))
	to := plan.value(rc, array.concat(path, ["to_port"]))
	is_number(from)
	is_number(to)
	from <= to
	not [from, to] in {[80, 80], [443, 443]}
}
