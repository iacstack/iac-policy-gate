#!/usr/bin/env python3
"""Bind reviewed location records to exact plan/source bytes. Does not infer HCL positions."""
import argparse
import hashlib
import json
import os
from collections import Counter
from pathlib import Path
import re
import stat
import unicodedata

MAX_MAP = 2 << 20
MAX_PLAN = 32 << 20
MAX_SOURCE = 2 << 20
MAX_TOTAL = 64 << 20
MAX_ENTRIES = 4096


def digest(data):
    return "sha256:" + hashlib.sha256(data).hexdigest()


def unique_object(items):
    result = {}
    for key, value in items:
        if key in result:
            raise ValueError("duplicate JSON key")
        result[key] = value
    return result


def read_bounded(path, limit):
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(fd, "rb") as stream:
        if not stat.S_ISREG(os.fstat(stream.fileno()).st_mode):
            raise ValueError("expected a regular file")
        data = stream.read(limit + 1)
    if len(data) > limit:
        raise ValueError("file too large")
    return data


def read_source(root_fd, uri, limit):
    """Open each reviewed path component relative to the directory, refusing symlinks."""
    parts = uri.split("/")
    dfd = os.dup(root_fd)
    try:
        for part in parts[:-1]:
            child = os.open(part, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW, dir_fd=dfd)
            os.close(dfd)
            dfd = child
        fd = os.open(parts[-1], os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=dfd)
        with os.fdopen(fd, "rb") as stream:
            if not stat.S_ISREG(os.fstat(stream.fileno()).st_mode):
                raise ValueError("expected a regular source file")
            data = stream.read(limit + 1)
        if len(data) > limit or not data or b"\x00" in data:
            raise ValueError("invalid or oversized source")
        data.decode("utf-8")
        return data
    finally:
        os.close(dfd)


def clean_text(value):
    return all(unicodedata.category(c) not in ("Cc", "Cf") for c in value)


def create(plan_path, source_root, locations_path):
    raw = read_bounded(plan_path, MAX_PLAN)
    plan = json.loads(raw, object_pairs_hook=unique_object)
    changes = plan.get("resource_changes", [])
    addresses = Counter(item["address"] for item in changes)
    deposed = {item["address"] for item in changes if "deposed" in item}
    locations = json.loads(read_bounded(locations_path, MAX_MAP), object_pairs_hook=unique_object)
    if not isinstance(locations, list) or len(locations) > MAX_ENTRIES:
        raise ValueError("invalid locations")
    root = Path(os.path.abspath(source_root))
    if root.resolve(strict=True) != root:
        raise ValueError("source root must not be a symlink")
    root_fd = os.open(root, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        entries = []
        seen = set()
        verified = {}
        remaining = MAX_TOTAL
        for row in locations:
            required = {"resource_address", "uri", "start_line"}
            if not isinstance(row, dict) or not required <= row.keys() <= (required | {"attribute"}):
                raise ValueError("invalid location entry")
            address, uri, line = row["resource_address"], row["uri"], row["start_line"]
            attribute = row.get("attribute", "")
            if not isinstance(address, str) or not address or len(address.encode()) > 1024 or not clean_text(address) or addresses[address] != 1 or address in deposed:
                raise ValueError("location must match exactly one plan resource instance")
            if not isinstance(attribute, str) or len(attribute.encode()) > 256 or not clean_text(attribute):
                raise ValueError("invalid attribute")
            if not isinstance(uri, str) or len(uri) > 512 or not re.fullmatch(r"[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)*\.tf", uri) or any(part.startswith(".") for part in uri.split("/")):
                raise ValueError("invalid relative source URI")
            if type(line) is not int or line < 1 or (address, attribute) in seen:
                raise ValueError("invalid or duplicate location")
            seen.add((address, attribute))
            if uri not in verified:
                data = read_source(root_fd, uri, min(MAX_SOURCE, remaining))
                remaining -= len(data)
                verified[uri] = digest(data), data.count(b"\n") + int(not data.endswith(b"\n"))
            file_hash, count = verified[uri]
            if line > count:
                raise ValueError("line outside source")
            entries.append({**row, "source_digest": file_hash})
        entries.sort(key=lambda row: (row["resource_address"], row.get("attribute", "")))
        return {"schema_version": "1", "plan_digest": digest(raw), "locations": entries}
    finally:
        os.close(root_fd)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--plan", required=True)
    parser.add_argument("--source-root", required=True)
    parser.add_argument("--locations", required=True, help="reviewed JSON array of exact operator-supplied positions")
    parser.add_argument("--output", required=True, help="new output file")
    args = parser.parse_args()
    try:
        out = (json.dumps(create(args.plan, args.source_root, args.locations), indent=2, ensure_ascii=True) + "\n").encode()
        if len(out) > MAX_MAP:
            raise ValueError("source map too large")
        fd = os.open(args.output, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
        with os.fdopen(fd, "wb") as stream:
            stream.write(out)
    except (OSError, ValueError, TypeError, KeyError, AttributeError):
        parser.exit(2, "Cannot create source map from reviewed locations. Check inputs, paths and bounds.\n")


if __name__ == "__main__":
    main()
