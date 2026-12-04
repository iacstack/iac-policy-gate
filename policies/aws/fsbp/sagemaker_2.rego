package gate.aws.fsbp.sagemaker_2

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_sagemaker_notebook_instance"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The notebook specifies the identifier of a customer VPC subnet.") if {
	subnet := plan.value(rc, ["subnet_id"])
	plan.subnet_id(subnet)
} else := plan.obs(rc, "fail", "The planned notebook has no subnet assignment and uses the SageMaker-managed network.") if {
	is_object(object.get(rc.change, "after", null))
	not plan.unresolved(rc, ["subnet_id"])
	plan.value(rc, ["subnet_id"]) in {null, ""}
} else := plan.obs(rc, "indeterminate", "The plan does not establish a customer VPC subnet for the notebook.")
