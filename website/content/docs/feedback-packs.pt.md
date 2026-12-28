---
title: Feedback e pacotes opcionais
description: Revise um plano ou documento IAM e exporte SARIF com localizações verificáveis.
url: /pt/feedback-packs/
weight: 20
---

Use o [binário verificado da v1.2.1](../quickstart/#step-2) e o checkout correspondente. Os dois pacotes são opcionais. Não é preciso ter conta na nuvem.

## Revise uma mudança sintética

Execute na raiz do repositório. Proteja os relatórios e use um caminho novo para cada exportação.

~~~bash
out=$(mktemp -d)
./bin/iac-policy-gate evaluate --plan examples/packs/review.plan.json \
  --config policies/common/policy-gate.yaml --profile basic \
  --format json --sarif "$out/common.sarif" > "$out/common.json"

./bin/iac-policy-gate evaluate --plan examples/packs/review.plan.json \
  --config policies/aws/iam/policy-gate.yaml --profile basic \
  --format json > "$out/iam.json"

./bin/iac-policy-gate evaluate-iam --policy examples/packs/identity.json \
  --kind identity --config policies/aws/iam/policy-gate.yaml \
  --format json --sarif "$out/identity.sarif" > "$out/identity.json"
~~~

* **Common 1.0.0** aponta o nome do bucket e a falta da tag de responsável. Em `policies/common/policy-gate.yaml`, ajuste `parameters.targets` por tipo e atributo. Defina o prefixo de nome, as chaves de tags exigidas e o tipo do input, com lista ou expressão regular opcional. Por exemplo, `example_service: {attribute: replicas, type: number, allow: [1, 2]}` limita o número planejado de réplicas. Em `approved`, informe as origens exatas do Git ou registry. A restrição declarada não comprova a versão instalada. O [exercício de módulos](../approved-modules/) continua disponível separadamente.
* **AWS IAM 1.0.0** produz sete achados. O vínculo que mostra apenas a referência deixa cinco regras com observações inconclusivas. Em `policies/aws/iam/policy-gate.yaml`, escolha `permissions`, `trust` ou os dois com `basic`. Configure `services`, `blocked` e `scopable` para sua organização. Inclua em `scopable` apenas ações que aceitam escopo por recurso. Os testes descrevem statements planejados. Acesso efetivo e validação completa da gramática AWS exigem análise separada.
* **IAM avulso** localiza uma permissão ampla de PassRole na linha 4. Use `--kind identity`, `trust` ou `resource`. O resultado identifica o documento por digest e não autoriza deploy.

## Leia as evidências

Use `finding_id`, `rule_id`, `resource_address`, `attribute` quando disponível, `reason`, `remediation` e `profile` para orientar a revisão. A evidência IAM identifica o índice do statement a partir de zero. O Gate não altera a política automaticamente.

Achados do plano permanecem no JSON e no SARIF com `source_mapping: unmapped`. Só localizações comprovadas podem aparecer como alertas no GitHub. Preserve o resumo da CI e consulte `summary.rules_indeterminate` mesmo sem alertas. Um erro técnico retorna 2. Com saída 0, ainda é necessário ler a [decisão de deploy](../decisions/) e seguir os [controles da esteira](../pipelines/).

## Rastreabilidade (v1.3.0)

A v1.3.0 suporta localizações fornecidas pelo operador, vinculadas pelos hashes do plan e do arquivo. O resultado diferencia associação mapeada, parcial e desconhecida; não infere HCL nem altera decisões. Não disponível na v1.2.1. Use o binário verificado da v1.3.0 após a publicação. Veja o [guia de rastreabilidade](https://github.com/iacstack/iac-policy-gate/blob/main/docs/source-provenance.md).
