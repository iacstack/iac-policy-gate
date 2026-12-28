---
title: Referência da CLI
description: Comandos, parâmetros e códigos de saída do IaC Policy Gate v1.2.1.
url: /pt/cli/
weight: 19
---

## Comandos {#commands}

Use `--sarif NOVO_CAMINHO` junto com texto ou JSON para gravar um arquivo SARIF 2.1.0 novo. Execute `iac-policy-gate evaluate-iam --policy ARQUIVO --kind identity|trust|resource --config CAMINHO` para um documento IAM avulso. Escolha um dos três tipos. A avaliação avulsa recusa parâmetros de deploy. Veja [exemplos e perfis](../feedback-packs/).

<dl>
<dt><code>iac-policy-gate evaluate --plan PATH</code></dt><dd>Avalia um plan com as políticas selecionadas.</dd>
<dt><code>iac-policy-gate --version</code> / <code>iac-policy-gate version</code></dt><dd>Mostra a versão do binário.</dd>
<dt><code>iac-policy-gate --help</code> / <code>iac-policy-gate evaluate --help</code></dt><dd>Mostra o uso. Você também pode usar <code>-h</code>.</dd></dl>

## Parâmetros de evaluate {#flags}

<dl><dt><code>--plan PATH</code></dt><dd><strong>Obrigatório.</strong> Caminho do plan em JSON exportado com <code>terraform show -json tfplan</code> ou <code>tofu show -json tfplan</code>. Não passe o arquivo binário <code>tfplan</code>.</dd>
<dt><code>--config PATH</code></dt><dd><strong>Padrão: <code>policy-gate.yaml</code>.</strong> YAML local do pacote de políticas. O CI faz checkout do pacote antes da avaliação; a flag não recebe URL. Os caminhos de Rego são relativos ao arquivo de configuração.</dd>
<dt><code>--profile NAME</code></dt><dd><strong>Padrão: <code>basic</code>.</strong> Nome de um perfil definido no YAML. Seleciona quais regras avaliar, não se o deploy será aprovado.</dd>
<dt><code>--format text|json</code></dt><dd><strong>Padrão: <code>text</code>.</strong> <code>text</code> é pra leitura no terminal; <code>json</code> é pra filtros com jq, relatórios e uso pela esteira.</dd>
<dt><code>--decision-policy PATH</code></dt><dd><strong>Opcional.</strong> YAML que interpreta achados e gera o parecer <code>pass</code>, <code>warn</code> ou <code>deny</code>. Sem essa flag o relatório não inclui <code>advisory</code>.</dd>
<dt><code>--deploy-policy PATH</code></dt><dd><strong>Opcional, junto de <code>--deploy-context</code>.</strong> Arquivo Rego com <code>data.deploy.decision</code>. Retorna <code>Allow</code>, <code>RequireApproval</code> ou <code>Deny</code>, mais o motivo.</dd>
<dt><code>--deploy-context PATH</code></dt><dd><strong>Opcional, junto de <code>--deploy-policy</code>.</strong> JSON com <code>environment</code> (texto não vazio) e <code>operation</code> (<code>apply</code> ou <code>destroy</code>). Gere a partir de dados confiáveis da esteira.</dd></dl>

## Saída e códigos de retorno {#exit-codes}

`0` significa que a avaliação terminou. Ela ainda pode retornar `Deny` ou `RequireApproval`. `2` indica erro de argumentos ou de avaliação. Se não houver uma decisão válida, não rode o apply.

O Gate não usa o código de saída `1` para `Deny`. Um script da sua esteira pode retornar `1` para bloquear o job depois de ler a decisão; esse código é do script, não do Gate.

No JSON, `.findings[].message` explica o achado e `.deployment_decision.reason` explica a decisão. Em erros devolvidos pelo relatório, leia `.error`. Erros de uso da CLI podem sair em stderr.

Veja os [primeiros passos](../quickstart/) ou como [consumir a saída na esteira](../pipelines/).

## Parâmetros da versão candidata

`evaluate --source-map PATH --source-root DIR` recebe um mapa de origem fornecido pelo operador e um checkout protegido. As duas flags devem ser usadas juntas. Sem inferência HCL nem novas políticas; não disponível na v1.2.1. Veja a [rastreabilidade da candidata](../feedback-packs/).
