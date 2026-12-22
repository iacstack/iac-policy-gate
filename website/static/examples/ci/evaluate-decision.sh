#!/usr/bin/env bash
# Evaluate and verify the report. This script does not approve or apply.
set -euo pipefail
if [[ $# != 6 ]]; then
  printf '%s\n' 'Usage: evaluate-decision.sh PLAN_JSON CONFIG PROFILE DEPLOY_REGO CONTEXT_JSON REPORT_JSON' >&2
  exit 2
fi
plan=$1 config=$2 profile=$3 policy=$4 context=$5 report=$6
# The verified release binary must be available in the runner.
bin=${IAC_POLICY_GATE_BIN:-./bin/iac-policy-gate}
digest="sha256:$(sha256sum "$plan" | awk '{print $1}')"
if ! "$bin" evaluate --plan "$plan" --config "$config" --profile "$profile" \
  --deploy-policy "$policy" --deploy-context "$context" --format json > "$report"; then
  echo 'Policy evaluation failed; do not apply.' >&2
  exit 2
fi
if ! decision=$(jq -er --arg digest "$digest" '
  select(.plan_digest == $digest)
  | .deployment_decision.action
  | select(. == "Allow" or . == "RequireApproval" or . == "Deny")
' "$report"); then
  echo 'Missing/invalid decision or report plan mismatch; do not apply.' >&2
  exit 2
fi
printf '%s\n' "$decision"
