# Trace a plan finding to reviewed source

[Português](#português) · [Feedback and packs](feedback-and-packs.md)

**Requires v1.3.0; not available in v1.2.1.** Use the verified v1.3.0 binary once published and the matching checkout for this exercise. No infrastructure is created.

Terraform and OpenTofu plan JSON identify resource instances and planned values, but do not provide reliable HCL line numbers. This feature adds a separate, **operator-supplied source map**, bound to the exact plan bytes and source file bytes. A reviewer or trusted source-mapping tool—not the Gate or an untrusted plan—asserts the address-to-line association. A matching checksum verifies bytes, not the truth of that association. The Gate does not parse HCL or infer variable, expression, module-source or statement provenance.

## First review in five minutes

Run in the repository root, with the v1.3.0 binary at `./bin/iac-policy-gate`. Inspect the [reviewed locations](../examples/source-map/locations.json), [HCL source](../examples/source-map/main.tf#L4) and [synthetic plan](../testdata/plan-fail.json). This is a sanitized local illustration, not a live AWS plan or an invitation to apply the HCL.

1. Read the plan address and rule attribute. Confirm the exact file/line in the analyzed checkout. The example supplies the exact attribute line for `aws_s3_bucket_public_access_block.example`.
2. Bind the reviewed locations to the plan and source bytes with the included offline helper (Linux, Python 3). It writes a new private JSON file; it does not discover locations.

```sh
umask 077
out=$(mktemp -d)
python3 examples/source-map/create-map.py \
  --plan testdata/plan-fail.json \
  --source-root . \
  --locations examples/source-map/locations.json \
  --output "$out/source-map.json"
```

3. Evaluate as usual with the two optional flags:

```sh
./bin/iac-policy-gate evaluate \
  --plan testdata/plan-fail.json --config policy-gate.yaml \
  --source-map "$out/source-map.json" --source-root . \
  --format json --sarif "$out/results.sarif" > "$out/report.json"

jq '{plan_digest, source_map_digest,
     findings: [.findings[] | {rule_id, resource_address, attribute,
                               source_mapping, source_provenance, location}]}' "$out/report.json"
```

The one failed check links to `examples/source-map/main.tf:4` and identifies the location as operator-supplied. The same location and provenance appear in SARIF result properties. Running without the two flags retains the v1.2.1 report and unlocated finding.

## Manifest contract

The versioned, closed JSON object has `schema_version: "1"`, `plan_digest: "sha256:<64 lowercase hex>"` and a `locations` array. Each entry requires `resource_address`, `uri`, `start_line`, `source_digest` (same SHA-256 form) and optionally `attribute`. A missing or empty attribute attests only the resource declaration. The helper takes a JSON array of these operator-reviewed entries **without** `source_digest`, computes hashes and emits a new map. No syntax inference is performed.

Use exact, complete resource instance addresses from `resource_changes`, including nested module names, count indices and for_each keys. Each reused declaration must be explicitly associated with each instance; the evaluator does not drop indices, use substrings, or guess a matching module. Only an unaltered observation address appearing exactly once in the plan and without any explicit deposed marker is eligible. A display address changed by legacy sanitization cannot select a map entry. Duplicate/deposed identities, module-level observations and arbitrary custom observation addresses remain unlocated.

Run against a protected, read-only checkout of the analyzed revision with a non-symlink root. The trusted operator owns the map and checkout selection; keep the map and source tree immutable throughout the review. The checks do not establish a guarantee against concurrent path or file replacement by another writer. URI is a strict portable relative `.tf` path beneath that root, with no dot-directory, traversal, scheme, escape sequence or symlink. Only regular UTF-8 source files up to 2 MiB each are supported, with 64 MiB cumulative source verification, a 2 MiB manifest and a maximum of 4096 entries. The line is one-based and checked against the actual file length. Map and source hashes must represent the original bytes. Do not pass plan, source map, or source tree from a PR author into an agent with access outside their authorized review scope.

| Source provenance status | What it means | SARIF |
| --- | --- | --- |
| `mapped` (`exact_metadata`) | Operator supplied an exact address/attribute key, file digest matches, and line exists. Kind is `operator_supplied_attribute` or `operator_supplied_resource`. | Physical location included, with provenance; the association is an operator claim, not a Gate inference. |
| `partial` (`resource_only`) | A verified declaration exists, but the finding refers to an attribute with no exact supplied location. | No physical location. |
| `unknown` | Missing source association (`missing_metadata`), missing/stale/unsupported file or line (`source_unverified`), or no unique plan instance (`not_plan_resource`). | No physical location. |

Without the two flags, there is no `source_map_digest` or `source_provenance` and all plan findings remain `unmapped`. With the flags, the report and SARIF run properties bind `source_map_digest` to the map bytes, and each finding carries `source_provenance`; statuses other than mapped keep legacy `source_mapping: unmapped`. Existing plan finding IDs do not change when metadata is added or removed. Standalone IAM's independent JSON statement mapping is unchanged. Plan-based IAM links refer to the supplied HCL attribute, not a rendered statement's original HCL line.

Malformed/duplicate metadata or a plan digest mismatch is error 2, not a policy failure or pass. An unavailable source file stays unknown; it does not change check outcomes, counts, optional advisory or deployment decision. Provenance is appended only after decision evaluation. The Gate never uploads SARIF. Submit mapped results only after independently reviewing the supplied association and confirming files belong to the analyzed commit. Keep reports and SARIF private: even relative names and resource addresses can be sensitive. No source text, actual variable values or absolute path is added by this feature.

## Português

**Requer v1.3.0; não disponível na v1.2.1.** Use o binário verificado da v1.3.0 após a publicação e o checkout correspondente, sem criar infraestrutura.

O JSON do plan não informa linhas HCL confiáveis. O novo mapa é **fornecido pelo operador ou ferramenta de mapeamento de confiança**. Os hashes vinculam o mapa aos bytes exatos do plan e dos arquivos, mas não comprovam a associação endereço–linha por si só. O Gate não interpreta HCL.

Execute os dois comandos da seção anterior. Primeiro, revise o endereço e atributo no plan e a linha no checkout. Depois, use `create-map.py` para gerar o JSON com hashes e informe juntos `--source-map` e `--source-root` ao comando `evaluate`. O exemplo aponta para `examples/source-map/main.tf:4`, sem precisar de AWS, Terraform instalado ou Kubernetes.

Use endereços completos e exatos, inclusive módulos aninhados e índices de count/for_each. A ausência de uma localização exata não é suprida por heurística:

- `mapped`: associação fornecida pelo operador, arquivo e linha verificados. Inclui a localização no SARIF.
- `partial`: existe associação à declaração do recurso, mas não ao atributo do achado. Não inclui localização física.
- `unknown`: metadado ausente, origem não verificada ou instância ambígua/inexistente. Continua sem localização física.

O contrato JSON permanece schema 1. `source_map_digest` identifica os bytes do mapa e `source_provenance` distingue a qualidade da associação. O ID do achado, as contagens, regras, recomendação, decisão e códigos de saída permanecem iguais. Mapa malformado ou com digest de outro plan retorna erro técnico (2); arquivo ausente ou alterado não converte o achado em aprovação. Sem as novas flags, a saída original permanece intacta.

Use arquivos `.tf` relativos ao checkout protegido, sem symlinks, caminhos absolutos ou fugas de diretório. Mantenha o mapa e o checkout protegido sem alterações concorrentes durante a revisão; a verificação não garante segurança contra substituição simultânea de caminhos/arquivos. Os limites de tamanho e quantidade estão descritos acima. Não publique o mapa nem dados privados; revise as associações antes de enviar ao GitHub Code Scanning. A análise IAM JSON avulsa continua com a localização original do statement; um atributo HCL de um plan IAM não prova a origem de cada statement.
