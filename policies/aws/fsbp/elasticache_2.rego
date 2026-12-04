package gate.aws.fsbp.elasticache_2

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_elasticache_cluster"})
	plan.value(rc, ["engine"]) != "memcached"
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The cache cluster enables automatic minor version upgrades.") if {
	plan.value(rc, ["engine"]) in {"redis", "valkey"}
	plan.value(rc, ["auto_minor_version_upgrade"]) == true
} else := plan.obs(rc, "fail", "The cache cluster disables automatic minor version upgrades.") if {
	plan.value(rc, ["engine"]) in {"redis", "valkey"}
	plan.value(rc, ["auto_minor_version_upgrade"]) == false
} else := plan.obs(rc, "indeterminate", "The plan does not establish the cache engine and its automatic minor version upgrade setting.")
