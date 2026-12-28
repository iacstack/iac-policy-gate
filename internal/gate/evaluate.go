package gate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode"

	"github.com/open-policy-agent/opa/v1/ast"
	"github.com/open-policy-agent/opa/v1/rego"
	"github.com/open-policy-agent/opa/v1/storage/inmem"
)

var severities = []string{"critical", "high", "medium", "low", "info"}

func isSeverity(s string) bool {
	for _, v := range severities {
		if s == v {
			return true
		}
	}
	return false
}

type Observation struct {
	ResourceAddress string    `json:"resource_address"`
	Status          string    `json:"status"`
	Message         string    `json:"message,omitempty"`
	Attribute       string    `json:"attribute,omitempty"`
	Evidence        *Evidence `json:"evidence,omitempty"`
	Remediation     string    `json:"remediation,omitempty"`
	// Display-safe addresses retain the legacy JSON/identity. Remember whether
	// cleaning changed the observation so it cannot select an unrelated source map.
	addressSanitized bool
}
type Finding struct {
	ID         string            `json:"finding_id,omitempty"`
	Profile    string            `json:"profile,omitempty"`
	Reason     string            `json:"reason,omitempty"`
	Location   *Location         `json:"location,omitempty"`
	Mapping    string            `json:"source_mapping,omitempty"`
	Provenance *SourceProvenance `json:"source_provenance,omitempty"`
	RuleID     string            `json:"rule_id"`
	Severity   string            `json:"severity"`
	Observation
}
type Check struct {
	RuleID             string        `json:"rule_id"`
	Status             string        `json:"status"`
	FindingCount       int           `json:"finding_count"`
	IndeterminateCount int           `json:"indeterminate_count"`
	Observations       []Observation `json:"observations"`
}
type Summary struct {
	Evaluated     int            `json:"rules_evaluated"`
	Passed        int            `json:"rules_passed"`
	Failed        int            `json:"rules_failed"`
	NotApplicable int            `json:"rules_not_applicable"`
	Indeterminate int            `json:"rules_indeterminate"`
	BySeverity    map[string]int `json:"findings_by_severity"`
}
type PolicySource struct {
	Packs         map[string]string `json:"packs,omitempty"`
	GitRevision   string            `json:"git_revision,omitempty"`
	ContentDigest string            `json:"content_digest"`
}
type Report struct {
	DocumentDigest     string              `json:"document_digest,omitempty"`
	DocumentKind       string              `json:"document_kind,omitempty"`
	SchemaVersion      string              `json:"schema_version"`
	EvaluationStatus   string              `json:"evaluation_status"`
	Profile            string              `json:"profile,omitempty"`
	PlanDigest         string              `json:"plan_digest,omitempty"`
	SourceMapDigest    string              `json:"source_map_digest,omitempty"`
	PolicySource       *PolicySource       `json:"policy_source,omitempty"`
	Summary            *Summary            `json:"summary,omitempty"`
	Checks             []Check             `json:"checks"`
	Findings           []Finding           `json:"findings"`
	Advisory           *Advisory           `json:"advisory,omitempty"`
	DeploymentDecision *DeploymentDecision `json:"deployment_decision,omitempty"`
	Error              string              `json:"error,omitempty"`
}

func parsePlan(b []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var p map[string]any
	if err := dec.Decode(&p); err != nil || p == nil {
		return nil, errors.New("invalid JSON plan")
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return nil, errors.New("expected one JSON plan")
	}
	v, ok := p["format_version"].(string)
	if !ok || !strings.HasPrefix(v, "1.") {
		return nil, errors.New("unsupported JSON plan format")
	}
	if p["errored"] == true || p["complete"] == false {
		return nil, errors.New("plan is errored or incomplete")
	}
	// A successful no-op plan may omit resource_changes. A state file is not a plan.
	if _, ok := p["planned_values"].(map[string]any); !ok {
		return nil, errors.New("expected planned_values in plan JSON")
	}
	if raw, exists := p["resource_changes"]; exists {
		changes, ok := raw.([]any)
		if !ok {
			return nil, errors.New("invalid resource_changes")
		}
		for _, item := range changes {
			rc, ok := item.(map[string]any)
			if !ok {
				return nil, errors.New("invalid resource change")
			}
			_, hasAddr := rc["address"].(string)
			_, hasType := rc["type"].(string)
			c, hasChange := rc["change"].(map[string]any)
			if !hasAddr || !hasType || !hasChange {
				return nil, errors.New("invalid resource change")
			}
			if _, ok := c["actions"].([]any); !ok {
				return nil, errors.New("invalid change actions")
			}
		}
	}
	return p, nil
}
func clean(s string) string {
	return strings.Map(func(c rune) rune {
		if unicode.IsControl(c) || unicode.Is(unicode.Cf, c) {
			return ' '
		}
		return c
	}, s)
}
func (c *Check) readObservations(value any, defaultAttribute string) error {
	arr, ok := value.([]any)
	if !ok {
		return errors.New("policy must produce an array of observations")
	}
	seen := map[string]bool{}
	for _, item := range arr {
		o, ok := item.(map[string]any)
		if !ok {
			return errors.New("invalid policy observation")
		}
		addr, aok := o["resource_address"].(string)
		status, sok := o["status"].(string)
		msg, mok := o["message"].(string)
		if !aok || addr == "" || len(addr) > 1024 || !sok {
			return errors.New("invalid or duplicate observation identity")
		}
		if status != "pass" && status != "fail" && status != "indeterminate" {
			return errors.New("invalid observation status")
		}
		if len(msg) > 2048 || (status != "pass" && (!mok || strings.TrimSpace(msg) == "")) {
			return errors.New("failed or indeterminate check needs a short reason")
		}
		safeAddress := clean(addr)
		obs := Observation{ResourceAddress: safeAddress, Status: status, Message: clean(msg), Attribute: defaultAttribute, addressSanitized: safeAddress != addr}
		if err := obs.readDetails(o); err != nil {
			return err
		}
		key := obs.identity(c.RuleID)
		if seen[key] {
			return errors.New("duplicate observation identity")
		}
		seen[key] = true
		c.Observations = append(c.Observations, obs)
		if status == "fail" {
			c.FindingCount++
		}
		if status == "indeterminate" {
			c.IndeterminateCount++
		}
	}
	sort.Slice(c.Observations, func(i, j int) bool {
		a, b := c.Observations[i], c.Observations[j]
		if a.ResourceAddress != b.ResourceAddress {
			return a.ResourceAddress < b.ResourceAddress
		}
		if a.Attribute != b.Attribute {
			return a.Attribute < b.Attribute
		}
		if a.index() != b.index() {
			return a.index() < b.index()
		}
		return a.identity(c.RuleID) < b.identity(c.RuleID)
	})
	switch {
	case c.FindingCount > 0:
		c.Status = "fail"
	case c.IndeterminateCount > 0:
		c.Status = "indeterminate"
	case len(c.Observations) > 0:
		c.Status = "pass"
	default:
		c.Status = "not_applicable"
	}
	return nil
}
func policyCapabilities() *ast.Capabilities {
	caps := ast.CapabilitiesForThisVersion()
	filtered := make([]*ast.Builtin, 0, len(caps.Builtins))
	for _, b := range caps.Builtins {
		switch b.Name {
		case "http.send", "net.lookup_ip_addr", "opa.runtime", "print", "trace":
			continue
		}
		filtered = append(filtered, b)
	}
	caps.Builtins = filtered
	return caps
}

func evaluate(ctx context.Context, x Resolved, plan map[string]any, planDigest, profile string, standalone *iamFile) (Report, error) {
	out := Report{SchemaVersion: "1", EvaluationStatus: "completed", Profile: profile, PlanDigest: planDigest,
		PolicySource: &PolicySource{GitRevision: x.Revision, ContentDigest: x.Digest},
		Summary:      &Summary{BySeverity: map[string]int{}}, Checks: []Check{}, Findings: []Finding{}}
	for _, s := range severities {
		out.Summary.BySeverity[s] = 0
	}
	var documents []any
	if standalone != nil {
		out.DocumentDigest, out.DocumentKind, out.PlanDigest = planDigest, standalone.kind, ""
		documents = []any{standalone.document}
	}
	args := []func(*rego.Rego){rego.StrictBuiltinErrors(true), rego.Capabilities(policyCapabilities())}
	paths := make([]string, 0, len(x.Sources))
	for p := range x.Sources {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		args = append(args, rego.Module(p, string(x.Sources[p])))
	}
	for _, id := range x.Selected {
		p := x.Config.Policies[id]
		opts := append(append([]func(*rego.Rego){}, args...), rego.Query(p.Query))
		if p.Pack != "" {
			if out.PolicySource.Packs == nil {
				out.PolicySource.Packs = map[string]string{}
			}
			out.PolicySource.Packs[p.Pack] = x.Config.Packs[p.Pack]
		}
		if p.Adapter == "aws-iam" {
			if documents == nil {
				documents = iamDocuments(plan)
			}
			opts = append(opts, rego.Input(map[string]any{"documents": documents}))
		} else if standalone != nil {
			return Report{}, errors.New("standalone IAM requires an IAM-only profile")
		} else {
			opts = append(opts, rego.Input(plan))
		}
		if p.Parameters != nil {
			// Convert YAML scalars into JSON types understood by the OPA store.
			raw, err := json.Marshal(p.Parameters)
			var params map[string]any
			d := json.NewDecoder(bytes.NewReader(raw))
			d.UseNumber()
			if err != nil || d.Decode(&params) != nil {
				return Report{}, fmt.Errorf("invalid parameters for policy %s", id)
			}
			opts = append(opts, rego.Store(inmem.NewFromObject(map[string]any{"parameters": params})))
		}
		res, err := rego.New(opts...).Eval(ctx)
		if err != nil {
			return Report{}, fmt.Errorf("policy %s could not be evaluated", id)
		}
		if len(res) != 1 || len(res[0].Expressions) != 1 {
			return Report{}, fmt.Errorf("policy %s returned an undefined or ambiguous result", id)
		}
		check := Check{RuleID: id, Observations: []Observation{}}
		if err := check.readObservations(res[0].Expressions[0].Value, p.Attribute); err != nil {
			return Report{}, fmt.Errorf("policy %s: %w", id, err)
		}
		out.Summary.Evaluated++
		switch check.Status {
		case "pass":
			out.Summary.Passed++
		case "fail":
			out.Summary.Failed++
		case "not_applicable":
			out.Summary.NotApplicable++
		}
		// Count rules with unresolved observations even if the same rule also found a failure.
		if check.IndeterminateCount > 0 {
			out.Summary.Indeterminate++
		}
		for i, o := range check.Observations {
			if o.Status == "fail" {
				f := feedback(id, profile, p, o, standalone)
				check.Observations[i] = f.Observation
				out.Findings = append(out.Findings, f)
				out.Summary.BySeverity[p.Severity]++
			}
		}
		out.Checks = append(out.Checks, check)
	}
	if standalone != nil && out.Summary.NotApplicable == out.Summary.Evaluated {
		return Report{}, errors.New("selected profile does not cover this IAM document kind")
	}
	return out, nil
}
