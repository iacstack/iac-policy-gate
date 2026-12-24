---
title: From plan to two warnings
description: Evaluate a sample plan and see two warnings without provisioning AWS resources.
url: /quickstart/
weight: 13
---

[Learning path](../guides/#learning-path) · **Step 1/5**

**Before you start:** Use Bash and jq. Install the binary once in this step.

**macOS:** the published archives are Linux amd64/arm64 only. Use a Linux container/VM or follow [Build from source](../build/) on a Mac with the Go version in the release’s `go.mod`; there is no official macOS binary in v1.2.0.

## 1. Fork the repository {#step-1}

Fork [IaC Policy Gate](https://github.com/iacstack/iac-policy-gate) on your Git host. If you use a different host, import a copy of the repository. Check out your fork locally and open a terminal at its root. The checkout already contains the sample plan, profile and rules.

## 2. Put the binary in your checkout {#step-2}

A fork copies the Git files. Do not rely on upstream release downloads appearing in the fork. Use the [official v1.2.0 binary](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.0) and install it in `bin/` in the checkout without committing the executable. On Linux or WSL, with curl, tar, sha256sum and jq:

~~~bash
set -e
case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "Unsupported Linux architecture" >&2; exit 1 ;;
esac

version=v1.2.0
archive="iac-policy-gate_${version}_linux_${arch}.tar.gz"
base="https://github.com/iacstack/iac-policy-gate/releases/download/$version"
bin_dir="$PWD/bin"
download_dir=$(mktemp -d)
mkdir -p "$bin_dir"
(
  cd "$download_dir"
  curl -fLO "$base/$archive"
  curl -fLO "$base/SHA256SUMS"
  sha256sum --ignore-missing -c SHA256SUMS &&
    tar -xzf "$archive" -C "$bin_dir"
)
./bin/iac-policy-gate --version
~~~

You do not need Go, Terraform or an AWS account for this local test.

## 3. Inspect the sample plan {#plan}

The <a href="../examples/security-group/security-group.plan.json" download>sample JSON</a> proposes a root-level security group with SSH on **port 22** open to **`0.0.0.0/0`**. AWS rule `EC2.19` flags the exposure. Team rule `org.sg.root-resource` flags direct declaration outside a child module. It does not verify child-module provenance.

## 4. Run the local test {#evaluate}

~~~bash
./bin/iac-policy-gate evaluate \
  --plan examples/quickstart/security-group.plan.json \
  --config ./policy-gate.quickstart.yaml \
  --profile quickstart \
  --decision-policy ./examples/quickstart/monitor.yaml \
  --format json > policy-report.json

jq '{recommendation: .advisory.recommendation,
     findings: [.findings[] | {rule_id, severity, resource_address, message}],
     reasons: [.advisory.reasons[] | {rule_id, action}]}' policy-report.json
~~~

`evaluate` does not take your fork URL. It reads the local `--config` in the checkout and selects `--profile quickstart` from that YAML.

~~~text
{
  "recommendation": "warn",
  "findings": [
    {
      "rule_id": "EC2.19",
      "severity": "critical",
      "resource_address": "aws_security_group.quickstart",
      "message": "A planned unrestricted ingress rule includes at least one AWS-designated high-risk TCP port."
    },
    {
      "rule_id": "org.sg.root-resource",
      "severity": "high",
      "resource_address": "aws_security_group.quickstart",
      "message": "Declare this security group through the organization's approved module, not as a root resource."
    }
  ],
  "reasons": [
    {
      "rule_id": "EC2.19",
      "action": "warn"
    },
    {
      "rule_id": "org.sg.root-resource",
      "action": "warn"
    }
  ]
}
~~~

`findings[].message` explains why each rule triggered. In this plan, `EC2.19` flags SSH open to the internet, and `org.sg.root-resource` flags the security group declared directly in the root module. Both messages refer to the same resource.

<aside><code>critical</code> and <code>high</code> are the underlying severities. The demo policy returns <code>warn</code>; this local test neither blocks a pipeline nor applies resources.</aside>

## Optional preview: read the decision for the same plan {#decision}

On a first pass, stop after confirming the two warnings. Continue to [Rules and profiles](../policies/) and return to this preview later.

Run again with the deployment policy in Rego. The monitoring advisory is still `warn`, but the deployment policy reads the findings and returns `Deny` for the critical exposure. These are separate output fields.

~~~bash
./bin/iac-policy-gate evaluate \
  --plan examples/quickstart/security-group.plan.json \
  --config ./policy-gate.quickstart.yaml \
  --profile quickstart \
  --decision-policy ./examples/quickstart/monitor.yaml \
  --deploy-policy ./examples/deployment/deploy.rego \
  --deploy-context ./examples/deployment/uat-apply.json \
  --format json > deployment-report.json

jq '{advisory: .advisory.recommendation,
     action: .deployment_decision.action,
     reason: .deployment_decision.reason,
     findings: [.findings[] | {rule_id, severity, resource_address, message}]}' deployment-report.json
~~~

<aside><strong>What the next step reads:</strong> <code>.advisory.recommendation</code> is advisory; <code>.deployment_decision.action</code> drives the workflow route. The reason is in <code>.deployment_decision.reason</code>. The Gate can return <code>Deny</code> with exit zero; the pipeline reads the field and stops.</aside>

See the [complete GitHub Actions workflow and all three routes](../pipelines/#github-actions).

<aside><strong>Before you move on:</strong> The security group plan shows both findings with messages and a <code>warn</code> advisory. The <code>Deny</code> decision at the end is an optional preview.</aside>

<div class="pager"><a href="../guides/#learning-path">← Learning path</a><a href="../policies/">Rules and profiles →</a></div>
