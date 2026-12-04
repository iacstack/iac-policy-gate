package gate.aws.fsbp.sagemaker_3

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_sagemaker_notebook_instance"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "Notebook users are not granted root access by the planned setting.") if {
	plan.value(rc, ["root_access"]) == "Disabled"
} else := plan.obs(rc, "fail", "The planned notebook setting grants root access to users.") if {
	plan.value(rc, ["root_access"]) == "Enabled"
} else := plan.obs(rc, "indeterminate", "The plan does not establish the notebook user's root access setting.")
