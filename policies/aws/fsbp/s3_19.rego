package gate.aws.fsbp.s3_19

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_s3_access_point"})
	obs := plan.public_block(rc, ["public_access_block_configuration"])
]
