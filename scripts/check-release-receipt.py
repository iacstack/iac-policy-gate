#!/usr/bin/env python3
# SPDX-License-Identifier: Apache-2.0
"""Cross-check sanitized prepare provenance against the exact approved packet."""
import argparse
import json
from pathlib import Path
import re


def verify(path, version, source, manifest, draft, run, attempt):
    if not re.fullmatch(r"v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)", version):
        raise ValueError("Invalid version")
    if not re.fullmatch(r"[0-9a-f]{40}", source) or not re.fullmatch(r"[0-9a-f]{64}", manifest):
        raise ValueError("Invalid source or manifest digest")
    if any(type(value) is not int or value <= 0 for value in (draft, run, attempt)):
        raise ValueError("Invalid draft/run/attempt identifier")
    path = Path(path)
    if path.is_symlink() or not path.is_file() or path.stat().st_size > 4096:
        raise ValueError("Missing or invalid prepare receipt")
    actual = json.loads(path.read_text(encoding="utf-8"))
    expected = {
        "schema": 1, "version": version, "source_sha": source,
        "manifest_sha256": manifest, "draft_id": draft,
        "prepare_run_id": run, "prepare_attempt": attempt,
    }
    if actual != expected or any(type(actual[key]) is not int for key in ("schema", "draft_id", "prepare_run_id", "prepare_attempt")):
        raise ValueError("Receipt does not bind the exact reviewed packet to this official prepare run")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("receipt", type=Path)
    parser.add_argument("version")
    parser.add_argument("source")
    parser.add_argument("manifest")
    parser.add_argument("draft", type=int)
    parser.add_argument("run", type=int)
    parser.add_argument("attempt", type=int)
    args = parser.parse_args()
    try:
        verify(args.receipt, args.version, args.source, args.manifest, args.draft, args.run, args.attempt)
    except (OSError, ValueError) as exc:
        parser.exit(1, f"Prepare provenance rejected: {exc}\n")
    print("PASS: official prepare provenance matches the exact reviewed packet.")


if __name__ == "__main__":
    main()
