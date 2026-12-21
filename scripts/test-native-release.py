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

    def test_signed_metadata_validates_binding_before_archive_fetch(self):
        raw = json.dumps(self.body).encode()
        values = {"audiofonyx-release.json": raw, "audiofonyx-release.json.sig": self.sign(raw),
                  "audiofonyx-linux-amd64.tar.gz": self.item}
        args = SimpleNamespace(github_release=self.tag, trusted_key=self.key)
        with patch.object(installer.platform, "machine", return_value="x86_64"), \
             patch.object(installer, "remote_bytes", side_effect=lambda v, n, s: values[n]) as fetch, \
             patch.object(installer, "bundle", return_value=[b"binary", b"license"]) as unpack:
            self.assertEqual(installer.github_bundle(args)[0], self.hash)
            self.assertEqual([x.args[1] for x in fetch.call_args_list], list(values))
            self.assertEqual(unpack.call_count, 1)
            fetch.reset_mock()
            values["audiofonyx-release.json"] = raw + b"\n"
            with self.assertRaisesRegex(ValueError, "signature"):
                installer.github_bundle(args)
            self.assertEqual(fetch.call_count, 2)
            self.assertEqual(unpack.call_count, 1)

    def test_signed_wrong_tag_duplicate_key_and_size_are_refused(self):
        raws = [json.dumps({**self.body, "version": "v0.1.0-beta.2"}).encode(),
                json.dumps(self.body).replace('"schema": 1', '"schema": 1, "schema": 1').encode(),
                json.dumps({**self.body, "assets": {name: {"sha256": self.hash, "size": True}
                    for name in installer.RELEASE_NAMES}}).encode()]
        for raw in raws:
            with self.assertRaises(ValueError):
                installer.signed_release(raw, self.sign(raw), self.key.read_bytes(), self.tag)

    def test_only_official_https_redirect_origins(self):
        for url in ("https://release-assets.githubusercontent.com/asset", "https://github.com/x"):
            self.assertTrue(installer.release_url_allowed(url))
        for url in ("http://github.com/x", "https://example.invalid/x", "https://github.com:8080/x",
                    "https://user@github.com/x"):
            self.assertFalse(installer.release_url_allowed(url))

if __name__ == "__main__":
    unittest.main()
