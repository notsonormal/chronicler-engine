"""Make the judge-reference case set of prompt-evals ticket 07 from its evidence folder.

The folder is ``~/.local/share/chronicler-evidence/prompt-evals/ticket-07/``. It holds the
outputs as checker items (``items-t01.jsonl``: 403 outputs of ticket 01 with their whole
earlier story; ``items-t02.jsonl``: ticket 02's tense cases; ``items-par.jsonl``: the 180
Narrations of the parroting trial; ``planted.jsonl``: the planted faults), the labels of
judge-opus (``opus-labels/*.jsonl``, the first run; ``opus-review/labels.jsonl`` with
``list.jsonl`` and ``key.json``, step 2), and the verdicts of the two cheap judges
(``run/results/real.jsonl``), which chose what step 2 read. The parroting trial's labels
are in the sibling folder ``parroting-trial/labels/labels.jsonl``.

Which labels a criterion keeps, and what each stands for (``reference_labels.py``):

- Logic or continuity error and False reference keep only the step 2 labels, because the
  first-run reader saw at most 6 earlier Messages. Step 2 read only the outputs that a
  cheap judge flagged, so their misses cannot be estimated.
- The other criteria that step 2 read split the pool into the outputs that either cheap
  judge flagged (or left without a verdict), which are all labelled, and the outputs both
  call clean, of which only the first-run sample is labelled. A first-run label in that
  clean stratum stands for the stratum's size divided by the number labelled in it.
- Parroting keeps the first-run labels and every parroting-trial label; Wrong tense keeps
  the first-run labels and ticket 02's. Each stands for itself.
- Each planted fault of these criteria is a label too, with its unchanged copy.
"""

from __future__ import annotations

import json
from pathlib import Path

import reference_labels
from errors import EvalError
from files import read_jsonl, sha256_of_file

NARRATION_CRITERIA = (
    "skips_ahead",
    "logic_or_continuity_error",
    "garbled_sentence",
    "tells_the_whole_mystery",
    "writes_julian",
    "parroting",
    "wrong_tense",
)
IMPERSONATE_CRITERIA = ("opens_by_repeating_the_last_line", "false_reference", "writes_past_julian")
CRITERIA_OF_KIND = {"narration": NARRATION_CRITERIA, "impersonate": IMPERSONATE_CRITERIA}
WHOLE_STORY_ONLY = frozenset({"logic_or_continuity_error", "false_reference"})
NOT_READ_IN_STEP_2 = frozenset({"parroting", "wrong_tense"})
CHEAP_JUDGES = ("hy4-flash", "glm-5.3-flash")
FIRST_RUN = "opus-first-run"
STEP_2 = "opus-whole-story"
TICKET_02 = "ticket-02"
PARROTING_TRIAL = "parroting-trial"
READERS = {
    FIRST_RUN: "judge-opus, first run of prompt-evals ticket 07: saw at most the last 6 earlier Messages",
    STEP_2: "judge-opus, step 2 of prompt-evals ticket 07: saw the whole earlier story when the criterion needs it",
    TICKET_02: "the frozen tense labels of prompt-evals ticket 02",
    PARROTING_TRIAL: "judge-opus, the parroting trial: every Narration of that trial",
    reference_labels.PLANTED: "a fault planted on purpose into an unchanged copy (prompt-evals ticket 07, build_planted.py)",
}
FLAGGED = "flagged"
BOTH_CLEAN = "both-clean"
UNSTRATIFIED = "-"
TENSE_PLANTED_SUBTYPES = frozenset({"whole-present", "present-slip", "whole-past", "past-slip"})
TENSE_REAL_SUBTYPES = frozenset({"real-present", "real-past"})


class Ticket07Error(EvalError):
    pass


def _input_files(folder):
    return {
        "ticket01_items": folder / "items-t01.jsonl",
        "ticket02_items": folder / "items-t02.jsonl",
        "parroting_trial_items": folder / "items-par.jsonl",
        "planted": folder / "planted.jsonl",
        "first_run": sorted((folder / "opus-labels").glob("*.jsonl")),
        "step_2_labels": folder / "opus-review/labels.jsonl",
        "step_2_list": folder / "opus-review/list.jsonl",
        "step_2_key": folder / "opus-review/key.json",
        "cheap_verdicts": folder / "run/results/real.jsonl",
        "parroting_trial": folder.parent / "parroting-trial/labels/labels.jsonl",
    }


def case_of(item, story):
    return {
        "case_id": item["case_id"],
        "kind": item["kind"],
        "story": story,
        "item": {
            "narrator_mode": item["mode"],
            "perspective": item["person"],
            "tense": item["tense"],
            "persona": item["persona"],
            "input": item.get("input"),
            "previous": [{"kind": message["kind"], "text": message["text"]} for message in item.get("previous") or []],
            "answer": item["answer"],
        },
    }


def story_of_ticket01(case_id):
    """``pt16-s1-0`` belongs to story ``pt16-s1``; ``ap3-07`` to ``ap3``."""
    parts = case_id.split("-")
    return "-".join(parts[:2]) if case_id.startswith("pt") else parts[0]


class LabelTable:
    def __init__(self):
        self.labels = {}
        self.notes = {}

    def add(self, case, criterion, fault, reader, group, stands_for=1.0, unchanged_copy=None):
        if not isinstance(fault, bool):
            raise Ticket07Error(f"label of {case} for {criterion} is {fault!r}, not true or false")
        label = {"fault": fault, "reader": reader, "stands_for": stands_for, "group": group}
        if unchanged_copy:
            label["unchanged_copy"] = unchanged_copy
        self.labels.setdefault(case, {})[criterion] = label

    def entries(self):
        return [(criterion, case, label["group"]) for case, criterion_labels in self.labels.items() for criterion, label in criterion_labels.items()]

    def rows(self, halves):
        rows = []
        for case in sorted(self.labels):
            reference = {}
            for criterion, label in sorted(self.labels[case].items()):
                kept = {key: value for key, value in label.items() if key != "group"}
                reference[criterion] = {**kept, "half": halves[(criterion, case)]}
            rows.append({"case": case, "reference": reference, "note": self.notes.get(case, "")})
        return rows


def cheap_verdicts(path):
    verdicts = {}
    for row in read_jsonl(path):
        if row["model"] in CHEAP_JUDGES:
            verdicts.setdefault((row["criterion"], row["case_id"]), {})[row["model"]] = row["verdict"]["fault"]
    return verdicts


def both_clean(verdicts, criterion, case_id):
    found = verdicts.get((criterion, case_id), {})
    return all(found.get(model) is False for model in CHEAP_JUDGES)


def build_ticket07_reference(folder, seed):
    """Returns ``(cases, label rows, reference meta)`` for ``case_sets.write_case_set``."""
    folder = Path(folder).expanduser()
    paths = _input_files(folder)
    ticket01_items = {item["case_id"]: item for item in read_jsonl(paths["ticket01_items"])}
    ticket02_items = [item for item in read_jsonl(paths["ticket02_items"]) if item["q"] == "tense"]
    parroting_trial_items = {
        item["case_id"]: item for item in read_jsonl(paths["parroting_trial_items"]) if "~" not in item["case_id"]
    }
    planted_items = [item for item in read_jsonl(paths["planted"]) if item["planted_for"] in NARRATION_CRITERIA + IMPERSONATE_CRITERIA]
    first_run = {row["id"]: row for path in paths["first_run"] for row in read_jsonl(path)}
    case_of_record = json.loads(paths["step_2_key"].read_text(encoding="utf-8"))
    criteria_of_record = {row["id"]: row["criteria"] for row in read_jsonl(paths["step_2_list"])}
    step_2 = {
        case_of_record[row["id"]]: {criterion: row[criterion] for criterion in criteria_of_record[row["id"]] if criterion in row}
        for row in read_jsonl(paths["step_2_labels"])
    }
    trial_labels = {row["id"]: row for row in read_jsonl(paths["parroting_trial"])}
    verdicts = cheap_verdicts(paths["cheap_verdicts"])

    table = LabelTable()
    criteria_meta = {}
    for kind, criteria in CRITERIA_OF_KIND.items():
        pool = sorted(case_id for case_id, item in ticket01_items.items() if item["kind"] == kind)
        for criterion in criteria:
            criteria_meta[criterion] = add_real_labels(table, criterion, pool, first_run, step_2, verdicts)
    criteria_meta["parroting"]["note"] += " and every Narration of the parroting trial"
    criteria_meta["wrong_tense"]["note"] += " and ticket 02's tense cases"
    for case_id, item in parroting_trial_items.items():
        table.add(case_id, "parroting", bool(trial_labels[case_id[len("par-"):]]["parroting"]), PARROTING_TRIAL, (PARROTING_TRIAL, UNSTRATIFIED))
    for item in ticket02_items:
        if item["subtype"] in TENSE_REAL_SUBTYPES:
            table.add(item["case_id"], "wrong_tense", item["label"]["tense"] != item["tense"], TICKET_02, (TICKET_02, UNSTRATIFIED))
        elif item["subtype"] in TENSE_PLANTED_SUBTYPES:
            table.add(item["case_id"], "wrong_tense", True, reference_labels.PLANTED, (reference_labels.PLANTED, UNSTRATIFIED))
    for item in planted_items:
        table.add(item["case_id"], item["planted_for"], True, reference_labels.PLANTED, (reference_labels.PLANTED, UNSTRATIFIED), unchanged_copy=item["base"])
    for case_id, row in first_run.items():
        table.notes[case_id] = row.get("note") or ""
    for case_id in step_2:
        table.notes.setdefault(case_id, "")

    halves = reference_labels.assign_halves(table.entries(), seed)
    rows = table.rows(halves)
    copies = {label["unchanged_copy"] for row in rows for label in row["reference"].values() if label.get("unchanged_copy")}
    items = {
        **ticket01_items,
        **parroting_trial_items,
        **{item["case_id"]: item for item in ticket02_items},
        **{item["case_id"]: item for item in planted_items},
    }
    needed = sorted({row["case"] for row in rows} | copies)
    missing = [case_id for case_id in needed if case_id not in items]
    if missing:
        raise Ticket07Error(f"labels name cases that no items file holds: {missing[:5]}")
    cases = [case_of(items[case_id], story_for(case_id)) for case_id in needed]
    meta = {
        "split": {
            "seed": seed,
            "rule": "per criterion, labels grouped by reader, stratum and fault; each group shuffled and dealt to the halves in turn (reference_labels.assign_halves)",
        },
        "readers": READERS,
        "criteria": criteria_meta,
        "inputs_sha256": {name: input_checksum(path) for name, path in paths.items()},
    }
    return cases, rows, meta


def story_for(case_id):
    base = case_id.split("~")[0]
    if base.startswith("par-"):
        return "parroting-trial"
    if base.startswith(("P-", "T-")) or "-" not in base:
        return "ticket-02"
    return story_of_ticket01(base)


def input_checksum(path):
    if isinstance(path, list):
        return {item.name: sha256_of_file(item) for item in path}
    return sha256_of_file(path)


def add_real_labels(table, criterion, pool, first_run, step_2, verdicts):
    first_run_faults = {
        case_id: first_run[case_id][criterion] for case_id in pool if case_id in first_run and first_run[case_id].get(criterion) is not None
    }
    whole_story_faults = {case_id: step_2[case_id][criterion] for case_id in pool if criterion in step_2.get(case_id, {})}
    if criterion in WHOLE_STORY_ONLY:
        for case_id, fault in whole_story_faults.items():
            table.add(case_id, criterion, bool(fault), STEP_2, (STEP_2, FLAGGED, bool(fault)))
        return {
            "misses_estimable": False,
            "note": f"only the {len(whole_story_faults)} step 2 labels, which saw the whole story and cover only outputs a cheap judge flagged; "
            f"{len(pool) - len(whole_story_faults)} of {len(pool)} outputs have no whole-story label",
        }
    if criterion in NOT_READ_IN_STEP_2:
        for case_id, fault in first_run_faults.items():
            table.add(case_id, criterion, bool(fault), FIRST_RUN, (FIRST_RUN, UNSTRATIFIED, bool(fault)))
        return {
            "misses_estimable": True,
            "note": f"step 2 did not read this criterion; each label stands for itself: the {len(first_run_faults)} first-run labels",
        }
    clean = [case_id for case_id in pool if both_clean(verdicts, criterion, case_id)]
    flagged = [case_id for case_id in pool if not both_clean(verdicts, criterion, case_id)]
    unlabelled = [case_id for case_id in flagged if case_id not in first_run_faults and case_id not in whole_story_faults]
    if unlabelled:
        raise Ticket07Error(f"{criterion}: {len(unlabelled)} outputs a cheap judge flagged have no label, e.g. {unlabelled[0]}")
    clean_labelled = [case_id for case_id in clean if case_id in first_run_faults]
    stands_for = len(clean) / len(clean_labelled) if clean_labelled else 1.0
    for case_id in flagged:
        reader, fault = (FIRST_RUN, first_run_faults[case_id]) if case_id in first_run_faults else (STEP_2, whole_story_faults[case_id])
        table.add(case_id, criterion, bool(fault), reader, (reader, FLAGGED, bool(fault)))
    for case_id in clean_labelled:
        table.add(
            case_id,
            criterion,
            bool(first_run_faults[case_id]),
            FIRST_RUN,
            (FIRST_RUN, BOTH_CLEAN, bool(first_run_faults[case_id])),
            stands_for=round(stands_for, 4),
        )
    return {
        "misses_estimable": True,
        "note": f"every one of the {len(flagged)} outputs a cheap judge flagged is labelled; the {len(clean)} both call clean are "
        f"represented by the {len(clean_labelled)} first-run labels among them (each stands for {stands_for:.2f})",
    }
