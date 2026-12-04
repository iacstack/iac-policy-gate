package gate.aws.fsbp.elasticache_7

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_elasticache_cluster"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The cache cluster specifies a custom subnet group.") if {
	name := plan.value(rc, ["subnet_group_name"])
	is_string(name)
	trim_space(name) != ""
	name != "default"
} else := plan.obs(rc, "fail", "The cache cluster specifies the default subnet group.") if {
	plan.value(rc, ["subnet_group_name"]) == "default"
} else := plan.obs(rc, "indeterminate", "The plan does not establish a cache subnet group, including any value inherited from a replication group.")
