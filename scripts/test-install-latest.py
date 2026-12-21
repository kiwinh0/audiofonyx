"""Offline behavior checks for the checked-in Bash installer."""
import hashlib
import io
from argparse import Namespace
import json
import errno
import gzip
import struct
import tarfile
import os
import pty
import select
import shlex
import time
from pathlib import Path
import subprocess
import tempfile
import types
import unittest
from unittest.mock import patch
from urllib.error import HTTPError

root = Path(__file__).resolve().parents[1]
wrapper = root / "install.sh"
app = types.ModuleType("install_latest")
script = wrapper.read_text().split("<<'PY'\n", 1)[1].rsplit("\nPY\n", 1)[0]
exec(compile(script, str(wrapper), "exec"), app.__dict__)


class LatestInstallerTests(unittest.TestCase):
    def test_quick_install(self):
        digest = hashlib.sha256(wrapper.read_bytes()).hexdigest()
        for name in ("README.md", ".doc/installation.md"):
            doc = (root / name).read_text()
            self.assertIn(digest, doc)
            self.assertIn("curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash", doc)
        result = subprocess.run(["bash", "-s", "--", "--help"], input=wrapper.read_bytes(),
                                capture_output=True, timeout=10, check=True)
        self.assertIn(b"--channel", result.stdout)

    def test_incomplete_pipe_and_local_options_are_rejected(self):
        for data, option in [(wrapper.read_bytes().rsplit(b"\n}", 1)[0], "--help"),
                             (wrapper.read_bytes(), "status")]:
            result = subprocess.run(["bash", "-s", "--", option], input=data,
                                    capture_output=True, timeout=10)
            self.assertNotEqual(result.returncode, 0)
            self.assertFalse(result.stdout)

    def test_system_manager_sources_are_pinned(self):
        for name, digest in app.SYSTEM_SOURCE_HASHES.items():
            body = (root / "scripts" / name).read_bytes()
            self.assertEqual(hashlib.sha256(body).hexdigest(), digest)
            with patch.object(app, "fetch", return_value=body):
                self.assertEqual(app.system_source(name), body)
            with patch.object(app, "fetch", return_value=body + b"\n"):
                with self.assertRaisesRegex(ValueError, "source checksum differs"):
                    app.system_source(name)

    def test_system_service_unit_enables_lan_as_service_account(self):
        system = types.ModuleType("system_manager")
        source = root / "scripts/system-install.py"
        exec(compile(source.read_bytes(), str(source), "exec"), system.__dict__)
        config = {"prefix": str(system.PREFIX), "port": 18080, "channel": "beta"}
        with patch.object(system.platform, "freedesktop_os_release", return_value={"ID": "debian"}):
            unit = system.unit_text(config)
        self.assertIn("User=audiofonyx", unit)
        self.assertIn("--port 18080 --listen-lan --enable-managed-apply", unit)
        self.assertIn("WantedBy=multi-user.target", unit)
        self.assertIn("NoNewPrivileges=true", unit)

    def test_publisher_anchor_matches_documented_fingerprint(self):
        der = subprocess.run(
            ["openssl", "pkey", "-pubin", "-outform", "DER"],
            input=app.OFFICIAL_PUBLIC_KEY_PEM, stdout=subprocess.PIPE,
            stderr=subprocess.PIPE, check=True,
        ).stdout
        self.assertRegex(der.hex(), r"^302a300506032b6570032100[0-9a-f]{64}$")
        fingerprint = hashlib.sha256(der).hexdigest()
        self.assertIn(f"\n{fingerprint}\n", (root / "docs/native-install.md").read_text())

    def test_numeric_version_order_and_filtering(self):
        def row(tag, draft=False, beta=True):
            return {"tag_name": tag, "draft": draft, "prerelease": beta}
        page1 = [row("v0.1.0-beta.2")] * 100
        page2 = [row("v0.1.0-beta.10"), row("v9.0.0-beta.1", draft=True),
                 row("v9.0.0-beta.2", beta=False), row("v0.99.0-beta.01")]
        with patch.object(app, "fetch", side_effect=[json.dumps(page1).encode(), json.dumps(page2).encode()]) as fetch:
            self.assertEqual(app.latest_beta(), "v0.1.0-beta.10")
            self.assertEqual(fetch.call_count, 2)

    def test_no_key_fails_before_download(self):
        with patch.object(app.sys, "argv", ["install.sh", "--yes"]), \
             patch.object(app, "OFFICIAL_PUBLIC_KEY_PEM", b""), \
             patch.object(app, "installed_settings", return_value=None), \
             patch.object(app.platform, "system", return_value="Linux"), \
             patch.object(app.os, "getuid", return_value=1000), \
             patch.object(app, "fetch") as fetch:
            with self.assertRaisesRegex(ValueError, "not provisioned"):
                app.main()
            fetch.assert_not_called()

    def test_stable_discovery_has_no_beta_fallback(self):
        stable = {"tag_name": "v1.2.3", "prerelease": False, "draft": False}
        with patch.object(app, "fetch", return_value=json.dumps(stable).encode()) as fetch:
            self.assertEqual(app.latest_stable(), "v1.2.3")
            self.assertTrue(fetch.call_args.args[0].endswith("/latest"))
        with patch.object(app, "fetch", return_value=json.dumps({**stable, "prerelease": True}).encode()):
            with self.assertRaisesRegex(ValueError, "not selected automatically"):
                app.latest_stable()
        with patch.object(app, "fetch", side_effect=HTTPError("https://api.github.com/",404,"not found",{},None)):
            with self.assertRaisesRegex(ValueError, "Select beta explicitly"):
                app.latest_stable()

    def test_tty_choices_defaults_validation_and_no_color(self):
        output = io.StringIO()
        with patch.dict(app.os.environ, {"TERM": "xterm", "NO_COLOR": ""}):
            ui = app.Terminal(output, True)
            ui.banner()
            args = Namespace(channel=None, port=None)
            self.assertEqual(app.choices(args, io.StringIO("invalid\nbeta\n99999\n9123\n"), ui), ("beta", 9123))
            self.assertEqual(app.choices(args, None, ui), ("stable", 8080))
        self.assertIn("Audiofonyx", output.getvalue())
        self.assertNotIn("\x1b", output.getvalue())
        with self.assertRaisesRegex(ValueError, "cancelled"):
            app.choices(args, io.StringIO(""), ui)

    @unittest.skipUnless(app.platform.system() == "Linux" and os.getuid() != 0,
                         "controlling TTY smoke requires unprivileged Linux")
    def test_real_controlling_tty_even_when_stdin_is_piped(self):
        pid, fd = pty.fork()
        if pid == 0:
            with tempfile.TemporaryDirectory() as home:
                env = {**os.environ, "HOME": home, "TERM": "xterm", "NO_COLOR": ""}
                os.execvpe("bash", ["bash", "-c", "cat " + shlex.quote(str(wrapper)) + " | bash"], env)
        received = bytearray()
        def see(fragment, answer):
            deadline = time.monotonic() + 8
            while fragment not in received and time.monotonic() < deadline:
                if select.select([fd], [], [], 0.1)[0]:
                    try:
                        received.extend(os.read(fd, 4096))
                    except OSError as err:
                        if err.errno == errno.EIO:
                            break
                        raise
            self.assertIn(fragment, received)
            if answer is not None:
                os.write(fd, answer)
        try:
            see(b"Release channel", b"beta\n")
            see(b"Server port", b"77777\n")
            see(b"whole number from 1 to 65535", b"9123\n")
            see(b"Behind a reverse proxy", b"n\n")
            see(b"127.0.0.1:9123? [y/N]", b"n\n")
            see(b"Nothing was downloaded or changed", None)
            self.assertEqual(os.waitstatus_to_exitcode(os.waitpid(pid, 0)[1]), 130)
            self.assertNotIn(b"\x1b", received)
        finally:
            os.close(fd)
            try:
                os.kill(pid, 9)
                os.waitpid(pid, 0)
            except (ProcessLookupError, ChildProcessError):
                pass

    def test_existing_port_is_detected_without_any_mutation(self):
        with tempfile.TemporaryDirectory() as directory:
            p = Path(directory).resolve()
            generation = p / "generation-0123456789abcdef"
            generation.mkdir(mode=0o700)
            paths = [p/".audiofonyx-native-install", p/"active.json",
                     generation/"release.json", generation/"serve-settings.json"]
            values = [{"format": 2, "update_protocol": "same-schema-v1"},
                      {"current": generation.name}, {"version": "v0.1.0-beta.3"}, {"port": 9123}]
            for path, body in zip(paths, values):
                path.write_text(json.dumps(body))
            before = [path.read_bytes() for path in paths]
            self.assertEqual(app.installed_settings(p), ("v0.1.0-beta.3", 9123))
            self.assertEqual(before, [path.read_bytes() for path in paths])

    def test_current_verified_manifest_and_modified_launcher(self):
        with tempfile.TemporaryDirectory() as name:
            path = Path(name)
            subprocess.run(["openssl", "genpkey", "-algorithm", "Ed25519", "-out", path/"K"], check=True)
            subprocess.run(["openssl", "pkey", "-in", path/"K", "-pubout", "-out", path/"P"], check=True)
            key = (path/"P").read_bytes()
            launcher = b"synthetic launcher, never executes"
            tag = "v0.1.0-beta.10"
            metadata = f"{tag} {len(launcher)} {hashlib.sha256(launcher).hexdigest()} audiofonyx-launcher.pyz\n".encode()
            (path/"m").write_bytes(metadata)
            subprocess.run(["openssl", "pkeyutl", "-sign", "-rawin", "-inkey", path/"K",
                            "-in", path/"m", "-out", path/"s"], check=True)
            signature = (path/"s").read_bytes()
            with patch.object(app, "fetch", side_effect=[metadata, signature, launcher]):
                self.assertEqual(app.verified_launcher(tag, key, path).read_bytes(), launcher)
            with patch.object(app, "fetch", side_effect=[metadata, signature, b"wrong"]):
                with self.assertRaisesRegex(ValueError, "checksum"):
                    app.verified_launcher(tag, key, path)
            with patch.object(app, "fetch", side_effect=[metadata, signature]) as fetch:
                with self.assertRaisesRegex(ValueError, "does not match"):
                    app.verified_launcher("v0.1.0-beta.2", key, path)
                self.assertEqual(fetch.call_count, 2)

    def test_compact_install_verifies_before_export_and_passes_original_artifacts(self):
        tag = "v0.1.0-beta.2"
        name = "audiofonyx-linux-arm64.tar.gz"
        with tempfile.TemporaryDirectory() as name_root:
            work = Path(name_root)
            key, private = work / "public.pem", work / "private.pem"
            subprocess.run(["openssl", "genpkey", "-algorithm", "Ed25519", "-out", private], check=True)
            subprocess.run(["openssl", "pkey", "-in", private, "-pubout", "-out", key], check=True)

            # Static, non-runnable ELF fixture with one loadable segment.
            elf = bytearray(120)
            elf[:7] = b"\x7fELF\x02\x01\x01"
            struct.pack_into("<HH", elf, 16, 2, 183)
            struct.pack_into("<Q", elf, 32, 64)
            struct.pack_into("<HH", elf, 54, 56, 1)
            struct.pack_into("<I", elf, 64, 1)

            def archive(extra=False):
                stream = io.BytesIO()
                with tarfile.open(fileobj=stream, mode="w", format=tarfile.USTAR_FORMAT) as tar:
                    entries = [("audiofonyx", elf, 0o755), ("LICENSE", b"fixture", 0o644)]
                    if extra:
                        entries.append(("unexpected", b"extra", 0o644))
                    for member, data, mode in entries:
                        info = tarfile.TarInfo(member)
                        info.size, info.mode = len(data), mode
                        tar.addfile(info, io.BytesIO(data))
                return gzip.compress(stream.getvalue())

            def sign(payload, *, version=tag, channel="beta"):
                item = {"sha256": hashlib.sha256(payload).hexdigest(), "size": len(payload)}
                metadata = json.dumps({"schema": 1, "version": version, "channel": channel,
                                       "assets": dict.fromkeys(app.RELEASE_NAMES, item)}).encode()
                (work / "m").write_bytes(metadata)
                subprocess.run(["openssl", "pkeyutl", "-sign", "-rawin", "-inkey", private,
                                "-in", work / "m", "-out", work / "s"], check=True)
                return metadata, (work / "s").read_bytes()

            payload = archive()
            signed = sign(payload)
            launcher = work / "fixture.pyz"
            with patch.object(app.platform, "machine", return_value="aarch64"), \
                 patch.object(app, "fetch", side_effect=[*signed, payload]) as fetch, \
                 patch.object(app, "export_launcher", return_value=launcher) as export:
                path, args = app.release_install_args(tag, key.read_bytes(), work)
                self.assertEqual(path, launcher)
                self.assertEqual(args, ["--bundle", str(work / name), "--manifest", str(work / "bootstrap.txt"),
                                        "--signature", str(work / "bootstrap.sig"), "--signed-release-manifest",
                                        "--expect-version", tag])
                self.assertEqual((work / name).read_bytes(), payload)
                self.assertEqual(export.call_args.args[0], elf)
                self.assertEqual([x.args[0].rsplit("/", 1)[-1] for x in fetch.call_args_list],
                                 ["audiofonyx-release.json", "audiofonyx-release.json.sig", name])

            extra = archive(extra=True)
            for responses, message, wanted_fetches in [
                ([signed[0], b"x" * 64], "signature verification failed", 2),
                ([*sign(payload, version="v0.1.0-beta.3")], "version and channel", 2),
                ([*sign(payload, channel="stable")], "version and channel", 2),
                ([*signed, payload[:-1]], "signed size and checksum", 3),
                ([*sign(extra), extra], "extra archive", 3),
            ]:
                with self.subTest(message=message), \
                     patch.object(app.platform, "machine", return_value="aarch64"), \
                     patch.object(app, "fetch", side_effect=responses) as fetch, \
                     patch.object(app, "export_launcher") as export:
                    with self.assertRaisesRegex(ValueError, message):
                        app.release_install_args(tag, key.read_bytes(), work)
                    self.assertEqual(fetch.call_count, wanted_fetches)
                    export.assert_not_called()

    def test_published_beta_one_uses_only_legacy_path(self):
        with patch.object(app, "verified_launcher", return_value="legacy") as bootstrap, \
             patch.object(app, "fetch") as fetch:
            self.assertEqual(app.release_install_args("v0.1.0-beta.1", b"key", Path(".")),
                             ("legacy", ["--github-release", "v0.1.0-beta.1"]))
            bootstrap.assert_called_once()
            fetch.assert_not_called()


if __name__ == "__main__":
    unittest.main()
