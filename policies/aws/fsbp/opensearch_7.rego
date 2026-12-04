package gate.aws.fsbp.opensearch_7

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_opensearch_domain"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The plan enables fine-grained access control.") if {
	plan.value(rc, ["advanced_security_options",0,"enabled"]) == true
} else := plan.obs(rc, "fail", "The plan disables fine-grained access control.") if {
	plan.value(rc, ["advanced_security_options",0,"enabled"]) == false
} else := plan.obs(rc, "indeterminate", "The plan does not establish whether the domain enables fine-grained access control.")
