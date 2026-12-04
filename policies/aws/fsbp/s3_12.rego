package gate.aws.fsbp.s3_12

import rego.v1
import data.gate.aws.fsbp.common as plan

check := array.concat([obs |
	some rc in plan.managed({"aws_s3_bucket_ownership_controls"})
	obs := ownership(rc)
], [obs |
	some rc in plan.managed({"aws_s3_bucket_acl"})
	obs := acl(rc)
])

ownership(rc) := plan.obs(rc, "pass", "The planned bucket ownership control disables ACLs.") if {
	plan.value(rc, ["rule", 0, "object_ownership"]) == "BucketOwnerEnforced"
} else := plan.obs(rc, "indeterminate", "This planned ownership setting does not prove whether an ACL is used to grant user access.")

acl(rc) := plan.obs(rc, "fail", "The planned bucket ACL explicitly grants access with a public or broadly authenticated canned ACL.") if {
	plan.value(rc, ["acl"]) in {"public-read", "public-read-write", "authenticated-read"}
} else := plan.obs(rc, "indeterminate", "This ACL resource alone does not establish whether bucket user access relies on ACL permissions.")
