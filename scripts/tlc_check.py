#!/usr/bin/env python3
"""Check a log of steps against a TLA+ model with TLC.

    scripts/tlc_check.py <model> <log.ndjson>

<model> is a folder of models/. It holds the model, `Trace.tla` and `Trace.cfg`. The log is
NDJSON, one step per line (`internal/testkit/tlc` writes it). TLC and the JDK come from
mise.toml. The work files and the TLC output go to tmp/tlc/.

Exit code: 0 the model allows the run in the log, 1 it does not, 2 the check could not run
(a tool is missing, the log is malformed, TLC failed).
"""

import os
import shutil
import subprocess
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import trace_to_tla  # noqa: E402
from lib import ROOT, die, mise_where, setup_env  # noqa: E402


def main() -> int:
    setup_env()
    if len(sys.argv) != 3:
        die("usage: scripts/tlc_check.py <model> <log.ndjson>")
    model = sys.argv[1]
    log_arg = sys.argv[2]
    log_path = Path(log_arg)
    model_dir = ROOT / "models" / model
    if not (model_dir / "Trace.tla").is_file():
        die(f"models/{model}/Trace.tla not found")
    if not log_path.is_file():
        die(f"{log_arg} not found")

    mise_where("java")
    jar = mise_where("http:tla2tools") / "tla2tools.jar"

    log_stem = log_path.name.removesuffix(".ndjson")
    run_dir = ROOT / "tmp" / "tlc" / f"{model}-{log_stem}"
    if run_dir.exists():
        shutil.rmtree(run_dir)
    run_dir.mkdir(parents=True, exist_ok=True)
    for tla_file in model_dir.glob("*.tla"):
        shutil.copy2(tla_file, run_dir / tla_file.name)
    shutil.copy2(model_dir / "Trace.cfg", run_dir / "Trace.cfg")

    try:
        trace_tla = trace_to_tla.module(str(log_path))
        (run_dir / "TraceLog.tla").write_text(trace_tla, encoding="utf-8")
    except (OSError, ValueError) as error:
        die(f"the log cannot be read: {error}")

    tlc_heap = os.environ.get("TLC_HEAP") or "-Xmx512m"
    # TieredStopAtLevel=1 compiles with the first compiler only: a check of a log ends too soon to
    # repay the second one (measured: 30 % less time and half the CPU, also for the longest logs).
    # TLC unpacks its standard modules into java.io.tmpdir and removes them at its end, so runs that
    # share that folder break each other.
    cmd = [
        "mise",
        "exec",
        "--",
        "java",
        tlc_heap,
        "-XX:+UseParallelGC",
        "-XX:TieredStopAtLevel=1",
        f"-Djava.io.tmpdir={run_dir}",
        "-cp",
        str(jar),
        "tlc2.TLC",
        "-deadlock",
        "-workers",
        "1",
        "-metadir",
        "states",
        "-config",
        "Trace.cfg",
        "Trace.tla",
    ]
    env = {**os.environ, "MISE_EXEC_AUTO_INSTALL": "0"}
    tlc_out_path = run_dir / "tlc.out"
    with tlc_out_path.open("w", encoding="utf-8") as out_file:
        proc = subprocess.run(cmd, cwd=run_dir, env=env, stdout=out_file, stderr=subprocess.STDOUT, check=False)
    shutil.rmtree(run_dir / "states", ignore_errors=True)

    tlc_out = tlc_out_path.read_text(encoding="utf-8", errors="replace")
    if proc.returncode == 0:
        # TLC reports no error when TraceInit refuses the first line: it then has no state to check.
        for line in tlc_out.splitlines():
            if line.startswith("Finished computing initial states: 0 distinct states generated"):
                print(f"trace refused: {log_arg} (model {model} does not allow its first line)")
                return 1
        print(f"trace accepted: {log_arg} (model {model})")
        return 0
    if proc.returncode == 13:
        print(f"trace refused: {log_arg} (model {model} does not allow this run)")
        return 1

    tail = tlc_out.splitlines()[-20:]
    if tail:
        print("\n".join(tail), file=sys.stderr)
    die(f"TLC exited with {proc.returncode} on {log_arg}: see {tlc_out_path}")


if __name__ == "__main__":
    raise SystemExit(main())
