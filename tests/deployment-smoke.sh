#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
bin="${IAC_POLICY_GATE_BIN:-$PWD/bin/iac-policy-gate}"
policy=examples/deployment/deploy.rego
for pair in 'plan-pass uat-apply Allow' 'plan-pass production-apply RequireApproval' 'plan-fail uat-apply Deny'; do
  read -r plan context expected <<< "$pair"
  "$bin" evaluate --plan "testdata/$plan.json" --format json \
    --deploy-policy "$policy" --deploy-context "examples/deployment/$context.json" |
    jq -e --arg action "$expected" '.deployment_decision.action == $action and (.deployment_decision.policy_digest | test("^sha256:[0-9a-f]{64}$"))' >/dev/null
done
"$bin" evaluate --plan testdata/plan-pass.json --format json |
  jq -e 'has("deployment_decision") | not' >/dev/null
printf '%s\n' 'Deployment policy smoke checks passed'
