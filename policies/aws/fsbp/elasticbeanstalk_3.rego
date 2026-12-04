package gate.aws.fsbp.elasticbeanstalk_3

import rego.v1
import data.gate.aws.fsbp.common as plan
import data.gate.aws.fsbp.beanstalk_support as beanstalk

check := [obs |
	some rc in plan.managed({"aws_elastic_beanstalk_environment"})
	obs := result(rc)
]

result(rc) := plan.obs(rc, "pass", "The environment explicitly enables log streaming to CloudWatch.") if {
	beanstalk.option(rc, "aws:elasticbeanstalk:cloudwatch:logs", "StreamLogs") == "true"
} else := plan.obs(rc, "fail", "The environment explicitly disables log streaming to CloudWatch.") if {
	beanstalk.option(rc, "aws:elasticbeanstalk:cloudwatch:logs", "StreamLogs") == "false"
} else := plan.obs(rc, "indeterminate", "The plan does not establish the environment's log streaming setting; an application bundle or template may also contribute settings.")
