---
title: Encaixe o Gate entre plan e apply
description: A política fica no Git. A avaliação roda no seu runner. A esteira encaminha o resultado.
url: /pt/pipelines/
weight: 17
---

[Trilha de aprendizado](../guides/#learning-path) · **Etapa 5/5**

**Antes de começar:** Antes de rodar no GitHub, confirme as três decisões localmente. Configure o Environment protegido descrito no exemplo para testar a aprovação.

## 1. Instale o binário no runner {#step-1}

Use o binário Go publicado pra arquitetura do runner. Baixe a versão fixada, confira o checksum e extraia em `./bin` no workspace do job. O runner não precisa de Go pra executar esse binário.

~~~bash
set -e
case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "Unsupported Linux architecture" >&2; exit 1 ;;
esac

version=v1.2.0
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

## 2. Faça checkout das regras separadamente {#step-2}

Faça o checkout do seu fork ou repositório de políticas em `./policy-pack`, fixando o commit ou a tag. Use o mecanismo de acesso do seu CI se o repositório for privado. A URL pertence ao checkout Git; cada `evaluate` usa o `--config` local e o `--profile` selecionado. Não é necessário pôr token no comando do Gate.

No exemplo abaixo, a política de deploy do seu time está em `policy-pack/deploy.rego`; coloque o seu arquivo ali ou ajuste o caminho. O contexto deve vir do destino resolvido pelo CI, não de dados não confiáveis do pull request.

~~~bash
# Set the repository URL and a pinned commit or tag in the CI job.
git clone "$POLICY_REPO_URL" ./policy-pack
git -C ./policy-pack checkout --detach "$POLICY_REVISION"
~~~

Se o CI já tem uma ação nativa de checkout autenticado, use-a no lugar desses comandos, com o mesmo destino `./policy-pack`. O layout abaixo mostra onde cada parte fica no mesmo job:

~~~bash
./
├── plan.json                      # from the application's Terraform
├── bin/iac-policy-gate            # verified release binary
└── policy-pack/                   # separate, pinned checkout
    ├── policy-gate.quickstart.yaml
    ├── policies/                  # shared AWS rules
    └── examples/quickstart/        # example team rule and advisory
~~~

Com o `plan.json` gerado, este comando usa o perfil de demonstração do outro checkout:

~~~bash
./bin/iac-policy-gate evaluate \
  --plan ./plan.json \
  --config ./policy-pack/policy-gate.quickstart.yaml \
  --profile quickstart \
  --format json
~~~

O YAML registra as regras e os perfis. Os caminhos de arquivo Rego são resolvidos em relação ao YAML. Pra usar seu pacote de produção, passe o YAML e o perfil desse pacote; `quickstart` é só o perfil da demonstração. Se o plan e a avaliação estiverem em jobs diferentes, faça novo checkout da mesma revisão ou transfira o pacote internamente, e transfira o plan como artefato privado da execução.

## 3. Gere o plan e trate a decisão {#step-3}

Gere o plano binário e a representação JSON da mesma execução. Faça checkout do pacote de políticas em uma revisão fixa. Gere o contexto a partir da configuração confiável da esteira, não do texto do PR.

~~~bash
set -euo pipefail
umask 077
terraform plan -input=false -out=tfplan
terraform show -json tfplan > plan.json

./bin/iac-policy-gate evaluate \
  --plan plan.json --config ./policy-pack/policy-gate.yaml \
  --profile "$POLICY_PROFILE" --format json \
  --deploy-policy ./policy-pack/deploy.rego \
  --deploy-context ./resolved-deployment-context.json > policy-report.json

action=$(jq -er '
  select(.schema_version == "1" and .evaluation_status == "completed") |
  .deployment_decision.action |
  select(. == "Allow" or . == "RequireApproval" or . == "Deny")
' policy-report.json)

case "$action" in
  Allow) printf '%s\n' 'Allow' ;;
  RequireApproval) printf '%s\n' 'RequireApproval' ;;
  Deny) printf '%s\n' 'Deny' >&2; exit 1 ;;
esac
~~~

O trecho apenas emite ou bloqueia a ação; ele não executa `apply`. Ligue as saídas a jobs distintos, proteja a aprovação humana e valide os digests do plano original e do artefato JSON antes de aplicar. Se o Gate falhar ou a decisão esperada faltar, não execute o apply.

## 4. Proteja os artefatos {#step-4}

Plano e relatório podem conter dados sensíveis. Restrinja acesso e retenção. O Gate roda localmente e não precisa de credenciais de nuvem pra avaliar um JSON já gerado.

O [IaC Stack](https://iacstack.io/) pode coordenar as execuções; o Policy Gate funciona sozinho ou como etapa dessa integração.

## Do seu fork à sua primeira esteira {#fork-to-ci}

Em [Regras e perfis](../policies/), você já avaliou a tag `owner` no perfil `ownership`. Aqui você leva os mesmos arquivos para o runner. Faça o teste local primeiro, sem AWS ou `apply`. Depois, use a mesma regra no workflow do seu projeto.

### 1. O que fica em cada repositório {#fork-step-1}

~~~text
governance/                         # fork
├── policy-gate.team.yaml           # ownership profile
├── examples/team-pack/
│   ├── owner.rego                  # check
│   └── owner-deploy.rego           # deployment decision
└── testdata/plan-fail.json         # synthetic fixture

application/                        # separate repository
├── .github/workflows/…
└── …                               # Terraform or OpenTofu
~~~

<dl><dt><strong><code>policy-gate.team.yaml</code></strong></dt><dd>Registra a regra, a consulta e a severidade. O perfil <code>ownership</code> seleciona a checagem.</dd><dt><strong><code>examples/team-pack/owner.rego</code></strong></dt><dd>Verifica a tag de cada bucket S3 e explica o achado em <code>findings[].message</code>.</dd><dt><strong><code>examples/team-pack/owner-deploy.rego</code></strong></dt><dd>Transforma o relatório e o contexto em uma decisão com motivo. É o único arquivo novo desta etapa.</dd><dt><strong><code>testdata/plan-fail.json</code></strong></dt><dd>É só uma massa de teste. O CI de um projeto real avalia o plano gerado pelo próprio runner.</dd></dl>

### 2. Teste as três decisões no fork {#fork-step-2}

Salve o Rego abaixo em `examples/team-pack/owner-deploy.rego`, na raiz do seu fork. O arquivo de configuração vem da etapa anterior. Os caminhos das checagens são relativos ao YAML; a política de deploy é passada separadamente na CLI.

<details><summary>Ver a política de deploy em Rego</summary><div class="code"><div><span>REGO</span><button type="button" class="copy"></button></div><pre><code>package deploy

import rego.v1

default decision := {"action": "Deny", "reason": "Missing or unsupported deployment context."}

decision := {"action": "Deny", "reason": "The owner tag is missing or could not be verified."} if {
    ownership_failed
} else := {"action": "Allow", "reason": "Only tagged S3 bucket creates in UAT."} if {
    input.context.environment == "uat"
    input.context.operation == "apply"
    count(changes) &gt; 0
    every rc in changes {
        rc.type == "aws_s3_bucket"
        rc.change.actions == ["create"]
        owner_confirmed(rc.address)
    }
} else := {"action": "RequireApproval", "reason": "This change needs a human review."} if {
    input.context.environment in {"uat", "production"}
    input.context.operation == "apply"
}

ownership_failed if {
    some finding in input.report.findings
    finding.rule_id == "demo.team.owner-tag"
}

ownership_failed if input.report.summary.rules_indeterminate &gt; 0

changes := [rc |
    some rc in object.get(input.plan, "resource_changes", [])
    rc.mode == "managed"
    rc.change.actions != ["no-op"]
]

owner_confirmed(address) if {
    some check in input.report.checks
    check.rule_id == "demo.team.owner-tag"
    some observation in check.observations
    observation.resource_address == address
    observation.status == "pass"
}</code></pre></div></details>

Rode na raiz do fork. O comando isola o bucket do fixture original e cria uma cópia com a tag preenchida. O script falha se o resultado não for o esperado.

~~~bash
(
  set -euo pipefail
  lab=$(mktemp -d)
  trap 'rm -rf "$lab"' EXIT
  jq '.resource_changes |= map(select(.type == "aws_s3_bucket"))' \
    testdata/plan-fail.json > "$lab/missing.json"
  jq '.resource_changes[0].change.after.tags.owner = "finance"' \
    "$lab/missing.json" > "$lab/tagged.json"

  for scenario in 'missing uat Deny' 'tagged uat Allow' \
                  'tagged production RequireApproval'; do
    read -r fixture environment expected <<< "$scenario"
    jq -n --arg env "$environment" '{environment: $env, operation: "apply"}' \
      > "$lab/context.json"
    ./bin/iac-policy-gate evaluate \
      --plan "$lab/$fixture.json" \
      --config ./policy-gate.team.yaml \
      --profile ownership \
      --deploy-policy ./examples/team-pack/owner-deploy.rego \
      --deploy-context "$lab/context.json" --format json > "$lab/report.json"
    jq -e --arg expected "$expected" --arg env "$environment" '
      select(.evaluation_status == "completed" and .deployment_decision.action == $expected)
      | {environment: $env, action: .deployment_decision.action,
         reason: .deployment_decision.reason,
         findings: [.findings[] | {rule_id, resource_address, message}]}
    ' "$lab/report.json"
  done
)
~~~

-   Sem tag em homologação: `Deny`, com a mensagem da regra.
-   Criação do bucket com tag em homologação: `Allow`.
-   Mesmo fixture com contexto de produção: `RequireApproval`.

Esse é o comportamento do Rego do exemplo, não um padrão do Policy Gate. Uma tag, sozinha, não torna um plano seguro para produção.

### 3. Use os mesmos arquivos no CI {#fork-step-3}

Versione os arquivos no fork. No repositório da aplicação, configure `POLICY_REPOSITORY` com o fork e `POLICY_COMMIT` com o SHA completo do commit. Use o [workflow abaixo](#github-actions) como base: mantenha o segundo checkout em `policy-pack/`, a instalação do binário e o roteamento. Aponte o passo de Terraform para o diretório real da aplicação e gere o contexto a partir do ambiente protegido da esteira, não de um arquivo ou parâmetro controlado pela PR.

No passo de avaliação, substitua a chamada de demo por esta. O checkout já foi feito pelo runner, então `--config` recebe um caminho local, não a URL do fork.

~~~bash
"$install_dir/iac-policy-gate" evaluate \
  --plan "$bundle/plan.json" \
  --config "$pack/policy-gate.team.yaml" \
  --profile ownership \
  --deploy-policy "$pack/examples/team-pack/owner-deploy.rego" \
  --deploy-context "$RUNNER_TEMP/context.json" \
  --format json > "$bundle/policy-report.json"
~~~

O passo seguinte continua lendo `.deployment_decision.action` e conferindo o digest do plano. `Allow` segue pelos demais controles, `RequireApproval` aguarda aprovação protegida e `Deny` bloqueia. Erro ou decisão ausente também bloqueiam. Qualquer `apply` usa o mesmo plano binário salvo, não o JSON. O workflow completo abaixo continua com `terraform_data` e com a política própria da demo: sem um bucket S3, ele não exercita a tag `owner`.

## Outras esteiras de CI {#other-ci}

A CLI independe do provedor de CI. O código `0` indica que a avaliação terminou, inclusive quando retorna `Deny`; não significa autorização para aplicar. O Gate não retorna `1` para Deny.

Use os exemplos em um runner Linux com binário verificado, Bash, jq e sha256sum. Faça checkout de um pacote de políticas aprovado, prepare o contexto confiável e exporte o JSON do plan binário salvo. Baixe [evaluate-decision.sh](../../examples/ci/evaluate-decision.sh) e [route-decision.sh](../../examples/ci/route-decision.sh) para a mesma pasta `ci/`.

O primeiro script confere o digest do plan JSON e imprime somente a decisão válida. O segundo é um wrapper conservador de validação: `0` para Allow, `1` para Deny, `2` para erro ou relatório inválido e `3` para revisão necessária. Esses são códigos do **wrapper**, não da CLI.

### Runner genérico em shell

Rode a partir da raiz do checkout do Policy Gate com os exemplos locais:

~~~bash
bash ./ci/route-decision.sh testdata/plan-pass.json policy-gate.yaml basic \
  examples/deployment/deploy.rego examples/deployment/uat-apply.json policy-report.json
~~~

A mesma validação pode ser usada em GitLab CI, Jenkins, Argo Workflows ou outro runner. Por exemplo, um job GitLab CI (exemplo de sintaxe, não um lab hospedado no GitLab):

```yaml
policy_check:
  stage: test
  script:
    - bash ./ci/route-decision.sh plan.json ./policy-pack/policy-gate.yaml basic ./policy-pack/deploy.rego deploy-context.json policy-report.json
  allow_failure: false
```

O job pressupõe que a etapa anterior disponibiliza esses arquivos, os dois scripts e o binário verificado. Mantenha o plan e relatório privados. O job para de propósito se a decisão exigir aprovação; em uma esteira que suporte aprovação humana, encaminhe a decisão validada a um gate protegido separado. Nenhum dos wrappers executa apply.

[Use o Gate no IaC Stack / Argo Workflows](../iacstack-integration/).

## Workflow completo no GitHub Actions {#github-actions}

Este exemplo usa apenas `terraform_data`, que altera estado local. Não precisa de conta AWS e não provisiona nada na nuvem. O security group ficou no Quickstart pra mostrar um bloqueio real da regra; aqui o objetivo é praticar as três rotas sem custo de infraestrutura.

<figure style="margin:18px 0"><img alt="Validate, plan salvo e exportação JSON passam pelo Gate. A saída Allow segue pro apply, RequireApproval espera um revisor e Deny para." src="../../assets/github-actions-policy-gate-pt.svg" width="1060" height="479" style="width:100%;height:auto;border-radius:14px"></figure>

### Prepare os dois repositórios

1.  No repo de aplicação, copie o [workflow, o Terraform e as instruções](https://github.com/iacstack/iac-policy-gate/tree/c5f7a61b9c70f6235e78a41b459be2a45c46326f/examples/github-actions). Coloque `policy-gate-demo.yml` em `.github/workflows/` e mantenha o Terraform em `examples/github-actions/terraform/`.
2.  Faça um fork pra governança. No repo de aplicação, configure `POLICY_REPOSITORY` no formato `owner/repo` e `POLICY_COMMIT` com o SHA completo. O segundo `actions/checkout` instala o pack em `policy-pack/`. Se for privado, use uma credencial só de leitura nesse checkout.
3.  Crie o Environment `policy-gate-review`, configure **Required reviewers** e depois adicione `POLICY_GATE_REVIEW_ENABLED=true` **só nesse Environment**. Sem a proteção disponível no seu plano do GitHub, não trate a rota como aprovação humana. [Como configurar no GitHub](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments).

Pra rodar sem fork na primeira tentativa, use `POLICY_REPOSITORY=iacstack/iac-policy-gate` e o commit testado `c5f7a61b9c70f6235e78a41b459be2a45c46326f`. Depois troque pelo seu fork e fixe um commit dele.

### Como o output chega ao próximo job

O Terraform salva `tfplan` e exporta `plan.json`. O Gate avalia **o JSON**. O workflow lê a decisão no relatório e publica `action` com `GITHUB_OUTPUT`. O job seguinte lê `needs.plan_policy.outputs.action` no `if`.

~~~bash
action=$(jq -er '
  .deployment_decision.action
  | select(. == "Allow" or . == "RequireApproval" or . == "Deny")
' policy-report.json)
printf 'action=%s\n' "$action" >> "$GITHUB_OUTPUT"
~~~

<dl><dt><code>Allow</code></dt><dd>O job de apply usa o mesmo plano binário salvo.</dd><dt><code>RequireApproval</code></dt><dd>O job aguarda um revisor no Environment protegido. Só depois o apply usa aquele mesmo plano.</dd><dt><code>Deny</code></dt><dd>O job de bloqueio falha; o apply não roda.</dd></dl>

Rode manualmente no `main` com `development`, `production` e `blocked-demo`. O workflow confere os checksums e a identidade do plan antes do apply. Pra um projeto real, guarde o plan e o relatório em artefatos privados da execução.

<details><summary>Ver e copiar o workflow YAML completo</summary><div class="code"><div><span>YAML</span><button type="button" class="copy"></button></div><pre><code>name: Policy Gate demo

on:
  workflow_dispatch:
    inputs:
      scenario:
        description: "Choose the routing behavior to try"
        type: choice
        required: true
        default: development
        options:
          - development
          - production
          - blocked-demo

permissions:
  contents: read

env:
  GATE_VERSION: v1.2.0
  TERRAFORM_VERSION: "1.17.2"
  TF_IN_AUTOMATION: "true"

jobs:
  plan_policy:
    name: Validate, plan and evaluate policies
    if: github.ref == 'refs/heads/main'
    runs-on: ubuntu-24.04
    outputs:
      action: ${{ steps.route.outputs.action }}
    steps:
      - uses: actions/checkout@de0fac2e4500dabe0009e67214ff5f5447ce83dd # v6.0.2
        with:
          ref: ${{ github.sha }}
          persist-credentials: false

      - uses: hashicorp/setup-terraform@dfe3c3f87815947d99a8997f908cb6525fc44e9e # v4.0.1
        with:
          terraform_version: ${{ env.TERRAFORM_VERSION }}
          terraform_wrapper: false

      - name: Validate and save the Terraform plan
        run: |
          set -euo pipefail
          umask 077
          bundle="$RUNNER_TEMP/plan-bundle"
          mkdir -p "$bundle"
          terraform -chdir=examples/github-actions/terraform init -backend=false -input=false
          terraform -chdir=examples/github-actions/terraform validate
          terraform -chdir=examples/github-actions/terraform plan -input=false -out="$bundle/tfplan"
          terraform -chdir=examples/github-actions/terraform show -json "$bundle/tfplan" &gt; "$bundle/plan.json"
          (cd "$bundle"; sha256sum tfplan plan.json &gt; SHA256SUMS)

      - name: Validate the governance source
        env:
          POLICY_REPOSITORY: ${{ vars.POLICY_REPOSITORY }}
          POLICY_COMMIT: ${{ vars.POLICY_COMMIT }}
        run: |
          set -euo pipefail
          [[ "$POLICY_REPOSITORY" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]]
          [[ "$POLICY_COMMIT" =~ ^[a-f0-9]{40}$ ]]

      - name: Check out the governance repository
        uses: actions/checkout@de0fac2e4500dabe0009e67214ff5f5447ce83dd # v6.0.2
        with:
          repository: ${{ vars.POLICY_REPOSITORY }}
          ref: ${{ vars.POLICY_COMMIT }}
          path: policy-pack
          token: ${{ secrets.POLICY_READ_TOKEN || github.token }}
          persist-credentials: false

      - name: Install the published Gate and evaluate the JSON plan
        env:
          SCENARIO: ${{ inputs.scenario }}
          POLICY_COMMIT: ${{ vars.POLICY_COMMIT }}
        run: |
          set -euo pipefail
          umask 077
          bundle="$RUNNER_TEMP/plan-bundle"
          pack="$GITHUB_WORKSPACE/policy-pack"
          [[ $(git -C "$pack" rev-parse HEAD) == "$POLICY_COMMIT" ]]
          install_dir=$(mktemp -d)
          base="https://github.com/iacstack/iac-policy-gate/releases/download/$GATE_VERSION"
          archive="iac-policy-gate_"$GATE_VERSION"_linux_amd64.tar.gz"
          (
            cd "$install_dir"
            curl -fsSLO "$base/$archive"
            curl -fsSLO "$base/SHA256SUMS"
            sha256sum --ignore-missing -c SHA256SUMS
            tar -xzf "$archive"
          )
          [[ $("$install_dir/iac-policy-gate" --version) == "$GATE_VERSION" ]]
          case "$SCENARIO" in development|production|blocked-demo) ;; *) exit 1 ;; esac
          jq -n --arg env "$SCENARIO" '{environment: $env, operation: "apply"}' &gt; "$RUNNER_TEMP/context.json"
          "$install_dir/iac-policy-gate" evaluate \
            --plan "$bundle/plan.json" \
            --config "$pack/policy-gate.quickstart.yaml" \
            --profile quickstart \
            --deploy-policy "$pack/examples/github-actions/deploy.rego" \
            --deploy-context "$RUNNER_TEMP/context.json" \
            --format json &gt; "$bundle/policy-report.json"

      - name: Validate the decision and export the job output
        id: route
        run: |
          set -euo pipefail
          bundle="$RUNNER_TEMP/plan-bundle"
          (cd "$bundle"; sha256sum -c SHA256SUMS)
          plan_sha=$(sha256sum "$bundle/plan.json" | cut -d' ' -f1)
          action=$(jq -er --arg digest "sha256:$plan_sha" '
            select(.schema_version == "1" and .evaluation_status == "completed" and .plan_digest == $digest)
            | .deployment_decision.action
            | select(. == "Allow" or . == "RequireApproval" or . == "Deny")
          ' "$bundle/policy-report.json")
          printf 'action=%s\n' "$action" &gt;&gt; "$GITHUB_OUTPUT"
          printf 'Policy Gate decision: %s\n' "$action" &gt;&gt; "$GITHUB_STEP_SUMMARY"

      - uses: actions/upload-artifact@b7c566a772e6b6bfb58ed0dc250532a479d7789f # v6.0.0
        with:
          name: plan-bundle-${{ github.run_attempt }}
          path: ${{ runner.temp }}/plan-bundle
          if-no-files-found: error
          retention-days: 1

  deny:
    name: Deny — stop
    needs: plan_policy
    if: needs.plan_policy.outputs.action == 'Deny'
    runs-on: ubuntu-24.04
    steps:
      - run: |
          echo "The deployment policy denied this plan." &gt;&amp;2
          exit 1

  review:
    name: RequireApproval — wait for a reviewer
    needs: plan_policy
    if: needs.plan_policy.outputs.action == 'RequireApproval'
    environment: policy-gate-review
    runs-on: ubuntu-24.04
    steps:
      - name: Confirm approval environment was configured
        env:
          REVIEW_CONFIGURED: ${{ vars.POLICY_GATE_REVIEW_ENABLED }}
        run: |
          test "$REVIEW_CONFIGURED" = true
          echo "The protected environment released this job."

  apply:
    name: Apply the exact saved demo plan
    needs: [plan_policy, review]
    if: &gt;-
      ${{ !cancelled() &amp;&amp; needs.plan_policy.result == 'success' &amp;&amp;
      (needs.plan_policy.outputs.action == 'Allow' ||
      (needs.plan_policy.outputs.action == 'RequireApproval' &amp;&amp; needs.review.result == 'success')) }}
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@de0fac2e4500dabe0009e67214ff5f5447ce83dd # v6.0.2
        with:
          ref: ${{ github.sha }}
          persist-credentials: false

      - uses: hashicorp/setup-terraform@dfe3c3f87815947d99a8997f908cb6525fc44e9e # v4.0.1
        with:
          terraform_version: ${{ env.TERRAFORM_VERSION }}
          terraform_wrapper: false

      - uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8.0.2
        with:
          name: plan-bundle-${{ github.run_attempt }}
          path: ${{ runner.temp }}/plan-bundle

      - name: Verify the saved plan, then apply locally
        env:
          EXPECTED_ACTION: ${{ needs.plan_policy.outputs.action }}
        run: |
          set -euo pipefail
          bundle="$RUNNER_TEMP/plan-bundle"
          (cd "$bundle"; sha256sum -c SHA256SUMS)
          plan_sha=$(sha256sum "$bundle/plan.json" | cut -d' ' -f1)
          jq -e --arg digest "sha256:$plan_sha" --arg action "$EXPECTED_ACTION" \
            '.plan_digest == $digest and .deployment_decision.action == $action' \
            "$bundle/policy-report.json" &gt;/dev/null
          terraform -chdir=examples/github-actions/terraform init -backend=false -input=false
          terraform -chdir=examples/github-actions/terraform apply -input=false "$bundle/tfplan"</code></pre></div></details>

<aside><strong>Antes de avançar:</strong> O GitHub Actions lê o resultado: libera, espera a aprovação humana ou bloqueia. O exemplo usa <code>terraform_data</code> e não precisa de conta AWS.</aside>

<div class="pager"><a href="../approved-modules/">← Módulos homologados</a><a href="../cli/">Referência da CLI →</a></div>
