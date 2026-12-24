---
title: Compilar do código-fonte
description: Compile o Policy Gate em Go ou use o binário publicado com seu próprio pacote de políticas.
url: /pt/build/
weight: 20
---

## Quando vale a pena compilar?

Se você só quer usar regras do seu fork, **não precisa** de outro binário. Faça checkout do pacote e passe `--config` e `--profile`. Compile se mudou o código da CLI ou quer testar um comportamento novo.

## Build na raiz do fork

Para o código da v1.2.1, instale **Go 1.26 ou compatível** conforme o [`go.mod`](https://github.com/iacstack/iac-policy-gate/blob/v1.2.1/go.mod). O primeiro build pode baixar as dependências Go.

~~~bash
go version
mkdir -p bin
go build -mod=readonly -trimpath -o bin/iac-policy-gate ./cmd/iac-policy-gate
./bin/iac-policy-gate --version
~~~

O binário local sem metadados de release responde `dev` em `--version`. Isso é esperado.

## Qual é o padrão se eu esquecer `--config`?

A CLI lê `policy-gate.yaml` na pasta de onde é chamada; o perfil padrão é `basic`. Você pode manter um `policy-gate.yaml` do seu time no checkout e rodar dali. No runner, prefira o caminho explícito pra não depender do diretório atual.

Se quiser outro **arquivo local** por padrão no seu build, altere o segundo argumento de `flags.String("config", ...)` em [`internal/gate/cli.go`](https://github.com/iacstack/iac-policy-gate/blob/v1.2.1/internal/gate/cli.go), por exemplo:

~~~text
config := flags.String("config", "company/policy-gate.yaml", "local policy configuration")
~~~

Depois, recompile. Esse caminho é relativo ao diretório de execução. **Não existe URL de repositório padrão:** um endereço remoto nessa linha não faz o Gate baixar nada. Isso exigiria implementar e manter resolução remota, revisão fixada e autenticação.

## O que controlar sem recompilar

`--plan` (JSON), `--config` (YAML local), `--profile` (nome dentro do YAML), `--format` (texto ou JSON) e, opcionalmente, `--decision-policy` (parecer YAML) ou `--deploy-policy` junto de `--deploy-context` (decisão de deploy e contexto confiável).

<div class="pager"><a href="../quickstart/">← Primeiros passos</a><a href="../pipelines/">Integração com CI →</a></div>
