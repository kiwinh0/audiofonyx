"""Offline behavior checks for the checked-in Bash installer."""
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile
import types
import unittest
from unittest.mock import patch

root = Path(__file__).resolve().parents[1]
wrapper = root / "install-latest.sh"
app = types.ModuleType("install_latest")
script = wrapper.read_text().split("<<'PY'\n", 1)[1].rsplit("\nPY\n", 1)[0]
exec(compile(script, str(wrapper), "exec"), app.__dict__)


class LatestInstallerTests(unittest.TestCase):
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
        with patch.object(app.sys, "argv", ["install-latest.sh"]), \
             patch.object(app.platform, "system", return_value="Linux"), \
             patch.object(app.os, "getuid", return_value=1000), \
             patch.object(app, "fetch") as fetch:
            with self.assertRaisesRegex(ValueError, "not provisioned"):
                app.main()
            fetch.assert_not_called()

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
