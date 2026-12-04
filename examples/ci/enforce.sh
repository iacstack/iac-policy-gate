#!/usr/bin/env bash
# The caller, not the evaluator, turns the recommendation into a blocked step.
set -euo pipefail
repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
bin=${IAC_POLICY_GATE_BIN:-"$repo/bin/iac-policy-gate"}
plan=${1:-"$repo/testdata/plan-fail.json"}
report=$("$bin" evaluate --plan "$plan" --config "$repo/policy-gate.yaml" --profile basic \
  --decision-policy "$repo/examples/production-decision.yaml" --format json)
recommendation=$(jq -er '
  select(.schema_version == "1" and .evaluation_status == "completed") |
  .advisory.recommendation | select(. == "pass" or . == "warn" or . == "deny")
' <<<"$report")
case "$recommendation" in
  pass) echo "Pipeline: continue." ;;
  warn) echo "Pipeline: continue with warnings." ;;
  deny) echo "Pipeline: blocked before apply." >&2; exit 1 ;;
esac
