---
title: Guias
description: Use o mesmo checkout e o mesmo binário v1.2.0 do começo ao fim. As quatro primeiras etapas rodam localmente, com planos sintéticos e sem credenciais AWS. Na última, o GitHub Actions executa o fluxo num repositório de teste, sem criar recursos na nuvem.
url: /pt/guides/
weight: 11
---

## Caminho recomendado {#learning-path}

1.  [**Primeiros passos**](../quickstart/) · Comece por aqui.\
    Rodar o binário sem AWS e ler o primeiro relatório.\
    **Antes de avançar:** O plan de Security Group retorna os dois achados com mensagem e o parecer `warn`. A decisão `Deny` no fim é uma prévia opcional.

2.  [**Regras e perfis**](../policies/)\
    Entender de onde vem um achado: a regra Rego, o YAML e o perfil.\
    **Antes de avançar:** O perfil `ownership` avalia só a regra de tag e mostra por que o bucket falhou. Escrever a regra de `cost-center` é um exercício extra.

3.  [**Decisões de deploy**](../decisions/)\
    Separar o achado técnico da decisão que a esteira usa.\
    **Antes de avançar:** O mesmo plan dá `Allow` em UAT e `RequireApproval` em produção. Um plan com violação dá `Deny`.

4.  [**Módulos homologados**](../approved-modules/)\
    Usar as duas peças juntas: checagem da origem e decisão de deploy.\
    **Antes de avançar:** O módulo homologado passa na regra, mas ainda pede revisão neste exemplo. Origem externa, versão não homologada e origem ausente retornam `Deny`.

5.  [**Integração com CI**](../pipelines/)\
    Levar o fluxo local pra esteira, com checkout das regras e uma rota por decisão. [Do seu fork à sua primeira esteira](../pipelines/#fork-to-ci).\
    **Antes de avançar:** O GitHub Actions lê o resultado: libera, espera a aprovação humana ou bloqueia. O exemplo usa `terraform_data` e não precisa de conta AWS.

## Fora da trilha {#optional}

[Compilar do código-fonte](../build/). Use só se quiser alterar ou recompilar a ferramenta. Nenhuma das cinco etapas exige Go.

## Referências {#reference}

<div class="cards docs-cards"><a href="../cli/"><span>REFERÊNCIAS <i>↗</i></span><h3>Referência da CLI</h3><p>Comandos, parâmetros, valores padrão e códigos de saída.</p></a><a href="../aws/"><span>REFERÊNCIAS <i>↗</i></span><h3>Pacote de regras AWS FSBP</h3><p>Regras de plan baseadas no AWS Security Hub Foundational Security Best Practices.</p></a></div>

## Integrações e operação

- [Integração com IaC Stack](../iacstack-integration/)
- [Outras esteiras de CI](../pipelines/#other-ci)
- [Solução de problemas](../troubleshooting/)
