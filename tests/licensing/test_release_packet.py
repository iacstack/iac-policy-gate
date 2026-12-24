#!/usr/bin/env python3
# SPDX-License-Identifier: Apache-2.0
"""Synthetic packet fixtures; never publish or modify a real release."""
import hashlib
import importlib.util
import io
from pathlib import Path
import tarfile
import tempfile
import sys
import unittest

sys.dont_write_bytecode = True
spec = importlib.util.spec_from_file_location("packet", Path(__file__).resolve().parents[2] / "scripts/check-release-packet.py")
packet = importlib.util.module_from_spec(spec)
spec.loader.exec_module(packet)
VERSION = "v0.0.0"
SHA = "a" * 40


class PacketTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.amd = f"iac-policy-gate_{VERSION}_linux_amd64.tar.gz"
        self.arm = f"iac-policy-gate_{VERSION}_linux_arm64.tar.gz"
        self.source = f"iac-policy-gate_{SHA}_source.tar.gz"
        (self.root / self.amd).write_bytes(b"synthetic amd")
        (self.root / self.arm).write_bytes(b"synthetic arm")
        self.write_source(SHA)
        self.manifest = self.root / "SHA256SUMS"
        self.rehash()

    def write_source(self, sha):
        with tarfile.open(self.root / self.source, "w:gz") as archive:
            for name, value in (("SOURCE_VERSION", VERSION), ("SOURCE_REVISION", sha)):
                contents = (value + "\n").encode()
                member = tarfile.TarInfo("source/" + name)
                member.size = len(contents)
                archive.addfile(member, io.BytesIO(contents))

    def rehash(self):
        self.manifest.write_text("".join(f"{packet.digest(self.root / name)}  {name}\n" for name in (self.amd, self.arm, self.source)))
        self.approved = packet.digest(self.manifest)

    def verify(self):
        return packet.verify(VERSION, SHA, self.approved, self.root)

    def test_exact_packet_passes(self):
        self.assertEqual(len(self.verify()), 3)

    def test_changed_binary_is_rejected(self):
        (self.root / self.amd).write_bytes(b"changed")
        with self.assertRaises(ValueError):
            self.verify()

    def test_changed_manifest_even_if_consistent_is_rejected(self):
        approved = self.approved
        (self.root / self.arm).write_bytes(b"changed")
        self.rehash()
        self.approved = approved
        with self.assertRaises(ValueError):
            self.verify()

    def test_wrong_source_even_with_rehashed_packet_is_rejected(self):
        self.write_source("b" * 40)
        self.rehash()
        with self.assertRaises(ValueError):
            self.verify()

    def test_path_traversal_rejected(self):
        self.manifest.write_text("0" * 64 + "  ../untrusted\n")
        self.approved = packet.digest(self.manifest)
        with self.assertRaises(ValueError):
            self.verify()

    def test_duplicate_manifest_entry_rejected(self):
        line = self.manifest.read_text().splitlines()[0]
        with self.manifest.open("a") as stream:
            stream.write(line + "\n")
        self.approved = packet.digest(self.manifest)
        with self.assertRaises(ValueError):
            self.verify()

    def test_extra_file_rejected(self):
        (self.root / "extra").touch()
        with self.assertRaises(ValueError):
            self.verify()


if __name__ == "__main__":
    unittest.main()
