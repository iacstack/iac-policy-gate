"""Verify all local generated links plus legacy routes and translated navigation."""
import posixpath
import sys
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import unquote, urljoin, urlparse

class Page(HTMLParser):
    def __init__(self, path):
        super().__init__(convert_charrefs=True)
        self.links, self.ids = [], set()
        self.feed(path.read_text(encoding="utf-8"))
    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if "id" in a:
            self.ids.add(a["id"])
        for key in ("href", "src"):
            if key in a and tag in ("a", "img", "script", "link"):
                self.links.append(a[key])

root=Path(sys.argv[1])
origin="https://policygate.iacstack.io"
pages={p:Page(p) for p in root.rglob("*.html")}
errors=[]
for route in ("", "docs", "labs", "guides", "product", "quickstart", "policies", "decisions", "pipelines", "aws", "approved-modules", "cli", "build", "faq", "troubleshooting", "releases", "iacstack-integration"):
    for prefix in ("", "pt"):
        p=root/prefix/route/"index.html"
        if p not in pages:
            errors.append(f"Missing route {p}")
for path,page in pages.items():
    if path.name!="index.html":
        continue
    base=origin+"/"+path.parent.relative_to(root).as_posix().strip(".")+"/"
    for link in page.links:
        if link.startswith(("data:", "mailto:", "javascript:")): continue
        url=urlparse(urljoin(base, link))
        if url.netloc!=urlparse(origin).netloc: continue
        target=root/unquote(url.path.lstrip("/"))
        if target.is_dir(): target=target/"index.html"
        if not target.exists():
            errors.append(f"{path}: missing {link}")
        elif url.fragment and target in pages and unquote(url.fragment) not in pages[target].ids:
            errors.append(f"{path}: missing fragment {link}")
if errors:
    raise SystemExit("\n".join(errors))
print(f"Validated {len(pages)} HTML files, local links and existing bilingual routes.")
