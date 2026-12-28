#!/usr/bin/env python3
"""Build self-contained Linux and Windows release bundles with a pinned harper-ls helper.

    scripts/release.py [--out <dir>] [--cache <dir>] [--target <linux|windows|all>]
"""

import hashlib
import os
import shutil
import subprocess
import sys
import tarfile
import urllib.error
import urllib.request
import zipfile
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from lib import ROOT, die, setup_env  # noqa: E402

HARPER_VERSION = "3.4.0"
HARPER_BASE_URL = f"https://github.com/Automattic/harper/releases/download/v{HARPER_VERSION}"

LINUX_ARCHIVE = "harper-ls-x86_64-unknown-linux-gnu.tar.gz"
LINUX_SHA256 = "d80ca6f932ee04e9bebf41b9089cad472a64978ed45d7e01283d872346e6ed70"

WINDOWS_ARCHIVE = "harper-ls-x86_64-pc-windows-msvc.zip"
WINDOWS_SHA256 = "07b1eed553827cc98483b7fc15da018ee76bd357b977ab04f3c07d9de820ede9"

USAGE = """\
usage: scripts/release.py [--out <dir>] [--cache <dir>] [--target <linux|windows|all>]

Options:
  --out <dir>      Output folder for platform bundles (default: tmp/release)
  --cache <dir>    Cache folder for downloaded archives (default: tmp/release-cache)
  --target <name>  Platform to build: linux, windows, or all (default: all)
  -h, --help       Show this help"""


def _parse_args(argv: list[str]) -> tuple[Path, Path, str]:
    out_dir = Path("tmp/release")
    cache_dir = Path("tmp/release-cache")
    target = "all"
    idx = 0
    while idx < len(argv):
        arg = argv[idx]
        if arg == "--out":
            if idx + 1 >= len(argv):
                die("--out requires a directory")
            out_dir = Path(argv[idx + 1])
            idx += 2
        elif arg == "--cache":
            if idx + 1 >= len(argv):
                die("--cache requires a directory")
            cache_dir = Path(argv[idx + 1])
            idx += 2
        elif arg == "--target":
            if idx + 1 >= len(argv):
                die("--target requires linux, windows, or all")
            target = argv[idx + 1]
            idx += 2
        elif arg in ("-h", "--help"):
            print(USAGE)
            raise SystemExit(0)
        else:
            die(f"unknown argument: {arg}")

    if target not in ("linux", "windows", "all"):
        die(f"invalid --target '{target}' (expected linux, windows, or all)")
    return out_dir, cache_dir, target


def _sha256_file(path: Path) -> str:
    with path.open("rb") as handle:
        return hashlib.file_digest(handle, "sha256").hexdigest()


def _fetch_and_verify(cache_dir: Path, archive_name: str, expected_sha256: str) -> Path:
    archive_path = cache_dir / archive_name
    part_path = Path(f"{archive_path}.part")

    if not archive_path.is_file():
        print(f"Downloading {archive_name} (v{HARPER_VERSION})...", flush=True)
        part_path.unlink(missing_ok=True)
        url = f"{HARPER_BASE_URL}/{archive_name}"
        try:
            with urllib.request.urlopen(url) as response, part_path.open("wb") as dst:
                shutil.copyfileobj(response, dst)
        except (OSError, urllib.error.URLError) as error:
            part_path.unlink(missing_ok=True)
            die(f"failed to download {url}: {error}")
        actual = _sha256_file(part_path)
        if actual != expected_sha256:
            part_path.unlink(missing_ok=True)
            die(f"SHA-256 mismatch for {part_path}: got {actual}, expected {expected_sha256}")
        part_path.replace(archive_path)
        return archive_path

    actual = _sha256_file(archive_path)
    if actual != expected_sha256:
        die(f"SHA-256 mismatch for {archive_path}: got {actual}, expected {expected_sha256}")
    return archive_path


def _unpack_tar_entry(archive_path: Path, entry: str, dest_dir: Path) -> Path:
    out_path = dest_dir / Path(entry).name
    with tarfile.open(archive_path, "r:gz") as tf:
        member = next((m for m in tf.getmembers() if m.name.removeprefix("./") == entry and m.isfile()), None)
        if member is None:
            die(f"{entry} not found in {archive_path}")
        src = tf.extractfile(member)
        if src is None:
            die(f"could not read {entry} from {archive_path}")
        with src, out_path.open("wb") as dst:
            shutil.copyfileobj(src, dst)
    out_path.chmod(0o755)
    return out_path


def _unpack_zip_entry(archive_path: Path, entry: str, dest_dir: Path) -> Path:
    out_path = dest_dir / Path(entry).name
    with zipfile.ZipFile(archive_path) as zf:
        try:
            info = zf.getinfo(entry)
        except KeyError:
            die(f"{entry} not found in {archive_path}")
        with zf.open(info) as src, out_path.open("wb") as dst:
            shutil.copyfileobj(src, dst)
    out_path.chmod(0o755)
    return out_path


def _copy_data(dest_dir: Path) -> None:
    data_dst = dest_dir / "data"
    if data_dst.exists():
        shutil.rmtree(data_dst)
    shutil.copytree(ROOT / "data", data_dst)


def _du_size(path: Path) -> str:
    proc = subprocess.run(["du", "-sh", str(path)], capture_output=True, text=True, check=True)
    return proc.stdout.split()[0]


def main() -> int:
    setup_env()
    os.chdir(ROOT)
    out_dir, cache_dir, target = _parse_args(sys.argv[1:])

    if not shutil.which("go"):
        die("go is missing")

    out_dir.mkdir(parents=True, exist_ok=True)
    cache_dir.mkdir(parents=True, exist_ok=True)

    built_platforms: list[str] = []

    if target in ("linux", "all"):
        archive = _fetch_and_verify(cache_dir, LINUX_ARCHIVE, LINUX_SHA256)
        linux_dir = out_dir / "linux-amd64"
        linux_dir.mkdir(parents=True, exist_ok=True)
        _unpack_tar_entry(archive, "harper-ls", linux_dir)
        subprocess.run(
            ["go", "build", "-trimpath", "-ldflags=-s -w", "-o", str(linux_dir / "chronicler"), "./cmd/chronicler"],
            cwd=ROOT,
            env={**os.environ, "GOOS": "linux", "GOARCH": "amd64", "CGO_ENABLED": "0"},
            check=True,
        )
        _copy_data(linux_dir)
        built_platforms.append("linux-amd64")

    if target in ("windows", "all"):
        archive = _fetch_and_verify(cache_dir, WINDOWS_ARCHIVE, WINDOWS_SHA256)
        windows_dir = out_dir / "windows-amd64"
        windows_dir.mkdir(parents=True, exist_ok=True)
        _unpack_zip_entry(archive, "harper-ls.exe", windows_dir)
        subprocess.run(
            ["go", "build", "-trimpath", "-ldflags=-s -w", "-o", str(windows_dir / "chronicler.exe"), "./cmd/chronicler"],
            cwd=ROOT,
            env={**os.environ, "GOOS": "windows", "GOARCH": "amd64", "CGO_ENABLED": "0"},
            check=True,
        )
        _copy_data(windows_dir)
        built_platforms.append("windows-amd64")

    print(f"==> Release bundles built (harper-ls v{HARPER_VERSION}):")
    for platform in built_platforms:
        pdir = out_dir / platform
        print(f"  {pdir} ({_du_size(pdir)})")
        for item in sorted(pdir.iterdir()):
            print(f"    {item.name:<18s} {_du_size(item)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
