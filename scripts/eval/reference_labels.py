"""Reference labels: what a trusted reader said about real outputs, frozen in a judge-reference case set.

A judge-reference case set (``set.json`` kind ``judge-reference``) holds outputs, not requests.
The ``item`` of each case carries its ``answer`` already, so the set is never replayed
(``loop.py run`` refuses it); ``loop.py agreement`` scores a checker against it
(``agreement.py``). Its ``labels.jsonl`` holds one row per case:

    {"case": "pt16-s1-0", "note": "...", "reference": {"skips_ahead": {"fault": true,
     "reader": "opus-whole-story", "half": "held-out", "stands_for": 1.0}}}

- ``reader`` names who gave the label (``ticket07_reference.READERS``). A planted fault has the reader
  ``planted`` and names, in ``unchanged_copy``, the case of the output the fault was
  planted into; that output is a case of the set too, so the false alarms can be counted.
- ``half`` is ``tuning`` or ``held-out``. A rubric or a judge model is tuned on the tuning
  half and reported on the held-out half only. The split is made once, when the set is
  made and before any rubric changes (``assign_halves``).
- ``stands_for`` is the number of outputs of the pool that the label stands for. A label
  on an output that was read because a judge flagged it stands for itself (1). A label on
  a sampled output stands for its share of the stratum it was drawn from, so that the
  misses can be estimated over the whole pool.

``set.json`` carries ``reference``: the split seed and rule, what each reader saw, and per
criterion whether the misses can be estimated (``misses_estimable``) with a ``note``.
"""

from __future__ import annotations

import random
from dataclasses import dataclass

from errors import EvalError
from files import sha256_of_file

KIND = "judge-reference"
TUNING = "tuning"
HELD_OUT = "held-out"
BOTH_HALVES = "all"
HALVES = (TUNING, HELD_OUT)
PLANTED = "planted"


class ReferenceSetError(EvalError):
    pass


@dataclass(frozen=True)
class ReferenceLabel:
    case: str
    criterion: str
    fault: bool
    reader: str
    half: str
    stands_for: float = 1.0
    unchanged_copy: str | None = None

    @property
    def planted(self):
        return self.reader == PLANTED


def reference_of(case_set):
    if case_set.meta.get("kind") != KIND or "reference" not in case_set.meta:
        raise ReferenceSetError(f"case set {case_set.name} is not a {KIND} set; it holds no reference labels")
    return case_set.meta["reference"]


def criterion_reference(case_set, criterion):
    criteria = reference_of(case_set)["criteria"]
    if criterion not in criteria:
        raise ReferenceSetError(f"case set {case_set.name} has no reference labels for {criterion}; it has {sorted(criteria)}")
    return criteria[criterion]


def labels_for(case_set, criterion, half):
    if half not in (*HALVES, BOTH_HALVES):
        raise ReferenceSetError(f"half {half!r} is not one of {', '.join((*HALVES, BOTH_HALVES))}")
    criterion_reference(case_set, criterion)
    labels = []
    for case_id, row in sorted(case_set.labels.items()):
        label = row["reference"].get(criterion)
        if label is None or (half != BOTH_HALVES and label["half"] != half):
            continue
        labels.append(
            ReferenceLabel(
                case=case_id,
                criterion=criterion,
                fault=label["fault"],
                reader=label["reader"],
                half=label["half"],
                stands_for=label.get("stands_for", 1.0),
                unchanged_copy=label.get("unchanged_copy"),
            )
        )
    return labels


def assign_halves(entries, seed):
    """``entries`` are ``(criterion, case, group)``; returns ``{(criterion, case): half}``.

    The deal's position carries over from one group to the next, so an odd group does not always
    give its extra label to the same half.
    """
    groups = {}
    for criterion, case, group in entries:
        groups.setdefault(criterion, {}).setdefault(group, []).append(case)
    halves = {}
    for criterion in sorted(groups):
        dealt = 0
        for group in sorted(groups[criterion]):
            cases = sorted(groups[criterion][group])
            random.Random(f"{seed}|{criterion}|{group}").shuffle(cases)
            for case in cases:
                halves[(criterion, case)] = HALVES[dealt % 2]
                dealt += 1
    return halves


class LabelTable:
    def __init__(self):
        self.labels = {}
        self.notes = {}

    def add(self, case, criterion, fault, reader, group, stands_for=1.0, unchanged_copy=None):
        if not isinstance(fault, bool):
            raise ReferenceSetError(f"label of {case} for {criterion} is {fault!r}, not true or false")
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


def input_checksum(path):
    if isinstance(path, list):
        return {item.name: sha256_of_file(item) for item in path}
    return sha256_of_file(path)
