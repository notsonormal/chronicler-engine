"""Mutation testing with cargo-mutants: ``python build.py mutants start|status|stop``.

It is never part of the full gate or of any other ``build.py`` step, and it never fails a build.
A run lists the surviving mutants for the author to fix with a test or to mark accepted.

Two forms:

- ``start`` (changed functions): every mutant of each function in ``src/`` that a line changed
  since ``HEAD`` touches: the caller's uncommitted and untracked changes. ``--base <ref>``
  counts from the merge-base with that ref instead, for committed work on a branch. A change
  that touches no production function gets no run.
- ``start --all`` (all production code): every mutant of a commit (``--commit``). With no
  ``--file`` and no ``--function`` it takes about a day: run it only when the owner asks.
  ``--file <glob>`` and ``--function <name>`` limit it to a short run, which needs no ask. A
  limited run proves a test written for a survivor, because a change that adds only tests touches
  no function.

Both forms test a snapshot commit of the caller's working tree (``snapshot_commit``): tracked
edits, deletions and every untracked file that git does not ignore, in any folder. The run tests
the tree as it was at ``start``. An explicit ``--commit <sha>`` tests that commit instead.

cargo-mutants 27.1.0 skips its name filters (``--re``, ``--exclude-re``) for "delete field"
mutants. So this script applies the name rules to a listing itself and runs exactly that selection
(``RunPlan``). Before it lists or starts, it refuses the plan unless cargo-mutants lists exactly the
selection.

``start`` prepares the run and returns at once; the run goes on detached. ``status`` prints its
progress and, once it ends, the survivors minus the accepted ones. ``stop`` ends it cleanly. One
run at a time: ``start`` refuses while one is live.

``start --list`` prints the mutants and starts nothing, so it works while a run is live. It never
takes the run lock and never touches the run's worktree or the run folders. It lists in a separate
listing worktree at the same commit, under its own short lock: a second ``--list`` at the same
moment is refused. cargo-mutants only parses the source to list, so ``--list`` does not compile
and does not take the build slot.

A run works in the ``mutants`` worktree (``scripts/mutation_worktree.py``), checked out at the
run's commit. The run record names that commit, and the caller's HEAD when it is a snapshot.
Every cargo build call takes the machine-wide build slot (``scripts/machine_slot.py``) through a
``cargo`` shim, so a run never compiles at the same time as another build. Each call joins the end
of the slot's line, so a build that already waits goes before the run's next mutant. The test run
of a mutant takes no slot, the browser slot included, because it starts no browser test: it runs the
binaries of its build and cannot compile (``cargo_shim``). A test run with no build before it runs
whole under the slot. A slot wait counts against the
mutant timeout, which is why the timeout is long. Only the run uses its worktree's target dir,
one mutant after the other, so nothing can relink a binary under a test run. The run records live
outside the checkout (``scripts/mutation_runs.py``). The standing exclusions and the accepted
survivors are in ``.config/mutation.toml`` of the checkout this script lives in
(``scripts/mutation_config.py``).

When a run ends, ``status`` names its end state:

- Only a run that ends ``finished`` gives a full survivor list.
- For any other end state (``stopped``, ``baseline failed``, ``failed``, ``died``), read
  ``run.log``, fix the cause and start the run again. ``baseline failed`` means that the tree
  fails its tests without a mutant.
- Run each listed timeout again with ``start --file <its file>``, or with
  ``start --all --file <its file>`` after a full run. Handle its result the same way.
- Each survivor and each timeout gets a test that catches it or an ``[[accepted]]`` entry. The
  work can be committed before the run ends. The tests and entries then go in a follow-up commit.

Accept a survivor in ``.config/mutation.toml`` when no test can tell it apart (an equivalent
mutant), or when a test of it costs more than it protects. Say which in the reason.

Run standalone, ``python scripts/mutation.py`` takes the checkout of the working directory as the
caller. Only ``build.py`` adds the lld linker variable, so set it yourself in that case.
"""

from __future__ import annotations

import argparse
import contextlib
import json
import os
import shutil
import signal
import subprocess
import sys
import tempfile
import time
from dataclasses import dataclass
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import machine_slot  # noqa: E402
import nextest_reuse  # noqa: E402
import target_dir  # noqa: E402
import target_seed  # noqa: E402
from mutation_config import ConfigError, MutationConfig, Mutant, load_config  # noqa: E402
from mutation_runs import (  # noqa: E402
    END_FILE,
    FORM_ALL,
    FORM_CHANGED,
    LOG_FILE,
    OUTCOMES,
    RunRecord,
    RunStore,
    commit_label,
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
    listing_worktree_path,
    live_run_dir,
    name_lock_holder,
    prepare_worktree,
    release_worktree,
    run_is_live,
    take_run_lock,
    worktree_path,
)

SCRIPT_CHECKOUT = Path(__file__).resolve().parents[1]
# HEAD makes a forgotten --base give "No run" instead of a run over a whole branch.
DEFAULT_BASE = "HEAD"
# The llm binary is left out: its tests call a real provider and are ignored, so it catches no mutant.
TEST_TARGETS = ("--lib", "--test=storage", "--test=bootstrap", "--test=http")
MUTANT_TIMEOUT_SECS = 1800
SLOT_WAIT_SECS = 7200
STOP_GRACE_SECS = 60

REAL_CARGO_ENV = "CHRONICLER_MUTANTS_REAL_CARGO"
CARGO_LOG_ENV = "CHRONICLER_MUTANTS_CARGO_LOG"
RUN_LABEL_ENV = "CHRONICLER_MUTANTS_RUN"
BINARIES_METADATA_ENV = "CHRONICLER_MUTANTS_BINARIES_METADATA"
_UNSLOTTED_CARGO = {"metadata", "mutants", "locate-project", "--version", "-V", "version", "fmt"}
_STOP_SIGNALS = (signal.SIGTERM, signal.SIGINT, signal.SIGHUP)

CARGO_LOG_FILE = "cargo.log"
BINARIES_METADATA_FILE = "nextest-binaries.json"
DIFF_FILE = "changes.diff"
COMMAND_FILE = "command.json"

# The caller may have no git identity configured, and the snapshot must not depend on one.
_SNAPSHOT_AUTHOR = "chronicler-mutants"
_SNAPSHOT_EMAIL = "chronicler-mutants@localhost"
SNAPSHOT_IDENTITY = {
    "GIT_AUTHOR_NAME": _SNAPSHOT_AUTHOR,
    "GIT_AUTHOR_EMAIL": _SNAPSHOT_EMAIL,
    "GIT_COMMITTER_NAME": _SNAPSHOT_AUTHOR,
    "GIT_COMMITTER_EMAIL": _SNAPSHOT_EMAIL,
}


def _lines(text: str) -> list[str]:
    return [line for line in text.splitlines() if line]


@dataclass(frozen=True)
class Snapshot:
    commit: str
    parent: str


def snapshot_commit(caller: Path) -> Snapshot:
    """No ref names the commit: the run's worktree HEAD keeps it from git's garbage collection."""
    if git(caller, "ls-files", "-u").strip():
        raise MutationError("the working tree has unmerged files; finish the merge first")
    head = git(caller, "rev-parse", "HEAD").strip()
    index = Path(git(caller, "rev-parse", "--git-path", "index").strip())
    index = index if index.is_absolute() else caller / index
    scratch = Path(tempfile.mkdtemp(prefix="mutation-index-"))
    try:
        staging = {**os.environ, "GIT_INDEX_FILE": str(scratch / "index")}
        if index.exists():
            # copy2 keeps the index's mtime. Git compares the content of an entry whose mtime is not
            # older than the index; a fresh mtime would hide a same-size edit made in that second.
            shutil.copy2(index, scratch / "index")
        git(caller, "add", "-A", env=staging)
        tree = git(caller, "write-tree", env=staging).strip()
    finally:
        shutil.rmtree(scratch, ignore_errors=True)
    if tree == git(caller, "rev-parse", f"{head}^{{tree}}").strip():
        return Snapshot(commit=head, parent=head)
    identity = {**os.environ, **SNAPSHOT_IDENTITY}
    commit = git(caller, "commit-tree", tree, "-p", head, "-m", "mutation snapshot", env=identity).strip()
    return Snapshot(commit=commit, parent=head)


@dataclass(frozen=True)
class CallerChanges:
    merge_base: str
    since_base: list[str]
    diff: str


def read_caller_changes(caller: Path, base: str, commit: str) -> CallerChanges:
    merge_base = git(caller, "merge-base", base, commit).strip()
    diff = git(caller, "diff", "--no-color", "--no-renames", merge_base, commit, "--", "src/")
    since_base = _lines(git(caller, "diff", "--name-only", "--no-renames", merge_base, commit, "--", "src/"))
    return CallerChanges(merge_base=merge_base, since_base=since_base, diff=diff)


def production_files(paths: list[str], config: MutationConfig) -> list[str]:
    return [
        path
        for path in paths
        if path.startswith("src/") and path.endswith(".rs") and not config.excludes_file(path)
    ]


def file_args(globs: list[str]) -> list[str]:
    return [arg for glob in globs for arg in ("--file", glob)]


def _cargo_mutants(config: MutationConfig, selection: list[str]) -> list[str]:
    cmd = [shutil.which("cargo-mutants") or "cargo-mutants", "mutants", "--no-config"]
    return cmd + config.file_exclusion_args() + selection


def listing_command(config: MutationConfig, selection: list[str], output: Path | None = None) -> list[str]:
    cmd = _cargo_mutants(config, selection)
    if output is not None:
        cmd += ["--output", str(output)]
    return cmd + ["--list", "--json"]


def run_command(config: MutationConfig, selection: list[str], output: Path) -> list[str]:
    cmd = _cargo_mutants(config, selection) + ["--in-place", "--test-tool", "nextest", "--no-shuffle"]
    for target in TEST_TARGETS:
        cmd += ["--cargo-arg", target]
    cmd += ["--timeout", str(MUTANT_TIMEOUT_SECS), "--build-timeout", str(MUTANT_TIMEOUT_SECS)]
    return cmd + ["--output", str(output), "--", "--fail-fast"]


def list_mutants(worktree: Path, cmd: list[str]) -> list[Mutant]:
    proc = subprocess.run(cmd, cwd=worktree, capture_output=True, text=True)
    if proc.returncode != 0:
        raise MutationError(f"cargo-mutants --list failed: {proc.stderr.strip()}")
    # cargo-mutants prints no output at all, not an empty JSON list, when the selection matches nothing.
    if not proc.stdout.strip():
        return []
    return [Mutant.from_cargo_mutants(entry) for entry in json.loads(proc.stdout)]


@dataclass(frozen=True)
class Selection:
    """``listed`` holds every mutant cargo-mutants lists in the files of ``mutants``: the selected ones, and the
    ones the name rules removed (other functions, ``--function`` misses, the config's function exclusions)."""

    mutants: list[Mutant]
    listed: list[Mutant]
    touched_functions: list[str]


def select_mutants(
    config: MutationConfig, worktree: Path, files: list[str], function_filter: list[str], in_diff: Path | None
) -> Selection:
    """cargo-mutants filters by file only; the name rules (``--function``, the config's function exclusions) apply here."""
    scope = file_args(files)
    if in_diff is None:
        listed = list_mutants(worktree, listing_command(config, scope))
        wanted = set(function_filter)
        mutants = [m for m in listed if not config.excludes(m) and (not wanted or m.function in wanted)]
        return Selection(mutants, listed, [])
    in_changes = list_mutants(worktree, listing_command(config, [*scope, "--in-diff", str(in_diff)]))
    touched = [mutant for mutant in in_changes if not config.excludes(mutant)]
    touched_functions = sorted({_function_label(mutant) for mutant in touched})
    if not touched:
        return Selection([], [], touched_functions)
    listed = list_mutants(worktree, listing_command(config, file_args(sorted({m.file for m in touched}))))
    mutants = [m for m in listed if not config.excludes(m) and _in_touched_function(m, touched)]
    return Selection(mutants, listed, touched_functions)


def _in_touched_function(mutant: Mutant, touched: list[Mutant]) -> bool:
    """``--in-diff`` selects only the mutants on a changed line; the changed form tests every mutant of a touched function."""
    if mutant.function:
        return any(t.function == mutant.function and t.file == mutant.file for t in touched)
    return any(t.name == mutant.name for t in touched)


LEFT_OUT_FILE = Path("mutants.out") / "previously_caught.txt"


@dataclass(frozen=True)
class RunPlan:
    """The cargo-mutants arguments that test exactly a selection, and the names they must leave out.

    cargo-mutants 27.1.0 applies ``--re`` and ``--exclude-re`` to every mutant but a "delete field"
    one, and has no option to test a list of mutants. ``--iterate`` is its one exact filter by name:
    it skips each mutant named in ``mutants.out/previously_caught.txt`` of the ``--output`` folder.
    A run moves that file to ``mutants.out.old/`` and writes the same names in its new ``mutants.out/``.
    cargo-mutants also reads ``caught.txt`` and ``unviable.txt`` from the output folder, so the run folder
    must be new (it is: ``mkdir`` without ``exist_ok``). A resume or retry in the runner would have to clear them.
    """

    args: list[str]
    left_out: list[str]

    @classmethod
    def of(cls, selection: Selection) -> RunPlan:
        files = sorted({mutant.file for mutant in selection.mutants})
        chosen = {mutant.name for mutant in selection.mutants}
        left_out = sorted({m.name for m in selection.listed if m.file in files and m.name not in chosen})
        return cls(file_args(files) + ["--iterate"], left_out)

    def write_left_out(self, output: Path) -> None:
        path = output / LEFT_OUT_FILE
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text("".join(f"{name}\n" for name in self.left_out))


def prepare_run_plan(config: MutationConfig, worktree: Path, selection: Selection, output: Path) -> RunPlan:
    plan = RunPlan.of(selection)
    plan.write_left_out(output)
    planned = {mutant.name for mutant in list_mutants(worktree, listing_command(config, plan.args, output))}
    selected = {mutant.name for mutant in selection.mutants}
    if planned != selected:
        extra = sorted(planned - selected)
        missing = sorted(selected - planned)
        raise MutationError(
            f"cargo-mutants would test {len(extra)} mutants outside the selection and skip {len(missing)} of it: "
            + "; ".join((extra + missing)[:5])
        )
    return plan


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
    env.pop(machine_slot.BUILD.held_env, None)
    env.update(
        {
            "CARGO": str(shim),
            "PATH": f"{shim.parent}{os.pathsep}{env.get('PATH', '')}",
            "CARGO_TARGET_DIR": record.target,
            "NEXTEST_STATUS_LEVEL": "leak",
            machine_slot.BUILD.wait_env: str(SLOT_WAIT_SECS),
            REAL_CARGO_ENV: real_cargo,
            CARGO_LOG_ENV: str(run_dir / CARGO_LOG_FILE),
            BINARIES_METADATA_ENV: str(run_dir / BINARIES_METADATA_FILE),
            RUN_LABEL_ENV: record.run_id,
        }
    )
    return env


def on_stop_signals(handler) -> None:
    for sig in _STOP_SIGNALS:
        signal.signal(sig, handler)


def _run_child(cmd: list[str], capture: bool = False) -> tuple[int, str]:
    """The exit code as a shell gives it, so a child killed by a signal reads 128 + the signal."""
    child = subprocess.Popen(cmd, stdout=subprocess.PIPE if capture else None, text=True)
    on_stop_signals(lambda signum, _frame: child.send_signal(signum))
    stdout, _ = child.communicate()
    rc = child.returncode
    return (rc if rc >= 0 else 128 - rc), stdout or ""


def cargo_shim(args: list[str]) -> int:
    """cargo-mutants builds a mutant with ``nextest run --no-run`` and tests it with ``nextest run``.

    The build becomes ``nextest list`` under the build slot, and its binaries metadata goes to a
    file of the run. The test run reuses that file outside the slot, so it never compiles.
    """
    real = os.environ[REAL_CARGO_ENV]
    if not args or args[0] in _UNSLOTTED_CARGO:
        os.execv(real, [real, *args])
    log_path = Path(os.environ[CARGO_LOG_ENV])

    def log(message: str) -> None:
        with log_path.open("a") as fh:
            fh.write(f"{time.strftime('%F %T')} pid={os.getpid()} {message}\n")

    if args[:2] == ["nextest", "run"]:
        metadata = Path(os.environ[BINARIES_METADATA_ENV])
        if nextest_reuse.NO_RUN in args:
            return _build_test_binaries(real, args, metadata, log)
        return _run_test_binaries(real, args, metadata, log)
    return _slotted(real, args, args, log)[0]


def _slotted(real: str, cmd_args: list[str], display_args: list[str], log, capture: bool = False) -> tuple[int, str]:
    label = f"mutants {os.environ.get(RUN_LABEL_ENV, '')}".strip()
    start = time.monotonic()
    with machine_slot.hold(machine_slot.BUILD, label, echo=lambda m: log("slot: " + m)) as acquired:
        waited = time.monotonic() - start
        rc, stdout = _run_child([real, *cmd_args], capture)
        log(f"slot={acquired} wait={waited:.1f}s run={time.monotonic() - start - waited:.1f}s rc={rc} {' '.join(display_args)[:140]}")
    return rc, stdout


def _build_test_binaries(real: str, args: list[str], metadata: Path, log) -> int:
    """The metadata file of the last mutant goes first, so a failed build leaves no file to test."""
    metadata.unlink(missing_ok=True)
    build_args, _ = nextest_reuse.split_run_args(args[2:])
    rc, stdout = _slotted(real, nextest_reuse.list_binaries_args(build_args), args, log, capture=True)
    found, rest = nextest_reuse.split_list_output(stdout)
    if rest:
        print(rest, flush=True)
    if rc == 0 and found is None:
        log("ERROR: the build printed no binaries metadata; the mutant counts as unviable.")
        return 1
    if found is not None:
        metadata.write_text(found)
    return rc


def _run_test_binaries(real: str, args: list[str], metadata: Path, log) -> int:
    if not metadata.is_file():
        log(f"WARN: no binaries metadata at {metadata}; the test run builds and runs whole under the slot.")
        return _slotted(real, args, args, log)[0]
    _, run_args = nextest_reuse.split_run_args(args[2:])
    log(f"test run starts outside the slot; {machine_slot.describe_status(machine_slot.BUILD)}")
    start = time.monotonic()
    rc, _ = _run_child([real, *nextest_reuse.reuse_run_args(run_args, metadata)])
    log(f"slot=outside run={time.monotonic() - start:.1f}s rc={rc} {' '.join(args)[:140]}")
    return rc


def _new_run_id(form: str) -> str:
    return f"{time.strftime('%Y%m%d-%H%M%S')}-{form}"


def _function_label(mutant: Mutant) -> str:
    return f"{mutant.file}: {mutant.function or '(outside any function) ' + mutant.name}"


def _print_list(echo, commit_label: str, function_filter: list[str], touched_functions: list[str], mutants: list[Mutant]) -> None:
    echo(commit_label)
    if function_filter:
        echo(f"Function filter: {', '.join(function_filter)}")
    if touched_functions:
        echo(f"Changed functions: {len(touched_functions)}")
        for label in touched_functions:
            echo(f"  {label}")
    for mutant in mutants:
        echo(f"  {mutant.name}")
    echo(f"{len(mutants)} mutants")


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


@dataclass(frozen=True)
class Scope:
    form: str
    commit: str
    snapshot_parent: str | None
    changes: CallerChanges | None


def resolve_scope(args, caller: Path, config: MutationConfig, echo) -> Scope | None:
    form = FORM_ALL if args.all else FORM_CHANGED
    snapshot_parent = None
    if args.commit is None:
        snap = snapshot_commit(caller)
        commit = snap.commit
        snapshot_parent = snap.parent if snap.commit != snap.parent else None
    else:
        commit = git(caller, "rev-parse", "--verify", f"{args.commit}^{{commit}}").strip()
    changes = None
    if form == FORM_CHANGED:
        changes = read_caller_changes(caller, args.base, commit)
        if not production_files(changes.since_base, config):
            echo(f"No run: no production file under src/ changed since {args.base} ({changes.merge_base[:8]}).")
            return None
    return Scope(form=form, commit=commit, snapshot_parent=snapshot_parent, changes=changes)


def start(args, caller: Path, linker_env: dict, echo=print) -> int:
    config = load_config(SCRIPT_CHECKOUT)
    scope = resolve_scope(args, caller, config, echo)
    if scope is None:
        return 0
    if args.list:
        return list_selection(args, scope, caller, config, echo)
    return start_run(args, scope, caller, config, linker_env, echo)


def list_selection(args, scope: Scope, caller: Path, config: MutationConfig, echo) -> int:
    """Lists in the listing worktree, so a live run keeps the run lock, the run worktree and the run folders."""
    worktree = listing_worktree_path(caller)
    lock_fd = take_run_lock(worktree)
    if lock_fd is None:
        echo("Another `mutants start --list` is running; try again in a moment. Nothing listed.")
        return 1
    try:
        prepare_worktree(caller, worktree, scope.commit, "mutation list", echo)
        try:
            with tempfile.TemporaryDirectory(prefix="mutation-list-") as scratch:
                in_diff = _write_diff(Path(scratch), scope)
                selection = select_mutants(config, worktree, args.file, args.function, in_diff)
                if selection.mutants:
                    prepare_run_plan(config, worktree, selection, Path(scratch))
        finally:
            with contextlib.suppress(Exception):
                release_worktree(worktree, scope.commit, echo)
    finally:
        os.close(lock_fd)
    _print_list(echo, commit_label(scope.commit, scope.snapshot_parent, 8), args.function, selection.touched_functions, selection.mutants)
    if not selection.mutants:
        echo("No run: the changes make no mutant.")
    return 0


def _write_diff(folder: Path, scope: Scope) -> Path | None:
    if scope.changes is None:
        return None
    in_diff = folder / DIFF_FILE
    in_diff.write_text(scope.changes.diff)
    return in_diff


def start_run(args, scope: Scope, caller: Path, config: MutationConfig, linker_env: dict, echo) -> int:
    worktree = worktree_path(caller)
    lock_fd = take_run_lock(worktree)
    if lock_fd is None:
        echo("A mutation run is live; `python build.py mutants status` shows it. Not started.")
        return 1
    store = RunStore(results_root())
    run_id = _new_run_id(scope.form)
    run_dir = store.run_dir(run_id)
    name_lock_holder(lock_fd, run_dir)
    runner_started = False
    try:
        prepare_worktree(caller, worktree, scope.commit, f"mutation run {run_id}", echo)
        record = RunRecord(
            run_id=run_id,
            form=scope.form,
            commit=scope.commit,
            snapshot_parent=scope.snapshot_parent,
            caller=str(caller),
            worktree=str(worktree),
            target=str(target_dir.prepare_target_dir(worktree)),
            started=time.strftime("%Y-%m-%dT%H:%M:%S%z"),
            files=list(args.file),
            function_filter=list(args.function),
        )
        run_dir.mkdir(parents=True)
        in_diff = _write_diff(run_dir, scope)
        if scope.changes is not None:
            record.base = scope.changes.merge_base
        selection = select_mutants(config, worktree, record.files, record.function_filter, in_diff)
        record.touched_functions = selection.touched_functions
        if not selection.mutants:
            _print_list(echo, record.commit_label(8), record.function_filter, record.touched_functions, [])
            echo("No run: the changes make no mutant.")
            return 0
        plan = prepare_run_plan(config, worktree, selection, run_dir)
        record.mutants = len(selection.mutants)
        record.save(run_dir)
        env = run_environment(run_dir, record, linker_env)
        write_json(run_dir / COMMAND_FILE, {"argv": run_command(config, plan.args, run_dir)})
        record.runner_pid = _spawn_runner(run_dir, store, record, lock_fd, env)
        runner_started = True
        record.save(run_dir)
    finally:
        if not runner_started:
            with contextlib.suppress(Exception):
                release_worktree(worktree, scope.commit, echo)
            shutil.rmtree(run_dir, ignore_errors=True)
        os.close(lock_fd)
    echo(f"Started mutation run {run_id}: {record.mutants} mutants, {scope.form} form, {record.commit_label(8)}.")
    echo(f"  Results: {run_dir}")
    echo(f"  Log:     {run_dir / LOG_FILE}")
    echo("  Progress: python build.py mutants status    Stop: python build.py mutants stop")
    return 0


@dataclass
class RunnerSignals:
    stop_requested: bool = False
    cargo_mutants: subprocess.Popen | None = None

    def on_stop(self, _signum, _frame) -> None:
        self.stop_requested = True
        if self.cargo_mutants is not None and self.cargo_mutants.poll() is None:
            self.cargo_mutants.send_signal(signal.SIGTERM)


def run_detached(store: RunStore, run_id: str, lock_fd: int) -> int:
    run_dir = store.run_dir(run_id)
    record = RunRecord.load(run_dir)
    cmd = json.loads((run_dir / COMMAND_FILE).read_text())["argv"]
    worktree = Path(record.worktree)
    signals = RunnerSignals()
    on_stop_signals(signals.on_stop)

    rc = -1
    print(f"{time.strftime('%F %T')} run {record.run_id} at {record.commit} in {worktree}", flush=True)
    try:
        with machine_slot.hold(machine_slot.BUILD, f"mutants {record.run_id} seed", echo=print):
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
    start_parser.add_argument("--commit", default=None, help="With --all: the commit to test (default: a snapshot of the working tree).")
    start_parser.add_argument("--base", default=DEFAULT_BASE, help="Changed form: the ref whose merge-base the changes count from (default HEAD: the uncommitted changes).")
    start_parser.add_argument("--file", action="append", default=[], metavar="GLOB", help="Only the mutants of files matching GLOB (repeatable).")
    start_parser.add_argument("--function", action="append", default=[], metavar="NAME", help="With --all: only the mutants of the function NAME, as cargo-mutants names it, for example TokenBudget::response_tokens (repeatable).")
    start_parser.add_argument("--list", action="store_true", help="Print the mutants and start nothing. Works while a run is live.")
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
        if not args.all and args.commit is not None:
            parser.error("--commit needs --all; the changed form tests a snapshot of the working tree")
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
