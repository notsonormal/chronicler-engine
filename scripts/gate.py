#!/usr/bin/env python3
"""Run the gate, stopping at the first failure.

    scripts/gate.py            check a change while you work: tools, public check, format, lint,
                               diagram check and the Go tests without the race detector
    scripts/gate.py --merge    the full gate: adds the race detector, rapid suites, trace
                               validation and all browser tests; records the passed tree
    scripts/gate.py --release  merge gate with fresh runs (-count=1, no reuse, forced traces,
                               Chromium only, Windows build)

The merge gate holds `gate_slot.SLOT` (`CHRONICLER_GATE_SLOT=0` disables it); the everyday gate
takes no slot. The Go race tests (except guardrails), rapid suites, trace validation, and
browser tests reuse cached passes unless `CHRONICLER_GATE_REUSE=0` (`CHRONICLER_FORCE_TRACES=1`
forces traces).
"""

import contextlib
import importlib.util
import os
import shutil
import signal
import subprocess
import sys
import time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import gate_reuse  # noqa: E402
import gate_slot  # noqa: E402
import gate_tree_pass  # noqa: E402
import trim_go_cache  # noqa: E402
from lib import ROOT, die, setup_env  # noqa: E402

RACE_BUILD_FLAGS = ["-gcflags=all=-dwarf=false"]

_current_proc: subprocess.Popen | None = None


class _StepFailed(Exception):
    pass


class _GateInterrupted(BaseException):
    """Subclasses BaseException so `except Exception` cannot swallow signal unwinds."""

    def __init__(self, code: int):
        super().__init__(code)
        self.code = code


def _browser_runner():
    path = ROOT / "tests" / "browser" / "run.py"
    spec = importlib.util.spec_from_file_location("chronicler_browser_run", path)
    if spec is None or spec.loader is None:
        die(f"cannot load {path}")
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def _freeze(pid: int) -> list[int]:
    """Suspend pid before inspecting its children so none can fork unseen."""
    try:
        os.kill(pid, signal.SIGSTOP)
    except OSError:
        return []
    pids = [pid]
    for children_file in Path(f"/proc/{pid}/task").glob("*/children"):
        try:
            text = children_file.read_text()
        except OSError:
            continue
        for token in text.split():
            with contextlib.suppress(ValueError):
                pids.extend(_freeze(int(token)))
    return pids


def _is_alive(pid: int) -> bool:
    try:
        stat_text = Path(f"/proc/{pid}/stat").read_text()
    except OSError:
        return False
    rparen = stat_text.rfind(")")
    if rparen == -1:
        return False
    rest = stat_text[rparen + 2 :].split()
    return bool(rest) and rest[0] != "Z"


def _stop_tree(pid: int) -> None:
    pids = _freeze(pid)
    if not pids:
        return
    for p in pids:
        with contextlib.suppress(OSError):
            os.kill(p, signal.SIGTERM)
        with contextlib.suppress(OSError):
            os.kill(p, signal.SIGCONT)
    for _ in range(100):
        if not any(_is_alive(p) for p in pids):
            return
        time.sleep(0.1)
    kill_pids: list[int] = []
    for p in pids:
        kill_pids.extend(_freeze(p))
    for p in kill_pids:
        with contextlib.suppress(OSError):
            os.kill(p, signal.SIGKILL)


def _run_cmd(cmd: list[str], *, env: dict[str, str] | None = None, capture: bool = False) -> str:
    global _current_proc
    proc = subprocess.Popen(
        cmd,
        cwd=ROOT,
        env=env,
        stdout=subprocess.PIPE if capture else None,
        stderr=subprocess.PIPE if capture else None,
        text=capture,
        errors="surrogateescape" if capture else None,
    )
    _current_proc = proc
    try:
        stdout, stderr = proc.communicate()
    finally:
        _current_proc = None
        if proc.poll() is None:
            with contextlib.suppress(OSError, subprocess.SubprocessError):
                proc.wait(timeout=1)
    if proc.returncode != 0:
        if capture and stderr:
            print(stderr, file=sys.stderr, end="")
        raise _StepFailed
    return stdout or ""


def _step(name: str, fn) -> None:
    start = time.monotonic()
    print(f"==> {name}", flush=True)
    try:
        fn()
    except _StepFailed:
        print(f"<== {name} FAILED after {int(time.monotonic() - start)} s", file=sys.stderr, flush=True)
        raise
    except (OSError, subprocess.CalledProcessError) as error:
        print(str(error), file=sys.stderr)
        print(f"<== {name} FAILED after {int(time.monotonic() - start)} s", file=sys.stderr, flush=True)
        raise _StepFailed from error
    print(f"<== {name}: {int(time.monotonic() - start)} s", flush=True)


def _format_check() -> None:
    out = _run_cmd(
        ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "*.go"],
        capture=True,
    )
    go_files = [path for path in out.split("\0") if path and (ROOT / path).is_file()]
    if not go_files:
        return
    unformatted = _run_cmd(["gofmt", "-l", *go_files], capture=True).strip()
    if unformatted:
        print("gofmt: these files are not formatted (run gofmt -w):", file=sys.stderr)
        print(unformatted, file=sys.stderr)
        raise _StepFailed


def _lint_env() -> dict[str, str]:
    # With a cold cache, GOGC=400 cuts lint from 81 s to 47 s, and GOMEMLIMIT cuts its peak memory
    # from 2.9 GB to 1.2 GB. Other steps keep Go's defaults: GOGC=400 doubles the memory of the
    # race tests and saves them no time.
    return {"GOGC": "400", "GOMEMLIMIT": "1200MiB", **os.environ}


def _lint() -> None:
    _run_cmd(["golangci-lint", "run", "--allow-parallel-runners", "./..."], env=_lint_env())


def _guardrails_tests(test_flags: list[str]) -> None:
    _run_cmd(["go", "test", *test_flags, "-race", *RACE_BUILD_FLAGS, "./internal/guardrails"])


def _non_guardrails_packages() -> list[str]:
    out = _run_cmd(
        ["go", "list", "-f", "{{.ImportPath}}\t{{with .Module}}{{.Path}}{{end}}", "./..."],
        capture=True,
    )
    pkgs: list[str] = []
    for line in out.splitlines():
        if not line:
            continue
        pkg, _, mod = line.partition("\t")
        if mod and pkg == f"{mod}/internal/guardrails":
            continue
        pkgs.append(pkg)
    if not pkgs:
        raise _StepFailed
    return pkgs


def _race_tests(test_flags: list[str], jobs: str) -> None:
    pkgs = _non_guardrails_packages()
    _run_cmd(["go", "test", *test_flags, "-p", jobs, "-race", *RACE_BUILD_FLAGS, *pkgs])


def gated(kind: str) -> tuple[str, list[str]]:
    out = _run_cmd(["go", "run", "scripts/gated_tests.go", kind], capture=True)
    lines = [line for line in out.splitlines() if line]
    if len(lines) < 2:
        raise _StepFailed
    return lines[0], lines[1:]


def traces(test_flags: list[str]) -> None:
    gated_run, gated_packages = gated("tlc")
    _run_cmd(
        ["go", "test", *test_flags, "-count=1", "-p", "1", "-run", gated_run, *gated_packages],
        env={**os.environ, "CHRONICLER_TLC": "1"},
    )


def rapid_suites(test_flags: list[str]) -> None:
    # The full on-disk SQLite rapid suite takes 32 s under the race detector and 2 s without it
    # (measured), so that one test (guardrails.NoRaceTest) runs without -race.
    gated_run, gated_packages = gated("rapid")
    _run_cmd(
        ["go", "test", *test_flags, "-race", *RACE_BUILD_FLAGS, "-count=1", "-run", gated_run, *gated_packages],
        env={**os.environ, "CHRONICLER_FULL_RAPID": "1"},
    )
    gated_run, gated_packages = gated("rapid-norace")
    _run_cmd(
        ["go", "test", *test_flags, "-count=1", "-run", gated_run, *gated_packages],
        env={**os.environ, "CHRONICLER_FULL_RAPID": "1"},
    )


def _browser_types() -> None:
    _browser_runner().ensure_node_modules()
    _run_cmd(["npm", "--prefix", "tests/browser", "run", "--silent", "typecheck"])


def _ensure_hooks_path() -> None:
    try:
        current = subprocess.run(
            ["git", "config", "--get", "core.hooksPath"],
            cwd=ROOT,
            capture_output=True,
            text=True,
            check=False,
        )
        value = current.stdout.strip()
        if current.returncode == 0 and value:
            if value != "scripts/hooks":
                print(f"gate: core.hooksPath is already {value!r}; left unchanged", flush=True)
            return
        if current.returncode not in (0, 1):
            print(f"gate: could not read core.hooksPath: {current.stderr.strip()}", flush=True)
            return
        subprocess.run(["git", "config", "core.hooksPath", "scripts/hooks"], cwd=ROOT, check=True)
        print("gate: core.hooksPath set to scripts/hooks", flush=True)
    except Exception as error:
        print(f"gate: could not set core.hooksPath: {error}", flush=True)


def _quick_checks(merge: bool) -> None:
    for tool in ("go", "gofmt", "golangci-lint", "gitleaks", "java", "python3"):
        if not shutil.which(tool):
            die(f"{tool} is missing: run 'mise install'")
    if merge:
        missing = _browser_runner().missing_lightpanda()
        if missing:
            die(missing)
    _step("public check (tracked files)", lambda: _run_cmd([sys.executable, "scripts/public_check.py"]))
    _step("gofmt", _format_check)


def _steps(test_flags: list[str], merge: bool, release: bool) -> None:
    steps = []
    if merge:
        steps.append(("trim the Go build cache", trim_go_cache.main))
    steps.append(("golangci-lint", _lint))
    if release:
        steps.append(
            (
                "build for Windows",
                lambda: _run_cmd(
                    ["go", "build", "./..."],
                    env={**os.environ, "GOOS": "windows", "CGO_ENABLED": "0"},
                ),
            )
        )
    jobs = str(2 * (os.cpu_count() or 1))
    if merge:
        steps.append(("guardrails", lambda: _guardrails_tests(test_flags)))
        steps.append(
            (
                "go test -race",
                lambda: gate_reuse.run_with_reuse("race", ["go_test_race"], lambda: _race_tests(test_flags, jobs)),
            )
        )
        steps.append(
            (
                "rapid property suites",
                lambda: gate_reuse.run_with_reuse("rapid", ["rapid_suites"], lambda: rapid_suites(test_flags)),
            )
        )
    else:
        steps.append(("go test", lambda: _run_cmd(["go", "test", *test_flags, "-p", jobs, "./..."])))
    steps.append(("diagram staleness check", lambda: _run_cmd([sys.executable, "scripts/gen_diagrams.py", "--check"])))
    if merge:
        steps.append(
            (
                "trace validation",
                lambda: gate_reuse.run_with_reuse("traces", ["traces"], lambda: traces(test_flags)),
            )
        )
        steps.append(("browser test types", _browser_types))
        browser_cmd = ["python3", "tests/browser/run.py", "--forbid-only"]
        steps.append(
            (
                "browser tests",
                lambda: gate_reuse.run_with_reuse("browser", browser_cmd, lambda: _run_cmd(browser_cmd)),
            )
        )
    for name, fn in steps:
        _step(name, fn)


def main() -> int:
    setup_env()
    os.chdir(ROOT)

    usage = "usage: scripts/gate.py [--merge | --release]"
    if len(sys.argv) > 2:
        die(usage)
    merge = False
    release = False
    label = "merge gate"
    fresh: list[str] = []
    arg = sys.argv[1] if len(sys.argv) == 2 else ""
    if arg == "":
        pass
    elif arg == "--merge":
        merge = True
    elif arg == "--release":
        merge = True
        release = True
        label = "release gate"
        fresh = ["-count=1"]
        os.environ["CHRONICLER_GATE_REUSE"] = "0"
        os.environ["CHRONICLER_FORCE_TRACES"] = "1"
        os.environ["CHRONICLER_BROWSER"] = "chromium"
    else:
        die(usage)

    signal_map = {
        signal.SIGINT: ("INT", 130),
        signal.SIGTERM: ("TERM", 143),
        signal.SIGHUP: ("HUP", 129),
    }
    prev_handlers = {}

    def _on_signal(signum, _frame):
        for s in signal_map:
            signal.signal(s, signal.SIG_IGN)
        if _current_proc is not None:
            _stop_tree(_current_proc.pid)
        sig_name, exit_code = signal_map[signum]
        os.write(2, f"gate: stopped by SIG{sig_name}\n".encode())
        raise _GateInterrupted(exit_code)

    for s in signal_map:
        prev_handlers[s] = signal.signal(s, _on_signal)

    try:
        total_start = time.monotonic()
        run = None
        if merge:
            try:
                run = gate_tree_pass.GateRun(str(ROOT))
                note = run.starting_note()
                if note:
                    print(f"gate: {note}", flush=True)
            except Exception as error:
                print(f"gate: this run will record nothing: {error}", flush=True)
        _ensure_hooks_path()
        _quick_checks(merge)

        # go test's vet pass is off because golangci-lint already ran those analyzers.
        test_flags = ["-vet=off", *fresh]
        slot = gate_slot.SLOT.hold(label) if merge else contextlib.nullcontext()
        with slot:
            _steps(test_flags, merge, release)
        elapsed = int(time.monotonic() - total_start)
        print(f"gate passed in {elapsed} s", flush=True)
        if merge:
            if run is not None:
                try:
                    _, message = run.finish(elapsed)
                    print(f"gate: {message}", flush=True)
                except Exception as error:
                    print(f"gate: could not record the pass: {error}", flush=True)
        else:
            print(
                "left out the race detector, rapid property suites, trace validation and browser tests: "
                "scripts/gate.py --merge runs them",
                flush=True,
            )
        return 0
    except _StepFailed:
        return 1
    except _GateInterrupted as interrupted:
        return interrupted.code
    finally:
        for s, prev in prev_handlers.items():
            signal.signal(s, prev)


if __name__ == "__main__":
    raise SystemExit(main())
