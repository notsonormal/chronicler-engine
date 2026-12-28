import os
import shutil
import subprocess
import sys
from pathlib import Path
from typing import NoReturn

ROOT = Path(__file__).resolve().parent.parent


def _prepend_path(entries: list[str], folder: str) -> None:
    if folder in entries:
        entries.remove(folder)
    entries.insert(0, folder)


def setup_env() -> None:
    os.environ["ROOT"] = str(ROOT)
    trusted = os.environ.get("MISE_TRUSTED_CONFIG_PATHS", "")
    trusted_parts = [p for p in trusted.split(os.pathsep) if p]
    if str(ROOT) not in trusted_parts:
        trusted_parts.insert(0, str(ROOT))
    os.environ["MISE_TRUSTED_CONFIG_PATHS"] = os.pathsep.join(trusted_parts)

    path_entries = [p for p in os.environ.get("PATH", "").split(os.pathsep) if p]
    home = Path.home()
    for candidate in (home / ".local" / "go" / "bin", home / "go" / "bin", home / ".local" / "bin"):
        if candidate.is_dir():
            _prepend_path(path_entries, str(candidate))
    os.environ["PATH"] = os.pathsep.join(path_entries)

    mise = shutil.which("mise", path=os.environ["PATH"])
    if mise:
        proc = subprocess.run([mise, "bin-paths"], cwd=ROOT, capture_output=True, text=True, check=False)
        if proc.returncode == 0:
            for line in proc.stdout.splitlines():
                if line:
                    _prepend_path(path_entries, line)
            os.environ["PATH"] = os.pathsep.join(path_entries)

    goflags = os.environ.get("GOFLAGS", "")
    if not goflags:
        go_bin = shutil.which("go", path=os.environ["PATH"])
        if go_bin:
            proc = subprocess.run([go_bin, "env", "GOFLAGS"], cwd=ROOT, capture_output=True, text=True, check=False)
            if proc.returncode == 0:
                goflags = proc.stdout.strip()
    tokens = goflags.split()
    if "-trimpath" not in tokens:
        tokens.append("-trimpath")
    os.environ["GOFLAGS"] = " ".join(tokens)


def mise_where(tool: str, missing_msg: str = "TLC or the JDK is missing: run 'mise install'") -> Path:
    mise = shutil.which("mise")
    if not mise:
        die(missing_msg)
    proc = subprocess.run([mise, "where", tool], cwd=ROOT, capture_output=True, text=True, check=False)
    if proc.returncode != 0 or not proc.stdout.strip():
        die(missing_msg)
    return Path(proc.stdout.strip())


def java_and_tlc() -> tuple[Path, Path]:
    java_bin = mise_where("java") / "bin" / "java"
    if not java_bin.is_file():
        die(f"java not found at {java_bin}: run 'mise install'")
    tla_jar = mise_where("http:tla2tools") / "tla2tools.jar"
    if not tla_jar.is_file():
        die(f"tla2tools.jar not found at {tla_jar}")
    return java_bin, tla_jar


def die(msg: str) -> NoReturn:
    name = Path(sys.argv[0]).name or "script"
    print(f"{name}: {msg}", file=sys.stderr)
    raise SystemExit(2)
