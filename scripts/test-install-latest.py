"""Offline behavior checks for the checked-in Bash installer."""
import hashlib
import io
from argparse import Namespace
import json
import errno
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
                os.execvpe("bash", ["bash", "-c", "printf ignored | bash " + shlex.quote(str(wrapper))], env)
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


if __name__ == "__main__":
    unittest.main()
