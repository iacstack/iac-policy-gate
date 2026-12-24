package gate.aws.fsbp.ec2_19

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

result(rc, sources) := object.union(plan.obs(rc, "fail", "A planned unrestricted ingress rule includes at least one AWS-designated high-risk TCP port."), {
	"remediation": "Restrict inbound sources and ports to the required clients and services, then review the new plan.",
}) if {
	some path in sources
	unrestricted(rc, path)
	disallowed(rc, path)
} else := plan.obs(rc, "indeterminate", "No matching violation was proven; the plan does not establish all effective security group ingress.")

disallowed(rc, path) if {
	protocol(rc, path) in {"-1", -1, "all"}
}

blocked := {20, 21, 22, 23, 25, 110, 135, 143, 445, 1433, 1434, 3000, 3306, 3389, 4333, 5000, 5432, 5500, 5601, 8080, 8088, 8888, 9200, 9300}

disallowed(rc, path) if {
	protocol(rc, path) in {"tcp", "6", 6}
	from := plan.value(rc, array.concat(path, ["from_port"]))
	to := plan.value(rc, array.concat(path, ["to_port"]))
	is_number(from)
	is_number(to)
	some port in blocked
	from <= port
	port <= to
}
