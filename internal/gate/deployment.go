package gate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/open-policy-agent/opa/v1/rego"
)

type DeploymentDecision struct {
	Action        string `json:"action"`
	Reason        string `json:"reason"`
	PolicyDigest  string `json:"policy_digest"`
	ContextDigest string `json:"context_digest"`
}

type deploymentContext struct {
	Environment string `json:"environment"`
	Operation   string `json:"operation"`
}

func parseDeploymentContext(raw []byte) (deploymentContext, error) {
	var out deploymentContext
	// Read keys explicitly to reject unknown and repeated fields rather than
	// allowing a duplicate operation to silently override an earlier value.
	dec := json.NewDecoder(bytes.NewReader(raw))
	start, err := dec.Token()
	if err != nil || start != json.Delim('{') {
		return out, errors.New("deployment context must be a JSON object")
	}
	seen := map[string]bool{}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return out, errors.New("invalid deployment context")
		}
		name, ok := key.(string)
		if !ok || seen[name] {
			return out, errors.New("invalid or duplicate deployment context field")
		}
		seen[name] = true
		var dest *string
		switch name {
		case "environment":
			dest = &out.Environment
		case "operation":
			dest = &out.Operation
		default:
			return out, errors.New("unknown deployment context field")
		}
		if err := dec.Decode(dest); err != nil {
			return out, errors.New("deployment context fields must be strings")
		}
	}
	if end, err := dec.Token(); err != nil || end != json.Delim('}') || dec.Decode(new(any)) != io.EOF {
		return out, errors.New("invalid deployment context")
	}
	if out.Environment == "" || len(out.Environment) > 128 || strings.TrimSpace(out.Environment) != out.Environment || clean(out.Environment) != out.Environment {
		return out, errors.New("deployment context requires a non-empty environment")
	}
	if out.Operation != "apply" && out.Operation != "destroy" {
		return out, errors.New("deployment context operation must be apply or destroy")
	}
	return out, nil
}

func evaluateDeployment(ctx context.Context, policyPath, contextPath string, plan map[string]any, report Report) (*DeploymentDecision, error) {
	policy, err := read(policyPath)
	if err != nil {
		return nil, errors.New("cannot read deployment policy")
	}
	raw, err := read(contextPath)
	if err != nil {
		return nil, errors.New("cannot read deployment context")
	}
	contextValues, err := parseDeploymentContext(raw)
	if err != nil {
		return nil, err
	}

	// Use JSON field names (and preserve exact number representations) when
	// projecting the existing report into the deployment policy input.
	encoded, err := json.Marshal(report)
	if err != nil {
		return nil, errors.New("cannot prepare deployment policy input")
	}
	var reportInput map[string]any
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	if err := decoder.Decode(&reportInput); err != nil {
		return nil, errors.New("cannot prepare deployment policy input")
	}
	result, err := rego.New(
		rego.Query("data.deploy.decision"),
		rego.Module("deployment.rego", string(policy)),
		rego.Input(map[string]any{
			"plan":    plan,
			"report":  reportInput,
			"context": map[string]any{"environment": contextValues.Environment, "operation": contextValues.Operation},
		}),
		rego.StrictBuiltinErrors(true),
		rego.Capabilities(policyCapabilities()),
	).Eval(ctx)
	if err != nil {
		return nil, errors.New("deployment policy could not be evaluated")
	}
	if len(result) != 1 || len(result[0].Expressions) != 1 {
		return nil, errors.New("deployment policy returned an undefined or ambiguous result")
	}
	out, ok := result[0].Expressions[0].Value.(map[string]any)
	if !ok || len(out) != 2 {
		return nil, errors.New("deployment policy must return an object with action and reason")
	}
	action, _ := out["action"].(string)
	reason, _ := out["reason"].(string)
	if action != "Allow" && action != "RequireApproval" && action != "Deny" {
		return nil, errors.New("invalid deployment policy action")
	}
	if len(reason) > 2048 || strings.TrimSpace(reason) == "" || clean(reason) != reason {
		return nil, errors.New("deployment policy requires a short, single-line reason")
	}
	return &DeploymentDecision{Action: action, Reason: reason, PolicyDigest: hash(policy), ContextDigest: hash(raw)}, nil
}
