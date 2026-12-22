#!/usr/bin/env python3
"""Build a deterministic opt-in supervisor zipapp from reviewed local sources.

This command does not install or activate anything. Administrator deployment
is separate from ordinary installers and never runs a release binary as root.
"""

import argparse
import hashlib
from pathlib import Path
import zipfile

FILES = (
    ("__main__.py", "native-install.py"),
    ("native_update_apply.py", "native_update_apply.py"),
    ("native_update_snapshot.py", "native_update_snapshot.py"),
    ("native_web_migration.py", "native_web_migration.py"),
    ("native_schema_maintenance.py", "native-migration-maintenance.py"),
    ("native_schema_preflight.py", "native-migration-preflight.py"),
)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    base = Path(__file__).resolve().parent
    if args.output.suffix != ".pyz":
        parser.error("output must end in .pyz")
    sources = []
    for name, source in FILES:
        path = base / source
        if not path.is_file() or path.is_symlink():
            parser.error(f"not a regular reviewed source: {source}")
        sources.append((name, path.read_bytes()))
    with zipfile.ZipFile(args.output, "x", compression=zipfile.ZIP_DEFLATED) as archive:
        for name, data in sources:
            archive.writestr(zipfile.ZipInfo(name), data, compress_type=zipfile.ZIP_DEFLATED)
    with args.output.open("rb") as package:
        print(hashlib.file_digest(package, "sha256").hexdigest())


if __name__ == "__main__":
    main()
