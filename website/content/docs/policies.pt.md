---
title: Crie sua primeira regra em Rego
description: Veja como uma regra vira uma checagem selecionável antes de entrar na pipeline.
url: /pt/policies/
weight: 14
---

[Trilha de aprendizado](../guides/#learning-path) · **Etapa 2/5**

**Antes de começar:** Já instalou o binário no Quickstart? Rode os exemplos do mesmo checkout.

## 1. Escreva a checagem {#step-1}

O exemplo abaixo lê `input.resource_changes` e exige a tag `owner` em buckets S3 gerenciados. Ele separa valores desconhecidos de falhas e não avalia exclusões puras. Reutilize a estrutura para seus próprios critérios.

<details><summary>Ver o Rego completo</summary><div class="code"><div><span>REGO</span><button type="button" class="copy"></button></div><pre><code>package gate.team.owner

import rego.v1

# Example business policy only; not a shipped framework control.
check := [item |
	some rc in input.resource_changes
	rc.type == "aws_s3_bucket"
	rc.mode == "managed"
	rc.change.actions != ["delete"]
	item := outcome(rc)
]

outcome(rc) := {
	"resource_address": rc.address,
	"status": "indeterminate",
	"message": "The plan does not establish the owner tag.",
} if {
	unknown_owner(rc.change)
} else := {
	"resource_address": rc.address,
	"status": "pass",
} if {
	after := object.get(rc.change, "after", {})
	is_object(after)
	tags := object.get(after, "tags", {})
	is_object(tags)
	owner := object.get(tags, "owner", "")
	is_string(owner)
	trim_space(owner) != ""
} else := {
	"resource_address": rc.address,
	"status": "fail",
	"message": "Add a non-empty owner tag to the planned bucket.",
}

unknown_owner(change) if {
	object.get(change, "after_unknown", {}) == true
}

unknown_owner(change) if {
	unknown := object.get(change, "after_unknown", {})
	is_object(unknown)
	tags := object.get(unknown, "tags", false)
	tags == true
}

unknown_owner(change) if {
	unknown := object.get(change, "after_unknown", {})
	is_object(unknown)
	tags := object.get(unknown, "tags", {})
	is_object(tags)
	object.get(tags, "owner", false) == true
}</code></pre></div></details>

## 2. Registre e selecione {#step-2}

Salve como `policy-gate.team.yaml` na raiz do checkout da v1.2.1. A consulta liga o pacote Rego à regra exportada e o caminho do arquivo é relativo à configuração. O módulo abaixo é só um grupo reutilizável de checagens; não é um módulo Terraform.

~~~bash
(set -o noclobber; cat > policy-gate.team.yaml <<'YAML'
schema_version: "1"
policies:
  demo.team.owner-tag:
    file: examples/team-pack/owner.rego
    query: data.gate.team.owner.check
    severity: medium
modules:
  team.ownership: [demo.team.owner-tag]
profiles:
  ownership:
    include_modules: [team.ownership]
YAML
)
~~~

Cole o bloco Bash para criar o arquivo. Se ele já existir, confira o conteúdo em vez de sobrescrevê-lo.

## 3. Rode a regra {#step-3}

~~~bash
./bin/iac-policy-gate evaluate \
  --plan testdata/plan-fail.json --config policy-gate.team.yaml \
  --profile ownership --format json |
  jq -e 'if .evaluation_status == "completed" then
    {profile, findings: [.findings[] | {rule_id, severity, resource_address, message}]}
  else error(.error // "Policy Gate evaluation did not complete") end'
~~~

~~~text
{
  "profile": "ownership",
  "findings": [
    {
      "rule_id": "demo.team.owner-tag",
      "severity": "medium",
      "resource_address": "aws_s3_bucket.example",
      "message": "Add a non-empty owner tag to the planned bucket."
    }
  ]
}
~~~

O relatório deve conter a regra `demo.team.owner-tag` com severidade `medium`. Para criar sua própria checagem, copie o Rego, mude o critério e dê a ele um ID estável. Teste valores aceitos, reprovados e desconhecidos.

<aside>O perfil seleciona <strong>o que verificar</strong>. A política de deploy define <strong>o que fazer com o resultado</strong>.</aside>

Quando chegar à integração com CI, leve este mesmo YAML e o perfil `ownership` ao runner: [Do seu fork à sua primeira esteira](../pipelines/#fork-to-ci).

## Exercício opcional: sua própria regra Rego {#custom-rego}

Depois de rodar a checagem de `owner`, escreva uma regra para `cost-center` e compare o plan com e sem a tag.

<details><summary>Abrir o exercício</summary><h3>Crie a sua regra e registre no profile</h3><p>Este exemplo exige uma tag <code>cost-center</code> em buckets novos ou alterados. O primeiro arquivo define a observação. O YAML liga a consulta Rego ao profile. O último arquivo decide: devolver <code>Deny</code> por violação ou evidência inconclusiva, ou <code>RequireApproval</code> nos demais casos.</p><div class="code"><div><span>BASH</span><button type="button" class="copy"></button></div><pre><code>lab=$(mktemp -d)
cat &gt; "$lab/cost-center.rego" &lt;&lt;'REGO'
package demo.tags

import rego.v1

check := [observation |
    some rc in input.resource_changes
    rc.mode == "managed"
    rc.type == "aws_s3_bucket"
    some action in rc.change.actions
    action in {"create", "update"}
    observation := assess(rc)
]

unknown(change) if object.get(change, "after_unknown", {}) == true
unknown(change) if object.get(change, ["after_unknown", "tags"], false) == true
unknown(change) if object.get(change, ["after_unknown", "tags", "cost-center"], false) == true

assess(rc) := finding(rc, "indeterminate", "The cost-center tag is unknown in the plan.") if {
    unknown(rc.change)
} else := finding(rc, "pass", "The bucket has a non-empty cost-center tag.") if {
    value := object.get(rc.change, ["after", "tags", "cost-center"], "")
    is_string(value)
    trim_space(value) != ""
} else := finding(rc, "fail", "Add a non-empty cost-center tag to the bucket.")

finding(rc, status, message) := {
    "resource_address": rc.address, "status": status, "message": message
}
REGO

cat &gt; "$lab/policy-gate.yaml" &lt;&lt;'YAML'
schema_version: "1"
policies:
  demo.team.cost-center:
    file: cost-center.rego
    query: data.demo.tags.check
    severity: medium
profiles:
  cost-center:
    include_rules: [demo.team.cost-center]
YAML

cat &gt; "$lab/deploy.rego" &lt;&lt;'REGO'
package deploy

import rego.v1

decision := {"action": "Deny", "reason": "The cost-center check was inconclusive."} if {
    input.report.summary.rules_indeterminate &gt; 0
} else := {"action": "Deny", "reason": "A bucket is missing the cost-center tag."} if {
    some finding in input.report.findings
    finding.rule_id == "demo.team.cost-center"
} else := {"action": "RequireApproval", "reason": "No tag violation; this lab still requires review."}
REGO</code></pre></div><h3>Compare um bucket com e sem a tag</h3><div class="code"><div><span>BASH</span><button type="button" class="copy"></button></div><pre><code>(
  set -euo pipefail
  cp testdata/plan-fail.json "$lab/missing-tag.json"
  jq '(.resource_changes[] | select(.type == "aws_s3_bucket") |
       .change.after.tags["cost-center"]) = "finance"' \
    "$lab/missing-tag.json" &gt; "$lab/with-tag.json"

  for scenario in missing-tag with-tag; do
    printf '\n%s\n' "$scenario"
    ./bin/iac-policy-gate evaluate \
      --plan "$lab/$scenario.json" --config "$lab/policy-gate.yaml" \
      --profile cost-center --deploy-policy "$lab/deploy.rego" \
      --deploy-context examples/deployment/uat-apply.json --format json \
      &gt; "$lab/$scenario.report.json"
    jq '{findings: [.findings[] | {rule_id, resource_address, message}],
         decision: (.deployment_decision | {action, reason})}' \
      "$lab/$scenario.report.json"
  done
)</code></pre></div><p><strong>Resultado:</strong> sem a tag, o relatório mostra o motivo e retorna <code>Deny</code>. Com a tag, não há achado dessa regra, e o exemplo retorna <code>RequireApproval</code>. Só o profile <code>cost-center</code> é avaliado. Para integrar a decisão, use <a href="../pipelines/#github-actions">o exemplo de GitHub Actions</a>.</p></details>

<aside><strong>Antes de avançar:</strong> O perfil <code>ownership</code> avalia só a regra de tag e mostra por que o bucket falhou. Escrever a regra de <code>cost-center</code> é um exercício extra.</aside>

<div class="pager"><a href="../quickstart/">← Primeiros passos</a><a href="../decisions/">Decisões de deploy →</a></div>
