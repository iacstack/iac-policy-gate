---
title: Módulos homologados
description: Bloqueie uma origem ou versão fora da lista da empresa, antes do apply.
url: /pt/approved-modules/
weight: 16
---

[Trilha de aprendizado](../guides/#learning-path) · **Etapa 4/5**

**Antes de começar:** Depois de entender as três decisões, combine Rego, profile e política de deploy em um exemplo só.

Na raiz do checkout, use o binário v1.2.0 e o jq. Se ainda não preparou o ambiente, comece pelos [primeiros passos](../quickstart/). Rode os blocos no mesmo terminal.

## 1. Defina o que é homologado {#step-1}

O profile seleciona a regra. A lista em Rego aprova apenas a origem e a restrição de versão declaradas para o módulo fictício Contoso. Mesmo nome de chamada, origem diferente: o resultado muda. O [Rego de deploy](../decisions/) bloqueia um achado ou uma checagem inconclusiva.

~~~bash
lab=$(mktemp -d)
cat > "$lab/module-source.rego" <<'REGO'
package demo.modules

import rego.v1

# Replace these entries with approved sources and exact constraints.
approved := {"app.terraform.io/contoso/network/aws": "1.2.3"}
root := object.get(input, ["configuration", "root_module"], null)
calls := object.get(root, "module_calls", {}) if is_object(root)

check := [observation(name, calls[name]) | some name in object.keys(calls)] if {
    is_object(calls)
} else := [{
    "resource_address": "(root module)",
    "status": "indeterminate",
    "message": "The plan does not contain usable root configuration."
}]

observation(name, call) := result(name, "indeterminate", "Module source is missing.") if {
    not has_source(call)
} else := result(name, "pass", "Module source and version constraint match the allowlist.") if {
    approved[call.source] == object.get(call, "version_constraint", "")
} else := result(name, "fail", sprintf("Module source or version constraint is not approved: %s (%s).", [
    call.source, object.get(call, "version_constraint", "")
]))

has_source(call) if {
    is_object(call)
    is_string(call.source)
    trim_space(call.source) != ""
}

result(name, status, message) := {
    "resource_address": sprintf("module.%s", [name]),
    "status": status,
    "message": message
}
REGO

cat > "$lab/policy-gate.yaml" <<'YAML'
schema_version: "1"
policies:
  org.module.approved-source:
    file: module-source.rego
    query: data.demo.modules.check
    severity: high
profiles:
  approved-modules:
    include_rules: [org.module.approved-source]
YAML

cat > "$lab/deploy.rego" <<'REGO'
package deploy

import rego.v1

decision := {"action": "Deny", "reason": "An unapproved module source or version constraint was found."} if {
    some finding in input.report.findings
    finding.rule_id == "org.module.approved-source"
} else := {"action": "Deny", "reason": "The module source check was inconclusive."} if {
    input.report.summary.rules_indeterminate > 0
} else := {"action": "RequireApproval", "reason": "No blocked direct module call; this lab still requires review."}
REGO
~~~

## 2. Compare quatro plans sintéticos {#step-2}

O comando só altera os dados de configuração de uma fixture local. Não baixa módulos nem roda Terraform ou apply.

~~~bash
(
  set -euo pipefail
  fixture=testdata/plan-pass.json

  # Synthetic plans only: no modules are downloaded or installed.
  jq '.configuration.root_module.module_calls = {
    network: {
      source: "app.terraform.io/contoso/network/aws",
      version_constraint: "1.2.3"
    }
  }' "$fixture" > "$lab/approved.json"
  jq '.configuration.root_module.module_calls.network.source =
      "registry.terraform.io/other/network/aws"' \
    "$lab/approved.json" > "$lab/external.json"
  jq '.configuration.root_module.module_calls.network.version_constraint = "9.9.9"' \
    "$lab/approved.json" > "$lab/wrong-version.json"
  jq 'del(.configuration.root_module.module_calls.network.source)' \
    "$lab/approved.json" > "$lab/missing-source.json"

  for scenario in approved external wrong-version missing-source; do
    printf '\n%s\n' "$scenario"
    ./bin/iac-policy-gate evaluate \
      --plan "$lab/$scenario.json" --config "$lab/policy-gate.yaml" \
      --profile approved-modules --deploy-policy "$lab/deploy.rego" \
      --deploy-context examples/deployment/uat-apply.json --format json \
      > "$lab/$scenario.report.json"

    jq '{observations: [.checks[].observations[] | {resource_address, status, message}],
         decision: (.deployment_decision | {action, reason})}' \
      "$lab/$scenario.report.json"
  done
)
~~~

## 3. Confira a saída {#step-3}

-   **approved:** a checagem passa; a política do lab ainda exige `RequireApproval`.
-   **external** e **wrong-version:** `Deny`; a mensagem identifica `module.network` e a origem ou versão não aprovada.
-   **missing-source:** a checagem é inconclusiva; esse lab retorna `Deny`.

<aside>Exemplo para chamadas diretas da raiz. Ele verifica os campos <code>source</code> e <code>version_constraint</code> emitidos pelo <a href="https://github.com/hashicorp/terraform/blob/v1.17.2/internal/command/jsonconfig/config.go">Terraform 1.17.2</a>, não inspeciona dependências transitivas nem atesta o código do módulo. Na sua esteira, valide o formato emitido e use um plan gerado pelo próprio runner.</aside>

<aside><strong>Antes de avançar:</strong> O módulo homologado passa na regra, mas ainda pede revisão neste exemplo. Origem externa, versão não homologada e origem ausente retornam <code>Deny</code>.</aside>

<div class="pager"><a href="../decisions/">← Decisões de deploy</a><a href="../pipelines/">Integração com CI →</a></div>
