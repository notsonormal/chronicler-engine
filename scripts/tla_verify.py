#!/usr/bin/env python3
"""TLA+ model checking and trace verification. Stops at the first failure.

    scripts/tla_verify.py                  fast model check (~2 min), then the TLC tests
    scripts/tla_verify.py <model>          fast check for models/<model> only (skips TLC tests)
    scripts/tla_verify.py --full           all 11 exhaustive configurations, then the TLC tests
    scripts/tla_verify.py --full <model>   exhaustive configurations for models/<model> only (skips TLC tests)

Env: `TLC_HEAP` (default `-Xmx512m`), `TLC_WORKERS` (default `auto`). Logs stay under `tmp/tlc/`.
Exit codes: 0 passed, 1 check/test failed, 2 invalid args or missing tool/input.
"""

import argparse
import os
import shutil
import subprocess
import sys
import time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from lib import ROOT, die, java_and_tlc, setup_env  # noqa: E402


def _check_model(
    model: str,
    tla_file: str,
    cfg_path: Path,
    only: str,
    java_bin: Path,
    jar: Path,
    tlc_heap: str,
    tlc_workers: str,
    tiered: bool,
) -> bool:
    if only and only != model:
        return True
    cfg_file = cfg_path.name
    is_fast = cfg_path.parent.name == "fast"
    run_tag = f"{model}-fast-{cfg_path.stem}" if is_fast else f"{model}-{cfg_path.stem}"
    rel_dir = Path("tmp") / "tlc" / f"check-{run_tag}"
    run_dir = ROOT / rel_dir
    model_dir = ROOT / "models" / model

    if not (model_dir / tla_file).is_file():
        die(f"models/{model}/{tla_file} not found")
    if not cfg_path.is_file():
        die(f"{cfg_path} not found")

    if run_dir.exists():
        shutil.rmtree(run_dir)
    run_dir.mkdir(parents=True, exist_ok=True)
    for path in model_dir.glob("*.tla"):
        shutil.copy2(path, run_dir / path.name)
    shutil.copy2(cfg_path, run_dir / cfg_file)

    start = time.monotonic()
    cmd = [str(java_bin), tlc_heap, "-XX:+UseParallelGC"]
    if tiered:
        # Short fast-mode checks finish sooner without C2 JIT; longer runs keep full JIT.
        cmd.append("-XX:TieredStopAtLevel=1")
    cmd.extend([
        f"-Djava.io.tmpdir={run_dir}",
        "-cp",
        str(jar),
        "tlc2.TLC",
        "-deadlock",
        "-workers",
        tlc_workers,
        "-metadir",
        "states",
        "-config",
        cfg_file,
        tla_file,
    ])
    tlc_out_path = run_dir / "tlc.out"
    with tlc_out_path.open("w", encoding="utf-8") as out_file:
        proc = subprocess.run(cmd, cwd=run_dir, stdout=out_file, stderr=subprocess.STDOUT, check=False)
    states_dir = run_dir / "states"
    if states_dir.exists():
        shutil.rmtree(states_dir)
    elapsed = int(time.monotonic() - start)

    label = f"{model}/fast/{cfg_file}" if is_fast else f"{model}/{cfg_file}"
    if proc.returncode != 0:
        tail = tlc_out_path.read_text(encoding="utf-8", errors="replace").splitlines()[-20:]
        if tail:
            print("\n".join(tail), file=sys.stderr)
        print(
            f"FAIL: model {label} exited with {proc.returncode} after {elapsed} s (see {rel_dir / 'tlc.out'})",
            file=sys.stderr,
        )
        return False
    print(f"  ok: {label} ({elapsed} s)", flush=True)
    return True


def _collect_configs(full: bool) -> list[tuple[str, str, Path]]:
    configs: list[tuple[str, str, Path]] = [
        ("game_life", "GameLife.tla", ROOT / "models" / "game_life" / "GameLife.cfg"),
        ("screen", "ScreenSync.tla", ROOT / "models" / "screen" / "ScreenSync.cfg"),
    ]
    if full:
        for cfg in sorted((ROOT / "models" / "d1").glob("*.cfg")):
            if cfg.name != "Trace.cfg":
                configs.append(("d1", "JobBusy.tla", cfg))
        if len(configs) != 11:
            die(f"expected 11 exhaustive model configurations, found {len(configs)}")
    else:
        fast_cfgs = sorted((ROOT / "models" / "d1" / "fast").glob("*.cfg"))
        if not fast_cfgs:
            die("no fast configurations found under models/d1/fast")
        for cfg in fast_cfgs:
            configs.append(("d1", "JobBusy.tla", cfg))
    return configs


def _step_models(only: str, full: bool, java_bin: Path, jar: Path, tlc_heap: str, tlc_workers: str) -> bool:
    start = time.monotonic()
    configs = _collect_configs(full)
    mode = "exhaustive" if full else "fast"
    scope = only or f"all {len(configs)} {mode} configurations"
    print(f"==> Step 1: model-check {scope}", flush=True)

    for model, tla_file, cfg_path in configs:
        tiered = (not full) and (model != "screen")
        if not _check_model(model, tla_file, cfg_path, only, java_bin, jar, tlc_heap, tlc_workers, tiered):
            return False

    print(f"<== Step 1: {int(time.monotonic() - start)} s", flush=True)
    return True


def _step_tlc_tests() -> bool:
    start = time.monotonic()
    print("==> Step 2: TLC tests", flush=True)
    proc = subprocess.run(
        ["go", "run", "scripts/gated_tests.go", "tlc"],
        cwd=ROOT,
        capture_output=True,
        text=True,
        check=False,
    )
    lines = [line for line in proc.stdout.splitlines() if line]
    if proc.returncode != 0 or len(lines) < 2:
        if proc.stderr:
            print(proc.stderr, file=sys.stderr, end="")
        print("FAIL: scripts/gated_tests.go tlc failed", file=sys.stderr)
        return False

    gated_run, gated_packages = lines[0], lines[1:]
    env = {**os.environ, "CHRONICLER_TLC": "1"}
    test_proc = subprocess.run(
        ["go", "test", "-count=1", "-p", "1", "-run", gated_run, *gated_packages],
        cwd=ROOT,
        env=env,
        check=False,
    )
    if test_proc.returncode != 0:
        print(f"FAIL: TLC tests failed after {int(time.monotonic() - start)} s", file=sys.stderr)
        return False

    print(f"<== Step 2: {int(time.monotonic() - start)} s", flush=True)
    return True


def _parse_args(argv: list[str]) -> tuple[bool, str]:
    parser = argparse.ArgumentParser(
        prog="scripts/tla_verify.py",
        description="TLA+ model checking (fast by default, --full for all 11 exhaustive configs) and trace tests.",
    )
    parser.add_argument("--full", action="store_true", help="Run all 11 exhaustive model configurations.")
    parser.add_argument(
        "model",
        nargs="?",
        choices=("game_life", "screen", "d1"),
        help="Check only one model (game_life, screen, or d1).",
    )
    args = parser.parse_args(argv)
    return args.full, args.model or ""


def main() -> int:
    setup_env()
    os.chdir(ROOT)
    full, only = _parse_args(sys.argv[1:])

    for tool in ("go", "python3", "mise"):
        if not shutil.which(tool):
            die(f"{tool} is missing: run 'mise install'")

    java_bin, jar = java_and_tlc()

    tlc_heap = os.environ.get("TLC_HEAP") or "-Xmx512m"
    tlc_workers = os.environ.get("TLC_WORKERS") or "auto"
    total_start = time.monotonic()

    if not _step_models(only, full, java_bin, jar, tlc_heap, tlc_workers):
        return 1
    if not only and not _step_tlc_tests():
        return 1
    print(f"tla_verify passed in {int(time.monotonic() - total_start)} s")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
