---
title: "Notas de versão"
description: "Versões publicadas do IaC Policy Gate e referências para download."
url: /pt/releases/
weight: 23
---

## v1.3.0

Rastreabilidade opcional de achados do plan com localizações revisadas pelo operador, hashes dos bytes do plan e do arquivo, e estados mapeado, parcial e desconhecido em JSON schema 1 e SARIF. Sem novas regras ou pacotes; decisões e códigos de saída são preservados. Veja [rastreabilidade](../feedback-packs/) e confirme a disponibilidade na [página oficial de releases](https://github.com/iacstack/iac-policy-gate/releases) antes de baixar.

## v1.2.1 · 24 de dezembro de 2026

A v1.2.1 é a primeira release publicada desta série. A verificação de integridade interrompeu o empacotamento da tag v1.2.0 antes da publicação. O fluxo corrigido prepara os binários fora do checkout.

- Revise orientações determinísticas e exporte SARIF junto com o JSON de schema 1. Achados do plano sem localização continuam identificados.
- Selecione os [pacotes Common e AWS IAM](../feedback-packs/) ou revise JSON IAM avulso com a linha do statement. As decisões, os códigos de saída e as 54 regras FSBP foram preservados.
- Baixe o pacote Linux amd64 ou arm64 com checksums e o código-fonte correspondente. O material próprio usa Apache-2.0. Consulte as [licenças de terceiros](../legal/).

[Release e checksums](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.2.1) · [Registro de mudanças](https://github.com/iacstack/iac-policy-gate/blob/v1.2.1/CHANGELOG.md)

## v1.1.0 · 18 de dezembro de 2026

- Atualização do OPA embutido para v1.23.3.
- Primeiros passos locais com plan de Security Group, binário verificado da release, dois achados de exemplo e parecer de monitoramento.
- Arquivos Linux amd64 e arm64 publicados com SHA256SUMS.

[Download e release](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.1.0) · [Mudanças desde v1.0.0](https://github.com/iacstack/iac-policy-gate/compare/v1.0.0...v1.1.0)

## v1.0.0 · 16 de dezembro de 2026 (UTC)

- Primeira release v1 publicada com CLI em Go, OPA embutido, perfis versionados, avaliação de plan e política de deploy Rego opcional.
- Arquivos Linux amd64 e arm64 publicados com SHA256SUMS.

[Release v1.0.0](https://github.com/iacstack/iac-policy-gate/releases/tag/v1.0.0)

Fixe separadamente a versão do binário e a revisão do pacote de políticas. Leia as notas da release e valide regras e decisões com plans representativos antes do upgrade. Guarde o binário anterior verificado e a revisão compatível de políticas/configuração. Em caso de falha, restaure os dois e repita os testes de política e decisão antes de permitir o apply. O Gate não tem migração de cluster ou de state.

[Todas as releases](https://github.com/iacstack/iac-policy-gate/releases)
