# Architecture Decision Records

These records capture durable product decisions and their rationale, not a release plan or a second architecture specification. The first records are retrospective, recorded on 2026-12-24 against the published v1.2.1 baseline. The recorded date is not a claim about the original decision date; Accepted refers to the established maintained design evidenced by the linked source, not the outcome of a new release or production qualification.

| ADR | Status | Decision |
| --- | --- | --- |
| [0001](0001-local-deterministic-evaluator.md) | Accepted | Local deterministic evaluation in one Go CLI |
| [0002](0002-versioned-policy-packs.md) | Accepted | Evaluate the whole plan with versioned composable policies |
| [0003](0003-pipeline-owned-enforcement.md) | Accepted | Separate findings, recommendations, deployment decisions and authorization |
| [0004](0004-structured-feedback-sarif.md) | Accepted | Versioned structured findings and truthful SARIF export |
| [0005](0005-opt-in-packs-and-evidence-limits.md) | Accepted | Opt-in policy packs and evidence-bounded coverage |
| [0006](0006-offline-iam-analysis.md) | Accepted | Analyze rendered IAM documents offline without claiming effective permissions |
| [0007](0007-apache-2-and-release-provenance.md) | Accepted | Apache-2.0 project source and artifact-specific distribution review |
| [0008](0008-single-release-pipeline.md) | Accepted | One release workflow, evidence-based qualification and unchanged promotion |
| [0009](0009-operator-supplied-plan-provenance.md) | Proposed | Opt-in, explicitly operator-supplied plan provenance |

Consult existing records when qualifying a requirement or designing a change. Use sequential numbers and the status Proposed, Accepted, Rejected or Superseded. Record context, actual alternatives, decision, consequences, validation and references. A material new decision requires maintainer acceptance before being marked Accepted. Preserve previous records; when superseding one, link the successor and mark the prior record Superseded instead of silently rewriting history. Do not record private credentials, internal discussions or sensitive plan data.

Canonical references: [architecture](../architecture.md), [roadmap](../roadmap.md), [changelog](../../CHANGELOG.md), [licensing scope](../licensing.md). Architecture and product contracts remain the source of implementation detail; ADRs explain why their boundaries exist. Release notes and qualification documentation govern release availability, support and test status.
