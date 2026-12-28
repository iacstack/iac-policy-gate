package gate

import (
	"encoding/json"
	"os"
)

type sarifObject map[string]any

// SARIF permits unlocated results. GitHub only displays located results.
// Keep the complete report on stdout regardless of the number mapped.
func sarif(r Report) sarifObject {
	rules, results := []sarifObject{}, []sarifObject{}
	seen := map[string]bool{}
	mapped := 0
	for _, f := range r.Findings {
		level := map[string]string{"critical": "error", "high": "error", "medium": "warning", "low": "note", "info": "note"}[f.Severity]
		if !seen[f.RuleID] {
			seen[f.RuleID] = true
			rules = append(rules, sarifObject{"id": f.RuleID, "shortDescription": sarifObject{"text": "IaC Policy Gate " + f.RuleID}, "defaultConfiguration": sarifObject{"level": level}})
		}
		props := sarifObject{"finding_id": f.ID, "resource_address": f.ResourceAddress, "profile": f.Profile, "severity": f.Severity, "source_mapping": f.Mapping, "remediation": f.Remediation}
		if f.Attribute != "" {
			props["attribute"] = f.Attribute
		}
		if f.Provenance != nil {
			props["source_provenance"] = f.Provenance
		}
		if f.Evidence != nil {
			props["evidence"] = f.Evidence
		}
		result := sarifObject{"ruleId": f.RuleID, "level": level, "message": sarifObject{"text": f.ResourceAddress + ": " + f.Reason + " " + f.Remediation}, "properties": props}
		if loc := f.Location; loc != nil {
			mapped++
			result["locations"] = []sarifObject{{"physicalLocation": sarifObject{"artifactLocation": sarifObject{"uri": loc.URI}, "region": sarifObject{"startLine": loc.StartLine}}}}
		}
		results = append(results, result)
	}
	properties := sarifObject{"mapped": mapped, "unmapped": len(results) - mapped, "summary": r.Summary, "policy_source": r.PolicySource, "profile": r.Profile}
	if r.SourceMapDigest != "" {
		properties["source_map_digest"] = r.SourceMapDigest
	}
	if r.DocumentDigest != "" {
		properties["document_digest"] = r.DocumentDigest
		properties["document_kind"] = r.DocumentKind
	} else {
		properties["plan_digest"] = r.PlanDigest
	}
	run := sarifObject{
		"tool":       sarifObject{"driver": sarifObject{"name": "IaC Policy Gate", "informationUri": "https://github.com/iacstack/iac-policy-gate", "rules": rules}},
		"results":    results,
		"properties": properties,
	}
	return sarifObject{"version": "2.1.0", "$schema": "https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/schemas/sarif-schema-2.1.0.json", "runs": []sarifObject{run}}
}

func writeSARIF(path string, r Report) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	err = enc.Encode(sarif(r))
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		os.Remove(path)
		if err != nil {
			return err
		}
		return closeErr
	}
	return nil
}
