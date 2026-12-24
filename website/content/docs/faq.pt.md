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

A v1.2.0 oferece Linux amd64/arm64. No Windows, use WSL; no macOS, use um ambiente Linux ou [compile do código-fonte](../build/).

## Posso escrever minhas regras?

Sim. Registre suas regras Rego e selecione-as em um perfil. Veja [Regras e perfis](../policies/) ou rode os [primeiros passos](../quickstart/).

## Podemos usar o Gate internamente com Apache-2.0? {#license-faq}

O código-fonte próprio atual usa Apache-2.0. O uso comercial é permitido; executar uma CLI independente e sem modificações não exige, por si só, publicar os módulos de Terraform ou o código da esteira. Confira os termos da release utilizada, as obrigações de distribuição e a política da empresa. Veja as [perguntas práticas sobre a licença](../legal/#license-faq).

## Compare as abordagens {#compare-approaches}

| Abordagem | Quando considerar |
| --- | --- |
| [Checkov](https://www.checkov.io/7.Scan%20Examples/Terraform%20Plan%20Scanning.html) | Buscar configurações inadequadas no código IaC e nos plans de Terraform com seu conjunto de checagens. |
| [Trivy](https://trivy.dev/docs/latest/guide/coverage/iac/terraform/) | Avaliar configurações e plans de Terraform dentro de uma esteira mais ampla de segurança. |
| [OPA diretamente](https://www.openpolicyagent.org/docs/terraform) | Construir o contrato de avaliação e decisão com Rego e um motor de políticas de uso geral. |
| **IaC Policy Gate** | Avaliar o plan com catálogo de regras Rego versionado e perfis, checar módulos homologados e devolver relatório estruturado e decisão de deploy opcional para a esteira. |

Essas ferramentas podem coexistir. O Gate incorpora OPA, mas não substitui scanners gerais de segurança nem a conformidade dos recursos em execução na nuvem. Não executa o Terraform apply nem concede aprovação. A [integração com IaC Stack](../iacstack-integration/) é opcional.
