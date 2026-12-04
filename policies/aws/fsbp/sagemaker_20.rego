package gate.aws.fsbp.sagemaker_20

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed_awscc({"awscc_sagemaker_model_explainability_job_definition"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The planned job definition enables network isolation.") if {
	plan.value(rc, ["network_config","enable_network_isolation"]) == true
} else := plan.obs(rc, "fail", "The planned job definition disables network isolation.") if {
	plan.value(rc, ["network_config","enable_network_isolation"]) == false
} else := plan.obs(rc, "indeterminate", "The plan does not establish the job definition's network isolation setting.")
