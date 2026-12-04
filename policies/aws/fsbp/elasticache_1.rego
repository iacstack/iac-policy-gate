package gate.aws.fsbp.elasticache_1

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_elasticache_cluster", "aws_elasticache_replication_group"})
	not plan.value(rc, ["engine"]) in {"memcached", "valkey"}
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The planned Redis OSS resource retains automatic snapshots for at least one day.") if {
	plan.value(rc, ["engine"]) == "redis"
	days := plan.value(rc, ["snapshot_retention_limit"])
	is_number(days)
	days >= 1
} else := plan.obs(rc, "fail", "The planned Redis OSS resource does not retain automatic snapshots for at least one day.") if {
	plan.value(rc, ["engine"]) == "redis"
	days := plan.value(rc, ["snapshot_retention_limit"])
	is_number(days)
	days < 1
} else := plan.obs(rc, "indeterminate", "The plan does not establish Redis OSS automatic snapshot retention, including any settings managed by a replication group.")
