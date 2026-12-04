package gate.aws.fsbp.eks_1

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_eks_cluster"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The EKS API endpoint public-access setting is disabled.") if {
	plan.value(rc, ["vpc_config",0,"endpoint_public_access"]) == false
} else := plan.obs(rc, "fail", "The EKS API endpoint is configured for public access, regardless of CIDR restrictions.") if {
	plan.value(rc, ["vpc_config",0,"endpoint_public_access"]) in {true}
} else := plan.obs(rc, "indeterminate", "The plan does not establish whether the EKS API public endpoint is enabled.")
