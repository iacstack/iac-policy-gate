package gate.aws.fsbp.cloudfront_1

import rego.v1
import data.gate.aws.fsbp.common as plan

check := [obs |
	some rc in plan.managed({"aws_cloudfront_distribution"})
	not custom_origins_only(rc)
	obs := result(rc)
]

origin_indexes(rc) := {i |
	origins := plan.value(rc, ["origin"])
	is_array(origins)
	some i, _ in origins
}

s3_origin(rc, i) if {
	plan.singleton(rc, ["origin", i, "s3_origin_config"])
}

s3_origin(rc, i) if {
	attached_oac_type(rc, i, "s3")
}

attached_oac_type(rc, i, kind) if {
	id := plan.value(rc, ["origin", i, "origin_access_control_id"])
	is_string(id)
	id != ""
	some oac in plan.managed({"aws_cloudfront_origin_access_control"})
	plan.value(oac, ["id"]) == id
	plan.value(oac, ["origin_access_control_origin_type"]) == kind
}

custom_origin(rc, i) if {
	not s3_origin(rc, i)
	plan.singleton(rc, ["origin", i, "custom_origin_config"])
}

custom_origin(rc, i) if {
	not s3_origin(rc, i)
	plan.singleton(rc, ["origin", i, "vpc_origin_config"])
}

custom_origin(rc, i) if {
	not s3_origin(rc, i)
	some kind in {"lambda", "mediapackagev2", "mediastore"}
	attached_oac_type(rc, i, kind)
}

custom_origins_only(rc) if {
	indexes := origin_indexes(rc)
	count(indexes) > 0
	every i in indexes {
		custom_origin(rc, i)
	}
}

s3_origins_only(rc) if {
	indexes := origin_indexes(rc)
	count(indexes) > 0
	every i in indexes {
		s3_origin(rc, i)
	}
}

result(rc) := plan.obs(rc, "indeterminate", "The plan does not prove exclusively S3 origins, so applicability of the default root object control is unresolved.") if {
	not s3_origins_only(rc)
} else := plan.obs(rc, "pass", "The planned S3-origin distribution specifies a default root object.") if {
	root := plan.value(rc, ["default_root_object"])
	is_string(root)
	trim_space(root) != ""
} else := plan.obs(rc, "fail", "The planned S3-origin distribution does not specify a default root object.") if {
	not plan.unresolved(rc, ["default_root_object"])
	root := plan.value(rc, ["default_root_object"])
	root == null
} else := plan.obs(rc, "fail", "The planned S3-origin distribution does not specify a default root object.") if {
	root := plan.value(rc, ["default_root_object"])
	is_string(root)
	trim_space(root) == ""
} else := plan.obs(rc, "indeterminate", "The plan does not establish the distribution's default root object.")
