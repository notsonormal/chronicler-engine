"""Mutation testing with cargo-mutants: ``python build.py mutants start|status|stop``.

It is never part of the full gate or of any other ``build.py`` step, and it never fails a build.
A run lists the surviving mutants for the author to fix with a test or to mark accepted.

Two forms:

- ``start`` (changed functions): every mutant of each function in ``src/`` that a line changed
  since ``HEAD`` touches: the caller's uncommitted and untracked changes. ``--base <ref>``
  counts from the merge-base with that ref instead, for committed work on a branch. A change that touches no production function gets no run.
- ``start --all`` (all production code): every mutant of a commit (``--commit``, default the
  caller's HEAD).

``start`` prepares the run and returns at once; the run goes on detached. ``status`` prints its
progress and, once it ends, the survivors minus the accepted ones. ``stop`` ends it cleanly. One
run at a time: ``start`` refuses while one is live.

The run works in the ``mutants`` worktree (``scripts/mutation_worktree.py``). The changed form
copies in the caller's uncommitted and untracked files under ``src/``, and the run record names
the commit and each copied file with its hash, so the record names the code. Every cargo build
and test call takes the machine-wide build slot (``scripts/build_slot.py``) through a ``cargo``
shim, so a run never overlaps another build. A slot wait counts against the mutant timeout, which
is why the timeout is long. The run records live outside the checkout
(``scripts/mutation_runs.py``). The standing exclusions and the accepted survivors are in
``.config/mutation.toml`` of the checkout this script lives in (``scripts/mutation_config.py``).

Run standalone, ``python scripts/mutation.py`` takes the checkout of the working directory as the
caller. Only ``build.py`` adds the lld linker variable, so set it yourself in that case.
"""

from __future__ import annotations

import argparse
import contextlib
import hashlib
import json
import os
import re
import shutil
import signal
import subprocess
import sys
import time
from dataclasses import dataclass
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import build_slot  # noqa: E402
import target_dir  # noqa: E402
import target_seed  # noqa: E402
from mutation_config import ConfigError, MutationConfig, Mutant, load_config, mutant_name_regex  # noqa: E402
from mutation_runs import (  # noqa: E402
    END_FILE,
    FORM_ALL,
    FORM_CHANGED,
    LOG_FILE,
    OUTCOMES,
    RunRecord,
    RunStore,
    end_state,
    read_json,
    render_status,
    results_root,
    run_state,
    write_json,
)
from mutation_worktree import (  # noqa: E402
    MutationError,
    checkout_root,
    git,
    live_run_dir,
    name_lock_holder,
    prepare_worktree,
    release_worktree,
    run_is_live,
    take_run_lock,
    worktree_path,
)

SCRIPT_CHECKOUT = Path(__file__).resolve().parents[1]
# HEAD, not main: a forgotten --base then gives "No run", not a run over a long branch.
DEFAULT_BASE = "HEAD"
TEST_TARGETS = ("--lib", "--test=storage", "--test=bootstrap", "--test=http", "--test=llm")
MUTANT_TIMEOUT_SECS = 1800
SLOT_WAIT_SECS = 7200
STOP_GRACE_SECS = 60

REAL_CARGO_ENV = "CHRONICLER_MUTANTS_REAL_CARGO"
CARGO_LOG_ENV = "CHRONICLER_MUTANTS_CARGO_LOG"
RUN_LABEL_ENV = "CHRONICLER_MUTANTS_RUN"
_UNSLOTTED_CARGO = {"metadata", "mutants", "locate-project", "--version", "-V", "version", "fmt"}
_STOP_SIGNALS = (signal.SIGTERM, signal.SIGINT, signal.SIGHUP)

# Uncommitted changes here reach the build or the tests, but the changed form copies only src/.
_BUILD_INPUTS_OUTSIDE_SRC = ("tests", "data", "assets", "Cargo.toml", "Cargo.lock", "build.rs")

CARGO_LOG_FILE = "cargo.log"
DIFF_FILE = "changes.diff"
COMMAND_FILE = "command.json"


def _lines(text: str) -> list[str]:
    return [line for line in text.splitlines() if line]


@dataclass(frozen=True)
class CallerChanges:
    """The caller's tree against its merge-base (``since_base``) and against its HEAD (the rest)."""

    head: str
    merge_base: str
    since_base: list[str]
    uncommitted: list[str]
    untracked: list[str]
    deleted: list[str]
    outside_src: list[str]


def read_caller_changes(caller: Path, base: str) -> CallerChanges:
    head = git(caller, "rev-parse", "HEAD").strip()
    merge_base = git(caller, "merge-base", base, "HEAD").strip()
    untracked = _lines(git(caller, "ls-files", "--others", "--exclude-standard"))
    untracked_src = [path for path in untracked if path.startswith("src/")]
    since_base = _lines(git(caller, "diff", "--name-only", "--no-renames", merge_base, "--", "src/"))
    vs_head = _lines(git(caller, "diff", "--name-only", "--no-renames", "HEAD"))
    deleted = _lines(git(caller, "diff", "--name-only", "--diff-filter=D", "HEAD", "--", "src/"))
    uncommitted = [p for p in vs_head if p.startswith("src/") and p not in deleted] + untracked_src
    outside = [p for p in vs_head + untracked if p.split("/", 1)[0] in _BUILD_INPUTS_OUTSIDE_SRC]
    return CallerChanges(
        head=head,
        merge_base=merge_base,
        since_base=sorted(set(since_base + untracked_src)),
        uncommitted=sorted(uncommitted),
        untracked=untracked_src,
        deleted=deleted,
        outside_src=outside,
    )


def production_files(paths: list[str], config: MutationConfig) -> list[str]:
    return [
        path
        for path in paths
        if path.startswith("src/") and path.endswith(".rs") and not config.excludes_file(path)
    ]


def changes_diff(caller: Path, merge_base: str, untracked_src: list[str]) -> str:
    """Untracked files appear as new files, because ``--in-diff`` reads this text."""
    parts = [git(caller, "diff", "--no-color", "--no-renames", merge_base, "--", "src/")]
    for path in untracked_src:
        parts.append(git(caller, "diff", "--no-color", "--no-index", "--", "/dev/null", path, ok_codes=(0, 1)))
    return "".join(parts)


def _sha256(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def copy_caller_changes(caller: Path, worktree: Path, changes: CallerChanges, record: RunRecord) -> None:
    """Bring the caller's uncommitted ``src/`` files into the worktree, and record each one."""
    record.base = changes.merge_base
    for path in changes.uncommitted:
        shutil.copy2(caller / path, worktree / path)
        record.copied[path] = _sha256(worktree / path)
    for path in changes.deleted:
        (worktree / path).unlink(missing_ok=True)
    record.deleted = list(changes.deleted)


def file_args(globs: list[str]) -> list[str]:
    return [arg for glob in globs for arg in ("--file", glob)]


def function_args(functions: list[str]) -> list[str]:
    """One ``--re`` per function, which keeps its mutants in every selected file."""
    return [arg for name in functions for arg in ("--re", mutant_name_regex(re.escape(name)))]


def changed_function_args(touched: list[Mutant]) -> list[str]:
    """The selection of every mutant of each function that a mutant in ``touched`` lies in.

    ``touched`` is what ``--in-diff`` lists, which keeps a mutant only when its own span touches a
    changed line. This widens it to the whole function: one anchored ``--re`` per function and
    file. A mutant outside any function is kept by its exact name.
    """
    patterns = set()
    for mutant in touched:
        if mutant.function:
            patterns.add(mutant_name_regex(re.escape(mutant.function), re.escape(mutant.file)))
        else:
            patterns.add(f"^{re.escape(mutant.name)}$")
    files = sorted({mutant.file for mutant in touched})
    return file_args(files) + [arg for pattern in sorted(patterns) for arg in ("--re", pattern)]


def cargo_mutants_command(config: MutationConfig, selection: list[str], output: Path | None) -> list[str]:
    """``selection`` holds the cargo-mutants flags that pick the mutants; ``output=None`` lists them."""
    cmd = [shutil.which("cargo-mutants") or "cargo-mutants", "mutants", "--no-config"]
    cmd += config.cargo_mutants_args() + selection
    if output is None:
        return cmd + ["--list", "--json"]
    cmd += ["--in-place", "--test-tool", "nextest", "--no-shuffle"]
    for target in TEST_TARGETS:
        cmd += ["--cargo-arg", target]
    cmd += ["--timeout", str(MUTANT_TIMEOUT_SECS), "--build-timeout", str(MUTANT_TIMEOUT_SECS)]
    return cmd + ["--output", str(output), "--", "--fail-fast"]


def list_mutants(worktree: Path, cmd: list[str]) -> list[Mutant]:
    proc = subprocess.run(cmd, cwd=worktree, capture_output=True, text=True)
    if proc.returncode != 0:
        raise MutationError(f"cargo-mutants --list failed: {proc.stderr.strip()}")
    # A selection that matches nothing prints nothing at all, not an empty JSON list.
    if not proc.stdout.strip():
        return []
    return [Mutant.from_cargo_mutants(entry) for entry in json.loads(proc.stdout)]


@dataclass(frozen=True)
class Selection:
    """The cargo-mutants flags that pick a run's mutants, and the mutants they pick."""

    args: list[str]
    mutants: list[Mutant]


def select_mutants(
    config: MutationConfig, worktree: Path, record: RunRecord, in_diff: Path | None
) -> Selection:
    """The full form takes every mutant of the named functions, or of all functions when it names
    none; the changed form takes every mutant of each touched function."""
    args = file_args(record.files)
    if in_diff is None:
        args += function_args(record.function_filter)
    else:
        touched = list_mutants(worktree, cargo_mutants_command(config, [*args, "--in-diff", str(in_diff)], None))
        record.functions = sorted({_function_label(mutant) for mutant in touched})
        if not touched:
            return Selection([], [])
        args = changed_function_args(touched)
    return Selection(args, list_mutants(worktree, cargo_mutants_command(config, args, None)))


def _shim_launcher(run_dir: Path) -> Path:
    shim = run_dir / "bin" / "cargo"
    shim.parent.mkdir(parents=True, exist_ok=True)
    shim.write_text(f'#!/bin/sh\nexec "{sys.executable}" "{Path(__file__).resolve()}" _cargo "$@"\n')
    shim.chmod(0o755)
    return shim


def run_environment(run_dir: Path, record: RunRecord, linker_env: dict) -> dict:
    real_cargo = shutil.which("cargo")
    if real_cargo is None:
        raise MutationError("cargo is not on PATH")
    shim = _shim_launcher(run_dir)
    env = {**os.environ, **linker_env}
    env.pop(build_slot.HELD_ENV, None)
    env.update(
        {
            "CARGO": str(shim),
            "PATH": f"{shim.parent}{os.pathsep}{env.get('PATH', '')}",
            "CARGO_TARGET_DIR": record.target,
            "NEXTEST_STATUS_LEVEL": "leak",
            build_slot.WAIT_ENV: str(SLOT_WAIT_SECS),
            REAL_CARGO_ENV: real_cargo,
            CARGO_LOG_ENV: str(run_dir / CARGO_LOG_FILE),
            RUN_LABEL_ENV: record.run_id,
        }
    )
    return env


def on_stop_signals(handler) -> None:
    for sig in _STOP_SIGNALS:
        signal.signal(sig, handler)


def cargo_shim(args: list[str]) -> int:
    """The ``cargo`` that cargo-mutants calls: one build slot per heavy call, its wait logged."""
    real = os.environ[REAL_CARGO_ENV]
    if not args or args[0] in _UNSLOTTED_CARGO:
        os.execv(real, [real, *args])
    log_path = Path(os.environ[CARGO_LOG_ENV])

    def log(message: str) -> None:
        with log_path.open("a") as fh:
            fh.write(f"{time.strftime('%F %T')} pid={os.getpid()} {message}\n")

    label = f"mutants {os.environ.get(RUN_LABEL_ENV, '')}".strip()
    start = time.monotonic()
    with build_slot.hold(label, echo=lambda m: log("slot: " + m)) as acquired:
        waited = time.monotonic() - start
        child = subprocess.Popen([real, *args])
        on_stop_signals(lambda signum, _frame: child.send_signal(signum))
        rc = child.wait()
        log(f"slot={acquired} wait={waited:.1f}s run={time.monotonic() - start - waited:.1f}s rc={rc} {' '.join(args)[:140]}")
    return rc if rc >= 0 else 128 - rc


def _new_run_id(form: str) -> str:
    return f"{time.strftime('%Y%m%d-%H%M%S')}-{form}"


def _function_label(mutant: Mutant) -> str:
    return f"{mutant.file}: {mutant.function or '(outside any function) ' + mutant.name}"


def _print_list(echo, record: RunRecord, mutants: list[Mutant]) -> None:
    if record.function_filter:
        echo(f"Function filter: {', '.join(record.function_filter)}")
    if record.functions:
        echo(f"Changed functions: {len(record.functions)}")
        for label in record.functions:
            echo(f"  {label}")
    for mutant in mutants:
        echo(f"  {mutant.name}")
    echo(f"{len(mutants)} mutants")


def _warn_outside_src(changes: CallerChanges, echo) -> None:
    if changes.outside_src:
        echo("WARNING: these uncommitted changes outside src/ are not in the run; commit them,")
        echo("         or a survivor may be one that a test of them would catch:")
        for path in changes.outside_src:
            echo(f"           {path}")


def _spawn_runner(run_dir: Path, store: RunStore, record: RunRecord, lock_fd: int, env: dict) -> int:
    with (run_dir / LOG_FILE).open("ab") as log:
        runner = subprocess.Popen(
            [sys.executable, str(Path(__file__).resolve()), "_run", str(store.root), record.run_id, str(lock_fd)],
            cwd=run_dir,
            env=env,
            stdin=subprocess.DEVNULL,
            stdout=log,
            stderr=subprocess.STDOUT,
            start_new_session=True,
            pass_fds=(lock_fd,),
        )
    return runner.pid


def start(args, caller: Path, linker_env: dict, echo=print) -> int:
    config = load_config(SCRIPT_CHECKOUT)
    form = FORM_ALL if args.all else FORM_CHANGED
    changes = None
    if form == FORM_CHANGED:
        changes = read_caller_changes(caller, args.base)
        if not production_files(changes.since_base, config):
            echo(f"No run: no production file under src/ changed since {args.base} ({changes.merge_base[:8]}).")
            return 0
        _warn_outside_src(changes, echo)
        commit = changes.head
    else:
        commit = git(caller, "rev-parse", "--verify", f"{args.commit}^{{commit}}").strip()

    worktree = worktree_path(caller)
    lock_fd = take_run_lock(worktree)
    if lock_fd is None:
        echo("A mutation run is live; `python build.py mutants status` shows it. Not started.")
        return 1
    store = RunStore(results_root())
    run_id = _new_run_id(form)
    run_dir = store.run_dir(run_id)
    name_lock_holder(lock_fd, run_dir)
    runner_started = False
    try:
        prepare_worktree(caller, worktree, commit, f"mutation run {run_id}", echo)
        record = RunRecord(
            run_id=run_id,
            form=form,
            commit=commit,
            caller=str(caller),
            worktree=str(worktree),
            target=str(target_dir.prepare_target_dir(worktree)),
            started=time.strftime("%Y-%m-%dT%H:%M:%S%z"),
            files=list(args.file),
            function_filter=list(args.function),
        )
        run_dir.mkdir(parents=True)
        in_diff = None
        if changes is not None:
            copy_caller_changes(caller, worktree, changes, record)
            in_diff = run_dir / DIFF_FILE
            in_diff.write_text(changes_diff(caller, changes.merge_base, changes.untracked))
        selection = select_mutants(config, worktree, record, in_diff)
        if args.list or not selection.mutants:
            _print_list(echo, record, selection.mutants)
            if not selection.mutants:
                echo("No run: the changes make no mutant.")
            return 0
        record.mutants = len(selection.mutants)
        record.save(run_dir)
        env = run_environment(run_dir, record, linker_env)
        write_json(run_dir / COMMAND_FILE, {"argv": cargo_mutants_command(config, selection.args, run_dir)})
        record.runner_pid = _spawn_runner(run_dir, store, record, lock_fd, env)
        runner_started = True
        record.save(run_dir)
    finally:
        if not runner_started:
            with contextlib.suppress(Exception):
                release_worktree(worktree, commit, echo)
            shutil.rmtree(run_dir, ignore_errors=True)
        os.close(lock_fd)
    echo(f"Started mutation run {run_id}: {record.mutants} mutants, {form} form, commit {commit[:8]}.")
    if record.copied or record.deleted:
        echo(f"  Copied {len(record.copied)} and deleted {len(record.deleted)} uncommitted file(s) of {caller}.")
    echo(f"  Results: {run_dir}")
    echo(f"  Log:     {run_dir / LOG_FILE}")
    echo("  Progress: python build.py mutants status    Stop: python build.py mutants stop")
    return 0


@dataclass
class RunnerSignals:
    """What the runner's stop handler sets, and the cargo-mutants process it signals."""

    stop_requested: bool = False
    cargo_mutants: subprocess.Popen | None = None

    def on_stop(self, _signum, _frame) -> None:
        self.stop_requested = True
        if self.cargo_mutants is not None and self.cargo_mutants.poll() is None:
            self.cargo_mutants.send_signal(signal.SIGTERM)


def run_detached(store: RunStore, run_id: str, lock_fd: int) -> int:
    """The detached process of one run. It holds the run lock (``lock_fd``) until it ends."""
    run_dir = store.run_dir(run_id)
    record = RunRecord.load(run_dir)
    cmd = json.loads((run_dir / COMMAND_FILE).read_text())["argv"]
    worktree = Path(record.worktree)
    signals = RunnerSignals()
    on_stop_signals(signals.on_stop)

    rc = -1
    print(f"{time.strftime('%F %T')} run {record.run_id} at {record.commit} in {worktree}", flush=True)
    try:
        with build_slot.hold(f"mutants {record.run_id} seed", echo=print):
            target_seed.seed_if_cold(worktree, Path(record.target), "debug", print)
        if not signals.stop_requested:
            print("$ " + " ".join(cmd), flush=True)
            signals.cargo_mutants = subprocess.Popen(cmd, cwd=worktree, start_new_session=True)
            rc = _wait_for_cargo_mutants(signals)
    finally:
        try:
            release_worktree(worktree, record.commit, lambda m: print(m, flush=True))
        except MutationError as err:
            print(f"Could not release the worktree: {err}", flush=True)
        outcome = end_state(rc, signals.stop_requested)
        write_json(run_dir / END_FILE, {"state": outcome, "rc": rc, "ended": time.strftime("%Y-%m-%dT%H:%M:%S%z")})
        print(f"{time.strftime('%F %T')} run {outcome} (cargo-mutants exit {rc})", flush=True)
        store.remove_old_runs()
        os.close(lock_fd)
    return 0


def _wait_for_cargo_mutants(signals: RunnerSignals) -> int:
    """Its exit code. After a stop it gets ``STOP_GRACE_SECS`` to end, then its group is killed."""
    child = signals.cargo_mutants
    stop_seen = None
    while True:
        try:
            return child.wait(timeout=1)
        except subprocess.TimeoutExpired:
            pass
        if signals.stop_requested:
            stop_seen = stop_seen or time.monotonic()
            if time.monotonic() - stop_seen > STOP_GRACE_SECS:
                with contextlib.suppress(ProcessLookupError):
                    os.killpg(child.pid, signal.SIGKILL)


def _pick_run(store: RunStore, run_id: str | None) -> str | None:
    ids = store.run_ids()
    if run_id is not None:
        return run_id if run_id in ids else None
    return ids[-1] if ids else None


def status(args, echo=print) -> int:
    store = RunStore(results_root())
    run_id = _pick_run(store, args.run)
    if run_id is None:
        echo("No mutation run" + (f" {args.run}." if args.run else " yet."))
        return 1 if args.run else 0
    run_dir = store.run_dir(run_id)
    record = RunRecord.load(run_dir)
    end = read_json(run_dir / END_FILE)
    live = end is None and live_run_dir(Path(record.worktree)) == run_dir
    state = run_state(end, live)
    for line in render_status(record, state, read_json(run_dir / OUTCOMES), load_config(SCRIPT_CHECKOUT), run_dir):
        echo(line)
    return 0


def _is_runner(pid: int) -> bool:
    try:
        argv = Path(f"/proc/{pid}/cmdline").read_bytes().split(b"\0")
    except OSError:
        return False
    return b"_run" in argv and any(arg.endswith(b"mutation.py") for arg in argv)


def stop(caller: Path, echo=print) -> int:
    worktree = worktree_path(caller)
    run_dir = live_run_dir(worktree)
    if run_dir is None:
        echo("No mutation run is live.")
        return 0
    record = RunRecord.load(run_dir)
    if record.runner_pid is None or not _is_runner(record.runner_pid):
        echo(f"The live run {record.run_id} has no runner process to stop; the run lock is held by another process.")
        return 1
    os.kill(record.runner_pid, signal.SIGTERM)
    echo(f"Stopping mutation run {record.run_id} (runner pid {record.runner_pid})...")
    deadline = time.monotonic() + STOP_GRACE_SECS + 120
    while run_is_live(worktree) and time.monotonic() < deadline:
        time.sleep(1)
    if run_is_live(worktree):
        echo("The run did not end in time; see its log.")
        return 1
    end = read_json(run_dir / END_FILE) or {}
    echo(f"Mutation run {record.run_id}: {end.get('state', 'ended')}. The worktree {worktree} is clean and unlocked.")
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="python build.py mutants",
        description="Mutation testing with cargo-mutants. Never a gate: it only lists survivors.",
    )
    sub = parser.add_subparsers(dest="action", required=True)
    start_parser = sub.add_parser("start", help="Start a detached run and return at once.")
    start_parser.add_argument("--all", action="store_true", help="Every production mutant, not only the changed functions.")
    start_parser.add_argument("--commit", default="HEAD", help="With --all: the commit to test (default HEAD).")
    start_parser.add_argument("--base", default=DEFAULT_BASE, help="Changed form: the ref whose merge-base the changes count from (default HEAD: the uncommitted changes).")
    start_parser.add_argument("--file", action="append", default=[], metavar="GLOB", help="Only the mutants of files matching GLOB (repeatable).")
    start_parser.add_argument("--function", action="append", default=[], metavar="NAME", help="With --all: only the mutants of the function NAME, as cargo-mutants names it, for example TokenBudget::response_tokens (repeatable).")
    start_parser.add_argument("--list", action="store_true", help="Print the mutants and start nothing.")
    status_parser = sub.add_parser("status", help="Progress of the newest run, and its survivors once it ends.")
    status_parser.add_argument("--run", default=None, help="A run id from the results folder (default the newest).")
    sub.add_parser("stop", help="End the live run cleanly.")
    return parser


def parse_args(argv: list[str]) -> argparse.Namespace:
    parser = build_parser()
    args = parser.parse_args(argv)
    if args.action == "start":
        if args.all and args.base != DEFAULT_BASE:
            parser.error("--base only applies to the changed form; --all tests a whole commit")
        if not args.all and args.commit != "HEAD":
            parser.error("--commit needs --all; the changed form tests the caller's HEAD and working tree")
        if not args.all and args.function:
            parser.error("--function needs --all; the changed form picks the changed functions itself")
    return args


def main(argv: list[str] | None = None, linker_env: dict | None = None) -> int:
    argv = sys.argv[1:] if argv is None else argv
    if argv[:1] == ["_cargo"]:
        return cargo_shim(argv[1:])
    if argv[:1] == ["_run"]:
        return run_detached(RunStore(Path(argv[1])), argv[2], int(argv[3]))
    args = parse_args(argv)
    try:
        if args.action == "start":
            return start(args, checkout_root(Path.cwd()), linker_env or {})
        if args.action == "status":
            return status(args)
        return stop(checkout_root(Path.cwd()))
    except (MutationError, ConfigError) as err:
        print(f"ERROR: {err}")
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
