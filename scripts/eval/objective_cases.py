"""The ``objective`` case sets: the windows of the "and" Objectives and the early question.

``objective-pk-girl-and`` holds one case for each Narration (and event Narration) in the window of
each Objective that asks one of the sentences of the parts file (``and-parts.json``, a map of each
sentence to its endings: a list of endings, each a list of parts). The command::

    python scripts/eval/loop.py cases objective-and --parts <and-parts.json> --marks <marks.jsonl> \\
        --name <set name> --source-commit <commit> --source-commit-basis <how it is known>

The window of an Objective of a pack runs over the entries that are not Inputs after the Message
where it became current (``became_current`` of the pack's ``objectives.json``, ``start`` for the
Scenario), up to 5 Narrations after its mark. The mark is the later of ``true_from`` and the
last Message of ``unclear``; when ``true_from`` is null the window runs to the end of the run.
An Objective of a pack is found by its sentence: it is the Objective whose stored Quantifier
requests, between the Message where it became current and the Message where it was done, ask the
sentence as Objective ``1``. A sentence that no Objective, or two Objectives, of a pack asks
stops the command and names the pack.

Each case keeps its pack, its ``owner_entry`` (the id of the entry of the Narration), the
Objective's ``objective_key``, the sentence asked by id in ``quantifier.objectives`` (the field
``quantifier_cases.labels_from_marks`` reads) and its ``endings``. The labels come from the marks:
``cases labels <set> --marks <marks.jsonl>``.

``objective-pk-girl-early`` is built from a Quantifier set with ``cases objective-early``: each case
keeps its id, its pack and its ``owner_entry``, and asks two Objectives in the ``whole`` form, ``1``
(the sentence that the stored call asked) and ``2`` (``CASSIE_FREE``). The labels of the stored set
are copied as they are.

Both sets read the story from the stored narrator calls (``full_story.py``) and build the request
with ``objective_request.py``.
"""

from __future__ import annotations

import json
from pathlib import Path

from case_builders import case_dict
from case_sets import CaseSetError
from full_story import story_at
from objective_request import OBJECTIVE_KIND, objective_messages
from quantifier import map_of_request
from quantifier_cases import index_marks, normalize_pack, pack_from_home, usable_quantifier_calls

CASSIE_FREE = "Cassie is free."
NARRATIONS_AFTER_THE_MARK = 5
# The Quantifier's max_tokens in the stored PK Girl calls (known: ``quantifier-pk-girl-done-early``).
OBJECTIVE_MAX_TOKENS = 32768
NOT_REACHED = "not reached"
START = "start"


def read_parts(path):
    parts = json.loads(Path(path).expanduser().read_text(encoding="utf-8"))
    if not isinstance(parts, dict) or not parts:
        raise CaseSetError(f"{path}: a parts file is a JSON map of sentences to endings")
    for sentence, endings in parts.items():
        valid = isinstance(endings, list) and endings and all(
            isinstance(ending, list) and ending and all(isinstance(part, str) and part for part in ending)
            for ending in endings
        )
        if not valid:
            raise CaseSetError(f"{path}: the endings of {sentence!r} are a non-empty list of non-empty lists of parts")
    return parts


def objective_key_of(pack, objectives, sentence):
    """The key of the Objective of ``pack`` whose stored Quantifier requests ask ``sentence`` as Objective 1."""
    keys = set()
    for call in usable_quantifier_calls(pack):
        if map_of_request(call["system_prompt"], call["user_prompt"])["objectives"].get("1") != sentence:
            continue
        for objective in objectives:
            current = objective["became_current"]
            if current == NOT_REACHED:
                continue
            after = -1 if current == START else current
            if after < call["owner"] and (objective["done_at"] is None or call["owner"] <= objective["done_at"]):
                keys.add(objective["key"])
    if len(keys) != 1:
        raise CaseSetError(f"pack {pack.folder}: {len(keys)} Objectives ask {sentence!r} ({sorted(keys)}), not one")
    return keys.pop()


def window_entries(pack, objective, mark):
    current = objective["became_current"]
    after = -1 if current == START else current
    narrations = [entry for entry in pack.story if entry["message_type"] != "Input" and entry["id"] > after]
    if mark is None:
        return narrations
    later = [entry for entry in narrations if entry["id"] > mark]
    if len(later) <= NARRATIONS_AFTER_THE_MARK:
        return narrations
    last = later[NARRATIONS_AFTER_THE_MARK - 1]["id"]
    return [entry for entry in narrations if entry["id"] <= last]


def mark_entry_of(true_from, unclear):
    return None if true_from is None else max([true_from, *unclear])


def objective_case(case_id, pack, entry_id, objectives, key, endings, max_tokens):
    story = story_at(pack, entry_id)
    case = case_dict(
        case_id,
        OBJECTIVE_KIND,
        "objective",
        "/".join(Path(pack.folder).resolve().parts[-3:]),
        story.call_id,
        max_tokens,
        objective_messages(story, objectives),
        quantifier={"objectives": dict(objectives)},
    )
    case["owner_entry"] = entry_id
    case["pack"] = pack_from_home(pack.folder)
    case["objective_key"] = key
    if endings:
        case["endings"] = [list(ending) for ending in endings]
    return case


def build_and_cases(marks_rows, parts, load_pack):
    """One case for each Narration of the window of each (pack, "and" sentence) mark."""
    marks = index_marks(marks_rows)
    wanted = [row for row in marks_rows if row["done_when"] in parts]
    cases, packs, windows = [], {}, []
    for row in sorted(wanted, key=lambda row: (normalize_pack(row["pack"]), row["done_when"])):
        folder = Path(row["pack"]).expanduser()
        if folder not in packs:
            objectives = json.loads((folder / "objectives.json").read_text(encoding="utf-8"))["objectives"]
            packs[folder] = (load_pack(folder), objectives)
        pack, objectives = packs[folder]
        sentence = row["done_when"]
        key = objective_key_of(pack, objectives, sentence)
        objective = next(candidate for candidate in objectives if candidate["key"] == key)
        true_from, unclear = marks[(normalize_pack(row["pack"]), sentence)]
        entries = window_entries(pack, objective, mark_entry_of(true_from, sorted(unclear)))
        windows.append((str(folder), key, len(entries)))
        for entry in entries:
            cases.append(
                objective_case(f"c{len(cases) + 1:03d}", pack, entry["id"], {"1": sentence}, key, parts[sentence], OBJECTIVE_MAX_TOKENS)
            )
    return cases, windows


def build_early_cases(stored_cases, load_pack, pack_folder_of):
    """One case for each case of a stored Quantifier set, asking its sentence and ``CASSIE_FREE``, in the ``whole`` form."""
    cases, packs = [], {}
    for stored in stored_cases:
        folder = pack_folder_of(stored)
        if folder not in packs:
            packs[folder] = load_pack(folder)
        sentence = stored["quantifier"]["objectives"]["1"]
        case = objective_case(
            stored["case_id"], packs[folder], stored["owner_entry"], {"1": sentence, "2": CASSIE_FREE}, None, None, stored["max_tokens"]
        )
        case["selection"] = stored.get("selection")
        cases.append(case)
    return cases
