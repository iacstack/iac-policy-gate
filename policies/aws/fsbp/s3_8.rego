package gate.aws.fsbp.s3_8

import rego.v1
import data.gate.aws.fsbp.common as plan

bucket_settings := plan.managed({"aws_s3_bucket_public_access_block"})

check := array.concat([observation |
	some rc in bucket_settings
	observation := block_result(rc)
], [observation |
	some rc in plan.managed({"aws_s3_bucket"})
	not known_settings_target(rc)
	observation := plan.obs(rc, "indeterminate", "No planned bucket-level public-access block can be associated with this bucket using a known identifier.")
])

known_settings_target(rc) if {
	some key in {"bucket", "id"}
	bucket := plan.value(rc, [key])
	is_string(bucket)
	bucket != ""
	some settings in bucket_settings
	plan.value(settings, ["bucket"]) == bucket
}

block_result(rc) := plan.obs(rc, "fail", "One or more planned bucket-level Block Public Access flags are disabled; this does not establish effective public access.") if {
	some key in plan.public_block_keys
	plan.value(rc, [key]) == false
} else := plan.obs(rc, "pass", "The plan enables all four bucket-level Block Public Access flags.") if {
	every key in plan.public_block_keys {
		plan.value(rc, [key]) == true
	}
} else := plan.obs(rc, "indeterminate", "The plan does not establish all four bucket-level Block Public Access flags.")
