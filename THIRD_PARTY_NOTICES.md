# Third-party licenses and distribution

The Apache-2.0 choice covers IaC Policy Gate's own material in this source revision. It does not relicense dependencies, upstream adaptations, engines, OS packages or historical copies. Preserve their exact notices and terms. The complete Apache text and project choice are separate from upstream licenses.

| Component / distribution | Treatment |
| --- | --- |
| Linked Go packages | Exact module versions in go.mod/go.sum and licensing/go-modules.json; preserve root AND nested legal files, not only module headers. Generated distribution notices retain module-relative paths. |
| Go runtime/standard library | Preserve the actual toolchain LICENSE/PATENTS; the archive records the toolchain. |
| Hugo Docsy v0.14.3 and frontend assets | Upstream Apache-2.0 theme plus component-specific Bootstrap, jQuery, Font Awesome and npm licenses; source references do not relicense them. See LICENSES/docsy-v0.14.3.txt and the locked website dependencies. |
| Embedded OPA v1.23.3 | Apache-2.0 at module root, with additional legal files in internal subcomponents (including Go template, JSON schema, semantic version and AWS provider code). Preserve all nested legal files with their paths. |
| yaml.v3 and other linked dependencies | File-level MIT/Apache partitions or their actual MIT/BSD/Apache terms; do not reduce a partitioned module to a freely selectable OR license. |
| website/layouts/_partials/head.html | Upstream Docsy adaptation remains Apache-2.0, explicitly marked in the file; excluded from a blanket own-code claim. |
| AWS FSBP identifiers/control references and comparison projects | References and observed implementation comparisons do not prove exclusive authorship or certify compliance. No license is asserted over an external standard or reference policy library. |

The CLI embeds OPA; this is different from a pipeline invoking an independent CLI. The latter fact alone is not a blanket conclusion about every integration. The project source license does not automatically license pre-migration Gate binaries.

Future distributions need the applicable license files and notices. Apache-2.0 does not require publishing the project-owned source for binary distribution; any upstream source-delivery obligations remain component-specific. The project retains its paired source archive as a reproducibility policy. The source packager vendors the pinned Go dependency source and preserves nested notices. An SPDX label, SBOM, source URL or LICENSE file alone is not proof of complete compliance.

The generated documentation links the verbatim notices in [website/static/licenses](website/static/licenses). They cover Docsy, Bootstrap, the Popper code bundled by Bootstrap, jQuery and Font Awesome Free, including the SIL Open Font License for the unchanged webfonts. Unused Docsy static libraries are excluded. See [the v1.2.0 distribution review](licensing/v1.2.0.md) and the input-bound decision in licensing/release-review.json. The review is technical and bounded.
