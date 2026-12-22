---
title: "Solução de problemas"
description: "Diagnostique erros de avaliação, achados e decisões na esteira."
url: /pt/troubleshooting/
weight: 22
---

| Sintoma | O que checar primeiro |
| --- | --- |
| Binário não executa | Confira a arquitetura Linux e o checksum; no Windows use WSL. Veja [instalação](../quickstart/). |
| Plan inválido | Use JSON exportado com `terraform show -json tfplan` ou `tofu show -json tfplan`, não o plan binário. |
| Configuração ou regra não encontrada | Informe o YAML local com `--config` e confira o perfil; caminhos Rego são relativos ao arquivo. |
| Código de saída 2 | Erro de avaliação ou de uso. Leia stderr e, quando presente, `.error` no relatório. Pare a esteira. |
| Deny com saída 0 | Resultado normal: a avaliação concluiu. Leia `.deployment_decision.reason` e bloqueie o apply. |
| Campo de decisão ausente | As flags de política de deploy e contexto devem vir juntas. Se a decisão for obrigatória, bloqueie na ausência. |
| Checagem indeterminada | Verifique se o plan contém a evidência necessária; não conte ausência de evidência como aprovação. |

## Evidências para compartilhar

Reúna a versão do Gate, revisão das políticas, perfil, código de retorno, ID da regra e o erro sem dados sensíveis. Não publique plans completos, credenciais ou relatórios/logs que possam conter segredos.

Veja o [contrato da CLI](../cli/#exit-codes) e a [integração com CI](../pipelines/).
