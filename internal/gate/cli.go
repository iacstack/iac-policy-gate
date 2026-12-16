package gate

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"time"
)

func Run(args []string, stdout, stderr io.Writer) int {
	usage := func() {
		fmt.Fprintln(stderr, "usage: iac-policy-gate evaluate --plan plan.json [--profile basic] [--config policy-gate.yaml] [--decision-policy PATH] [--deploy-policy PATH --deploy-context PATH] [--format text|json]")
	}
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		usage()
		return 0
	}
	if len(args) == 0 || args[0] != "evaluate" {
		usage()
		return 2
	}
	flags := flag.NewFlagSet("evaluate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = usage
	plan := flags.String("plan", "", "Terraform or OpenTofu JSON plan")
	profile := flags.String("profile", "basic", "policy profile")
	config := flags.String("config", "policy-gate.yaml", "local policy configuration")
	mode := flags.String("format", "text", "text or json")
	rules := flags.String("decision-policy", "", "optional versioned decision policy")
	deployPolicy := flags.String("deploy-policy", "", "optional Rego deployment policy")
	deployContext := flags.String("deploy-context", "", "JSON deployment context supplied by the workflow")
	if err := flags.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || (*mode != "text" && *mode != "json") {
		usage()
		return 2
	}
	emit := func(r Report) error {
		if *mode == "json" {
			enc := json.NewEncoder(stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(r)
		}
		if r.Error != "" {
			_, err := fmt.Fprintln(stderr, "Evaluation error:", clean(r.Error))
			return err
		}
		s := r.Summary
		if _, err := fmt.Fprintf(stdout, "Profile: %s\nPolicies: %s\nPlan: %s\n\n", clean(r.Profile), r.PolicySource.ContentDigest, r.PlanDigest); err != nil {
			return err
		}
		if r.PolicySource.GitRevision != "" {
			if _, err := fmt.Fprintf(stdout, "Git revision: %s\n\n", r.PolicySource.GitRevision); err != nil {
				return err
			}
		}
		for _, c := range r.Checks {
			if _, err := fmt.Fprintf(stdout, "%-15s  %s\n", c.Status, c.RuleID); err != nil {
				return err
			}
			for _, o := range c.Observations {
				if o.Status != "pass" {
					if _, err := fmt.Fprintf(stdout, "  %s %s: %s\n", o.Status, o.ResourceAddress, o.Message); err != nil {
						return err
					}
				}
			}
		}
		if _, err := fmt.Fprintf(stdout, "\n%d evaluated, %d passed, %d failed, %d not applicable, %d with unresolved observations\n", s.Evaluated, s.Passed, s.Failed, s.NotApplicable, s.Indeterminate); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(stdout, "Findings: %d critical, %d high, %d medium, %d low, %d info\n", s.BySeverity["critical"], s.BySeverity["high"], s.BySeverity["medium"], s.BySeverity["low"], s.BySeverity["info"]); err != nil {
			return err
		}
		if r.Advisory != nil {
			if _, err := fmt.Fprintf(stdout, "Recommendation: %s (%s)\n", r.Advisory.Recommendation, r.Advisory.Policy.Name); err != nil {
				return err
			}
			for _, r := range r.Advisory.Reasons {
				if _, err := fmt.Fprintf(stdout, "  %s %s: %s (%s)\n", r.RuleID, r.ResourceAddress, r.Action, r.MatchedBy); err != nil {
					return err
				}
			}
		}
		if d := r.DeploymentDecision; d != nil {
			_, err := fmt.Fprintf(stdout, "Deployment decision: %s (%s)\n", d.Action, d.Reason)
			return err
		}
		return nil
	}
	fail := func(message string) int {
		if err := emit(Report{SchemaVersion: "1", EvaluationStatus: "error", Error: message, Checks: []Check{}, Findings: []Finding{}}); err != nil {
			fmt.Fprintln(stderr, "Cannot write report:", err)
		}
		return 2
	}
	seenDeployFlag := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "deploy-policy" || f.Name == "deploy-context" {
			seenDeployFlag = true
		}
	})
	if seenDeployFlag && (*deployPolicy == "" || *deployContext == "") {
		return fail("--deploy-policy and --deploy-context must be supplied together with non-empty paths")
	}
	if *plan == "" {
		return fail("--plan is required")
	}
	raw, err := read(*plan)
	if err != nil {
		return fail("cannot read plan")
	}
	p, err := parsePlan(raw)
	if err != nil {
		return fail(err.Error())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	x, err := resolve(ctx, *config, *profile)
	if err != nil {
		return fail(err.Error())
	}
	r, err := evaluate(ctx, x, p, hash(raw), *profile)
	if err != nil {
		return fail(err.Error())
	}
	if *rules != "" {
		r.Advisory, err = decision(*rules, x.Config.Policies, r)
		if err != nil {
			return fail(err.Error())
		}
	}
	if seenDeployFlag {
		r.DeploymentDecision, err = evaluateDeployment(ctx, *deployPolicy, *deployContext, p, r)
		if err != nil {
			return fail(err.Error())
		}
	}
	if err := emit(r); err != nil {
		fmt.Fprintln(stderr, "Cannot write report:", err)
		return 2
	}
	return 0
}
