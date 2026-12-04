package gate.aws.fsbp.opensearch_2

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_opensearch_domain"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The OpenSearch domain specifies VPC subnets; this does not evaluate subnet routing.") if {
	plan.singleton(rc, ["vpc_options"])
	subnets := plan.value(rc, ["vpc_options", 0, "subnet_ids"])
	is_array(subnets)
	count(subnets) > 0
	some i, _ in subnets
	subnet := plan.value(rc, ["vpc_options", 0, "subnet_ids", i])
	plan.subnet_id(subnet)
} else := plan.obs(rc, "fail", "The planned OpenSearch domain has no VPC options and uses a public service endpoint.") if {
	is_object(object.get(rc.change, "after", null))
	not plan.unresolved(rc, ["vpc_options"])
	plan.value(rc, ["vpc_options"]) in {[], null}
} else := plan.obs(rc, "indeterminate", "The plan does not establish the domain's placement in a VPC.")
