"""Check repository-relative Markdown targets and Markdown heading anchors."""
from pathlib import Path
import re
import sys
from urllib.parse import unquote, urlsplit

root = Path(__file__).resolve().parents[1]
files = [root / name for name in ("AGENTS.md", "README.md", "CONTRIBUTING.md", "CHANGELOG.md")]
files.extend((root / "docs").rglob("*.md"))


def prose(path):
    text = path.read_text(encoding="utf-8")
    return re.sub(r"(?ms)^\s*(?:```|~~~).*?^\s*(?:```|~~~)[^\n]*$", "", text)


def anchors(path):
    found = set()
    repeats = {}
    for heading in re.findall(r"(?m)^#{1,6}\s+(.+)$", prose(path)):
        heading = re.sub(r"\[([^\]]+)\]\([^)]*\)", r"\1", heading)
        slug = re.sub(r"[^\w\s-]", "", heading.lower()).replace(" ", "-")
        slug = slug.strip("-")
        n = repeats.get(slug, 0)
        repeats[slug] = n + 1
        found.add(slug + (f"-{n}" if n else ""))
    return found | set(re.findall(r'\bid=["\']([^"\']+)["\']', prose(path)))


issues = []
checked = 0
for path in files:
    if not path.is_file():
        issues.append(f"Missing documentation entry: {path.relative_to(root)}")
        continue
    text = prose(path)
    for raw in re.findall(r"!?\[[^\]]*\]\(([^)\s]+)\)", text):
        link = urlsplit(raw)
        if link.scheme or link.netloc:
            continue
        target = (path.parent / unquote(link.path)).resolve() if link.path else path
        if not target.is_relative_to(root) or not target.exists():
            issues.append(f"{path.relative_to(root)}: missing/outside target {raw}")
            continue
        checked += 1
        fragment = unquote(link.fragment)
        if fragment and target.suffix == ".md" and not re.fullmatch(r"L\d+(?:-L\d+)?", fragment):
            if fragment not in anchors(target):
                issues.append(f"{path.relative_to(root)}: missing heading anchor {raw}")
if issues:
    sys.exit("\n".join(issues))
print(f"Validated {checked} repository-relative Markdown links in {len(files)} files.")
