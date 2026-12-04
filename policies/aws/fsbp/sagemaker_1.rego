package gate.aws.fsbp.sagemaker_1

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_sagemaker_notebook_instance"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The notebook disables direct internet access.") if {
	plan.value(rc, ["direct_internet_access"]) == "Disabled"
} else := plan.obs(rc, "fail", "The notebook enables direct internet access.") if {
	plan.value(rc, ["direct_internet_access"]) == "Enabled"
} else := plan.obs(rc, "indeterminate", "The plan does not establish the notebook's direct internet setting.")
