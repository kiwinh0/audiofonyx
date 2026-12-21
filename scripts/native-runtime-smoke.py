#!/usr/bin/env python3
"""Opt-in QA for an already-known local Linux build. Never installs or fetches artifacts."""

import argparse
from contextlib import contextmanager
import hashlib
import io
import json
import os
from pathlib import Path
import platform
import re
import shutil
import signal
import subprocess
import tarfile
import tempfile
import time
from urllib.parse import quote
from urllib.request import ProxyHandler, Request, build_opener

MAX_ARCHIVE = 64 << 20
MAX_BINARY = 96 << 20
ARCHES = {"x86_64": ("amd64", 62), "amd64": ("amd64", 62),
          "aarch64": ("arm64", 183), "arm64": ("arm64", 183)}
TITLE = "Audiofonyx QA Synthetic Tone"


class SmokeError(Exception):
    pass


def read_artifact(path, expected, arch, machine):
    if path.name != f"audiofonyx-linux-{arch}.tar.gz":
        raise SmokeError(f"Se necesita el paquete local Linux {arch} con su nombre original.")
    if path.is_symlink() or not path.is_file():
        raise SmokeError("El paquete debe ser un archivo local regular, no un enlace.")
    with path.open("rb") as source:
        encoded = source.read(MAX_ARCHIVE + 1)
    if len(encoded) > MAX_ARCHIVE or hashlib.sha256(encoded).hexdigest() != expected:
        raise SmokeError("El paquete supera el tamaño permitido o no coincide con el SHA-256 indicado.")
    # Consume only the exact binary and public license, never extract paths.
    with tarfile.open(fileobj=io.BytesIO(encoded), mode="r:gz") as archive:
        binary_info = archive.next()
        if (binary_info is None or binary_info.name != "audiofonyx" or
                binary_info.type != tarfile.REGTYPE or not 1 <= binary_info.size <= MAX_BINARY):
            raise SmokeError("El paquete no contiene el ejecutable esperado.")
        entry = archive.extractfile(binary_info)
        if entry is None:
            raise SmokeError("No se pudo leer el ejecutable del paquete.")
        with entry:
            binary = entry.read(MAX_BINARY + 1)
        license_info = archive.next()
        if (license_info is None or license_info.name != "LICENSE" or
                license_info.type != tarfile.REGTYPE or not 1 <= license_info.size <= 65536 or
                archive.next() is not None):
            raise SmokeError("El paquete tiene archivos inesperados.")
    if (binary[:6] != b"\x7fELF\x02\x01" or len(binary) != binary_info.size or
            int.from_bytes(binary[16:18], "little") != 2 or
            int.from_bytes(binary[18:20], "little") != machine):
        raise SmokeError(f"El ejecutable no es ELF64 para Linux {arch}.")
    return binary


@contextmanager
def run_server(binary, root, env, run_number):
    with (root / f"server-{run_number}.log").open("w+") as log:
        proc = subprocess.Popen(
            [str(binary), "--addr", "127.0.0.1:0", "--data-dir", str(root / "state")],
            cwd=root, env=env, stdout=log, stderr=log, start_new_session=True,
        )
        try:
            for _ in range(150):
                log.seek(0)
                hit = re.search(r'http server listening" addr=(127\.0\.0\.1:[0-9]+)', log.read(1 << 20))
                if hit:
                    break
                if proc.poll() is not None:
                    raise SmokeError(f"El servidor terminó antes de escuchar (código {proc.returncode}).")
                time.sleep(0.1)
            else:
                raise SmokeError("El servidor temporal no abrió su puerto local.")
            # Loopback requests never inherit a proxy from the host.
            opener = build_opener(ProxyHandler({}))

            def request(path, method="GET", headers=None):
                query = Request("http://" + hit[1] + path, method=method, headers=headers or {})
                with opener.open(query, timeout=5) as response:
                    return response.status, response.read(2 << 20), response.headers

            yield request
        finally:
            if proc.poll() is None:
                proc.terminate()
            try:
                proc.wait(timeout=12)
            except subprocess.TimeoutExpired:
                try:
                    os.killpg(proc.pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass
                proc.wait(timeout=3)


def check_status(request, version):
    if request("/healthz")[0] != 200:
        raise SmokeError("La comprobación de salud no devolvió HTTP 200.")
    info = json.loads(request("/api/v1/system/info")[1])
    if info.get("name") != "Audiofonyx" or info.get("version") != version:
        raise SmokeError("La versión HTTP no coincide con la versión esperada.")
    status, page, _ = request("/search")
    if status != 200 or b"Audiofonyx" not in page or b"/_app/immutable/" not in page:
        raise SmokeError("No se encontró la interfaz web integrada.")


def find_tone(request):
    result = json.loads(request("/api/v1/library/search?q=" + quote(TITLE))[1])
    hits = result.get("tracks") or []
    return [track for track in hits if track.get("title") == TITLE]


def read_tone(request, trackid):
    endpoint = f"/api/v1/library/tracks/{quote(trackid, safe='')}/stream"
    status, head, headers = request(endpoint, headers={"Range": "bytes=0-127"})
    if status != 206 or len(head) != 128 or not headers.get("Content-Range", "").startswith("bytes 0-127/"):
        raise SmokeError("La API de audio no devolvió el rango solicitado.")
    status, audio, _ = request(endpoint)
    if status != 200 or not audio.startswith(head):
        raise SmokeError("El rango de audio no coincide con el archivo completo.")
    return audio


def smoke(args):
    arch = ARCHES.get(platform.machine().lower())
    if platform.system() != "Linux" or arch is None or os.geteuid() == 0:
        raise SmokeError("Ejecuta esta prueba como usuario sin privilegios en Linux AMD64 o ARM64.")
    if not re.fullmatch(r"[a-fA-F0-9]{64}", args.sha256):
        raise SmokeError("Indica un SHA-256 de 64 caracteres del artefacto conocido.")
    binary_bytes = read_artifact(args.archive, args.sha256.lower(), *arch)
    ffmpeg = None if args.health_only else shutil.which("ffmpeg")
    with tempfile.TemporaryDirectory(prefix="audiofonyx-qa-") as directory:
        root = Path(directory)
        home = root / "home"
        home.mkdir()
        state = root / "state"
        music = state / "music"
        music.mkdir(parents=True)
        env = {"PATH": os.environ.get("PATH", os.defpath), "HOME": str(home),
               "TMPDIR": str(root), "LANG": "C.UTF-8"}
        binary = root / "audiofonyx"
        binary.write_bytes(binary_bytes)
        binary.chmod(0o700)
        cli = subprocess.check_output([str(binary), "--version"], env=env, cwd=root, text=True, timeout=10)
        if cli.split()[:2] != ["Audiofonyx", args.version]:
            raise SmokeError("La versión del binario no coincide con la versión esperada.")
        if ffmpeg:
            subprocess.run(
                [ffmpeg, "-v", "error", "-f", "lavfi", "-i", "sine=frequency=455:duration=1.5",
                 "-metadata", f"title={TITLE}", str(music / "synthetic.mp3")],
                cwd=root, env=env, check=True, timeout=20,
            )

        with run_server(binary, root, env, 1) as request:
            check_status(request, args.version)
            if ffmpeg:
                if request("/api/v1/library/scan", "POST")[0] != 202:
                    raise SmokeError("No se pudo iniciar el escaneo de la pista sintética.")
                for _ in range(100):
                    hits = find_tone(request)
                    if len(hits) == 1 and hits[0].get("id"):
                        break
                    time.sleep(0.08)
                else:
                    raise SmokeError("La búsqueda local no encontró exactamente una pista sintética.")
                trackid = hits[0]["id"]
                audio = read_tone(request, trackid)
                subprocess.run([ffmpeg, "-v", "error", "-f", "mp3", "-i", "pipe:0", "-f", "null", "-"],
                               input=audio, cwd=root, env=env, check=True, timeout=20)
        with run_server(binary, root, env, 2) as request:
            check_status(request, args.version)
            if ffmpeg:
                hits = find_tone(request)
                if len(hits) != 1 or hits[0].get("id") != trackid or read_tone(request, trackid) != audio:
                    raise SmokeError("Tras reiniciar, no se conservó la misma pista y los mismos bytes.")
        print(f"Linux {arch[0]} {args.version}: SHA-256, versión, salud, web y reinicio comprobados.")
        if ffmpeg:
            print("Escaneo, búsqueda, HTTP 206 y decodificación del audio sintético comprobados.")
        else:
            print("Escaneo y audio no comprobados: FFmpeg no está disponible o se pidió solo salud.")
        print("Prueba local, no instalación ni verificación de firma.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--archive", required=True, type=Path, help="known local build archive")
    parser.add_argument("--sha256", required=True, help="expected digest obtained independently")
    parser.add_argument("--version", required=True, help="expected build version")
    parser.add_argument("--health-only", action="store_true", help="skip the FFmpeg fixture")
    try:
        smoke(parser.parse_args())
    except (SmokeError, OSError, subprocess.SubprocessError, ValueError, tarfile.TarError) as error:
        parser.exit(1, f"native-runtime-smoke: {error}\n")


if __name__ == "__main__":
    main()
