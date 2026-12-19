"""The end of each Objective in the stored run and in each version of a replay: the table of ticket 24.

``python scripts/eval/loop.py ends <trial folder>... --marks <marks.jsonl> [--out <file>]`` reads
trials of an ``objective`` case set (``objective-pk-girl-and``) and writes a table with one row
for each Objective of the set: its pack and key, its mark (``true_from`` and the last Message
of ``unclear``), the end in the stored run, and the end in each version and repeat of each trial.

The end in a version is the first case, in Message order, whose answer is "yes" (the answer of
``objective_scoring.read_objective_answers``, with the ``parts`` answers joined). The end in the
stored run is the Message where the engine marked the Objective done (``done_at`` of the pack's
``objectives.json``); it counts as the case of that Message. Each end is one of ``EARLY``,
``ON_TIME``, ``late by N Narrations``, ``MISSED`` and ``RIGHT_NO`` (``objective_scoring.classify_end``),
and the cell names the Message of the case. For a ``parts`` version the cell adds the Message of
the first "yes" of each part. A last table counts the ends of each version.
"""

from __future__ import annotations

import json
from collections import Counter
from pathlib import Path

import case_sets
import replay
import scoring
from errors import EvalError
from full_story import local_pack_folder
from objective_scoring import EARLY, MISSED, ON_TIME, RIGHT_NO, classify_end, end_of, read_objective_answers
from quantifier_cases import index_marks, normalize_pack

AFTER_THE_WINDOW = "late (after the window)"
NO_END = "no end"
END_KINDS = (EARLY, ON_TIME, "late", MISSED, RIGHT_NO)


class EndsError(EvalError):
    pass


def late_kind(kind):
    return "late" if kind.startswith("late by") or kind == AFTER_THE_WINDOW else kind


def objectives_of(cases):
    """The cases of each Objective of the set, in Message order: ``(pack, sentence)`` to ``[case]``."""
    groups = {}
    for case in cases:
        groups.setdefault((case["pack"], case["quantifier"]["objectives"]["1"]), []).append(case)
    return {key: sorted(group, key=lambda case: case["owner_entry"]) for key, group in groups.items()}


def stored_end(group, labels, done_at, true_from):
    """The case of the stored run's end, and what it is."""
    order = [case["case_id"] for case in group]
    if done_at is None:
        return None, classify_end(order, labels, None, true_from)
    case = next((case for case in group if case["owner_entry"] >= done_at), None)
    if case is None:
        return None, AFTER_THE_WINDOW
    return case["case_id"], classify_end(order, labels, case["case_id"], true_from)


def trial_columns(folder, case_set, prefix):
    trial, jobs = replay.read_trial(folder)
    if trial["case_set"]["name"] != case_set.name:
        raise EndsError(f"{folder} replays {trial['case_set']['name']}, not {case_set.name}")
    outputs = replay.read_outputs(folder)
    cases = {case["case_id"]: case for case in case_set.cases}
    requests = {job["id"]: job["messages"] for job in jobs}
    try:
        answers = read_objective_answers(cases, outputs, requests, scoring.invalid_reason)
    except EvalError as error:
        raise EndsError(f"{folder}: {error}") from error
    columns = {}
    for row in outputs:
        label = f"{prefix}{row['version']}" + (f" r{row['repeat']}" if trial["repeats"] > 1 else "")
        columns.setdefault(label, {})[row["case_id"]] = answers[row["id"]]["1"]
    return columns


def end_cell(group, labels, answers_of, true_from):
    """The kind of end and the cell of one Objective in one column.

    A column that holds some of the cases only (a smoke replay with ``--limit``) gives no end: the
    cell says how many cases it holds, and the counts leave it out.
    """
    order = [case["case_id"] for case in group]
    present = [case_id for case_id in order if case_id in answers_of]
    if len(present) != len(order):
        return None, "not replayed" if not present else f"partial, {len(present)} of {len(order)} cases"
    end = end_of(order, lambda case_id: answers_of[case_id].yes)
    kind = classify_end(order, labels, end, true_from)
    entry = {case["case_id"]: case["owner_entry"] for case in group}
    cell = kind if end is None else f"{kind} (Message {entry[end]})"
    last = answers_of[order[-1]].detail.get("parts")
    if last:
        firsts = ", ".join(
            f"{part}: {entry[state['first_yes']] if state['first_yes'] else '–'}" for part, state in last.items()
        )
        cell += f"; first yes of the parts, by Message: {firsts}"
    return kind, cell


def end_table(trial_folders, marks_rows):
    marks = index_marks(marks_rows)
    folders = [Path(folder).expanduser() for folder in trial_folders]
    first_trial, _ = replay.read_trial(folders[0])
    case_set = case_sets.load_case_set(first_trial["case_set"]["name"])
    if any(case["kind"] != "objective" for case in case_set.cases):
        raise EndsError(f"case set {case_set.name} does not hold objective cases")
    columns = {}
    for folder in folders:
        prefix = f"{folder.name}: " if len(folders) > 1 else ""
        for label, column in trial_columns(folder, case_set, prefix).items():
            if label in columns:
                raise EndsError(f"the column {label} appears twice")
            columns[label] = column
    labels = {case_id: label["done"]["1"] for case_id, label in case_set.labels.items()}
    header = ["Pack", "Objective", "Mark: true from, last unclear", "Stored run", *columns]
    rows, counts = [], {name: Counter() for name in ["Stored run", *columns]}
    for (pack, sentence), group in objectives_of(case_set.cases).items():
        true_from, unclear = marks[(normalize_pack(pack), sentence)]
        key = group[0]["objective_key"]
        record = json.loads((local_pack_folder(pack) / "objectives.json").read_text(encoding="utf-8"))
        done_at = next(objective["done_at"] for objective in record["objectives"] if objective["key"] == key)
        stored_case, stored_kind = stored_end(group, labels, done_at, true_from)
        stored_cell = stored_kind if done_at is None else f"{stored_kind} (Message {done_at})"
        counts["Stored run"][late_kind(stored_kind)] += 1
        cells = []
        for name, column in columns.items():
            kind, cell = end_cell(group, labels, column, true_from)
            if kind is not None:
                counts[name][late_kind(kind)] += 1
            cells.append(cell)
        mark = f"{true_from}, {max(unclear) if unclear else '–'}"
        rows.append(["/".join(Path(pack).parts[-3:]), f"`{key}`", mark, stored_cell, *cells])
    lines = [
        "# The end of each Objective",
        "",
        f"Case set `{case_set.name}`, {len(rows)} Objectives, {len(case_set.cases)} cases. "
        "The end is the first case, in Message order, whose answer is yes.",
        "",
        "| " + " | ".join(header) + " |",
        "|" + "---|" * len(header),
        *["| " + " | ".join(row) + " |" for row in rows],
        "",
        "## Counts",
        "",
        "| Version | " + " | ".join(END_KINDS) + " |",
        "|" + "---|" * (len(END_KINDS) + 1),
        *[f"| {name} | " + " | ".join(str(count[kind]) for kind in END_KINDS) + " |" for name, count in counts.items()],
    ]
    return "\n".join(lines) + "\n"
