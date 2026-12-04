package gate.aws.fsbp.s3_24

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_s3control_multi_region_access_point"})
	obs := plan.public_block(rc, ["details", 0, "public_access_block"])
]
