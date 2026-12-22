# IaC Policy Gate documentation

The site uses Hugo Extended 0.160.1 and Docsy 0.14.3, just like IaC Stack Controller. The original navy/mint identity remains; navigation, language selector, search, typography, code blocks, and page layout use the shared design pattern.

English is published at / and Brazilian Portuguese at /pt/. Existing guide paths, anchor IDs, media, and historical redirects are preserved. The product's canonical URL remains https://policygate.iacstack.io/.

## Build locally

Install Go 1.24+, Node.js 24, and Hugo Extended 0.160.1.

```sh
cd website
npm ci --ignore-scripts
hugo server
```

For a production-like static build, run `hugo --gc --minify --panicOnWarning` from website. The contents of website/public are the generated site; do not edit or commit them.

Documentation build validation runs on pull requests. The Documentation workflow also supports a manual production deploy from main via GitHub Pages. Before the first production deploy, select GitHub Actions as the Pages build source in repository settings (keep the existing custom domain and HTTPS). The old gh-pages branch remains the historic deployment source until then.

The `content` files are bilingual Markdown guides and authored Hugo home sections; the static files preserve the existing visual media and redirects. Release artifacts are not rebuilt by the documentation workflow.
