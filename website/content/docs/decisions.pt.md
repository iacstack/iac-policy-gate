---
title: Você define o que pode ir pro apply
description: Escreva os critérios em Rego e compartilhe a mesma versão entre esteiras.
url: /pt/decisions/
weight: 15
---

[Trilha de aprendizado](../guides/#learning-path) · **Etapa 3/5**

**Antes de começar:** Use o binário e o checkout do Quickstart. Esta etapa compara decisões; nenhum apply é executado.

## Teste as três decisões {#test-decisions}

`Allow` continua pelos controles da esteira; `RequireApproval` aguarda aprovação humana do plano salvo; `Deny` bloqueia. A decisão é produzida pela regra `data.deploy.decision`, que recebe o plano, o relatório e o contexto confiável de ambiente e operação. O Gate não executa Terraform nem concede aprovação.

~~~bash
(
set -euo pipefail
for pair in 'plan-pass uat-apply' 'plan-pass production-apply' 'plan-fail uat-apply'; do
  read -r plan context <<< "$pair"
  ./bin/iac-policy-gate evaluate \
    --plan "testdata/$plan.json" --format json \
    --deploy-policy examples/deployment/deploy.rego \
    --deploy-context "examples/deployment/$context.json" |
    jq -e --arg plan "$plan" --arg context "$context" '
      if .evaluation_status == "completed" and .deployment_decision then
        {plan: $plan, context: $context,
         decision: (.deployment_decision | {action, reason}),
         findings: [.findings[] | {rule_id, severity, resource_address, message}]}
      else error(.error // "Missing deployment decision") end'
done
)
~~~

O plano de teste passa em UAT e pede aprovação em produção. O terceiro caso usa outro plano, com violação, e retorna `Deny`. Esses dados são sintéticos; não reutilize em produção um plano real gerado em UAT.

## Escreva a sua decisão

Exemplo: negar quando a checagem de tag produzir um achado; nos demais casos, exigir revisão. Salve o exemplo em `owner-deploy.rego`, use-o no lugar de `examples/deployment/deploy.rego` e inclua `--profile expanded` no caso `plan-fail`.

~~~rego
package deploy

import rego.v1

decision := {"action": "Deny", "reason": "Required checks were inconclusive."} if {
    input.report.summary.rules_indeterminate > 0
} else := {"action": "Deny", "reason": "The bucket is missing an owner tag."} if {
    some finding in input.report.findings
    finding.rule_id == "demo.team.owner-tag"
} else := {"action": "RequireApproval", "reason": "This example does not auto-approve changes."}
~~~

Na esteira, use as três rotas no [exemplo completo de GitHub Actions](../pipelines/#github-actions).

<aside>O parecer YAML opcional (<code>pass</code>, <code>warn</code>, <code>deny</code>) é outro recurso e não substitui a decisão de deploy. <a href="https://github.com/iacstack/iac-policy-gate/blob/v1.2.0/docs/decision-policy.md">Ver o contrato do parecer</a>.</aside>

<aside><strong>Antes de avançar:</strong> O mesmo plan dá <code>Allow</code> em UAT e <code>RequireApproval</code> em produção. Um plan com violação dá <code>Deny</code>.</aside>

<div class="pager"><a href="../policies/">← Regras e perfis</a><a href="../approved-modules/">Módulos homologados →</a></div>
