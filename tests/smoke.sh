#!/usr/bin/env bash
# Owns no credentials, engines, cloud resources, or Kubernetes cluster.
set -euo pipefail
repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
bin=${IAC_POLICY_GATE_BIN:-"$tmp/iac-policy-gate"}
if [[ -z ${IAC_POLICY_GATE_BIN:-} ]]; then go build -trimpath -o "$bin" ./cmd/iac-policy-gate; fi
export IAC_POLICY_GATE_BIN="$bin"
"$bin" evaluate --plan testdata/plan-fail.json > "$tmp/human.txt"
grep -F 'Bucket-level block_public_policy is false' "$tmp/human.txt" >/dev/null
"$bin" evaluate --plan testdata/plan-fail.json --profile expanded --format json |
  jq -e '.summary.findings_by_severity.high == 1 and .summary.findings_by_severity.medium == 1 and (has("advisory") | not)' >/dev/null
bash examples/ci/monitor.sh testdata/plan-fail.json
bash examples/ci/enforce.sh testdata/plan-pass.json
for plan in fail unknown; do
  status=0
  bash examples/ci/enforce.sh "testdata/plan-$plan.json" || status=$?
  [[ $status == 1 ]]
done
"$bin" evaluate --plan examples/quickstart/security-group.plan.json \
  --config policy-gate.quickstart.yaml --profile quickstart \
  --decision-policy examples/quickstart/monitor.yaml --format json \
  | jq -e '
      .advisory.recommendation == "warn"
      and ([.findings[].rule_id] | sort) == ["EC2.19", "org.sg.root-resource"]
      and ([.advisory.reasons[] | select(.action == "warn") | .rule_id] | sort)
        == ["EC2.19", "org.sg.root-resource"]
      and (has("deployment_decision") | not)
    ' >/dev/null
echo 'Smoke passed: same report can monitor or block; no cloud calls.'
