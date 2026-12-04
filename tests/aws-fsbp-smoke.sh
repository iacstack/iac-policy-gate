#!/usr/bin/env bash
# Exercise the AWS FSBP catalog through the Go CLI without cloud calls.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
bin=${IAC_POLICY_GATE_BIN:-"$work/iac-policy-gate"}
if [[ -z ${IAC_POLICY_GATE_BIN:-} ]]; then
  go build -mod=readonly -trimpath -o "$bin" ./cmd/iac-policy-gate
fi
config=policy-gate.aws-fsbp.yaml
input=testdata/aws-fsbp/plan.json

"$bin" evaluate --config "$config" --profile fsbp-plan --plan "$input" --format json > "$work/report.json"
jq -e '.evaluation_status == "completed" and (.checks | length) == 54 and (has("advisory") | not)
  and (.findings | all(.severity == "critical" or .severity == "high" or .severity == "medium"))
  and (.findings | all(.message | length > 0))' "$work/report.json" >/dev/null

# The report must explain the observed setting without embedding plan secrets.
if grep -Fq 'fixture-secret-never-print' "$work/report.json"; then
  echo 'Sensitive fixture value appeared in the report.' >&2
  exit 1
fi

# Compare the complete observation set so skipped unknowns cannot conceal failures.
jq -r '.checks[] | .rule_id as $id | .observations[] | [$id, .resource_address, .status] | @tsv' \
  "$work/report.json" | LC_ALL=C sort > "$work/actual"
LC_ALL=C sort testdata/aws-fsbp/expected.tsv > "$work/expected"
diff -u "$work/expected" "$work/actual"

"$bin" evaluate --config "$config" --profile fsbp-critical --plan "$input" --format json |
  jq -e '([.checks[].rule_id] | sort) == ["DMS.1", "EC2.19", "Lambda.1", "MSK.4", "Opensearch.2", "RDS.2", "Redshift.1", "S3.19"] and (.findings | all(.severity == "critical"))' >/dev/null
"$bin" evaluate --config "$config" --profile fsbp-eks --plan "$input" --format json |
  jq -e '[.checks[].rule_id] == ["EKS.1"]' >/dev/null
"$bin" evaluate --config "$config" --profile fsbp-plan --plan testdata/plan-nothing.json --format json |
  jq -e '.summary.rules_not_applicable == 54 and (.findings | length) == 0' >/dev/null
"$bin" evaluate --config "$config" --profile fsbp-critical-high --plan "$input" --format json |
  jq -e '(.checks | length) == 42 and (.findings | all(.severity == "critical" or .severity == "high"))' >/dev/null
"$bin" evaluate --config "$config" --profile fsbp-medium --plan "$input" --format json |
  jq -e '(.checks | length) == 12 and (.findings | all(.severity == "medium"))' >/dev/null
printf '%s\n' 'AWS FSBP smoke passed: exact rule IDs, severity, selection, and observation outcomes.'
