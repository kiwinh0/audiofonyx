"""Offline native workflow tests; keys and state below are disposable fixtures."""
from contextlib import contextmanager, redirect_stdout
import io
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import socket
import subprocess
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("native_install", Path(__file__).with_name("native-install.py"))
installer = importlib.util.module_from_spec(spec)
spec.loader.exec_module(installer)


class ChannelTests(unittest.TestCase):
    def test_exact_signed_stable_and_beta_channel(self):
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder)
            private, public = root / "synthetic.pem", root / "public.pem"
            manifest, signature = root / "manifest", root / "sig"
            subprocess.run(["openssl", "genpkey", "-algorithm", "Ed25519", "-out", str(private)], check=True)
            subprocess.run(["openssl", "pkey", "-in", str(private), "-pubout", "-out", str(public)], check=True)
            fixture = b"synthetic archive body"
            digest = hashlib.sha256(fixture).hexdigest()
            assets = {name: {"sha256": digest, "size": len(fixture)} for name in installer.RELEASE_NAMES}
            for tag, channel in (("v1.2.3", "stable"), ("v1.2.3-beta.1", "beta")):
                for signed_channel in ("stable", "beta"):
                    raw = json.dumps({"schema": 1, "version": tag, "channel": signed_channel, "assets": assets}).encode()
                    manifest.write_bytes(raw)
                    subprocess.run(["openssl", "pkeyutl", "-sign", "-rawin", "-inkey", str(private),
                                    "-in", str(manifest), "-out", str(signature)], check=True)
                    if channel == signed_channel:
                        self.assertEqual(installer.signed_release(raw, signature.read_bytes(), public.read_bytes(), tag), assets)
                        archive = root / "audiofonyx-linux-amd64.tar.gz"
                        archive.write_bytes(fixture)
                        args = SimpleNamespace(bundle=archive, manifest=manifest, signature=signature,
                                               expect_version=tag, trusted_key=public)
                        with patch.object(installer.platform, "machine", return_value="x86_64"), \
                             patch.object(installer, "bundle", return_value=(b"binary", b"licence")):
                            self.assertEqual(installer.verified_local_release(args)[0], digest)
                        with self.assertRaisesRegex(ValueError, "version"):
                            installer.signed_release(raw, signature.read_bytes(), public.read_bytes(),
                                                     "v1.2.4" if channel == "stable" else "v1.2.3-beta.2")
                    else:
                        with self.assertRaisesRegex(ValueError, "channel"):
                            installer.signed_release(raw, signature.read_bytes(), public.read_bytes(), tag)
            for tag in ("latest", "beta", "v01.2.3", "v1.2.3-beta.0", "v1.2.3-rc.1"):
                with self.assertRaises(ValueError):
                    installer.release_channel(tag)


class ManagedRequestTests(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name).resolve()
        self.updates = self.root / "data" / "updates"
        self.updates.mkdir(parents=True, mode=0o700)

    def test_queue_accepts_canonical_versions_of_both_channels(self):
        pending = self.updates / installer.PENDING
        def queue(version):
            pending.write_text(json.dumps({"schema": 1, "version": version}))
            pending.chmod(0o600)
            return installer.claim_update(self.root)
        for version in ("v1.2.3", "v1.2.3-beta.4"):
            self.assertEqual(queue(version), version)
        for version in ("../v1.2.3", "v1.2.3/..", "v1.2", "v1.2.3-rc.1", "v01.2.3", 1, None):
            with self.assertRaises(ValueError):
                queue(version)
            self.assertFalse(pending.exists())

    def test_staged_release_must_be_signed_for_its_own_channel(self):
        private, public = self.root / "private.pem", self.root / "public.pem"
        subprocess.run(["openssl", "genpkey", "-algorithm", "Ed25519", "-out", str(private)], check=True)
        subprocess.run(["openssl", "pkey", "-in", str(private), "-pubout", "-out", str(public)], check=True)
        body = b"synthetic archive body"
        digest = hashlib.sha256(body).hexdigest()
        assets = {name: {"sha256": digest, "size": len(body)} for name in installer.RELEASE_NAMES}
        verify = installer.staged_verifier(self.root, public)
        for version, right, wrong in (("v1.2.3", "stable", "beta"), ("v1.2.4-beta.1", "beta", "stable")):
            stage = self.updates / version
            stage.mkdir(mode=0o700)
            for name in assets:
                (stage / name).write_bytes(body)
            def sign(channel):
                manifest = stage / "audiofonyx-release.json"
                manifest.write_text(json.dumps({"schema": 1, "version": version, "channel": channel, "assets": assets}))
                subprocess.run(["openssl", "pkeyutl", "-sign", "-rawin", "-inkey", str(private),
                                "-in", str(manifest), "-out", str(manifest) + ".sig"], check=True)
            with patch.object(installer.platform, "machine", return_value="x86_64"), \
                 patch.object(installer, "bundle", return_value=(b"binary", b"licence")):
                sign(right)
                candidate = verify(version)
                self.assertEqual((candidate.version, candidate.archive_sha256), (version, digest))
                sign(wrong)
                with self.assertRaisesRegex(ValueError, "version and channel"):
                    verify(version)
                sign(right)
                (stage / "audiofonyx-release.json").write_text("{}")
                with self.assertRaises(ValueError):
                    verify(version)

    def test_launcher_tells_the_server_that_it_applies_stables(self):
        generation = self.root
        (generation / "audiofonyx").write_bytes(b"synthetic")
        (generation / "data").chmod(0o700)
        class Started(Exception):
            pass
        for key, expected in ((None, None), (self.root / "key", "1")):
            with patch.object(installer, "public_key_hex", return_value="0" * 64), \
                 patch.object(installer.subprocess, "Popen", side_effect=Started) as start:
                with self.assertRaises(Started):
                    with installer.process(generation, managed_key=key):
                        pass
            self.assertEqual(start.call_args.kwargs["env"].get("AUDIOFONYX_UPDATE_STABLE"), expected)


class NativePortTests(unittest.TestCase):
    def setUp(self):
        fixture = tempfile.TemporaryDirectory()
        self.addCleanup(fixture.cleanup)
        self.root = Path(fixture.name).resolve()
        self.prefix = self.root / "install"
        self.prefix.mkdir(mode=0o700)
        key = self.root / "key"
        key.write_bytes(b"synthetic adapter fixture")
        self.install = SimpleNamespace(action="install", bundle="bundle",
                                       manifest="manifest", signature="signature", expect_version="v1.2.3",
                                       signed_release_manifest=True,
                                       trusted_key=key, prefix=self.prefix, port=8891,
                                       public_origin="https://audio.example.net", trusted_proxy_ip="127.0.0.1")
        self.serve = SimpleNamespace(action="serve", prefix=self.prefix, port=None, enable_managed_apply=False)
        self.events = []
        @contextmanager
        def fake_process(path, port=None, managed_key=None, proxy_env=None, **options):
            self.events.append((port, proxy_env))
            yield SimpleNamespace(wait=lambda: 0), "http://127.0.0.1:8891", "v1.2.3"
        self.enterContext(patch.object(installer.platform, "system", return_value="Linux"))
        self.enterContext(patch.object(installer, "checked_root", return_value=self.prefix))
        self.enterContext(patch.object(installer, "make_launcher", return_value=b"fixture launcher"))
        self.enterContext(patch.object(installer, "verified_local_release", return_value=("1" * 64, [b"binary", b"license"])))
        self.enterContext(patch.object(installer, "process", side_effect=fake_process))
        self.enterContext(patch.object(installer.signal, "signal"))
        self.enterContext(patch.dict(os.environ, {}, clear=True))
        self.enterContext(redirect_stdout(io.StringIO()))

    def generation(self):
        return self.prefix / json.loads((self.prefix / "active.json").read_text())["current"]

    def test_stored_port_and_proxy_then_explicit_override_and_legacy(self):
        installer.run(self.install)
        generation = self.generation()
        stored = generation / installer.SERVE_SETTINGS
        self.assertEqual(json.loads(stored.read_text()),
                         {"port": 8891, "public_origin": "https://audio.example.net", "trusted_proxy_ip": "127.0.0.1"})
        installer.run(self.serve)
        self.assertEqual(self.events[-1], (8891, {installer.PUBLIC_ORIGIN_ENV: "https://audio.example.net",
                                                 installer.PROXY_PEER_ENV: "127.0.0.1"}))
        self.serve.port = 0
        with patch.dict(os.environ, {installer.PUBLIC_ORIGIN_ENV: "https://new.example.net:8443",
                                     installer.PROXY_PEER_ENV: "192.0.2.10"}):
            installer.run(self.serve)
        self.assertEqual(self.events[-1], (0, {installer.PUBLIC_ORIGIN_ENV: "https://new.example.net:8443",
                                              installer.PROXY_PEER_ENV: "192.0.2.10"}))
        self.assertEqual(json.loads(stored.read_text())["port"], 8891)
        stored.unlink()
        self.serve.port = None
        installer.run(self.serve)
        self.assertEqual(self.events[-1], (0, {}))

    def test_reinstall_does_not_change_settings_and_both_channels_are_managed(self):
        installer.run(self.install)
        saved = self.generation() / installer.SERVE_SETTINGS
        before = saved.read_bytes()
        installer.run(SimpleNamespace(**{**vars(self.install), "port": 8892}))
        self.assertEqual(saved.read_bytes(), before)
        self.serve.enable_managed_apply = True
        release = self.generation() / "release.json"
        with patch.object(installer, "managed_serve") as managed:
            for version in ("v1.2.3", "v1.2.4-beta.1"):
                release.write_text(json.dumps({"sha256": "1" * 64, "version": version}))
                installer.run(self.serve)
            self.assertEqual(managed.call_count, 2)
            release.write_text(json.dumps({"sha256": "1" * 64, "version": "latest"}))
            with self.assertRaisesRegex(ValueError, "explicit"):
                installer.run(self.serve)
            self.assertEqual(managed.call_count, 2)

    def test_invalid_fresh_inputs_fail_without_writes(self):
        bad = ((0, None, None), (65536, None, None), (8080, "http://audio.example.net", "127.0.0.1"),
               (8080, "https://audio.example.net", None), (8080, "https://audio.example.net/path", "127.0.0.1"),
               (8080, "https://audio.example.net", "192.0.2.0/24"))
        for port, origin, peer in bad:
            with self.assertRaises(ValueError):
                installer.run(SimpleNamespace(**{**vars(self.install), "port": port,
                                                  "public_origin": origin, "trusted_proxy_ip": peer}))
            self.assertFalse(any(self.prefix.iterdir()))
        self.assertEqual(installer.verified_local_release.call_count, 0)

    def test_partial_proxy_environment_is_not_silently_combined(self):
        installer.run(self.install)
        with patch.dict(os.environ, {installer.PUBLIC_ORIGIN_ENV: "https://other.example.net"}):
            with self.assertRaisesRegex(ValueError, "together"):
                installer.run(self.serve)

    def test_protected_setup_code_created_reused_and_consumed(self):
        data = self.root / "browser-setup"
        data.mkdir(mode=0o700)
        with patch.object(installer, "require_native_features"), \
             patch.object(installer, "has_admin", return_value=False) as admin:
            with self.assertRaisesRegex(ValueError, "generate a protected setup link"):
                installer.setup_link_code(self.prefix, data)
            code = installer.setup_link_code(self.prefix, data, create=True)
            self.assertRegex(code, r"^[A-Za-z0-9_-]{32}$")
            self.assertEqual(installer.setup_link_code(self.prefix, data), code)
            self.assertEqual((data / installer.SETUP_CODE).stat().st_mode & 0o777, 0o600)
            admin.return_value = True
            self.assertEqual(installer.setup_link_code(self.prefix, data), "")
            self.assertFalse((data / installer.SETUP_CODE).exists())

    def test_only_checks_selected_loopback_port_without_stopping_listener(self):
        with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as listener:
            listener.bind(("127.0.0.1", 0))
            listener.listen()
            with self.assertRaisesRegex(ValueError, "unavailable"):
                installer.check_serve_port(listener.getsockname()[1])
            with socket.create_connection(listener.getsockname(), timeout=1):
                connection, _ = listener.accept()
                connection.close()


if __name__ == "__main__":
    unittest.main()
