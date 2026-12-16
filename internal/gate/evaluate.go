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
	ResourceAddress string `json:"resource_address"`
	Status          string `json:"status"`
	Message         string `json:"message,omitempty"`
}
type Finding struct {
	RuleID   string `json:"rule_id"`
	Severity string `json:"severity"`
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
	GitRevision   string `json:"git_revision,omitempty"`
	ContentDigest string `json:"content_digest"`
}
type Report struct {
	SchemaVersion      string              `json:"schema_version"`
	EvaluationStatus   string              `json:"evaluation_status"`
	Profile            string              `json:"profile,omitempty"`
	PlanDigest         string              `json:"plan_digest,omitempty"`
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
func (c *Check) readObservations(value any) error {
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
		if !aok || addr == "" || len(addr) > 1024 || !sok || seen[addr] {
			return errors.New("invalid or duplicate observation identity")
		}
		if status != "pass" && status != "fail" && status != "indeterminate" {
			return errors.New("invalid observation status")
		}
		if len(msg) > 2048 || (status != "pass" && (!mok || strings.TrimSpace(msg) == "")) {
			return errors.New("failed or indeterminate check needs a short reason")
		}
		seen[addr] = true
		c.Observations = append(c.Observations, Observation{clean(addr), status, clean(msg)})
		if status == "fail" {
			c.FindingCount++
		}
		if status == "indeterminate" {
			c.IndeterminateCount++
		}
	}
	sort.Slice(c.Observations, func(i, j int) bool { return c.Observations[i].ResourceAddress < c.Observations[j].ResourceAddress })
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

func evaluate(ctx context.Context, x Resolved, plan map[string]any, planDigest, profile string) (Report, error) {
	out := Report{SchemaVersion: "1", EvaluationStatus: "completed", Profile: profile, PlanDigest: planDigest,
		PolicySource: &PolicySource{GitRevision: x.Revision, ContentDigest: x.Digest},
		Summary:      &Summary{BySeverity: map[string]int{}}, Checks: []Check{}, Findings: []Finding{}}
	for _, s := range severities {
		out.Summary.BySeverity[s] = 0
	}
	args := []func(*rego.Rego){rego.Input(plan), rego.StrictBuiltinErrors(true), rego.Capabilities(policyCapabilities())}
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
		res, err := rego.New(opts...).Eval(ctx)
		if err != nil {
			return Report{}, fmt.Errorf("policy %s could not be evaluated", id)
		}
		if len(res) != 1 || len(res[0].Expressions) != 1 {
			return Report{}, fmt.Errorf("policy %s returned an undefined or ambiguous result", id)
		}
		check := Check{RuleID: id, Observations: []Observation{}}
		if err := check.readObservations(res[0].Expressions[0].Value); err != nil {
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
		for _, o := range check.Observations {
			if o.Status == "fail" {
				out.Findings = append(out.Findings, Finding{id, p.Severity, o})
				out.Summary.BySeverity[p.Severity]++
			}
		}
		out.Checks = append(out.Checks, check)
	}
	return out, nil
}
