"""Offline release contract tests; no GitHub traffic or production keys."""
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("native_install", Path(__file__).with_name("native-install.py"))
installer = importlib.util.module_from_spec(spec)
spec.loader.exec_module(installer)

class SignedReleaseTests(unittest.TestCase):
    def setUp(self):
        self.temp = self.enterContext(tempfile.TemporaryDirectory())
        self.root = Path(self.temp)
        self.private = self.root / "private.pem"
        self.key = self.root / "trusted.pem"
        subprocess.run(["openssl", "genpkey", "-algorithm", "Ed25519", "-out", str(self.private)], check=True)
        subprocess.run(["openssl", "pkey", "-in", str(self.private), "-pubout", "-out", str(self.key)], check=True)
        self.tag = "v0.1.0-beta.1"
        self.item = b"synthetic release asset"
        self.hash = hashlib.sha256(self.item).hexdigest()
        self.body = {"schema": 1, "version": self.tag, "channel": "beta",
                     "assets": {name: {"size": len(self.item), "sha256": self.hash}
                                for name in installer.RELEASE_NAMES}}

    def sign(self, raw):
        manifest, signature = self.root / "manifest", self.root / "signature"
        manifest.write_bytes(raw)
        subprocess.run(["openssl", "pkeyutl", "-sign", "-rawin", "-inkey", str(self.private),
                        "-in", str(manifest), "-out", str(signature)], check=True)
        return signature.read_bytes()

    def test_signed_metadata_validates_binding_before_unpack(self):
        raw = json.dumps(self.body).encode()
        archive = self.root / "audiofonyx-linux-amd64.tar.gz"
        archive.write_bytes(self.item)
        sig = self.sign(raw)
        manifest, signature = self.root / "manifest", self.root / "signature"
        args = SimpleNamespace(bundle=archive, manifest=manifest, signature=signature,
                               expect_version=self.tag, trusted_key=self.key)
        with patch.object(installer.platform, "machine", return_value="x86_64"), \
             patch.object(installer, "bundle", return_value=[b"binary", b"license"]) as unpack:
            self.assertEqual(installer.verified_local_release(args)[0], self.hash)
            self.assertEqual(unpack.call_count, 1)
            manifest.write_bytes(raw + b"\n")
            with self.assertRaisesRegex(ValueError, "signature"):
                installer.verified_local_release(args)
            self.assertEqual(unpack.call_count, 1)
    def test_signed_wrong_tag_duplicate_key_and_size_are_refused(self):
        raws = [json.dumps({**self.body, "version": "v0.1.0-beta.2"}).encode(),
                json.dumps(self.body).replace('"schema": 1', '"schema": 1, "schema": 1').encode(),
                json.dumps({**self.body, "assets": {name: {"sha256": self.hash, "size": True}
                    for name in installer.RELEASE_NAMES}}).encode()]
        for raw in raws:
            with self.assertRaises(ValueError):
                installer.signed_release(raw, self.sign(raw), self.key.read_bytes(), self.tag)

if __name__ == "__main__":
    unittest.main()
