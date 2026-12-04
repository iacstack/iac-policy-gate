package gate

import (
	"errors"
	"fmt"
)

type DecisionPolicy struct {
	SchemaVersion   string            `yaml:"schema_version"`
	Name            string            `yaml:"name"`
	Severity        map[string]string `yaml:"severity"`
	OnIndeterminate string            `yaml:"on_indeterminate"`
	Overrides       map[string]string `yaml:"overrides"`
}
type Reason struct {
	RuleID          string `json:"rule_id,omitempty"`
	ResourceAddress string `json:"resource_address,omitempty"`
	Action          string `json:"action"`
	MatchedBy       string `json:"matched_by"`
}
type Advisory struct {
	Recommendation string `json:"recommendation"`
	Policy         struct {
		Name   string `json:"name"`
		Digest string `json:"digest"`
	} `json:"policy"`
	Reasons []Reason `json:"reasons"`
}

var rank = map[string]int{"pass": 0, "warn": 1, "deny": 2}

func decision(path string, known map[string]Policy, result Report) (*Advisory, error) {
	if result.EvaluationStatus != "completed" || result.Summary == nil {
		return nil, errors.New("cannot advise on an incomplete evaluation")
	}
	b, err := read(path)
	if err != nil {
		return nil, errors.New("cannot read decision policy")
	}
	var p DecisionPolicy
	if err = decodeYAML(b, &p); err != nil {
		return nil, errors.New("invalid decision policy YAML")
	}
	if p.SchemaVersion != "1" || !ruleID.MatchString(p.Name) || len(p.Severity) != len(severities) {
		return nil, errors.New("invalid decision policy metadata or severity map")
	}
	for _, s := range severities {
		if _, ok := rank[p.Severity[s]]; !ok {
			return nil, fmt.Errorf("invalid decision action for severity %s", s)
		}
	}
	if p.OnIndeterminate != "warn" && p.OnIndeterminate != "deny" {
		return nil, errors.New("on_indeterminate must be warn or deny")
	}
	for id, a := range p.Overrides {
		if _, ok := known[id]; !ok {
			return nil, fmt.Errorf("decision policy overrides unknown rule %q", id)
		}
		if a != "warn" && a != "deny" {
			return nil, errors.New("rule overrides must be warn or deny")
		}
	}
	out := &Advisory{Recommendation: "pass", Reasons: []Reason{}}
	out.Policy.Name = p.Name
	out.Policy.Digest = hash(b)
	add := func(r Reason) {
		out.Reasons = append(out.Reasons, r)
		if rank[r.Action] > rank[out.Recommendation] {
			out.Recommendation = r.Action
		}
	}
	for _, f := range result.Findings {
		action, origin := p.Severity[f.Severity], "severity"
		if override, ok := p.Overrides[f.RuleID]; ok {
			action, origin = override, "rule_override"
		}
		add(Reason{f.RuleID, f.ResourceAddress, action, origin})
	}
	for _, ch := range result.Checks {
		for _, ob := range ch.Observations {
			if ob.Status == "indeterminate" {
				add(Reason{ch.RuleID, ob.ResourceAddress, p.OnIndeterminate, "indeterminate"})
			}
		}
	}
	return out, nil
}
