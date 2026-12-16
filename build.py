"""Full build, validate, and test for Chronicler Engine.

``AGENTS.md`` says which step to run when; ``ENVIRONMENT.md`` explains the machine-wide slots,
the checkout lock, target seeding and the test runs outside the build slot. Each script under
``scripts/`` documents its own ``CHRONICLER_*`` switches.

Invocation modes:

- Full gate (default): ``python build.py`` removes the linked worktrees that are safe to lose,
  then runs fmt, validation, clippy, guardrails and the test tiers (cargo-nextest).
  The gate skips ``py-tests`` unless ``build.py`` or ``scripts/`` changed, and skips ``pi-tests``
  unless ``.pi/`` changed (both run if ``git`` fails). ``--no-browser`` skips the browser tier,
  ``--coverage`` adds the coverage report, and the other top-level flags are gate-only too.
- Step mode: ``python build.py <step>`` runs one registry step (e.g. ``clippy``, ``fmt``,
  ``test-pattern <pattern>``) with a minimal prelude. A gate-only flag next to a step is rejected.
- ``python build.py run [-- <server flags>]`` builds the dev-profile binary under the build slot,
  then replaces this process with it, so the server links in the ``build.py`` environment and a
  switch between a step and the server costs no recompile. The port is checked before the build
  and again just before the exec.
- ``python build.py mutants start|status|stop`` runs mutation testing detached, in its own
  worktree (``scripts/mutation.py``). It is never a gate step, and it writes no build log.
- ``--cleanup`` deletes this checkout's cargo target dir and the machine-wide port-lock dir
  ``<tmp>/chronicler_test_ports``. Do not run it while another checkout is testing.

Test failure mode: a step run stops at the first failing test, and the full gate runs every
test, so one red gate names every failure. ``--fail-fast`` and ``--no-fail-fast`` override either
default, on either side of the step name; the last one wins. ``--coverage`` refuses
``--fail-fast``, because the coverage report needs every test.

Exit-code contract: a step run stops at its first failing step, and so does the full gate, except
for the test tiers, which record their failure and let the gate go on. The exit code is that of
the step that stopped the run, else 1 when a test tier failed, else 0. A report-only step warns
and never fails the run.

Output: stdout carries the step labels, ``$ cmd`` echoes, failure signals, the Step Timing
Summary and a ``Full build log:`` line naming ``logs/build_*.log``. Each completed run appends one
line to ``logs/build_history.txt`` (``scripts/build_history.py``); each test tier's epilogue line
compares its test count with that tier's newest record. A ``WARNING verify-<skill>: ...`` line
flags a verify skill whose TLA+ model may be stale (``scripts/verify_coverage.py``); it never
fails the build.

Prerequisites: Rust 1.85 or later and ``cargo-nextest``. The ``vale`` step needs Vale on
``PATH``. It installs outside the repo, so a rebuilt container drops it. Install it with::

    curl -sSL https://github.com/vale-cli/vale/releases/download/v3.25.1/vale_3.25.1_Linux_64-bit.tar.gz \
        | tar -xz -C ~/.local/bin vale

The ``pi-tests`` step needs Node 22 or later, which strips the TypeScript types of the
extension tests.
"""

from __future__ import annotations

import argparse
import contextlib
import errno
import io
import os
import re
import shlex
import shutil
import socket
import subprocess
import sys
import tempfile
import time
from collections import defaultdict
from dataclasses import dataclass, field
from pathlib import Path
from typing import Callable, NamedTuple

sys.path.insert(0, str(Path(__file__).resolve().parent / "scripts"))
import build_history  # noqa: E402
import build_report  # noqa: E402
import checkout_lock  # noqa: E402
import evidence  # noqa: E402
import live_use  # noqa: E402
import machine_slot  # noqa: E402
import nextest_reuse  # noqa: E402
import target_dir  # noqa: E402
import target_seed  # noqa: E402
import tmp_cleanup  # noqa: E402
import verify_coverage  # noqa: E402

# The Windows console codec cannot print cargo's Unicode output.
if sys.platform == "win32":
    sys.stdout = io.TextIOWrapper(sys.stdout.buffer, encoding="utf-8", errors="replace")
    sys.stderr = io.TextIOWrapper(sys.stderr.buffer, encoding="utf-8", errors="replace")


class _LogState:
    fh = None


def _set_log_fh(fh):
    _LogState.fh = fh


def log_status(msg: str = "") -> None:
    if _LogState.fh is not None:
        _LogState.fh.write(msg + "\n")
        _LogState.fh.flush()


def both_print(msg: str = "") -> None:
    print(msg)
    sys.stdout.flush()  # a build run detached with its output redirected stays pollable
    log_status(msg)


_LOG_NOISE_RE = re.compile(
    r"^\s*(?:(?:Compiling|Checking|Downloading|Updating|Adding|Building|Running `rustc`)\s+\S+"
    r"|info: cargo-llvm-cov)"
)


def _log_output(text: str) -> None:
    kept = [line for line in text.splitlines() if not _LOG_NOISE_RE.match(line)]
    if kept:
        log_status("\n".join(kept))


class StepCounter:
    def __init__(self, total: int):
        self.current = 0
        self.total = total

    def next(self, label: str):
        self.current += 1
        both_print(f"[{self.current}/{self.total}] {label}")


def check_rust_version():
    result = subprocess.run(
        ["rustc", "--version"],
        capture_output=True,
        text=True,
    )
    if result.returncode != 0:
        both_print("ERROR: Could not determine Rust version.")
        sys.exit(1)
    match = re.search(r"rustc (\d+)\.(\d+)", result.stdout)
    if not match:
        both_print("ERROR: Could not parse Rust version.")
        sys.exit(1)
    major, minor = int(match.group(1)), int(match.group(2))
    if major < 1 or (major == 1 and minor < 85):
        both_print(f"ERROR: Rust {major}.{minor} found, but >= 1.85 is required.")
        sys.exit(1)
    log_status(f"Rust version: {major}.{minor} (OK)")


def require_nextest():
    result = subprocess.run(
        ["cargo", "nextest", "--version"],
        capture_output=True,
        text=True,
    )
    if result.returncode != 0:
        both_print(
            "ERROR: The nextest library is required. Install it with: cargo install cargo-nextest --locked"
        )
        sys.exit(1)


_BROWSER_TEST_BINARY = "browser"
_BROWSER_FILTER = f"binary({_BROWSER_TEST_BINARY})"
_NON_BROWSER_FILTER = f"not binary({_BROWSER_TEST_BINARY})"

TIER_TEST_TARGETS: dict[str, tuple[str, ...]] = {
    "guardrails": ("architecture", "guardrails"),
    "integration": ("http", "storage", "bootstrap"),
    "browser": (_BROWSER_TEST_BINARY,),
    "llm": ("llm",),
}


def _test_flags(targets: tuple[str, ...]) -> str:
    return " ".join(f"--test {name}" for name in targets)


_NEXTEST_RUN = "cargo nextest run"
_FAIL_FAST = "--fail-fast"
_NO_FAIL_FAST = "--no-fail-fast"
_LLM_ARGS = " --profile llm --run-ignored all"
_INTEGRATION_CMD = f"{_NEXTEST_RUN} --lib {_test_flags(TIER_TEST_TARGETS['integration'])}"
_BROWSER_CMD = f"{_NEXTEST_RUN} {_test_flags(TIER_TEST_TARGETS['browser'])}"


def _coverage_cmd(filter_expr: str) -> str:
    """``--no-report`` defers the merge so both tier halves share one coverage report."""
    return f"cargo llvm-cov nextest --no-report --no-fail-fast -E '{filter_expr}'"


OUTPUT_PLAIN = "plain"
OUTPUT_RUSTFMT = "rustfmt"
OUTPUT_RUSTFMT_CHECK = "rustfmt-check"
# A Vale warning can print after the error that failed the step, so the last lines are not the cause.
OUTPUT_VALE = "vale"
OUTPUT_UNITTEST = "unittest"


class StepSpec(NamedTuple):
    name: str
    label: str
    cmd: str
    needs_nextest: bool = False
    pattern_arg: bool = False
    names_arg: bool = False
    help: str = ""
    tier: str | None = None
    output: str = "plain"


LIB_TEST_TARGET = "lib"
_PY_TESTS_DISCOVER_CMD = "python -m unittest discover scripts/tests -v"
_PY_TESTS_NAMED_CMD = "python -m unittest -v"


def _fail_flag(args) -> str:
    explicit = getattr(args, "fail_fast", None)
    if explicit is not None:
        return _FAIL_FAST if explicit else _NO_FAIL_FAST
    return _FAIL_FAST if getattr(args, "command", None) else _NO_FAIL_FAST


def _with_fail_flag(cmd: str, args) -> str:
    if not cmd.startswith(_NEXTEST_RUN):
        return cmd
    return f"{cmd} {_fail_flag(args)}"


REGISTRY: dict[str, StepSpec] = {
    spec.name: spec
    for spec in [
        StepSpec(
            "worktrees-link",
            "Linking the worktrees folder...",
            "python scripts/worktrees.py",
            help=(
                "Make the main checkout's `worktrees` link point at the folder of the linked"
                " worktrees beside it; a linked worktree gets no link."
            ),
        ),
        StepSpec(
            "remove-worktrees",
            "Removing safe worktrees and pruning stale target dirs...",
            "python scripts/remove_worktrees.py --apply --prune-targets",
            help=(
                "Remove linked worktrees that are clean, pushed, and have no live process"
                " inside; every other tree is refused with a reason. Also prunes the stale"
                " target dirs of the linked trees that survive, and prunes orphan target dirs"
                " whose checkouts are gone right away; the main worktree's target dir is"
                " never pruned."
            ),
        ),
        StepSpec(
            "fmt",
            "Formatting...",
            "cargo fmt",
            help="Format sources in place (same as the full gate's fmt step).",
            output=OUTPUT_RUSTFMT,
        ),
        StepSpec(
            "validate-data",
            "Validating JSON data...",
            "python scripts/validate_data.py",
            help="Validate JSON data files against schemas.",
        ),
        StepSpec(
            "check",
            "Checking compilation...",
            "cargo check --all-targets --all-features",
            help="Fast compile check across all targets; no lint (lighter than clippy).",
        ),
        StepSpec(
            "clippy",
            "Running clippy...",
            "cargo clippy --all-targets --all-features -- -D warnings",
            help=(
                "Check formatting (cargo fmt --check), lint prose with Vale, run the test file"
                " rules, lint Rust sources (warnings are errors), then run the architecture"
                " and guardrails test binaries."
            ),
        ),
        StepSpec(
            "test-structure",
            "Running test structure guardrail...",
            "python scripts/check_test_structure.py",
            help="Enforce the file rules of the Rust tests in src/ and tests/.",
        ),
        StepSpec(
            "spec-coverage",
            "Running spec-coverage guardrail...",
            "python scripts/validate_feature_spec.py",
            help="Enforce spec-scenario coverage and SCENARIO-tag rules.",
        ),
        StepSpec(
            "docstrings",
            "Running Python docstring guardrail...",
            "python scripts/check_python_docstrings.py",
            help="Check Python scripts for missing module docstrings.",
        ),
        StepSpec(
            "py-tests",
            "Running Python tests...",
            _PY_TESTS_DISCOVER_CMD,
            names_arg=True,
            output=OUTPUT_UNITTEST,
            help=(
                "Run the Python unit tests under scripts/tests with unittest. Optional names"
                " select tests, each a dotted unittest name from the repo root, for example"
                " `scripts.tests.test_machine_slot` or"
                " `scripts.tests.test_machine_slot.SomeTests.test_one`. With no name, every test runs."
                " In the gate, skipped unless build.py or scripts/ changed (always runs directly)."
            ),
        ),
        StepSpec(
            "pi-tests",
            "Running pi extension tests...",
            "node --test '.pi/extensions/**/*.test.ts'",
            help=(
                "Run every test file under .pi/extensions with Node's test runner. Needs Node 22"
                " or later, for the TypeScript type stripping. In the gate, skipped unless .pi/"
                " changed (always runs directly)."
            ),
        ),
        StepSpec(
            "duplicates",
            "Checking for duplicate code...",
            "python scripts/healthcheck.py duplicates",
            help=(
                "List duplicate-code clones of the files changed vs main, production first, and"
                " fail on a new production clone (rule: guardrails.md, Duplicate-Code Gate;"
                " --all lists the whole repo, --ref <ref> sets the base)."
            ),
        ),
        StepSpec(
            "http-routes-check",
            "Checking http_routes.md freshness...",
            "python scripts/extract_http_routes.py --check",
            help="Fail when the generated http_routes.md is stale.",
        ),
        StepSpec(
            "http-routes",
            "Regenerating http_routes.md...",
            "python scripts/extract_http_routes.py",
            help="Regenerate http_routes.md from router.rs.",
        ),
        StepSpec(
            "validate-docs",
            "Validating markdown docs...",
            "python scripts/validate_docs.py",
            help="Validate markdown docs and DOC anchors under docs/.",
        ),
        StepSpec(
            "validate-work-records",
            "Validating work-record links...",
            "python scripts/validate_work_records.py",
            help=(
                "Check the links and field rules of the live work records under work/, the Status of"
                " the closed maps, and the links and backticked work/ paths of the root docs, docs/"
                " and the skills."
            ),
        ),
        StepSpec(
            "vale",
            "Linting prose with Vale...",
            "python scripts/vale_lint.py --quiet",
            help=(
                "Lint docs/ and the root docs with Vale. The ASD-STE100 sentence-length,"
                " paragraph-length and semicolon rules fail the step. Needs vale on PATH."
            ),
            output=OUTPUT_VALE,
        ),
        StepSpec(
            "guardrails",
            "Running guardrail tests...",
            f"{_NEXTEST_RUN} {_test_flags(TIER_TEST_TARGETS['guardrails'])}",
            needs_nextest=True,
            tier="guardrails",
            help="Run the architecture and guardrails test binaries.",
        ),
        StepSpec(
            "integration",
            "Running integration tests...",
            _INTEGRATION_CMD,
            needs_nextest=True,
            tier="integration",
            help=(
                "Run the lib unit tests and the http, storage, and bootstrap test binaries."
            ),
        ),
        StepSpec(
            "browser",
            "Running browser tests...",
            _BROWSER_CMD,
            needs_nextest=True,
            tier="browser",
            help="Run only the browser (Playwright) test binary (about 4 minutes).",
        ),
        StepSpec(
            "test-pattern",
            "Running test-pattern step...",
            _NEXTEST_RUN,
            needs_nextest=True,
            pattern_arg=True,
            help=(
                "Run the tests whose name matches a pattern. With"
                " `--test-target <name>` only that test binary is built and run"
                f" (`--test <name>`, or `--test-target {LIB_TEST_TARGET}` for"
                " `--lib`); with no target, every test binary runs. `--repeat N` runs"
                " the tests N times with nextest --stress-count and stops at the first"
                " failure."
            ),
        ),
        StepSpec(
            "run",
            "Building dev server...",
            "cargo build --bin chronicler_engine",
            help=(
                "Build the dev server and replace this process with the binary."
                " Server flags go after `--`, e.g. `run -- --port 3099`."
            ),
        ),
    ]
}

def _add_fail_mode_flags(parser, default=None):
    parser.add_argument(
        "--fail-fast",
        dest="fail_fast",
        action="store_const",
        const=True,
        default=default,
        help=(
            "Stop the test tier at the first failing test (a step run does this"
            " by default; the full gate reports every failure)"
        ),
    )
    parser.add_argument(
        "--no-fail-fast",
        dest="fail_fast",
        action="store_const",
        const=False,
        default=default,
        help=(
            "Run every test and report every failure (the full gate does this"
            " by default; a step run stops at the first failure)"
        ),
    )


def parse_args(argv=None):
    parser = argparse.ArgumentParser(description="Chronicler Engine build script")
    gate = parser.add_argument_group("full-gate flags", "Rejected next to a step.")
    gate_only = [
        gate.add_argument(
            "--coverage",
            action="store_true",
            help="Run tests with coverage instrumentation (slower, useful for CI)",
        ),
        gate.add_argument(
            "--include-llm",
            action="store_true",
            dest="include_llm",
            help="Include slow LLM tests in the test suite",
        ),
        gate.add_argument(
            "--llm-only",
            action="store_true",
            dest="llm_only",
            help=(
                "Run only the slow LLM tests (skips formatting, clippy, guardrails, and other tests)"
            ),
        ),
        gate.add_argument(
            "--no-fmt",
            action="store_true",
            dest="no_fmt",
            help=(
                "Skip cargo fmt, and check the generated doc"
                " (http_routes.md) instead of regenerating it"
            ),
        ),
        gate.add_argument(
            "--no-browser",
            action="store_true",
            dest="no_browser",
            help=(
                "Run the full gate without the browser (Playwright) tier"
            ),
        ),
        gate.add_argument(
            "--cleanup",
            action="store_true",
            dest="cleanup",
            help="Delete this checkout's target dir and the machine-wide test port-lock dir. "
            "Do not run while another checkout is testing.",
        ),
        gate.add_argument(
            "--test-timings",
            action="store_true",
            dest="test_timings",
            help=(
                "Print a per-test timing report after the test step: the slowest tests"
                " sorted by wall-clock duration, plus per-binary totals."
                " Surfaces nextest's per-test durations without a separate command."
            ),
        ),
    ]
    _add_fail_mode_flags(parser)

    sub = parser.add_subparsers(dest="command", metavar="<step>")
    for spec in REGISTRY.values():
        step_parser = sub.add_parser(spec.name, help=spec.help)
        # SUPPRESS keeps the subparser from overwriting a flag typed before the step name.
        _add_fail_mode_flags(step_parser, default=argparse.SUPPRESS)
        if spec.pattern_arg:
            step_parser.add_argument(
                "pattern", help="Test-name pattern passed to cargo nextest"
            )
            step_parser.add_argument(
                "--test-target",
                dest="test_target",
                default=None,
                metavar="NAME",
                help=(
                    "Build and run only one test binary (`--test NAME`), or the"
                    f" lib unit tests (`{LIB_TEST_TARGET}`). Default: every test binary."
                ),
            )
            step_parser.add_argument(
                "--repeat",
                dest="repeat",
                type=int,
                default=None,
                metavar="N",
                help=(
                    "Run the matching tests N times with nextest --stress-count; stop at the"
                    " first failure or timeout and report how many runs passed."
                ),
            )
        if spec.names_arg:
            step_parser.add_argument(
                "test_names",
                nargs="*",
                metavar="NAME",
                help=(
                    "Run only these tests with unittest. Each is a dotted name from the"
                    " repo root: a module (scripts.tests.test_machine_slot), a class or a"
                    " test method. Default: every test."
                ),
            )
        if spec.name == "run":
            # REMAINDER keeps the leading `--`.
            step_parser.add_argument(
                "server_flags",
                nargs=argparse.REMAINDER,
                help="Flags forwarded verbatim to the server binary",
            )
        if spec.name == "duplicates":
            step_parser.add_argument(
                "--all",
                action="store_true",
                dest="duplicates_all",
                help="List the whole repo instead of only changed files (same gate)",
            )
            step_parser.add_argument(
                "--ref",
                dest="duplicates_ref",
                default=None,
                help="Base ref the changes are measured against (default: main)",
            )

    mutants_parser = sub.add_parser(
        "mutants",
        add_help=False,
        help=(
            "Mutation testing, never a gate: `mutants start [--all]` runs detached in its own"
            " worktree, `mutants status` lists the survivors, `mutants stop` ends the run"
            " (`mutants --help`)."
        ),
    )
    # Listed for --help only: main() hands `mutants ...` to scripts/mutation.py first.
    mutants_parser.add_argument("mutants_args", nargs=argparse.REMAINDER)

    args = parser.parse_args(argv)
    _reject_gate_flags_with_step(parser, args, gate_only)
    if getattr(args, "repeat", None) is not None and args.repeat < 1:
        parser.error("--repeat must be at least 1")
    if args.coverage and args.no_browser:
        parser.error(
            "--no-browser cannot be combined with --coverage: coverage needs the browser tier"
        )
    if args.coverage and getattr(args, "fail_fast", None):
        parser.error(
            "--fail-fast cannot be combined with --coverage: the coverage report"
            " needs the result of every test"
        )
    return args


def _reject_gate_flags_with_step(parser, args, gate_only: list[argparse.Action]):
    if args.command is None:
        return
    offenders = [action.option_strings[0] for action in gate_only if getattr(args, action.dest)]
    if offenders:
        parser.error(
            f"{', '.join(offenders)} only apply to the full gate and cannot be"
            f" combined with the '{args.command}' step"
        )


def _stamp_session_id():
    """mrn-context (.pi/extensions/mrn-context) reads this first line to show the log pointer only to the session that built it; unstamped logs stay visible to everyone."""
    session_id = os.environ.get("PI_SESSION_ID", "").strip()
    if session_id:
        log_status(f"Session-Id: {session_id}")


def _target_paths() -> tuple[Path, Path]:
    cargo_target_dir = target_dir.checkout_target_dir(Path.cwd())
    return cargo_target_dir, cargo_target_dir / "debug"


def _lld_linker_env(host=None, cache_dir=None) -> dict:
    if os.environ.get("CHRONICLER_NO_LLD") or not sys.platform.startswith("linux"):
        return {}
    if host is None:
        try:
            host = target_seed.rustc_host_triple()
        except RuntimeError:
            return {}
    var = "CARGO_TARGET_" + re.sub(r"[^A-Z0-9]", "_", host.upper()) + "_LINKER"
    if os.environ.get(var):
        return {}
    cache = cache_dir or Path(os.environ.get("XDG_CACHE_HOME") or Path.home() / ".cache")
    source = Path(__file__).resolve().parent / "scripts" / "lld-linker.sh"
    installed = Path(cache) / "chronicler-engine" / "lld-linker.sh"
    try:
        installed.parent.mkdir(parents=True, exist_ok=True)
        if not installed.exists() or installed.read_bytes() != source.read_bytes():
            staging = installed.with_name(f"lld-linker.sh.{os.getpid()}")
            shutil.copyfile(source, staging)
            staging.chmod(0o755)
            os.replace(staging, installed)
    except OSError:
        return {}
    return {var: str(installed)}


def _cargo_env_for() -> dict:
    # `leak` prints FAIL/RETRY/SLOW/LEAK lines but no PASS flood, so a leaking test is named, not only counted.
    cargo_target_dir = target_dir.prepare_target_dir(Path.cwd())
    return {
        "NEXTEST_STATUS_LEVEL": "leak",
        "CARGO_TARGET_DIR": str(cargo_target_dir),
        **_lld_linker_env(),
    }


def _warn_if_target_locked(cargo_target_dir: Path):
    if not is_target_locked(cargo_target_dir):
        return
    both_print(
        f"WARNING: Target directory {cargo_target_dir} appears to be "
        "locked by another cargo process."
    )
    both_print("         Another build of this checkout is running; this one waits for it.")
    both_print("         A build that must not wait runs in its own worktree.")


def _step_command(
    spec: StepSpec,
    pattern: str | None = None,
    extra: list[str] | None = None,
    test_target: str | None = None,
    test_names: list[str] | None = None,
) -> str:
    if spec.names_arg and test_names:
        return " ".join([_PY_TESTS_NAMED_CMD, *(shlex.quote(name) for name in test_names)])
    if spec.pattern_arg:
        target_flags = _test_target_flags(test_target)
        cmd = f"{spec.cmd}{target_flags} {shlex.quote(pattern)}"
    else:
        cmd = spec.cmd
    if extra:
        cmd = " ".join([cmd, *(shlex.quote(arg) for arg in extra)])
    return cmd


def _test_target_flags(test_target: str | None) -> str:
    if not test_target:
        return ""
    if test_target == LIB_TEST_TARGET:
        return " --lib"
    return f" --test {shlex.quote(test_target)}"


def clean_old_logs(log_dir: Path, max_age_days: int = 3):
    if not log_dir.exists():
        return
    now = time.time()
    max_age_sec = max_age_days * 86400
    removed = []
    for f in log_dir.iterdir():
        if (
            f.is_file()
            and f.name.startswith("build_")
            and f.suffix == ".log"
            and (now - f.stat().st_mtime) > max_age_sec
        ):
            f.unlink()
            removed.append(f.name)
    if removed:
        log_status(f"  Removed old build logs (> {max_age_days} days): {', '.join(removed)}")


def clean_tmp_dirs(tmp_dirs: list[Path], max_age_days: int = 30):
    live = live_use.LiveUse.read()
    if live is None:
        log_status("  Skipped the tmp cleanup: cannot inspect processes (no /proc)")
        return
    for tmp_dir in tmp_dirs:
        result = tmp_cleanup.clean_tmp(tmp_dir, max_age_days, time.time(), live)
        if result.removed:
            names = ", ".join(str(p) for p in result.removed)
            log_status(f"  Removed stale entries (> {max_age_days} days) in {tmp_dir}: {names}")
        for path, reason in result.failed:
            log_status(f"  Warning: Could not remove {path}: {reason}")


def is_target_locked(cargo_target_dir: Path) -> bool:
    """A target seed in progress holds the lock shared, so only an exclusive holder reads as a cargo build."""
    for profile in ["debug", "release"]:
        handle = target_seed.probe_shared_lock(cargo_target_dir / profile / ".cargo-lock")
        if handle is None:
            return True
        handle.close()
    return False



@dataclass
class StepResult:
    label: str
    rc: int = 0
    elapsed: float = 0.0
    report_only: bool = False
    fatal: bool = False
    tier: str | None = None
    counts: build_report.Counts | None = None
    leaks: list[tuple[str, str]] = field(default_factory=list)
    failures: list[tuple[str, str]] = field(default_factory=list)
    compile_errors: list[str] = field(default_factory=list)
    tail: list[str] = field(default_factory=list)
    stress: build_report.StressRuns | None = None

    @property
    def failed(self) -> bool:
        return self.rc != 0 and not self.report_only


class Step(NamedTuple):
    """``browser_run_declared`` is only for unsplit runs (coverage) that cannot list tests after
    building; nextest steps detect browser tests from the built binary instead.
    """

    label: str
    cmd: str = ""
    action: Callable[[Ctx], int | None] | None = None
    tier: str | None = None
    profile: str = ""
    output: str = OUTPUT_PLAIN
    check: bool = True
    report_only: bool = False
    timings: bool = False
    before: str = ""
    after: str = ""
    browser_run_declared: bool = False
    carry_locks: bool = False


class _CarriedLocks:
    def __init__(self) -> None:
        self._lock_stack = contextlib.ExitStack()
        self._build_slot_stack: contextlib.ExitStack | None = None
        self.checkout_locked = False

    def acquire(self, label: str) -> None:
        if self.checkout_locked:
            return
        cargo_target_dir, _ = _target_paths()
        self._lock_stack.enter_context(
            checkout_lock.hold(checkout_lock.lock_path(cargo_target_dir), label, both_print)
        )
        self.checkout_locked = True
        build_stack = contextlib.ExitStack()
        build_stack.enter_context(machine_slot.hold(machine_slot.BUILD, label, both_print))
        self._lock_stack.callback(build_stack.close)
        self._build_slot_stack = build_stack

    def release_build_slot(self) -> None:
        if self._build_slot_stack is not None:
            self._build_slot_stack.close()
            self._build_slot_stack = None

    def release_all(self) -> None:
        self._lock_stack.close()
        self._build_slot_stack = None
        self.checkout_locked = False


@dataclass
class Ctx:
    args: argparse.Namespace
    env: dict
    results: list[StepResult]
    seeded: bool = False
    carried_locks: _CarriedLocks = field(default_factory=_CarriedLocks)


def _prelude(args, results, nextest: bool = True) -> Ctx:
    check_rust_version()
    if nextest:
        require_nextest()
    cargo_target_dir, _ = _target_paths()
    log_status(f"Target directory: {cargo_target_dir}")
    _warn_if_target_locked(cargo_target_dir)
    return Ctx(args, _cargo_env_for(), results)


def _seed_cold_target(ctx: Ctx) -> None:
    """Requires the build slot so the warm source dir is idle."""
    if ctx.seeded:
        return
    ctx.seeded = True
    cargo_target_dir, profile_dir = _target_paths()
    try:
        target_seed.seed_if_cold(Path.cwd(), cargo_target_dir.resolve(), profile_dir.name, both_print)
    except Exception as err:  # seeding is an optimisation and must never fail the build
        both_print(f"Target seeding skipped: {err}")


def _stamp_target(ctx: Ctx) -> None:
    _, profile_dir = _target_paths()
    try:
        target_seed.stamp(profile_dir.resolve(), target_seed.build_signature(Path.cwd()))
    except (OSError, subprocess.SubprocessError):
        pass


@contextlib.contextmanager
def _cargo_slot(cmd: str, label: str, ctx: Ctx):
    heavy = machine_slot.is_heavy(cmd)
    with machine_slot.maybe_hold_build(cmd, label, both_print):
        if heavy:
            _seed_cold_target(ctx)
        yield
        if heavy:
            _stamp_target(ctx)


# The flag goes right after the subcommand, so it lands before clippy's `--`.
_JSON_OUTPUT_FLAGS = (
    (re.compile(r"^cargo (?:check|clippy|build)\b"), " --message-format json"),
    (re.compile(r"^cargo (?:nextest list|llvm-cov nextest)\b"), " --cargo-message-format json"),
)


def _with_json_output(cmd: str) -> str | None:
    for pattern, flag in _JSON_OUTPUT_FLAGS:
        match = pattern.match(cmd)
        if match:
            return cmd[: match.end()] + flag + cmd[match.end() :]
    return None


COMPILE_NICE_ENV = "CHRONICLER_COMPILE_NICE"
DEFAULT_COMPILE_NICE = 10
MAX_COMPILE_NICE = 19
_COMPILE_CMD_PATTERNS = (
    re.compile(r"^cargo (?:check|clippy|build)\b"),
    re.compile(r"^cargo nextest list\b.*--list-type binaries-only\b"),
)


def _compile_nice_value() -> int:
    """Non-root `nice` rejects a negative value."""
    raw = os.environ.get(COMPILE_NICE_ENV, "").strip()
    if not raw:
        return DEFAULT_COMPILE_NICE
    try:
        value = int(raw)
    except ValueError:
        return DEFAULT_COMPILE_NICE
    if value < 0:
        return DEFAULT_COMPILE_NICE
    if value == 0:
        return 0
    return min(value, MAX_COMPILE_NICE)


def _with_compile_nice(cmd: str) -> str:
    if os.name != "posix" or shutil.which("nice") is None:
        return cmd
    if not any(pattern.match(cmd) for pattern in _COMPILE_CMD_PATTERNS):
        return cmd
    nice = _compile_nice_value()
    if nice <= 0:
        return cmd
    return f"nice -n {nice} {cmd}"


class _Run(NamedTuple):
    rc: int
    text: str
    errors: list[str]
    elapsed: float
    binaries_metadata: str | None


def _run_command(cmd: str, env: dict, note: str = "") -> _Run:
    structured = _with_json_output(cmd)
    effective_cmd = _with_compile_nice(structured or cmd)
    both_print(f"$ {effective_cmd}{note}")
    start = time.time()
    proc = subprocess.run(
        effective_cmd,
        shell=True,
        cwd=os.getcwd(),
        env={**os.environ, **env},
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE if structured else subprocess.STDOUT,
        text=True,
        encoding="utf-8",
        errors="replace",
    )
    elapsed = time.time() - start
    metadata = None
    if structured:
        metadata, cargo_stdout = nextest_reuse.split_list_output(proc.stdout)
        cargo = build_report.read_cargo_stream(cargo_stdout)
        text, errors = f"{cargo.text}\n{proc.stderr}", cargo.errors
    else:
        text, errors = proc.stdout, []
    _log_output(text)
    return _Run(proc.returncode, text, errors, elapsed, metadata)


# nextest writes its JUnit report into its store, which `.config/nextest.toml` puts in `logs/nextest`
# of the workspace root whatever CARGO_TARGET_DIR says. The checkout lock serializes the nextest
# steps of a checkout, so each deletes, runs and reads it alone.
_NEXTEST_DIR = Path("logs") / "nextest"


def _junit_path(profile: str) -> Path:
    return _NEXTEST_DIR / profile / "junit.xml"


def _binaries_metadata_path(profile: str) -> Path:
    return _NEXTEST_DIR / profile / "binaries-metadata.json"


def _reuses_build(step: Step) -> bool:
    """``cargo llvm-cov`` sets up the instrumented build and its run together, so the step is
    never split."""
    return bool(step.profile) and step.cmd.startswith(_NEXTEST_RUN)


def _timings_note(step: Step) -> str:
    return "  (with --test-timings)" if step.timings else ""


def _run_nextest(step: Step, ctx: Ctx) -> _Run:
    build_args, run_args = nextest_reuse.split_run_args(shlex.split(step.cmd)[3:])
    metadata_path = _binaries_metadata_path(step.profile)
    metadata_path.unlink(missing_ok=True)
    build_cmd = shlex.join(["cargo", *nextest_reuse.list_binaries_args(build_args)])
    with _cargo_slot(build_cmd, step.label, ctx):
        build = _run_command(build_cmd, ctx.env)
    ctx.carried_locks.release_build_slot()
    if build.rc != 0:
        return build
    if build.binaries_metadata is None:
        return build._replace(rc=1, text=f"{build.text}\nThe build printed no binaries metadata.")
    metadata_path.parent.mkdir(parents=True, exist_ok=True)
    metadata_path.write_text(build.binaries_metadata, encoding="utf-8")
    run_cmd = shlex.join(["cargo", *nextest_reuse.reuse_run_args(run_args, metadata_path)])
    # The build slot is free again here, so this run never holds both slots (see _run_whole).
    browser = _runs_browser_binary(build.binaries_metadata, metadata_path, run_args, ctx)
    with _browser_slot(browser, step.label) as held:
        log_status(f"{_test_run_line(browser, held)} {machine_slot.describe_status(machine_slot.BUILD)}")
        run = _run_command(run_cmd, ctx.env, _timings_note(step))
    return run._replace(text=f"{build.text}\n{run.text}", errors=build.errors, elapsed=build.elapsed + run.elapsed)


_BAD_JSON = (ValueError, KeyError, TypeError, AttributeError)


def _runs_browser_binary(metadata: str, metadata_path: Path, run_args: list[str], ctx: Ctx) -> bool:
    try:
        if _BROWSER_TEST_BINARY not in nextest_reuse.built_binary_names(metadata):
            return False
    except _BAD_JSON:
        pass
    cmd = ["cargo", *nextest_reuse.list_tests_args(run_args, metadata_path)]
    both_print(f"$ {shlex.join(cmd)}")
    proc = subprocess.run(
        cmd,
        cwd=os.getcwd(),
        env={**os.environ, **ctx.env},
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
    )
    if proc.returncode == 0:
        try:
            return _BROWSER_TEST_BINARY in nextest_reuse.binaries_with_selected_tests(proc.stdout)
        except _BAD_JSON:
            pass
    _log_output(proc.stderr)
    both_print("Could not list the tests of the run; it takes the browser slot, because the build may have made the browser binary.")
    return True


@contextlib.contextmanager
def _browser_slot(browser: bool, label: str):
    if not browser:
        yield False
        return
    with machine_slot.hold(machine_slot.BROWSER, label, both_print) as held:
        yield held
    if held:
        log_status(f"Browser slot released at {time.strftime('%H:%M:%S')}.")


def _test_run_line(browser: bool, held: bool) -> str:
    at = time.strftime("%H:%M:%S")
    if not browser:
        return f"Test run outside the build slot, at {at}."
    if held:
        return f"Test run in the browser slot, outside the build slot, at {at}."
    return f"Test run without the browser slot (disabled, or the wait ran out), outside the build slot, at {at}."


def _run_whole(step: Step, ctx: Ctx) -> _Run:
    # Lock order: checkout lock, then build slot, then browser slot. A nextest browser run takes the
    # checkout lock, takes and frees the build slot, and only then takes the browser slot. So no
    # holder of the browser slot ever waits for the build slot or a checkout lock, and a coverage
    # run that waits here for the browser slot while it holds the build slot waits for runs that
    # end without needing anything it holds. Every waiter ahead in the browser line holds no build
    # slot either, because this run holds it. With no cycle in the wait graph there is no deadlock.
    with _cargo_slot(step.cmd, step.label, ctx), _browser_slot(step.browser_run_declared, step.label):
        return _run_command(step.cmd, ctx.env, _timings_note(step))


@contextlib.contextmanager
def _checkout_lock(step: Step, ctx: Ctx):
    if ctx.carried_locks.checkout_locked or not machine_slot.is_heavy(step.cmd):
        yield
        return
    cargo_target_dir, _ = _target_paths()
    with checkout_lock.hold(checkout_lock.lock_path(cargo_target_dir), step.label, both_print):
        yield


_FORMAT_CHECK_CMD = "cargo fmt --check -- -l"
_FORMAT_CHECK_LABEL = "Checking formatting..."
_FMT_FILE_LIMIT = 10


def _unformatted_detail(text: str) -> list[str]:
    files = build_report.unformatted_files(text)
    detail = [f"unformatted: {name}" for name in files[:_FMT_FILE_LIMIT]]
    if len(files) > _FMT_FILE_LIMIT:
        detail.append(f"... {len(files) - _FMT_FILE_LIMIT} more files")
    return (detail or build_report.tail(text)) + ["fix: python build.py fmt"]


def _run_cmd_step(step: Step, ctx: Ctx, result: StepResult) -> None:
    junit = _junit_path(step.profile) if step.profile else None
    if junit is not None:
        junit.unlink(missing_ok=True)
    run = _run_nextest(step, ctx) if _reuses_build(step) else _run_whole(step, ctx)
    result.rc = run.rc
    result.elapsed = round(run.elapsed, 2)
    result.counts = build_report.parse_summary(run.text)
    result.stress = build_report.parse_stress_summary(run.text)
    result.leaks = build_report.find_leaks(run.text)
    result.compile_errors = run.errors
    report = None
    if junit is not None and (run.rc != 0 or step.timings):
        report = build_report.read_junit(junit)
        result.failures = report.failures if report is not None else []
    if step.timings:
        _print_timing_report(report)
    if step.output in (OUTPUT_RUSTFMT, OUTPUT_RUSTFMT_CHECK):
        run.errors.extend(build_report.text_errors(run.text))
        result.compile_errors = run.errors
    if step.output == OUTPUT_RUSTFMT_CHECK and run.rc != 0 and not run.errors:
        result.tail = _unformatted_detail(run.text)
    elif run.rc == 0 or run.errors:
        return
    elif step.output == OUTPUT_VALE:
        result.tail = build_report.vale_failure_lines(run.text) or build_report.tail(run.text)
    elif step.output == OUTPUT_UNITTEST:
        result.tail = build_report.unittest_failure_lines(run.text) + build_report.tail(run.text)
    elif (
        step.profile
        and not result.failures
        and (
            result.counts is None
            or (result.counts.failed == 0 and result.counts.timed_out == 0)
        )
    ):
        result.tail = build_report.nextest_error_lines(run.text) or (
            build_report.tail(run.text) if result.counts is None else []
        )
    elif result.counts is None:
        result.tail = build_report.tail(run.text)


def _run_step(step: Step, ctx: Ctx) -> StepResult:
    result = StepResult(step.label, report_only=step.report_only, tier=step.tier)
    with _checkout_lock(step, ctx):
        if step.action:
            start = time.time()
            result.rc = step.action(ctx) or 0
            result.elapsed = round(time.time() - start, 2)
        else:
            _run_cmd_step(step, ctx, result)
    if result.rc != 0 and step.report_only:
        both_print(
            f"    Warning: {step.label.rstrip('.')} did not complete (report-only step);"
            " the build continues."
        )
    elif result.rc != 0 and step.check:
        result.fatal = True
        both_print(f"FAILED with code {result.rc}")
    return result


def _run_plan(plan: list[Step], ctx: Ctx) -> bool:
    counter = StepCounter(len(plan))
    try:
        for step in plan:
            counter.next(step.label)
            if not (step.cmd or step.action):
                continue
            if step.before:
                both_print(step.before)
            if step.carry_locks:
                ctx.carried_locks.acquire(step.label)
            result = _run_step(step, ctx)
            ctx.results.append(result)
            if step.after:
                both_print(step.after)
            if result.fatal:
                return False
        return True
    finally:
        ctx.carried_locks.release_all()


def _print_timing_report(report: build_report.JunitReport | None) -> None:
    both_print("")
    both_print("--- Test Timing Report ---")
    if report is None or not report.times:
        both_print("  No per-test durations in the nextest JUnit report.")
    else:
        # nextest names a test "<binary_id> <test_path>".
        per_binary = defaultdict(float)
        for secs, name in report.times:
            per_binary[name.split(" ", 1)[0]] += secs
        both_print(f"  Slowest tests (of {len(report.times)} measured, top 30):")
        for secs, name in sorted(report.times, reverse=True)[:30]:
            both_print(f"    {secs:>8.3f}s  {name}")
        both_print("")
        both_print("  Per-binary totals:")
        for binary, total in sorted(per_binary.items(), key=lambda kv: kv[1], reverse=True):
            both_print(f"    {total:>8.2f}s  {binary}")
        both_print(f"    {'':>8}   Sum of measured: {sum(t[0] for t in report.times):.2f}s")
    if report is not None and report.browser_checks:
        both_print("")
        both_print(f"  Slowest browser checks (of {len(report.browser_checks)}, top 30):")
        for secs, runner, name, status in sorted(report.browser_checks, reverse=True)[:30]:
            both_print(f"    {secs:>8.3f}s  [{status}]  {name}  ({runner.rsplit('::', 1)[-1]})")
    both_print("---")


def _spec_step(name: str, args, *, report_only: bool = False, cmd: str | None = None) -> Step:
    spec = REGISTRY[name]
    return Step(
        spec.label,
        _with_fail_flag(cmd or spec.cmd, args),
        tier=spec.tier,
        profile="default" if spec.needs_nextest else "",
        output=spec.output,
        check=not report_only,
        report_only=report_only,
    )


# The doc rewrites come first: the Python tests read the generated docs.
_GATE_CHECKS = (
    "http-routes-check",
    "validate-data",
    "clippy",
    "test-structure",
    "spec-coverage",
    "docstrings",
    "py-tests",
    "pi-tests",
    "validate-docs",
    "validate-work-records",
    "vale",
)

_GATE_DOC_REWRITERS = {
    "http-routes-check": "http-routes",
}


def _gate_step_name(name: str, args) -> str:
    if args.no_fmt:
        return name
    return _GATE_DOC_REWRITERS.get(name, name)


_PY_TEST_EXACT_PATHS = ("build.py",)
_PY_TEST_DIRS = ("scripts",)
_PI_TEST_DIRS = (".pi",)


def _git_output(repo_root: Path, *args: str) -> str | None:
    try:
        proc = subprocess.run(
            ["git", "-c", "core.quotePath=false", *args],
            cwd=repo_root,
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
        )
    except (OSError, subprocess.SubprocessError):
        return None
    return proc.stdout if proc.returncode == 0 else None


def _parse_porcelain_z(output: str) -> set[str] | None:
    paths: set[str] = set()
    tokens = output.split("\0")
    index = 0
    while index < len(tokens):
        entry = tokens[index]
        index += 1
        if not entry:
            continue
        if len(entry) < 4 or entry[2] != " ":
            return None
        status_xy = entry[:2]
        paths.add(entry[3:])
        if "R" in status_xy or "C" in status_xy:
            if index >= len(tokens) or not tokens[index]:
                return None
            paths.add(tokens[index])
            index += 1
    return paths


def _changed_files(repo_root: Path | None = None) -> set[str] | None:
    root = repo_root or Path.cwd()
    status_out = _git_output(root, "status", "--porcelain", "-z")
    if status_out is None:
        return None
    paths = _parse_porcelain_z(status_out)
    if paths is None:
        return None
    branch = _git_output(root, "rev-parse", "--abbrev-ref", "HEAD")
    if branch is None:
        return None
    if branch.strip() != "main":
        diff_out = _git_output(root, "diff", "--name-only", "--no-renames", "-z", "main...HEAD")
        if diff_out is None:
            return None
        paths.update(path for path in diff_out.split("\0") if path)
    return paths


def _any_path_matches(
    changed: set[str] | None, *, exact: tuple[str, ...] = (), dirs: tuple[str, ...] = ()
) -> bool:
    if changed is None:
        return True
    for raw in changed:
        path = raw.replace("\\", "/").rstrip("/")
        if path in exact or any(path == d or path.startswith(f"{d}/") for d in dirs):
            return True
    return False


def _gate_check_step(name: str, args, changed: set[str] | None) -> Step:
    step_name = _gate_step_name(name, args)
    if step_name == "py-tests" and not _any_path_matches(
        changed, exact=_PY_TEST_EXACT_PATHS, dirs=_PY_TEST_DIRS
    ):
        return Step(
            "Skipping Python tests (no build.py or scripts/ changes; run 'python build.py py-tests')"
        )
    if step_name == "pi-tests" and not _any_path_matches(changed, dirs=_PI_TEST_DIRS):
        return Step(
            "Skipping pi extension tests (no .pi/ changes; run 'python build.py pi-tests')"
        )
    return _spec_step(step_name, args)


_LLM_SKIPPED_NOTE = (
    "    NOTE: 2 LLM tests were skipped. Run 'python build.py --llm-only' to execute them."
)


def _test_tier_step(name: str, args) -> Step:
    """A tier with coverage or the LLM tests runs a different test set than the fixed tier, so it records no size."""
    suffix = " with coverage" if args.coverage else ""
    timings = " and timings" if args.test_timings else ""
    fields = dict(
        label=f"Running {name} tests{suffix}{timings}...", check=False, timings=args.test_timings
    )
    if args.coverage:
        browser = name == "browser"
        fields.update(tier=None, browser_run_declared=browser)
        cmd = _coverage_cmd(_BROWSER_FILTER if browser else _NON_BROWSER_FILTER)
    elif name == "integration" and args.include_llm:
        fields.update(tier=None, profile="llm")
        cmd = f"{_INTEGRATION_CMD} {_test_flags(TIER_TEST_TARGETS['llm'])}{_LLM_ARGS}"
    else:
        cmd = None
        if name == "integration":
            fields["after"] = _LLM_SKIPPED_NOTE
    return _spec_step(name, args, cmd=cmd)._replace(**fields)


def _plan(args) -> list[Step]:
    """The gate's ``fmt`` step rewrites files and the gate runs the guardrails itself, so only the
    narrow ``clippy`` step adds the format check, the Vale prose check, the test file rules and the
    guardrails. The full gate runs its guardrails step before the test tiers, so a guardrail failure
    fails the build at once."""
    if args.command:
        spec = REGISTRY[args.command]
        command = _step_command(
            spec,
            getattr(args, "pattern", None),
            _step_extra_args(spec, args),
            getattr(args, "test_target", None),
            getattr(args, "test_names", None),
        )
        step = _spec_step(spec.name, args, cmd=command)
        if spec.name != "clippy":
            return [step]
        return [
            Step(_FORMAT_CHECK_LABEL, _FORMAT_CHECK_CMD, output=OUTPUT_RUSTFMT_CHECK),
            _spec_step("vale", args),
            _spec_step("test-structure", args),
            step._replace(carry_locks=True),
            _spec_step("guardrails", args),
        ]
    plan = [
        _spec_step("worktrees-link", args, report_only=True),
        _spec_step("remove-worktrees", args, report_only=True),
    ]
    if not args.no_fmt:
        plan.append(_spec_step("fmt", args))
    changed = _changed_files()
    plan += [_gate_check_step(name, args, changed) for name in _GATE_CHECKS]
    plan += [_spec_step("duplicates", args), _spec_step("guardrails", args)]
    plan += [
        _test_tier_step(name, args)
        for name in ("integration", "browser")
        if not (name == "browser" and args.no_browser)
    ]
    if args.coverage:
        plan.append(
            Step(
                "Generating coverage report...",
                action=_generate_coverage_report,
                check=False,
                report_only=True,
            )
        )
    else:
        plan.append(Step("Skipping coverage report (use --coverage to enable)"))
    return plan


def _generate_coverage_report(ctx: Ctx) -> int:
    json_path = target_dir.coverage_report_path(Path.cwd())
    json_path.parent.mkdir(parents=True, exist_ok=True)
    ignore_regex = (
        r"src[\\/]main\.rs|bootstrap[\\/]logging\.rs"
        r"|llm[\\/]transport[\\/]utils[\\/]client\.rs|test_support[\\/].*\.rs"
    )
    report = _run_command(
        f'cargo llvm-cov report --json --output-path "{json_path}" --ignore-filename-regex "{ignore_regex}"',
        ctx.env,
    )
    if not json_path.exists():
        both_print("Warning: Could not generate coverage JSON.")
        return report.rc or 1
    summary = _run_command(f'python scripts/parse_coverage.py --json "{json_path}"', ctx.env)
    return report.rc or summary.rc


def run_gate(args, results):
    ctx = _prelude(args, results)
    if args.no_fmt:
        both_print("Skipping formatting; checking the generated doc (--no-fmt set).")
    if args.no_browser:
        both_print("Skipping the browser tier (--no-browser set).")
    if _run_plan(_plan(args), ctx):
        _gate_tail()


def run_step(args, results):
    plan = _plan(args)
    ctx = _prelude(args, results, nextest=any(step.profile for step in plan))
    _run_plan(plan, ctx)


def _gate_tail():
    project_root_tmp = Path(__file__).resolve().parent.parent / "tmp"
    engine_tmp = Path("tmp")
    clean_tmp_dirs([project_root_tmp, engine_tmp], max_age_days=30)
    evidence.clean_expired_evidence(lambda line: log_status(f"  {line}"))


def _step_extra_args(spec: StepSpec, args) -> list[str] | None:
    if spec.name == "test-pattern":
        repeat = getattr(args, "repeat", None)
        if repeat is not None:
            return ["--stress-count", str(repeat)]
        return None
    if spec.name == "duplicates":
        extra: list[str] = []
        if getattr(args, "duplicates_all", False):
            extra.append("--all")
        ref = getattr(args, "duplicates_ref", None)
        if ref:
            extra.extend(["--ref", ref])
        return extra
    return None


# Server bind defaults, mirrored from src/utils/cli.rs.
_DEFAULT_PORT = 3000
_DEFAULT_HOST = "0.0.0.0"


def _strip_passthrough(flags: list[str]) -> list[str]:
    if flags and flags[0] == "--":
        return flags[1:]
    return list(flags)


def _parse_bind_target(flags: list[str]) -> tuple[int, str] | None:
    """Non-serving modes and unparsed values return ``None`` so the server's clap parser gives the authoritative error."""
    if any(
        flag in ("--list-worlds", "--help", "-h", "--version", "-V")
        for flag in flags
    ):
        return None
    port, host = _DEFAULT_PORT, _DEFAULT_HOST
    for index, flag in enumerate(flags):
        value = None
        if flag in ("--port", "--host"):
            if index + 1 >= len(flags):
                return None
            value = flags[index + 1]
        elif flag.startswith("--port="):
            value = flag.split("=", 1)[1]
        elif flag.startswith("--host="):
            value = flag.split("=", 1)[1]
        if value is None:
            continue
        if flag.startswith("--port"):
            try:
                port = int(value)
            except ValueError:
                return None
            if not 0 <= port <= 65535:
                return None
        else:
            host = value
    return port, host


def _port_in_use(host: str, port: int) -> bool:
    """SO_REUSEADDR is set as tokio's Unix listener sets it, so the probe reports the conflict the real bind would.

    Other bind failures read as free: the server's own bind decides. mio omits SO_REUSEADDR on
    Windows, so a TIME_WAIT port reads free there.
    """
    family = socket.AF_INET6 if ":" in host else socket.AF_INET
    with socket.socket(family, socket.SOCK_STREAM) as probe:
        probe.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        try:
            probe.bind((host, port))
        except OSError as exc:
            return exc.errno == errno.EADDRINUSE
    return False


def _require_free_port(bind_target: tuple[int, str] | None) -> None:
    if bind_target is None:
        return
    port, host = bind_target
    if _port_in_use(host, port):
        both_print(f"ERROR: port {port} is in use.")
        both_print(
            f"       Stop the process using port {port}, or pass"
            " `-- --port <other>` to run on a different port."
        )
        sys.exit(1)



def _link_main_env(repo_root: Path) -> None:
    """A worktree outside the main checkout finds no ``.env``; the link gives the server the API keys a Connection does not store."""
    local = repo_root / ".env"
    if local.is_symlink() and not local.exists():
        local.unlink()
    elif os.path.lexists(local):
        return
    # git lists the main worktree first.
    main_root = target_seed.worktree_roots(repo_root)[0]
    if main_root.resolve() == repo_root.resolve():
        return
    source = main_root / ".env"
    if not source.is_file():
        log_status(f"No .env in the main checkout {main_root}: a Connection with no stored key fails.")
        return
    try:
        local.symlink_to(source)
    except OSError as exc:
        log_status(f"Could not link .env from the main checkout {main_root}: {exc}")
        return
    log_status(f"Linked .env from the main checkout {main_root}.")


def run_server(args, results):
    """Returns the argv to exec instead of exec'ing, because main() must first write the epilogue and history line."""
    server_flags = _strip_passthrough(getattr(args, "server_flags", []))
    ctx = _prelude(args, results, nextest=False)
    _require_free_port(_parse_bind_target(server_flags))
    _link_main_env(Path.cwd())
    spec = REGISTRY["run"]
    _run_plan([Step(spec.label, spec.cmd)], ctx)
    _, profile_dir = _target_paths()
    return [str(profile_dir / "chronicler_engine"), *server_flags]


def _exec_pending(exit_code: int, argv: list[str] | None) -> None:
    """Guards against another process binding the port while the build ran."""
    if exit_code != 0 or not argv:
        return
    _require_free_port(_parse_bind_target(argv[1:]))
    sys.stdout.flush()
    sys.stderr.flush()
    os.execv(argv[0], argv)


def run_cleanup(args):
    both_print("=== Cleanup Mode ===")

    lock_dir = Path(tempfile.gettempdir()) / "chronicler_test_ports"
    if lock_dir.exists():
        log_status(f"Cleaning stale port locks from {lock_dir}...")
        shutil.rmtree(lock_dir)

    cargo_target_dir, _ = _target_paths()
    if cargo_target_dir.exists():
        log_status(f"Removing build directory: {cargo_target_dir}")
        shutil.rmtree(cargo_target_dir)
    else:
        log_status(f"Build directory does not exist: {cargo_target_dir}")

    both_print("=== Cleanup Complete ===")


_LLM_BANNER = "\n".join(
    [
        "=" * 60,
        "NOTE: LLM tests contact the real OpenRouter API.",
        "      Each test takes 1-3 minutes. Total: ~3-9 minutes.",
        "      Do not interrupt. Set your tool timeout to >= 1200s.",
        "=" * 60,
    ]
)


def run_llm_only(args, results):
    ctx = _prelude(args, results)
    llm_cmd = (
        _with_fail_flag(f"{_NEXTEST_RUN}{_LLM_ARGS}", args)
        + f" {_test_flags(TIER_TEST_TARGETS['llm'])}"
    )
    _run_plan(
        [
            Step("Building...", "cargo build"),
            Step("Running LLM tests only...", llm_cmd, profile="llm", before=_LLM_BANNER),
            Step("Done"),
        ],
        ctx,
    )


_FAILURE_LIMIT = 20
_COMPILE_ERROR_LIMIT = 5


def _tier_sizes(results) -> dict[str, int]:
    return {r.tier: r.counts.size for r in results if r.tier and r.counts}


def _exit_code(results) -> int:
    fatal = next((r for r in results if r.fatal), None)
    if fatal is not None:
        return fatal.rc
    return 1 if any(r.failed for r in results) else 0


def _print_step_summary(results, log_path):
    if not results:
        return
    both_print("")
    both_print("--- Step Timing Summary ---")
    for r in results:
        status = "FAILED" if r.failed else "WARN" if r.rc != 0 else "OK"
        note = "  (report-only)" if r.report_only else ""
        both_print(f"  {r.elapsed:>6.2f}s  [{status}]  {r.label}{note}")
    both_print(f"  {'':>6}   Total: {sum(r.elapsed for r in results):.2f}s")
    failed = [r.label for r in results if r.failed]
    if failed:
        both_print(f"\n  Failed steps: {', '.join(failed)}")
    both_print(f"\n  Full log: {log_path}")
    both_print("---")


def _print_failures(results):
    failed = [r for r in results if r.failed]
    tests = [(r.label, name, message) for r in failed for name, message in r.failures]
    steps = [(r.label, r.tail) for r in failed if r.tail]
    if not tests and not steps:
        return
    both_print("")
    both_print("--- Failures ---")
    last_label = None
    for label, name, message in tests[:_FAILURE_LIMIT]:
        if label != last_label:
            both_print(f"  {label}")
            last_label = label
        both_print(f"    FAIL {name}")
        if message:
            both_print(f"      {message}")
    if len(tests) > _FAILURE_LIMIT:
        both_print(f"  ... {len(tests) - _FAILURE_LIMIT} more, see the log")
    for label, tail in steps:
        both_print(f"  {label}")
        for line in tail:
            both_print(f"    {line}")
    both_print("---")


def _epilogue_baselines(sizes: dict[str, int]) -> dict | None:
    if not sizes:
        return None
    try:
        return build_history.last_tier_sizes(build_history.HISTORY_FILE)
    except Exception:
        return None  # Best-effort: the plain nextest line still prints.


def _staleness_lines() -> list[str]:
    try:
        return verify_coverage.warning_lines(Path.cwd())
    except Exception as e:
        return [f"verify coverage check failed: {type(e).__name__}: {e}"]


def _print_epilogue(results, log_path, browser_skipped: bool) -> None:
    _print_step_summary(results, log_path)
    sizes = _tier_sizes(results)
    baselines = _epilogue_baselines(sizes)
    for r in results:
        if r.counts is None:
            continue
        line = f"{r.counts.line}  ({r.label})"
        if baselines is not None and r.tier in sizes:
            line += f"  {build_history.size_suffix(sizes[r.tier], baselines.get(r.tier))}"
        both_print(line)
    for r in results:
        if r.stress is not None:
            both_print(f"{r.stress.line}  ({r.label})")
    for r in results:
        for status, name in r.leaks:
            both_print(f"{status.lower()} test: {name}  ({r.label})")
    _print_failures(results)
    if browser_skipped:
        both_print('skipped: browser tier (run "python build.py browser")')
    errors = list(dict.fromkeys(e for r in results for e in r.compile_errors))
    if errors:
        both_print(f"compile errors (first {min(len(errors), _COMPILE_ERROR_LIMIT)} of {len(errors)}):")
        for line in errors[:_COMPILE_ERROR_LIMIT]:
            both_print(f"  {line}")
    for line in _staleness_lines():
        both_print(line)


def main(argv=None) -> tuple[int, list[str] | None]:
    raw_argv = sys.argv[1:] if argv is None else argv
    os.chdir(os.path.dirname(os.path.abspath(__file__)))
    if raw_argv[:1] == ["mutants"]:
        # Dispatched before the build parser, so `mutants --help` reaches the mutation parser.
        # Imported here: the mutation scripts need Linux (fcntl, /proc), every other step does not.
        import mutation

        return mutation.main(raw_argv[1:], linker_env=_lld_linker_env()), None
    args = parse_args(argv)

    run_start = time.time()
    history_args = " ".join(sys.argv[1:] if argv is None else argv).strip() or "(full gate)"

    # Taken at the start: an edit made during the run is not covered.
    tree = build_history.tree_identity(Path.cwd())

    log_dir = Path("logs")
    log_dir.mkdir(exist_ok=True)
    clean_old_logs(log_dir, max_age_days=3)
    log_path = log_dir / f"build_{time.strftime('%Y%m%d_%H%M%S')}_{os.getpid()}.log"
    log_fh = open(log_path, "w", encoding="utf-8")
    _set_log_fh(log_fh)
    _stamp_session_id()

    results: list[StepResult] = []
    exit_code = 0
    exec_argv = None
    browser_skipped = False
    try:
        both_print("=" * 60)
        both_print("=== Chronicler Engine Build ===")
        both_print(f"Full build log: {log_path}")
        both_print("=" * 60)

        if args.command == "run":
            exec_argv = run_server(args, results)
        elif args.command:
            run_step(args, results)
        elif args.cleanup:
            run_cleanup(args)
        elif args.llm_only:
            run_llm_only(args, results)
        else:
            browser_skipped = bool(args.no_browser)
            run_gate(args, results)
    except SystemExit as e:
        exit_code = int(e.code) if e.code is not None else 1
        raise
    finally:
        _print_epilogue(results, log_path, browser_skipped)

        both_print("=" * 60)
        both_print("=== Build Complete ===")
        both_print(f"Full build log: {log_path}")
        both_print("=" * 60)

        try:
            log_fh.flush()
            log_fh.close()
        except Exception:
            pass
        _set_log_fh(None)

        # Computed in finally so SystemExit paths record the real exit code in the journal.
        exit_code = exit_code or _exit_code(results)

        try:
            build_history.append(
                build_history.HISTORY_FILE,
                history_args,
                time.time() - run_start,
                exit_code,
                tree,
                build_history.tests_column(_tier_sizes(results)),
                next((r.label for r in results if r.failed), None),
            )
        except Exception:
            pass  # Best-effort bookkeeping; never fail a run over it.

    return exit_code, (exec_argv if exit_code == 0 else None)


if __name__ == "__main__":
    _code, _argv = main()
    _exec_pending(_code, _argv)
    sys.exit(_code)
