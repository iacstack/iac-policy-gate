#!/usr/bin/env python3
"""Check that every catalog entry is backed by an executable Terraform rule."""
from collections import Counter
import json
from pathlib import Path
import re

root = Path(__file__).resolve().parents[1]
catalog = json.loads((root / "catalog/aws-fsbp-v1.0.0.json").read_text(encoding="utf-8"))
controls = catalog["controls"]
ids = [c["id"] for c in controls]
assert catalog["scope"] == "terraform_plan" and ids
assert len(ids) == len({item.casefold() for item in ids}) == catalog["total"]
assert Counter(c["severity"] for c in controls) == catalog["severity_totals"]
assert all(
    re.fullmatch(r"https://docs\.aws\.amazon\.com/securityhub/latest/userguide/[\w.-]+\.html#[\w.-]+", c["source"])
    for c in controls
)
assert all(c["service"] == c["id"].split(".")[0] for c in controls)
assert {c["coverage"] for c in controls} <= {"plan_check", "partial"}
pack = (root / "policy-gate.aws-fsbp.yaml").read_text(encoding="utf-8")
entries = re.findall(r"(?m)^  ([\w-]+\.\d+):\n    file: ([^\n]+)\n    query: [^\n]+\n    severity: (\w+)$", pack)
assert len(entries) == len({rule for rule, _, _ in entries})
assert all((root / path).is_file() for _, path, _ in entries)
assert {rule: severity for rule, _, severity in entries} == {c["id"]: c["severity"] for c in controls}
print(f"AWS FSBP Terraform catalog: {len(controls)} executable mappings verified.")
