---
title: O que é o Policy Gate?
description: Governança antes do apply, sem trocar de esteira.
url: /pt/product/
weight: 12
---

O IaC Policy Gate é uma CLI em Go com Open Policy Agent (OPA) embutido. Ele avalia planos de Terraform e OpenTofu com as regras versionadas da sua organização. Você roda o binário no seu runner, sem um servidor OPA separado, Kubernetes ou o IaC Stack Controller.

<nav aria-label="Nesta página"><ul><li><a href="#problem">O problema</a></li><li><a href="#solution">A solução</a></li><li><a href="#architecture">Arquitetura</a></li><li><a href="#boundaries">O que o Gate não faz</a></li></ul></nav>

## O problema: o código seguiu o padrão. E a mudança? {#problem}

<dl><dt><strong>De onde vem o módulo?</strong></dt><dd>Uma regra da empresa pode comparar a origem e a versão declaradas com uma lista homologada. O endereço <code>module.*</code> sozinho não prova a procedência.</dd><dt><strong>O que o plan pretende criar ou mudar?</strong></dt><dd>Usar um módulo aprovado não impede que outro recurso seja declarado ao lado dele. Uma regra pode identificar um security group criado na raiz; outra pode apontar SSH irrestrito no mesmo plan.</dd><dt><strong>Quem define o que passa em cada ambiente?</strong></dt><dd>A equipe de plataforma pode versionar critérios uma vez. A mesma mudança pode seguir em homologação, pedir revisão em produção ou parar por uma violação, sem duplicar esses critérios em cada pipeline.</dd></dl>

## A solução: centralize as regras, não a execução {#solution}

Mantenha as regras em Git, escolha quais checagens rodar com um perfil e faça checkout de uma revisão fixa no runner. O Gate devolve o mesmo formato de relatório para equipes e esteiras diferentes. A decisão de deploy, quando configurada, segue os critérios que você escreveu em Rego.

## Arquitetura: do plan à decisão {#architecture}

<figure><img src="../../assets/policy-gate-overview.pt.svg" width="1672" height="941" loading="lazy" alt="O runner entrega o plan JSON e as políticas versionadas ao Gate; o relatório e a decisão opcional retornam à esteira." style="max-width:100%;height:auto"><figcaption>O Gate avalia e explica. A esteira decide como encaminhar o resultado.</figcaption></figure>

1.  **Leitor do plan JSON.** Lê o plan exportado com `terraform show -json` ou `tofu show -json`. O binário original do plan fica com a esteira para eventual apply.

2.  **Configuração local e perfil.** O YAML aponta para os arquivos Rego e registra o ID, a consulta e a severidade de cada regra. O perfil seleciona regras ou grupos. A CLI não busca políticas remotas por conta própria.

3.  **Motor OPA embarcado.** Executa as consultas Rego sobre o plan. Cada checagem pode passar, falhar, não se aplicar ou ficar inconclusiva quando falta evidência.

4.  **Relatório de evidências.** Reúne checagens, contagens e achados. Cada achado informa regra, severidade, recurso e `message`. O relatório identifica o conteúdo das políticas carregadas e o digest do plan JSON.

5.  **Parecer e decisão, quando solicitados.** O YAML de parecer produz `pass`, `warn` ou `deny`. Separadamente, o Rego de deploy lê o plan, o relatório e o contexto confiável de ambiente e operação, e retorna `Allow`, `RequireApproval` ou `Deny`, com um motivo.

6.  **Próxima etapa na esteira.** A esteira interpreta a decisão, protege a aprovação humana e só aplica o plan binário correspondente. Um resultado `Deny` pode vir com código de saída `0`: a avaliação terminou, mas a mudança foi bloqueada pela política.

Veja onde cada arquivo fica e como passa de um teste local ao runner: [Do seu fork à sua primeira esteira](../pipelines/#fork-to-ci).

## O que o Gate não faz {#boundaries}

O Gate não roda `apply`, não aprova no lugar de uma pessoa e não monitora recursos em produção. O [pacote AWS FSBP](../aws/) cobre controles selecionados visíveis no plan; não substitui o Security Hub nem comprova conformidade geral. A regra de módulos homologados é um exemplo de política da organização, não uma regra pronta do pacote AWS.

<div class="pager"><a href="../quickstart/">Ver o primeiro relatório →</a><a href="../guides/#learning-path">Seguir a trilha de guias →</a><a href="../cli/">Consultar a CLI →</a></div>
