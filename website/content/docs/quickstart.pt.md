---
title: Do plan aos dois avisos
description: Avalie um plan de exemplo e veja dois avisos, sem provisionar na AWS.
url: /pt/quickstart/
weight: 13
---

[Trilha de aprendizado](../guides/#learning-path) · **Etapa 1/5**

**Antes de começar:** Use Bash e jq. A instalação é feita uma vez nesta etapa.

**macOS:** os arquivos publicados são apenas Linux amd64/arm64. Use um container/VM Linux ou siga [Compilar do código-fonte](../build/) no Mac com a versão do Go indicada no `go.mod` da release; não há binário oficial macOS na v1.2.1.

## 1. Faça um fork do repositório {#step-1}

Faça um fork do [IaC Policy Gate](https://github.com/iacstack/iac-policy-gate) no seu provedor Git. Se estiver usando outro provedor, importe uma cópia do repositório. Faça o checkout do seu fork na máquina e abra um terminal na raiz dele. A cópia já tem o plan de exemplo, o perfil e as regras.

## 2. Coloque o binário no checkout {#step-2}

O fork copia os arquivos do Git; não conte com os downloads da release no fork. Use o [binário oficial da v1.2.1](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.1) e deixe-o em `bin/` no seu checkout, sem comitar o executável. No Linux ou WSL, com curl, tar, sha256sum e jq:

~~~bash
set -e
case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "Unsupported Linux architecture" >&2; exit 1 ;;
esac

version=v1.2.1
archive="iac-policy-gate_${version}_linux_${arch}.tar.gz"
base="https://github.com/iacstack/iac-policy-gate/releases/download/$version"
bin_dir="$PWD/bin"
download_dir=$(mktemp -d)
mkdir -p "$bin_dir"
(
  cd "$download_dir"
  curl -fLO "$base/$archive"
  curl -fLO "$base/SHA256SUMS"
  sha256sum --ignore-missing -c SHA256SUMS &&
    tar -xzf "$archive" -C "$bin_dir"
)
./bin/iac-policy-gate --version
~~~

Não precisa instalar Go, Terraform ou configurar uma conta AWS pra esse teste.

## 3. Veja o plan de exemplo {#plan}

O <a href="../../examples/security-group/security-group.plan.json" download>JSON de teste</a> propõe um security group direto na raiz e SSH na **porta 22** aberto pra **`0.0.0.0/0`**. A regra AWS `EC2.19` aponta a exposição. A regra da equipe `org.sg.root-resource` aponta a declaração fora de módulo. Não é um teste da procedência de módulos filhos.

## 4. Rode o teste local {#evaluate}

~~~bash
./bin/iac-policy-gate evaluate \
  --plan examples/quickstart/security-group.plan.json \
  --config ./policy-gate.quickstart.yaml \
  --profile quickstart \
  --decision-policy ./examples/quickstart/monitor.yaml \
  --format json > policy-report.json

jq '{recommendation: .advisory.recommendation,
     findings: [.findings[] | {rule_id, severity, resource_address, message}],
     reasons: [.advisory.reasons[] | {rule_id, action}]}' policy-report.json
~~~

O `evaluate` não recebe a URL do fork. Ele lê `--config` no checkout em que você já está e seleciona `--profile quickstart` dentro desse YAML.

~~~text
{
  "recommendation": "warn",
  "findings": [
    {
      "rule_id": "EC2.19",
      "severity": "critical",
      "resource_address": "aws_security_group.quickstart",
      "message": "A planned unrestricted ingress rule includes at least one AWS-designated high-risk TCP port."
    },
    {
      "rule_id": "org.sg.root-resource",
      "severity": "high",
      "resource_address": "aws_security_group.quickstart",
      "message": "Declare this security group through the organization's approved module, not as a root resource."
    }
  ],
  "reasons": [
    {
      "rule_id": "EC2.19",
      "action": "warn"
    },
    {
      "rule_id": "org.sg.root-resource",
      "action": "warn"
    }
  ]
}
~~~

`findings[].message` descreve por que cada regra disparou. Neste plan, `EC2.19` aponta SSH aberto para a internet e `org.sg.root-resource` aponta o security group declarado diretamente na raiz. As duas mensagens são sobre o mesmo recurso.

<aside><code>critical</code> e <code>high</code> são as severidades dos achados. O <code>warn</code> vem da política do exemplo: o teste não bloqueia uma esteira nem aplica recursos.</aside>

## Prévia opcional: veja a decisão no mesmo plan {#decision}

Se é sua primeira vez, pare depois de confirmar os dois avisos. Você pode seguir direto para [Regras e perfis](../policies/) e voltar a esta prévia depois.

Rode de novo com a política de deploy em Rego. O parecer de monitoramento continua `warn`, mas a política de deploy lê os achados e retorna `Deny` por causa da exposição crítica. São dois campos com funções diferentes.

~~~bash
./bin/iac-policy-gate evaluate \
  --plan examples/quickstart/security-group.plan.json \
  --config ./policy-gate.quickstart.yaml \
  --profile quickstart \
  --decision-policy ./examples/quickstart/monitor.yaml \
  --deploy-policy ./examples/deployment/deploy.rego \
  --deploy-context ./examples/deployment/uat-apply.json \
  --format json > deployment-report.json

jq '{advisory: .advisory.recommendation,
     action: .deployment_decision.action,
     reason: .deployment_decision.reason,
     findings: [.findings[] | {rule_id, severity, resource_address, message}]}' deployment-report.json
~~~

<aside><strong>Onde a próxima etapa lê:</strong> <code>.advisory.recommendation</code> é o parecer; <code>.deployment_decision.action</code> é a saída que a esteira usa pra decidir a rota. A razão está em <code>.deployment_decision.reason</code>. O Gate não precisa falhar o processo só pra devolver <code>Deny</code>; a esteira deve ler o campo e parar.</aside>

Na etapa 5 da trilha, veja o [workflow completo, com as três rotas](../pipelines/#github-actions).

<aside><strong>Antes de avançar:</strong> O plan de Security Group retorna os dois achados com mensagem e o parecer <code>warn</code>. A decisão <code>Deny</code> no fim é uma prévia opcional.</aside>

<div class="pager"><a href="../guides/#learning-path">← Trilha de aprendizado</a><a href="../policies/">Regras e perfis →</a></div>
