"""Offline behavior checks for the checked-in Bash installer."""
import base64
import hashlib
import io
import json
import os
import re
import gzip
import struct
import tarfile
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
    def git_pinned_bytes(self, revision, path):
        self.assertRegex(revision, r"^[0-9a-f]{40}$")
        # A local worktree can inspect an unmerged object. Check ancestry as
        # well so that a pin cannot accidentally reference a side branch.
        subprocess.run(["git", "merge-base", "--is-ancestor", revision, "HEAD"],
                       cwd=root, check=True, timeout=10)
        return subprocess.check_output(["git", "show", f"{revision}:{path}"], cwd=root, timeout=10)

    def test_quick_install(self):
        pinned_command = re.compile(
            r"https://raw\.githubusercontent\.com/kiwinh0/audiofonyx/"
            r"([0-9a-f]{40})/install\.sh .*?([0-9a-f]{64})"
        )
        for name in ("README.md", ".doc/installation.md"):
            doc = (root / name).read_text()
            pin = pinned_command.search(doc)
            self.assertIsNotNone(pin, name)
            revision, expected = pin.groups()
            self.assertEqual(hashlib.sha256(self.git_pinned_bytes(revision, "install.sh")).hexdigest(), expected)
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

    def test_terminal_art_and_status_colors(self):
        class TerminalOutput(io.StringIO):
            encoding = "utf-8"

            def fileno(self):
                return 1

        def render(env, width=80, tty=True):
            output = TerminalOutput()
            with patch.dict(app.os.environ, env, clear=True), \
                 patch.object(app.os, "get_terminal_size", return_value=os.terminal_size((width, 24))):
                ui = app.Terminal(output, tty)
                ui.banner()
                ui.status("Checking system compatibility...")
                ui.success("Signature verified.")
                ui.access("Open Audiofonyx at:", "http://192.0.2.10:8080", primary=True)
            return output.getvalue()

        colors = render({"TERM": "xterm-256color"})
        self.assertIn(app.Terminal.WORDMARK[1], colors)
        self.assertIn("Welcome to Audiofonyx.", colors)
        self.assertIn("🚀 Open Audiofonyx at:", colors)
        self.assertIn("\033[1;94m", colors)
        self.assertIn("\033[1;92m✓", colors)
        self.assertIn("\033[1;96mhttp://192.0.2.10:8080", colors)
        plain = render({"TERM": "xterm-256color", "NO_COLOR": "1"})
        self.assertNotIn("\033", plain)
        self.assertIn("Signature verified.", plain)
        narrow = render({"TERM": "dumb"}, width=35)
        self.assertNotIn(app.Terminal.WORDMARK[1], narrow)
        self.assertIn("Welcome to Audiofonyx.", narrow)
        logs = render({"TERM": "xterm-256color"}, tty=False)
        self.assertNotIn("\033", logs)
        self.assertIn("OK Signature verified.", logs)

    def test_system_manager_sources_are_pinned(self):
        for name, digest in app.SYSTEM_SOURCE_HASHES.items():
            revision = app.SYSTEM_SOURCE_COMMIT
            body = self.git_pinned_bytes(revision, f"scripts/{name}")
            self.assertEqual(body, (root / "scripts" / name).read_bytes(), name)
            self.assertEqual(hashlib.sha256(body).hexdigest(), digest, name)
            with patch.object(app, "fetch", return_value=body) as fetch:
                self.assertEqual(app.system_source(name), body)
                fetch.assert_called_once_with(
                    f"https://raw.githubusercontent.com/kiwinh0/audiofonyx/{revision}/scripts/{name}",
                    128 << 10, {"raw.githubusercontent.com"},
                )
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
            self.assertEqual(system.unit_text(dict(config, channel="stable")), unit)
        with patch.object(system.platform, "freedesktop_os_release", return_value={"ID": "ubuntu"}):
            self.assertNotIn("--enable-managed-apply", system.unit_text(config))
        self.assertIn("User=audiofonyx", unit)
        self.assertIn("--port 18080 --listen-lan --enable-managed-apply", unit)
        self.assertIn("WantedBy=multi-user.target", unit)
        self.assertIn("NoNewPrivileges=true", unit)

    def test_new_installation_is_offered_a_channel_that_exists(self):
        system = types.ModuleType("system_manager")
        source = root / "scripts/system-install.py"
        exec(compile(source.read_bytes(), str(source), "exec"), system.__dict__)
        ui = types.SimpleNamespace(detail=lambda text: None)
        self.assertEqual(system.first_channel(lambda channel: "v0.1.0", ui), "stable")
        missing = HTTPError("https://api.github.com/", 404, "missing", {}, None)
        with patch.object(app, "fetch", side_effect=missing):
            self.assertEqual(system.first_channel(lambda channel: app.latest_stable(), ui), "beta")
        # An unreachable GitHub is not the same as having no stable version.
        limited = HTTPError("https://api.github.com/", 403, "rate limited", {}, None)
        with patch.object(app, "fetch", side_effect=limited), self.assertRaises(HTTPError):
            system.first_channel(lambda channel: app.latest_stable(), ui)

    def test_images_carry_the_publisher_key(self):
        pem = app.OFFICIAL_PUBLIC_KEY_PEM.decode().splitlines()[1]
        key = base64.b64decode(pem)[-32:].hex()
        for name in ("Dockerfile", "Dockerfile.ghcr"):
            self.assertIn(f"AUDIOFONYX_UPDATE_PUBLIC_KEY={key} ", (root / name).read_text(), name)
        self.assertNotIn("AUDIOFONYX_UPDATE_PUBLIC_KEY", (root / "compose.yaml").read_text())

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
        for rows, expected in (
            ([row("v0.1.0-beta.10"), row("v0.1.0", beta=False)], "v0.1.0"),
            ([row("v0.1.0", beta=False), row("v0.2.0-beta.1")], "v0.2.0-beta.1"),
            ([row("v0.1.0-beta.10"), row("v0.1.0", beta=True), row("v0.3.0", draft=True, beta=False)], "v0.1.0-beta.10"),
        ):
            with patch.object(app, "fetch", return_value=json.dumps(rows).encode()):
                self.assertEqual(app.latest_beta(), expected)

    def test_no_key_fails_before_download(self):
        with patch.object(app.sys, "argv", ["install.sh", "--yes"]), \
             patch.object(app, "OFFICIAL_PUBLIC_KEY_PEM", b""), \
             patch.object(app.platform, "system", return_value="Linux"), \
             patch.object(app.os, "getuid", return_value=0), \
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

    def test_nonroot_cannot_start_system_install(self):
        with patch.object(app.sys, "argv", ["install.sh", "--yes"]), \
             patch.object(app.platform, "system", return_value="Linux"), \
             patch.object(app.os, "getuid", return_value=1000), \
             patch.object(app, "fetch") as fetch:
            with self.assertRaisesRegex(ValueError, "sudo or from a root console"):
                app.main()
            fetch.assert_not_called()

    def test_only_official_https_redirect_origins(self):
        for url in ("https://release-assets.githubusercontent.com/asset", "https://github.com/x"):
            self.assertTrue(app.allowed(url, app.ASSET_HOSTS))
        for url in ("http://github.com/x", "https://example.invalid/x", "https://user@github.com/x"):
            self.assertFalse(app.allowed(url, app.ASSET_HOSTS))

    def test_system_archive_authenticates_manifest_and_bytes_before_install(self):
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
            with patch.object(app.platform, "machine", return_value="aarch64"), \
                 patch.object(app, "fetch", side_effect=[*signed, payload]) as fetch:
                output = io.StringIO()
                path = app.download_system_archive(tag, key.read_bytes(), work, app.Terminal(output))
                progress = output.getvalue()
                self.assertIn("Signature verified.", progress)
                self.assertIn("Checksum and architecture verified.", progress)
                self.assertLess(progress.index("Signature verified."), progress.index("Downloading Audiofonyx"))
                self.assertEqual(path, work / name)
                self.assertEqual(path.read_bytes(), payload)
                self.assertEqual((work / "audiofonyx-release.json").read_bytes(), signed[0])
                self.assertEqual((work / "audiofonyx-release.json.sig").read_bytes(), signed[1])
                self.assertEqual([x.args[0].rsplit("/", 1)[-1] for x in fetch.call_args_list],
                                 ["audiofonyx-release.json", "audiofonyx-release.json.sig", name])
            legacy_tag = "v0.1.0-beta.1"
            with patch.object(app.platform, "machine", return_value="aarch64"), \
                 patch.object(app, "fetch", side_effect=[*sign(payload, version=legacy_tag), payload]):
                self.assertEqual(app.download_system_archive(legacy_tag, key.read_bytes(), work).read_bytes(), payload)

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
                     patch.object(app, "fetch", side_effect=responses) as fetch:
                    output = io.StringIO()
                    with self.assertRaisesRegex(ValueError, message):
                        app.download_system_archive(tag, key.read_bytes(), work, app.Terminal(output))
                    self.assertNotIn("Checksum and architecture verified.", output.getvalue())
                    self.assertEqual(fetch.call_count, wanted_fetches)

if __name__ == "__main__":
    unittest.main()
