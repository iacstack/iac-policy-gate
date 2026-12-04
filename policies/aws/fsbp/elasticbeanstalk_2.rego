package gate.aws.fsbp.elasticbeanstalk_2

import rego.v1
import data.gate.aws.fsbp.common as plan
import data.gate.aws.fsbp.beanstalk_support as beanstalk

check := [obs |
	some rc in plan.managed({"aws_elastic_beanstalk_environment"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The environment enables managed minor or patch platform updates and specifies a preferred update start time.") if {
	beanstalk.option(rc, "aws:elasticbeanstalk:managedactions", "ManagedActionsEnabled") == "true"
	beanstalk.option(rc, "aws:elasticbeanstalk:managedactions:platformupdate", "UpdateLevel") in {"minor", "patch"}
	preferred_time := beanstalk.option(rc, "aws:elasticbeanstalk:managedactions", "PreferredStartTime")
	is_string(preferred_time)
	regex.match("^(Mon|Tue|Wed|Thu|Fri|Sat|Sun):([01][0-9]|2[0-3]):[0-5][0-9]$", preferred_time)
} else := plan.obs(rc, "fail", "The environment explicitly disables managed platform updates.") if {
	beanstalk.option(rc, "aws:elasticbeanstalk:managedactions", "ManagedActionsEnabled") == "false"
} else := plan.obs(rc, "indeterminate", "The plan does not establish explicit managed platform update settings; an application bundle or template may also contribute settings.")
