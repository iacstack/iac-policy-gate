#!/usr/bin/env bash
# Monitor findings without treating them as a technical execution error.
set -euo pipefail
repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
bin=${IAC_POLICY_GATE_BIN:-"$repo/bin/iac-policy-gate"}
plan=${1:-"$repo/testdata/plan-fail.json"}
report=$("$bin" evaluate --plan "$plan" --config "$repo/policy-gate.yaml" --profile basic --format json)
jq -e '.schema_version == "1" and .evaluation_status == "completed" and (.summary | type == "object")' <<<"$report" >/dev/null
jq -r '.summary | "Monitor only: \(.findings_by_severity.high) high finding(s); \(.rules_indeterminate) rule(s) with unresolved observations."' <<<"$report"
