"""Offline OCI context fixture tests; no registry, release traffic or executable runs."""
import gzip
import hashlib
import importlib
import io
import json
from pathlib import Path
import struct
import subprocess
import tarfile
import tempfile
import unittest

release = importlib.import_module("prepare-ghcr-release")


def archive(arch, extra=False, machine=None):
    raw = bytearray(120)
    raw[:7] = b"\x7fELF\x02\x01\x01"
    struct.pack_into("<HH", raw, 16, 2, machine or {"amd64": 62, "arm64": 183}[arch])
    struct.pack_into("<Q", raw, 32, 64)
    struct.pack_into("<HH", raw, 54, 56, 1)
    struct.pack_into("<I", raw, 64, 1)
    data = io.BytesIO()
    with tarfile.open(fileobj=data, mode="w", format=tarfile.USTAR_FORMAT) as tar:
        entries = [("audiofonyx", bytes(raw), 0o755), ("LICENSE", b"fixture", 0o644)]
        if extra:
            entries.append(("unexpected.txt", b"extra", 0o644))
        for name, body, mode in entries:
            item = tarfile.TarInfo(name)
            item.size, item.mode = len(body), mode
            tar.addfile(item, io.BytesIO(body))
    return gzip.compress(data.getvalue()), bytes(raw)


class OCIReleaseTests(unittest.TestCase):
    def setUp(self):
        self.temp = self.enterContext(tempfile.TemporaryDirectory())
        self.root = Path(self.temp)
        self.private = self.root / "private.pem"
        self.key = self.root / "trusted.pem"
        self.output = self.root / "runtime"
        self.dockerfile = Path(__file__).resolve().parents[1] / "Dockerfile.ghcr"
        self.tag = "v0.1.0-beta.2"
        self.log = []
        subprocess.run(["openssl", "genpkey", "-algorithm", "Ed25519", "-out", self.private], check=True)
        subprocess.run(["openssl", "pkey", "-in", self.private, "-pubout", "-out", self.key], check=True)

    def inputs(self, bad_archive="", wrong_channel=False):
        blobs, binaries = {}, {}
        for arch in ("amd64", "arm64"):
            name = f"audiofonyx-linux-{arch}.tar.gz"
            blobs[name], binaries[arch] = archive(arch, bad_archive == "extra-"+arch,
                                                  62 if bad_archive == "wrong-"+arch else None)
        body = {"schema": 1, "version": self.tag,
                "channel": "stable" if wrong_channel else "beta",
                "assets": {name: {"size": len(blob), "sha256": hashlib.sha256(blob).hexdigest()}
                           for name, blob in blobs.items()}}
        blobs[release.MANIFEST] = json.dumps(body).encode()
        raw, sig = self.root / "manifest", self.root / "signature"
        raw.write_bytes(blobs[release.MANIFEST])
        subprocess.run(["openssl", "pkeyutl", "-sign", "-rawin", "-inkey", self.private,
                        "-in", raw, "-out", sig], check=True)
        blobs[release.SIGNATURE] = sig.read_bytes()
        meta = {"tag_name": self.tag, "draft": False, "prerelease": True,
                "published_at": "2026-01-01T00:00:00Z",
                "assets": [{"name": name, "size": len(blob), "state": "uploaded",
                            "browser_download_url": release.RELEASE_ROOT + self.tag + "/" + name}
                           for name, blob in blobs.items()]}
        return blobs, binaries, meta

    def prepare(self, blobs, meta):
        def fetch(tag, name, size):
            self.log.append(name)
            self.assertEqual(tag, self.tag)
            self.assertEqual(size, len(blobs[name]))
            return blobs[name]
        release.prepare(self.tag, self.key.read_bytes(), self.output,
                        self.dockerfile, meta, fetch)

    def test_only_official_https_asset_origins(self):
        for url in ("https://release-assets.githubusercontent.com/asset", "https://github.com/x"):
            self.assertTrue(release.release_url_allowed(url))
        for url in ("http://github.com/x", "https://example.invalid/x", "https://user@github.com/x"):
            self.assertFalse(release.release_url_allowed(url))

    def test_exact_native_binaries_and_runtime_context(self):
        blobs, binaries, meta = self.inputs()
        self.prepare(blobs, meta)
        self.assertEqual({p.name for p in self.output.iterdir()},
                         {"amd64", "arm64", "Dockerfile", "LICENSE"})
        for arch in ("amd64", "arm64"):
            self.assertEqual((self.output / arch / "audiofonyx").read_bytes(), binaries[arch])
        self.assertEqual((self.output / "LICENSE").read_bytes(), b"fixture")
        self.assertEqual((self.output / "Dockerfile").read_bytes(), self.dockerfile.read_bytes())
        self.assertEqual(len(meta["assets"]), 4)
        self.assertEqual(
            self.log,
            [release.MANIFEST, release.SIGNATURE,
             "audiofonyx-linux-amd64.tar.gz", "audiofonyx-linux-arm64.tar.gz"],
        )

    def test_legacy_extra_assets_are_not_container_inputs(self):
        blobs, _, meta = self.inputs()
        meta["assets"].extend({"name": name} for name in (
            "SHA256SUMS", "SHA256SUMS.sig", "audiofonyx-launcher.pyz",
            "audiofonyx-bootstrap.txt", "audiofonyx-bootstrap.txt.sig",
        ))
        self.prepare(blobs, meta)
        self.assertEqual(set(self.log), release.REQUIRED)
        self.assertEqual(len(self.log), 4)

    def test_signed_metadata_gate_does_not_fetch_archives(self):
        blobs, _, meta = self.inputs(wrong_channel=True)
        with self.assertRaisesRegex(ValueError, "requested version and channel"):
            self.prepare(blobs, meta)
        self.assertEqual(self.log, [release.MANIFEST, release.SIGNATURE])
        self.assertFalse(self.output.exists())

    def test_unsigned_or_modified_app_assets_are_refused(self):
        blobs, _, meta = self.inputs()
        key = release.SIGNATURE
        blobs[key] = b"\x00" + blobs[key][1:] if blobs[key][0] else b"\x01" + blobs[key][1:]
        with self.assertRaisesRegex(ValueError, "signature"):
            self.prepare(blobs, meta)
        self.assertFalse(self.output.exists())
        blobs, _, meta = self.inputs()
        key = "audiofonyx-linux-arm64.tar.gz"
        blobs[key] = b"X" + blobs[key][1:]
        with self.assertRaisesRegex(ValueError, "checksum"):
            self.prepare(blobs, meta)
        self.assertFalse(self.output.exists())

    def test_no_context_for_draft_wrong_arch_extra_archive_file_or_stable(self):
        blobs, _, meta = self.inputs()
        with self.assertRaisesRegex(ValueError, "already-published"):
            self.prepare(blobs, {**meta, "draft": True})
        self.assertEqual(self.log, [])
        for bad, message in (("wrong-arm64", "architecture"), ("extra-arm64", "extra archive")):
            blobs, _, meta = self.inputs(bad)
            with self.assertRaisesRegex(ValueError, message):
                self.prepare(blobs, meta)
            self.assertFalse(self.output.exists())
        with self.assertRaisesRegex(ValueError, "stable signing"):
            release.checked_version("v0.1.0")


if __name__ == "__main__":
    unittest.main()
