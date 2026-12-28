"""Exercise the built CLI on synthetic evidence. Never upload SARIF or plan data."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import sys
import hashlib

os.chdir(Path(__file__).resolve().parents[1])
binary = os.environ["IAC_POLICY_GATE_BIN"]
iam = "policies/aws/iam/policy-gate.yaml"
common = "policies/common/policy-gate.yaml"
plan = "examples/packs/review.plan.json"
identity = "examples/packs/identity.json"
deploy = ["--deploy-policy", "examples/deployment/deploy.rego",
          "--deploy-context", "examples/deployment/uat-apply.json"]


def run(command, *args, code=0):
    proc = subprocess.run([binary, command, *args, "--format", "json"],
                          capture_output=True, text=True)
    assert proc.returncode == code, (args, proc.stdout, proc.stderr)
    report = json.loads(proc.stdout)
    assert report["evaluation_status"] == ("completed" if code == 0 else "error")
    return report


def validate(path, report):
    data = json.loads(path.read_text())
    assert data["version"] == "2.1.0"
    if schema_path := os.getenv("SARIF_SCHEMA"):
        import jsonschema
        schema = json.loads(Path(schema_path).read_text())
        jsonschema.validate(data, schema)
    run, = data["runs"]
    driver = run["tool"]["driver"]
    assert driver["name"] == "IaC Policy Gate"
    assert [r["id"] for r in driver["rules"]] == sorted({f["rule_id"] for f in report["findings"]})
    assert len(run["results"]) == len(report["findings"])
    assert run["properties"]["summary"] == report["summary"]
    for key in ("plan_digest", "document_digest", "document_kind", "source_map_digest"):
        assert run["properties"].get(key) == report.get(key)
    for result, finding in zip(run["results"], report["findings"]):
        assert result["ruleId"] == finding["rule_id"] and result["message"]["text"]
        assert result["level"] in ("warning", "error", "note")
        assert result["properties"]["finding_id"] == finding["finding_id"]
        assert result["properties"].get("evidence") == finding.get("evidence")
        assert result["properties"].get("source_provenance") == finding.get("source_provenance")
    return run


with tempfile.TemporaryDirectory() as tmp:
    dest = Path(tmp)
    for config, name, count, unresolved in [(common, "common", 2, 0), (iam, "aws-iam", 7, 5)]:
        output = dest / (name + ".sarif")
        args = ["--config", config, "--plan", plan, *deploy]
        baseline = run("evaluate", *args)
        report = run("evaluate", *args, "--sarif", str(output))
        assert report == baseline
        assert report["policy_source"]["packs"] == {name: "1.0.0"}
        assert report["deployment_decision"]["action"] == "Deny"
        assert report["summary"]["rules_indeterminate"] == unresolved
        sarif = validate(output, report)
        assert sarif["properties"]["unmapped"] == count
        assert all("locations" not in r for r in sarif["results"])
        assert all(f["source_mapping"] == "unmapped" and f["remediation"] for f in report["findings"])

    output = dest / "standalone.sarif"
    args = ["--kind", "identity", "--policy", identity, "--config", iam]
    report = run("evaluate-iam", *args, "--sarif", str(output))
    assert "plan_digest" not in report and "deployment_decision" not in report
    assert report["document_digest"].startswith("sha256:")
    assert "ReviewRoleScope" not in (json.dumps(report) + output.read_text())
    result, = validate(output, report)["results"]
    assert result["ruleId"] == "iam.pass-role" and result["level"] == "error"
    location, = result["locations"]
    physical = location["physicalLocation"]
    assert physical["artifactLocation"]["uri"] == identity
    assert physical["region"]["startLine"] == 4
    assert Path(identity).read_text().splitlines()[3].strip() == "{"
    assert report["findings"][0]["evidence"]["statement_index"] == 0
    assert run("evaluate-iam", *args, *deploy, code=2).get("deployment_decision") is None

    for engine in ("terraform-1.17.2", "opentofu-1.13.11"):
        output = dest / (engine + ".sarif")
        report = run("evaluate", "--config", common, "--plan", "testdata/real/" + engine + ".json",
                     "--profile", "inputs", "--sarif", str(output), *deploy)
        assert report["deployment_decision"]["action"] == "RequireApproval"
        assert report["summary"]["rules_passed"] == 1
        assert validate(output, report)["results"] == []

    mapping = dest / "source-map.json"
    output = dest / "mapped-plan.sarif"
    example_plan = "testdata/plan-fail.json"
    subprocess.run([sys.executable, "examples/source-map/create-map.py",
                    "--plan", example_plan, "--source-root", ".",
                    "--locations", "examples/source-map/locations.json",
                    "--output", str(mapping)], check=True)
    report = run("evaluate", "--plan", example_plan, "--config", "policy-gate.yaml",
                 "--source-map", str(mapping), "--source-root", ".", "--sarif", str(output))
    assert report["source_map_digest"] == "sha256:" + hashlib.sha256(mapping.read_bytes()).hexdigest()
    finding, = report["findings"]
    assert finding["source_mapping"] == "mapped"
    assert finding["source_provenance"] == {"status": "mapped", "kind": "operator_supplied_attribute",
                                             "reason": "exact_metadata"}
    assert finding["location"] == {"uri": "examples/source-map/main.tf", "start_line": 4}
    result, = validate(output, report)["results"]
    location, = result["locations"]
    assert location["physicalLocation"]["artifactLocation"]["uri"] == finding["location"]["uri"]
    assert location["physicalLocation"]["region"]["startLine"] == 4

print("9 CLI invocations passed, including 6 SARIF exports.")
