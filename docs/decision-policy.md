# Optional decision policy

> The optional advisory described here is part of the versioned CLI contract. Consult the [changelog](../CHANGELOG.md) for release availability and the [ADR on enforcement separation](adr/0003-pipeline-owned-enforcement.md) for the decision boundary.

The evaluation report is the contract for every consumer. A team can stop there and use its own pipeline, script or tool to decide. If it wants a shared interpretation, it can ask the same CLI to compute an advisory from a separately versioned decision policy. Do not put these rules into profiles: profiles select checks; decision policies interpret results; pipelines enforce actions.

## Contract

- `--decision-policy PATH` is optional. If omitted, evaluation produces the normal report and **omits** `advisory`.
- Supported recommendations are `pass`, `warn` and `deny`. They are not approvals or actions. The pipeline can consume them, handle manual review, or apply its own logic to the facts instead.
- For each finding, use a rule-ID override when present, otherwise the configured severity action. Require a complete map for all supported severities, rejecting invalid actions and duplicate IDs. A rule-ID override changes only the recommendation, not the reported severity.
- Aggregate using the strongest action: `deny > warn > pass`. No findings and no inconclusive checks yields `pass`. A completed evaluation with an inconclusive check uses the explicit `on_indeterminate` action (`warn` or `deny`); do not silently treat it as a pass.
- Invalid decision configuration or an execution failure must be reported as an error with no favorable advisory. An advisory of `deny` is not a technical error and does not change the CLI exit contract. The caller must act on it explicitly.
- Record the decision policy identity and digest separately from the policy-pack revision and plan digest. Keep underlying checks and findings unchanged whether or not the advisory is enabled.

## Example configuration

Save this as `ci/production-decision.yaml` in the caller's repository, or have CI check it out at a pinned revision. A monitoring policy can explicitly map high to warn and use the same evaluation profile.

```yaml
schema_version: "1"
name: production
severity:
  critical: deny
  high: deny
  medium: warn
  low: warn
  info: pass
on_indeterminate: deny
overrides:
  org.aws.approved-module: warn
```

If the only finding is a high-severity `org.aws.approved-module` finding, it is still recorded as high. Its rule-ID override makes the overall recommendation `warn`. A different high finding with no override yields `deny`.

The report adds an object like this when requested (digest abbreviated here):

```json
{
  "advisory": {
    "recommendation": "warn",
    "policy": {"name": "production", "digest": "sha256:..."},
    "reasons": [
      {"rule_id": "org.aws.approved-module", "action": "warn", "matched_by": "rule_override"}
    ]
  }
}
```

Use the same `checks`, `findings` and `summary` fields as the report without an advisory. Tests cover no-policy, severity actions, rule-ID precedence, aggregation, inconclusive checks and invalid policy input. Resource-scoped exceptions, justifications and expiry can be designed later; they must never remove evidence.

This optional advisory is independent of the [Rego deployment policy](deployment-policy.md). The latter can read the completed report (including the advisory when requested) and the workflow-supplied environment and operation.
