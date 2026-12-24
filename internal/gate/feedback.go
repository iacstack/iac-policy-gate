package gate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
)

// Evidence is deliberately closed. Never copy an arbitrary Rego object,
// statement, condition value or plan fragment into a finding.
type Evidence struct {
	DocumentType   string `json:"document_type"`
	StatementIndex *int   `json:"statement_index,omitempty"`
	Action         string `json:"action,omitempty"`
	Condition      string `json:"condition,omitempty"`
}

type Location struct {
	URI       string `json:"uri"`
	StartLine int    `json:"start_line"`
}

var actionToken = regexp.MustCompile(`^(\*|[a-z0-9-]{1,64}:[a-z0-9*?]{1,128})$`)

func (o *Observation) readDetails(raw map[string]any) error {
	if v, ok := raw["remediation"]; ok {
		hint, ok := v.(string)
		if !ok || len(hint) > 1024 || clean(hint) != hint {
			return errors.New("invalid remediation")
		}
		o.Remediation = hint
	}
	if v, ok := raw["attribute"]; ok {
		s, ok := v.(string)
		if !ok || s == "" || len(s) > 256 || clean(s) != s {
			return errors.New("invalid observation attribute")
		}
		o.Attribute = s
	}
	if v, ok := raw["evidence"]; ok {
		b, err := json.Marshal(v)
		var e Evidence
		d := json.NewDecoder(bytes.NewReader(b))
		d.DisallowUnknownFields()
		if err != nil || d.Decode(&e) != nil || !iamKind(e.DocumentType) || (e.StatementIndex != nil && *e.StatementIndex < 0) || (e.Action != "" && !actionToken.MatchString(e.Action)) {
			return errors.New("invalid observation evidence")
		}
		switch e.Condition {
		case "", "absent", "present", "unrestricted", "restricted", "unclassified":
		default:
			return errors.New("invalid condition classification")
		}
		o.Evidence = &e
	}
	return nil
}

func (o Observation) index() int {
	if o.Evidence != nil && o.Evidence.StatementIndex != nil {
		return *o.Evidence.StatementIndex
	}
	return -1
}

func (o Observation) identity(rule string) string {
	kind := ""
	if o.Evidence != nil {
		kind = o.Evidence.DocumentType
	}
	return hash([]byte(fmt.Sprintf("%q/%q/%q/%q/%d", rule, o.ResourceAddress, o.Attribute, kind, o.index())))
}

func feedback(id, profile string, p Policy, o Observation, doc *iamFile) Finding {
	if o.Attribute == "" {
		o.Attribute = p.Attribute
	}
	if p.Remediation != "" {
		o.Remediation = p.Remediation
	}
	if o.Remediation == "" {
		o.Remediation = fmt.Sprintf("Review %s against %s in the pinned policy pack and re-evaluate the revised input.", o.ResourceAddress, id)
	}
	f := Finding{ID: o.identity(id), RuleID: id, Severity: p.Severity, Profile: profile, Reason: o.Message, Mapping: "unmapped", Observation: o}
	if doc != nil && doc.uri != "" && o.index() >= 0 && o.index() < len(doc.lines) && o.Evidence.DocumentType == doc.kind {
		f.Location = &Location{URI: doc.uri, StartLine: doc.lines[o.index()]}
		f.Mapping = "mapped"
		f.ID = hash([]byte(doc.uri + "\n" + f.ID))
	}
	return f
}
