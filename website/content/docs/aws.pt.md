---
title: Pacote de regras AWS FSBP
description: Regras de plan baseadas no AWS Security Hub Foundational Security Best Practices.
url: /pt/aws/
weight: 17
---

## Escolha a cobertura

O pacote usa controles do AWS Security Hub Foundational Security Best Practices (FSBP). O perfil `fsbp-plan` seleciona 54 checagens; `fsbp-critical-high`, 42; e `fsbp-medium`, 12. Há também perfis de controles críticos e EKS.

~~~bash
./bin/iac-policy-gate evaluate \
  --plan plan.json --config policy-gate.aws-fsbp.yaml \
  --profile fsbp-critical-high --format json
~~~

O Gate avalia o que pode ser confirmado no plano. Isso não substitui o monitoramento da infraestrutura em execução nem comprova conformidade global.

## Exemplos e limites

Controles de rede podem detectar portas sensíveis abertas pra qualquer origem quando a configuração está no plano. Já bloquear módulos de origem não homologada depende de regras e evidências da sua organização; não é um controle pronto do pacote AWS.

[Catálogo de checagens](https://github.com/iacstack/iac-policy-gate/blob/v1.2.0/docs/aws-fsbp-catalog.md) · [Cobertura e limites](https://github.com/iacstack/iac-policy-gate/blob/v1.2.0/docs/aws-fsbp-controls.md)

Consulte o [padrão AWS FSBP](https://docs.aws.amazon.com/securityhub/latest/userguide/fsbp-standard.html) para a definição dos controles. O pacote do Gate é uma seleção pré-apply baseada nesse padrão, não a implementação completa do Security Hub.

## Catálogo de controles {#catalog}

Filtre por serviço, ID ou severidade. A cobertura parcial indica que o plan não contém toda a evidência necessária; a ausência de evidência não é aprovação.

{{< fsbp-catalog >}}

<div class="pager"><a href="../pipelines/">← Integração com CI</a></div>
