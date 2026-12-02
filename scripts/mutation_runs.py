"""The records of the mutation runs: where they live, how long they stay, and what status prints.

Each run has one folder under ``<root>/runs/``, named ``<start time>-<form>``. It holds the run
record (``run.json``, written by ``start``), the end record (``end.json``, written by the runner
when the run ends) and cargo-mutants' own ``mutants.out/``. The root is
``$CHRONICLER_MUTANTS_ROOT``, else ``$XDG_STATE_HOME/chronicler-mutants``, else
``~/.local/state/chronicler-mutants``. The newest runs of each form are kept, the rest removed.
"""

from __future__ import annotations

import dataclasses
import json
import os
import shutil
from dataclasses import dataclass, field
from pathlib import Path

from mutation_config import MutationConfig, Mutant

ROOT_ENV = "CHRONICLER_MUTANTS_ROOT"
FORM_CHANGED = "changed"
FORM_ALL = "all"
# A full run takes about a day; ten short runs must not push it out.
KEEP_RUNS = {FORM_CHANGED: 10, FORM_ALL: 3}

RUN_FILE = "run.json"
END_FILE = "end.json"
LOG_FILE = "run.log"
OUTCOMES = Path("mutants.out") / "outcomes.json"

# cargo-mutants exit codes: 2 = survivors found, 3 = timeouts found, 4 = the unmutated tree fails.
_FINISHED_CODES = {0, 2, 3}
_BASELINE_FAILED_CODE = 4


@dataclass
class RunRecord:
    """What a run tests: written once by ``start`` (the runner pid added after the spawn)."""

    run_id: str
    form: str
    commit: str
    caller: str
    worktree: str
    target: str
    started: str
    base: str | None = None
    copied: dict[str, str] = field(default_factory=dict)
    deleted: list[str] = field(default_factory=list)
    files: list[str] = field(default_factory=list)
    functions: list[str] = field(default_factory=list)
    mutants: int = 0
    runner_pid: int | None = None

    def save(self, run_dir: Path) -> None:
        write_json(run_dir / RUN_FILE, dataclasses.asdict(self))

    @classmethod
    def load(cls, run_dir: Path) -> RunRecord:
        return cls(**json.loads((run_dir / RUN_FILE).read_text()))


def write_json(path: Path, data: dict) -> None:
    staging = path.with_suffix(".tmp")
    staging.write_text(json.dumps(data, indent=1) + "\n")
    os.replace(staging, path)


def read_json(path: Path) -> dict | None:
    try:
        return json.loads(path.read_text())
    except (OSError, ValueError):
        return None


def results_root() -> Path:
    override = os.environ.get(ROOT_ENV)
    if override:
        return Path(override)
    state = os.environ.get("XDG_STATE_HOME") or str(Path.home() / ".local" / "state")
    return Path(state) / "chronicler-mutants"


def run_form(run_id: str) -> str:
    return run_id.rsplit("-", 1)[-1]


def runs_to_remove(ids: list[str]) -> list[str]:
    """``ids`` oldest first. Each form keeps its own newest ``KEEP_RUNS``."""
    removed = []
    for form, keep in KEEP_RUNS.items():
        of_form = [run_id for run_id in ids if run_form(run_id) == form]
        removed += of_form[:-keep] if len(of_form) > keep else []
    return sorted(removed)


@dataclass(frozen=True)
class RunStore:
    root: Path

    @property
    def runs(self) -> Path:
        return self.root / "runs"

    def run_dir(self, run_id: str) -> Path:
        return self.runs / run_id

    def run_ids(self) -> list[str]:
        """Oldest first: a run id starts with its start time."""
        if not self.runs.is_dir():
            return []
        return sorted(p.name for p in self.runs.iterdir() if (p / RUN_FILE).is_file())

    def remove_old_runs(self) -> None:
        for run_id in runs_to_remove(self.run_ids()):
            shutil.rmtree(self.run_dir(run_id), ignore_errors=True)


def end_state(rc: int, stopped: bool) -> str:
    if stopped:
        return "stopped"
    if rc in _FINISHED_CODES:
        return "finished"
    if rc == _BASELINE_FAILED_CODE:
        return "baseline failed"
    return "failed"


def run_state(end: dict | None, live: bool) -> str:
    if live:
        return "running"
    if end is None:
        return "died (the next start resets the worktree)"
    return end["state"]


@dataclass(frozen=True)
class TestedMutant:
    mutant: Mutant
    outcome: str


_OUTCOME_WORDS = {
    "CaughtMutant": "caught",
    "MissedMutant": "missed",
    "Unviable": "unviable",
    "Timeout": "timeout",
}


def tested_mutants(outcomes_doc: dict) -> list[TestedMutant]:
    tested = []
    for outcome in outcomes_doc.get("outcomes", []):
        scenario = outcome.get("scenario")
        if isinstance(scenario, dict) and "Mutant" in scenario:
            word = _OUTCOME_WORDS.get(outcome.get("summary"), str(outcome.get("summary")).lower())
            tested.append(TestedMutant(Mutant.from_cargo_mutants(scenario["Mutant"]), word))
    return tested


def _mutant_line(mutant: Mutant) -> str:
    return f"  {mutant.location()}  {mutant.function}: {mutant.mutation}"


def render_status(
    record: RunRecord, state: str, outcomes_doc: dict | None, config: MutationConfig, run_dir: Path
) -> list[str]:
    form = "changed functions" if record.form == FORM_CHANGED else "all production code"
    lines = [f"Mutation run {record.run_id}: {state}", f"  Form: {form}, commit {record.commit[:12]}"]
    if record.base:
        lines.append(f"  Base: {record.base[:12]} (merge-base); copied files: {len(record.copied)}, deleted: {len(record.deleted)}")
    if record.files:
        lines.append(f"  Files: {', '.join(record.files)}")
    if record.functions and record.form == FORM_CHANGED:
        lines.append(f"  Changed functions: {len(record.functions)} (listed in {run_dir / RUN_FILE})")
    elif record.functions:
        lines.append(f"  Functions: {', '.join(record.functions)}")
    lines += [f"  Results: {run_dir}", f"  Log: {run_dir / LOG_FILE}"]
    tested = tested_mutants(outcomes_doc or {})
    # cargo-mutants counts its total_mutants as it goes; the listed count is the run's total.
    total = record.mutants
    counts = {word: sum(1 for t in tested if t.outcome == word) for word in _OUTCOME_WORDS.values()}
    lines.append(
        f"  Progress: {len(tested)} of {total} mutants tested ("
        + ", ".join(f"{word} {count}" for word, count in counts.items())
        + ")"
    )
    if state == "running":
        return lines
    missed = [t.mutant for t in tested if t.outcome == "missed"]
    open_survivors = [m for m in missed if not config.is_accepted(m)]
    accepted = len(missed) - len(open_survivors)
    lines.append(f"Survivors: {len(open_survivors)}" + (f" ({accepted} accepted, not listed)" if accepted else ""))
    lines += [_mutant_line(m) for m in open_survivors]
    timeouts = [t.mutant for t in tested if t.outcome == "timeout"]
    if timeouts:
        rerun = "--all --file <its file>" if record.form == FORM_ALL else "--file <its file>"
        lines.append(f"Timeouts: {len(timeouts)} (a slot wait can cause one; run each again with `mutants start {rerun}`)")
        lines += [_mutant_line(m) for m in timeouts]
    return lines
