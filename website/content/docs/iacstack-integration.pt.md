---
title: "Integração com IaC Stack Controller"
description: "Use o IaC Policy Gate após o plan do Terraform ou OpenTofu em um workflow Argo próprio."
url: /pt/iacstack-integration/
weight: 18
---

**Duas ferramentas independentes, um workflow governado.** O [IaC Stack Controller](https://iacstack.io/pt-br/) observa a IaCStack declarada e coordena a execução. O Argo Workflows executa a receita definida pelo time. O Policy Gate avalia o plan salvo no runner antes do apply.

## Fluxo de referência {#flow}

<div class="gate-stack-flow" aria-label="Fluxo do workflow">
  <div><strong>1. Intenção</strong><span>IaCStack (API do Kubernetes)</span></div>
  <div><strong>2. Coordenação</strong><span>Controller → Argo Workflow</span></div>
  <div><strong>3. Plan</strong><span>Terraform / OpenTofu → plan binário e JSON</span></div>
  <div class="gate-stack-focus"><strong>4. Policy Gate</strong><span>Rego versionado + contexto confiável → relatório e decisão</span></div>
  <div><strong>5. Decisão</strong><span>Allow → controles obrigatórios; RequireApproval → revisão protegida; Deny → bloqueio</span></div>
  <div><strong>6. Apply e acompanhamento</strong><span>Plan salvo autorizado → resultado do workflow → status da IaCStack</span></div>
</div>

O Gate não depende do IaC Stack e o controller não lê nem interpreta esse relatório automaticamente. O workflow é responsável por encaminhar a decisão, aprovar e aplicar. Você pode integrar o Gate sem alterar o controller nem a CRD.

## Implemente a etapa de política {#step}

Parta do seu [workflow registrado](https://iacstack.io/pt-br/docs/tutorials/bring-your-own/). Use um runner com o binário verificado do Policy Gate, Bash, jq e sha256sum. Faça checkout do pacote de políticas em uma revisão confiável e fixada. Plan, relatório e contexto ficam no workspace protegido ou no repositório privado de artefatos.

Após `terraform plan -out=tfplan` (ou equivalente no OpenTofu), exporte o JSON desse mesmo plan salvo. O trecho de referência pressupõe que a etapa anterior forneceu `tfplan`, `policy-pack/`, o binário verificado e `deploy-context.json` gerado a partir do destino confiável da execução.

~~~bash
set -euo pipefail
terraform show -json tfplan > plan.json
bash ./ci/evaluate-decision.sh plan.json \
  policy-pack/policy-gate.yaml basic policy-pack/deploy.rego \
  deploy-context.json policy-report.json > decision.txt
~~~

[Baixe o script de avaliação](../../examples/ci/evaluate-decision.sh). A saída é uma decisão validada, não uma autorização. Como exemplo de conexão com o template Argo, publique-a como parâmetro de saída:

~~~yaml
outputs:
  parameters:
    - name: action
      valueFrom:
        path: /workspace/decision.txt
~~~

Adapte o caminho ao workspace do seu template. É uma referência para implementar no seu WorkflowTemplate, não um workflow pronto para instalar.

## Encaminhe a decisão {#routing}

| Ação | Comportamento do workflow |
| --- | --- |
| Allow | Continue pelos controles obrigatórios e pela autorização técnica já definidos. |
| RequireApproval | Aguarde a aprovação de um revisor autorizado para o mesmo plan salvo. Se rejeitado, encerre a tentativa. |
| Deny | Encerre a tentativa sem apply. Nunca transforme Deny em pedido de aprovação. |
| Erro ou ação ausente | Bloqueie; não volte para o fluxo anterior de apply. |

**Ao adaptar o exemplo composable da v0.4.0:** `/workspace/policy-input.json` é um input reduzido da regra OPA daquele exemplo, não o JSON completo exigido pelo Policy Gate. Exporte o plan salvo completo, como acima. O template combinado usa `AutoApply`, `RequireApproval` e `Deny`: mapeie o `Allow` do Gate para `AutoApply` somente após validar a decisão; preserve as outras duas. Mantenha o caminho `NoChanges` quando o plan não tem mudanças e as etapas existentes de aprovação e autorização vinculadas ao plan.

[Exemplo composable: script de plan](https://github.com/iacstack/iac-stack-controller/blob/v0.4.0/examples/composable-pipeline/scripts/plan.sh) · [Workflow combinado](https://github.com/iacstack/iac-stack-controller/blob/v0.4.0/examples/composable-pipeline/combined/workflow.yaml)

Preserve o backend, locking e as regras existentes de integridade e autorização. Vincule o JSON avaliado ao plan salvo, proteja os artefatos e confira novamente antes do apply. A reconciliação de drift segue as mesmas políticas do workflow, inclusive aprovação quando exigida. Uma nova tentativa precisa avaliar o seu próprio plan.

Veja o [contrato de execução do IaC Stack](https://iacstack.io/pt-br/docs/reference/execution-contract/) e as [opções de aprovação](https://iacstack.io/pt-br/docs/operations/approval/).
