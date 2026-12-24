#!/usr/bin/env python3
# SPDX-License-Identifier: Apache-2.0
"""Verify the exact four-file release packet without executing or extracting it."""
import argparse
import hashlib
from pathlib import Path
import re
import tarfile


def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def verify(version, source, manifest_digest, directory):
    if not re.fullmatch(r"v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)", version):
        raise ValueError("Invalid version")
    if not re.fullmatch(r"[0-9a-f]{40}", source):
        raise ValueError("Invalid source SHA")
    if not re.fullmatch(r"[0-9a-f]{64}", manifest_digest):
        raise ValueError("Invalid manifest SHA-256")
    directory = Path(directory)
    source_name = f"iac-policy-gate_{source}_source.tar.gz"
    names = {
        f"iac-policy-gate_{version}_linux_amd64.tar.gz",
        f"iac-policy-gate_{version}_linux_arm64.tar.gz",
        source_name,
    }
    actual = {entry.name for entry in directory.iterdir() if entry.is_file() and not entry.is_symlink()}
    if actual != names | {"SHA256SUMS"} or len(list(directory.iterdir())) != 4:
        raise ValueError("Release packet must have exactly the three expected archives and SHA256SUMS")
    manifest = directory / "SHA256SUMS"
    if manifest.stat().st_size > 4096 or digest(manifest) != manifest_digest:
        raise ValueError("Release manifest does not match the reviewed SHA-256")
    entries = {}
    for line in manifest.read_text(encoding="utf-8").splitlines():
        match = re.fullmatch(r"([0-9a-f]{64})  ([A-Za-z0-9_.-]+)", line)
        if not match or match[2] not in names or match[2] in entries:
            raise ValueError("Unexpected or duplicate manifest entry")
        entries[match[2]] = match[1]
    if set(entries) != names or any(digest(directory / name) != value for name, value in entries.items()):
        raise ValueError("Archive checksums do not match the review")
    with tarfile.open(directory / source_name, "r:gz") as archive:
        for name, value in (("SOURCE_VERSION", version), ("SOURCE_REVISION", source)):
            member = archive.getmember("source/" + name)
            if not member.isfile() or member.size > 100:
                raise ValueError("Invalid source metadata")
            with archive.extractfile(member) as contents:
                if contents.read() != (value + "\n").encode():
                    raise ValueError("Archive source identity mismatch")
    return entries


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("version")
    parser.add_argument("source")
    parser.add_argument("manifest_digest")
    parser.add_argument("directory", type=Path)
    args = parser.parse_args()
    try:
        entries = verify(args.version, args.source, args.manifest_digest, args.directory)
    except (OSError, ValueError, KeyError, tarfile.TarError) as exc:
        parser.exit(1, f"Release packet rejected: {exc}\n")
    for name, checksum in sorted(entries.items()):
        print(f"{checksum}  {name}")


if __name__ == "__main__":
    main()
