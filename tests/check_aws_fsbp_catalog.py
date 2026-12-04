#!/usr/bin/env python3
"""Ensure the versioned AWS inventory and real profiles cannot drift silently."""
from collections import Counter
import json
from pathlib import Path
import re

root = Path(__file__).resolve().parents[1]
catalog = json.loads((root / "catalog/aws-fsbp-v1.0.0.json").read_text(encoding="utf-8"))
controls = catalog["controls"]
ids = [control["id"] for control in controls]
assert len(ids) == len({item.casefold() for item in ids}) == catalog["total"] == 368
assert Counter(control["severity"] for control in controls) == catalog["severity_totals"]
assert catalog["severity_totals"] == {"critical": 27, "high": 65, "medium": 241, "low": 35}
assert all(
    re.fullmatch(r"https://docs\.aws\.amazon\.com/securityhub/latest/userguide/[\w.-]+\.html#[\w.-]+", c["source"])
    for c in controls
)
assert all(c["service"] == c["id"].split(".")[0] for c in controls)
assert {c["coverage"] for c in controls} <= {"plan_check", "partial", "needs_more_evidence", "not_implemented", "out_of_scope"}
excluded = [c for c in controls if c["coverage"] == "out_of_scope"]
assert all(isinstance(c.get("coverage_reason"), str) and c["coverage_reason"].strip() for c in excluded)
assert {"IAM.4", "IAM.6"} <= {c["id"] for c in excluded}
pack = (root / "policy-gate.aws-fsbp.yaml").read_text(encoding="utf-8")
pack_ids_and_severity = dict(re.findall(r"(?m)^  ([\w-]+\.\d+):\n    file:[^\n]+\n    query:[^\n]+\n    severity: (\w+)$", pack))
executable = {c["id"]: c["severity"] for c in controls if c["coverage"] in {"plan_check", "partial"}}
assert executable and pack_ids_and_severity == executable
print(f"AWS FSBP catalog: {len(controls)} unique controls; {len(executable)} executable mappings checked.")
