#!/usr/bin/env bash
# Example for a validation-only CI job; blocked/review-required never auto-apply.
set -euo pipefail
script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
decision=$(bash "$script_dir/evaluate-decision.sh" "$@") || exit 2
case "$decision" in
  Allow) echo "Allow: proceed only through existing mandatory controls";;
  RequireApproval) echo "RequireApproval: route to a protected human review gate" >&2; exit 3;;
  Deny) echo "Deny: stop the pipeline" >&2; exit 1;;
  *) echo "Invalid decision: stop" >&2; exit 2;;
esac
