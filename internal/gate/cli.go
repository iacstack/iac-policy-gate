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
		fmt.Fprintln(stderr, "usage: iac-policy-gate evaluate --plan plan.json [--profile basic] [--config policy-gate.yaml] [--decision-policy PATH] [--deploy-policy PATH --deploy-context PATH] [--format text|json] [--sarif NEW_PATH] [--source-map PATH --source-root DIR]")
		fmt.Fprintln(stderr, "       iac-policy-gate evaluate-iam --policy FILE --kind identity|trust|resource --config PATH [--profile basic] [--decision-policy PATH] [--format text|json] [--sarif NEW_PATH]")
	}
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		usage()
		return 0
	}
	if len(args) == 0 || (args[0] != "evaluate" && args[0] != "evaluate-iam") {
		usage()
		return 2
	}
	iam := args[0] == "evaluate-iam"
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = usage
	var path, kind, sourceMapPath, sourceRoot string
	if iam {
		flags.StringVar(&path, "policy", "", "IAM JSON policy")
		flags.StringVar(&kind, "kind", "", "IAM document kind")
	} else {
		flags.StringVar(&path, "plan", "", "Terraform or OpenTofu JSON plan")
		flags.StringVar(&sourceMapPath, "source-map", "", "optional plan-bound operator source metadata JSON")
		flags.StringVar(&sourceRoot, "source-root", "", "protected source checkout root for metadata verification")
	}
	export := flags.String("sarif", "", "additional SARIF 2.1.0 output file (must not exist)")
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
		label, digest := "Plan", r.PlanDigest
		if iam {
			label, digest = "IAM "+kind, r.DocumentDigest
		}
		if _, err := fmt.Fprintf(stdout, "Profile: %s\nPolicies: %s\n%s: %s\n\n", clean(r.Profile), r.PolicySource.ContentDigest, label, digest); err != nil {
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
					subject := o.ResourceAddress
					if o.Attribute != "" && !iam {
						subject += "." + o.Attribute
					}
					if o.index() >= 0 {
						subject += fmt.Sprintf(" Statement[%d]", o.index())
					}
					if _, err := fmt.Fprintf(stdout, "  %s %s: %s\n", o.Status, subject, o.Message); err != nil {
						return err
					}
					if o.Status == "fail" && o.Remediation != "" {
						if _, err := fmt.Fprintf(stdout, "    %s\n", o.Remediation); err != nil {
							return err
						}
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
		if r.SourceMapDigest != "" {
			if _, err := fmt.Fprintln(stdout, "\nOperator-supplied source metadata (association not inferred):"); err != nil {
				return err
			}
			for _, f := range r.Findings {
				if f.Location != nil {
					if _, err := fmt.Fprintf(stdout, "  %s %s: %s:%d (%s)\n", f.RuleID, f.ResourceAddress, f.Location.URI, f.Location.StartLine, f.Provenance.Kind); err != nil {
						return err
					}
				} else if _, err := fmt.Fprintf(stdout, "  %s %s: %s (%s)\n", f.RuleID, f.ResourceAddress, f.Provenance.Status, f.Provenance.Reason); err != nil {
					return err
				}
			}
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
	seenDeployFlag, seenExportFlag, seenSourceFlag := false, false, false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "source-map" || f.Name == "source-root" {
			seenSourceFlag = true
		}
		if f.Name == "sarif" {
			seenExportFlag = true
		}
		if f.Name == "deploy-policy" || f.Name == "deploy-context" {
			seenDeployFlag = true
		}
	})
	if seenSourceFlag && (sourceMapPath == "" || sourceRoot == "") {
		return fail("--source-map and --source-root must be supplied together with non-empty paths")
	}
	if iam && seenDeployFlag {
		return fail("standalone IAM does not support deployment decisions")
	}
	if seenExportFlag && *export == "" {
		return fail("--sarif requires a new output path")
	}
	if seenDeployFlag && (*deployPolicy == "" || *deployContext == "") {
		return fail("--deploy-policy and --deploy-context must be supplied together with non-empty paths")
	}
	if iam && (path == "" || !iamKind(kind)) {
		return fail("--policy and --kind identity|trust|resource are required")
	}
	if path == "" {
		return fail("--plan is required")
	}
	raw, err := read(path)
	if err != nil {
		if iam {
			return fail("cannot read IAM document")
		}
		return fail("cannot read plan")
	}
	var p map[string]any
	var standalone *iamFile
	if iam {
		standalone = standaloneIAM(raw, path, kind)
		if standalone == nil {
			return fail("invalid or ambiguous IAM JSON document")
		}
	} else {
		p, err = parsePlan(raw)
		if err != nil {
			return fail(err.Error())
		}
	}
	var sources *sourceMap
	if seenSourceFlag {
		// An opt-in source link cannot rely on an ambiguous plan JSON.
		if doc, _ := decodeIAM(raw); doc == nil {
			return fail("ambiguous plan JSON for source mapping")
		}
		sources, err = openSourceMap(sourceMapPath, sourceRoot, hash(raw), p)
		if err != nil {
			return fail(err.Error())
		}
		defer sources.root.Close()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	x, err := resolve(ctx, *config, *profile)
	if err != nil {
		return fail(err.Error())
	}
	r, err := evaluate(ctx, x, p, hash(raw), *profile, standalone)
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
	// Report-only metadata does not change policy, advisory, or deployment decisions.
	if sources != nil {
		sources.enrich(&r)
	}
	if *export != "" {
		if err := writeSARIF(*export, r); err != nil {
			return fail("cannot write SARIF to a new output file")
		}
	}
	if err := emit(r); err != nil {
		fmt.Fprintln(stderr, "Cannot write report:", err)
		return 2
	}
	return 0
}
