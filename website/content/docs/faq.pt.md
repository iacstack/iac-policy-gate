---
title: "Perguntas frequentes"
description: "Respostas para times que avaliam o IaC Policy Gate."
url: /pt/faq/
weight: 21
---

## Preciso de Kubernetes, Argo ou de um servidor OPA?

Não. O Gate é uma CLI em Go com OPA embutido. Rode o binário da release no runner da sua esteira. A [integração com IaC Stack](../iacstack-integration/) é opcional.

## Ele impede qualquer recurso fora das regras?

Ele avalia o plan recebido com o perfil e a política selecionados. Evidência desconhecida ou não suportada não conta como aprovação. O [AWS FSBP](../aws/) cobre controles selecionados que podem ser avaliados pelo plan, não a conformidade de recursos em execução.

## Quem aprova e aplica?

A esteira é responsável por ambos. A decisão de deploy opcional devolve uma ação e o motivo; ela não concede aprovação nem chama o Terraform.

## O Gate baixa as políticas?

Não. Faça checkout de uma revisão aprovada do pacote de políticas e informe o arquivo de configuração local e o perfil. Os caminhos Rego são relativos a esse arquivo.

## Em quais plataformas o binário é publicado?

A v1.1.0 oferece Linux amd64/arm64. No Windows, use WSL; no macOS, use um ambiente Linux ou [compile do código-fonte](../build/).

## Posso escrever minhas regras?

Sim. Registre suas regras Rego e selecione-as em um perfil. Veja [Regras e perfis](../policies/) ou rode os [primeiros passos](../quickstart/).
