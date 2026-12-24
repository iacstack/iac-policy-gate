---
title: Approved modules
description: Block module sources or versions outside the company allowlist before apply.
url: /approved-modules/
weight: 16
---

[Learning path](../guides/#learning-path) · **Step 4/5**

**Before you start:** After you understand the three outcomes, combine Rego, a profile, and a deployment policy in one exercise.

From the checkout root, use the v1.2.0 binary and jq. See the [quickstart](../quickstart/) for setup and run both blocks in the same terminal.

## 1. Define what is approved {#step-1}

The profile selects the check. The Rego allowlist accepts only the declared source and version constraint for the fictional Contoso module. The same call name with a different source changes the result. The [deployment Rego](../decisions/) denies a finding or an inconclusive check.

~~~bash
lab=$(mktemp -d)
cat > "$lab/module-source.rego" <<'REGO'
package demo.modules

import rego.v1

# Replace these entries with approved sources and exact constraints.
approved := {"app.terraform.io/contoso/network/aws": "1.2.3"}
root := object.get(input, ["configuration", "root_module"], null)
calls := object.get(root, "module_calls", {}) if is_object(root)

check := [observation(name, calls[name]) | some name in object.keys(calls)] if {
    is_object(calls)
} else := [{
    "resource_address": "(root module)",
    "status": "indeterminate",
    "message": "The plan does not contain usable root configuration."
}]

observation(name, call) := result(name, "indeterminate", "Module source is missing.") if {
    not has_source(call)
} else := result(name, "pass", "Module source and version constraint match the allowlist.") if {
    approved[call.source] == object.get(call, "version_constraint", "")
} else := result(name, "fail", sprintf("Module source or version constraint is not approved: %s (%s).", [
    call.source, object.get(call, "version_constraint", "")
]))

has_source(call) if {
    is_object(call)
    is_string(call.source)
    trim_space(call.source) != ""
}

result(name, status, message) := {
    "resource_address": sprintf("module.%s", [name]),
    "status": status,
    "message": message
}
REGO

cat > "$lab/policy-gate.yaml" <<'YAML'
schema_version: "1"
policies:
  org.module.approved-source:
    file: module-source.rego
    query: data.demo.modules.check
    severity: high
profiles:
  approved-modules:
    include_rules: [org.module.approved-source]
YAML

cat > "$lab/deploy.rego" <<'REGO'
package deploy

import rego.v1

decision := {"action": "Deny", "reason": "An unapproved module source or version constraint was found."} if {
    some finding in input.report.findings
    finding.rule_id == "org.module.approved-source"
} else := {"action": "Deny", "reason": "The module source check was inconclusive."} if {
    input.report.summary.rules_indeterminate > 0
} else := {"action": "RequireApproval", "reason": "No blocked direct module call; this lab still requires review."}
REGO
~~~

## 2. Compare four synthetic plans {#step-2}

This command only changes configuration data in a local fixture. It does not download modules or run Terraform or apply.

~~~bash
(
  set -euo pipefail
  fixture=testdata/plan-pass.json

  # Synthetic plans only: no modules are downloaded or installed.
  jq '.configuration.root_module.module_calls = {
    network: {
      source: "app.terraform.io/contoso/network/aws",
      version_constraint: "1.2.3"
    }
  }' "$fixture" > "$lab/approved.json"
  jq '.configuration.root_module.module_calls.network.source =
      "registry.terraform.io/other/network/aws"' \
    "$lab/approved.json" > "$lab/external.json"
  jq '.configuration.root_module.module_calls.network.version_constraint = "9.9.9"' \
    "$lab/approved.json" > "$lab/wrong-version.json"
  jq 'del(.configuration.root_module.module_calls.network.source)' \
    "$lab/approved.json" > "$lab/missing-source.json"

  for scenario in approved external wrong-version missing-source; do
    printf '\n%s\n' "$scenario"
    ./bin/iac-policy-gate evaluate \
      --plan "$lab/$scenario.json" --config "$lab/policy-gate.yaml" \
      --profile approved-modules --deploy-policy "$lab/deploy.rego" \
      --deploy-context examples/deployment/uat-apply.json --format json \
      > "$lab/$scenario.report.json"

    jq '{observations: [.checks[].observations[] | {resource_address, status, message}],
         decision: (.deployment_decision | {action, reason})}' \
      "$lab/$scenario.report.json"
  done
)
~~~

## 3. Check the output {#step-3}

-   **approved:** the check passes; the lab policy still returns `RequireApproval`.
-   **external** and **wrong-version:** `Deny`; the message identifies `module.network` and the rejected source or version.
-   **missing-source:** the check is inconclusive, and the lab returns `Deny`.

<aside>This example covers direct root calls. It checks the <code>source</code> and <code>version_constraint</code> fields emitted by <a href="https://github.com/hashicorp/terraform/blob/v1.17.2/internal/command/jsonconfig/config.go">Terraform 1.17.2</a>; it does not inspect transitive dependencies or attest module contents. In CI, verify the emitted format and use a plan generated by the trusted runner.</aside>

<aside><strong>Before you move on:</strong> The approved module passes the check but still requires review in this example. An external source, an unapproved version, and a missing source return <code>Deny</code>.</aside>

<div class="pager"><a href="../decisions/">← Deployment decisions</a><a href="../pipelines/">CI integration →</a></div>
