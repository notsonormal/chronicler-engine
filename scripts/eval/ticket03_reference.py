"""Make the judge-reference case set of prompt-evals ticket 03 (Options) from its evidence.

Two folders hold the inputs. The ticket 03 evidence folder
(``~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-03/``) holds ``planted/planted.jsonl``
(faults planted on purpose into unchanged Options answers, with those unchanged copies as controls) and
``blind-key.json`` (which pack and call each blind-reading item came from). The blind-reading folder
holds what judge-sonnet read without knowing the versions: ``chunks/options-*.jsonl`` (60 real Options
answers), ``scenes.json`` (the scene each was written for) and ``labels/options-*.jsonl``.

Each criterion keeps two kinds of labels, and both stand for themselves (``stands_for`` 1):

- Real answers: the reader judged all six criteria on every one, so every real answer has a label for
  every criterion, and the misses of each criterion can be estimated.
- Planted faults: a fault of one criterion, planted into an unchanged copy, labelled ``planted`` for
  that criterion only. The unchanged copies are cases of the set but carry no label, as in ticket 07.
"""

from __future__ import annotations

import json
from pathlib import Path

import reference_labels
from case_builders import scene_without_options_closing
from errors import EvalError
from files import read_jsonl

FAULT_NAMES = ("writes_outcome", "wrong_voice", "off_genre", "false_reference", "not_distinct")
CRITERIA = tuple(f"options_{name}" for name in FAULT_NAMES)
BLIND_READER = "judge-sonnet"
READERS = {
    BLIND_READER: "judge-sonnet (claude-sonnet-5-5), a blind reading of real Options answers: all six criteria judged on every answer, without the version that wrote it",
    reference_labels.PLANTED: "a fault planted on purpose into an unchanged copy (prompt-evals ticket 03, build_planted.py)",
}
UNSTRATIFIED = "-"
STORY_OF_PLANTED = "p203-planted"


class Ticket03Error(EvalError):
    pass


def _input_files(folder, blind_reading):
    blind_reading = Path(blind_reading).expanduser()
    return {
        "planted": folder / "planted/planted.jsonl",
        "blind_key": folder / "blind-key.json",
        "scenes": blind_reading / "scenes.json",
        "chunks": sorted((blind_reading / "chunks").glob("options-*.jsonl")),
        "labels": sorted((blind_reading / "labels").glob("options-*.jsonl")),
    }


def case_of(case_id, story, item):
    return {
        "case_id": case_id,
        "kind": "options",
        "story": story,
        "item": {
            "narrator_mode": item["narrator_mode"],
            "perspective": item["perspective"],
            "tense": item["tense"],
            "persona": item["persona"],
            "input": None,
            "previous": [{"kind": message["kind"], "text": message["text"]} for message in item["previous"]],
            "option_count": item["option_count"],
            "scene": item["scene"],
            "answer": item["answer"],
        },
    }


def real_cases_and_labels(table, paths):
    scenes = json.loads(paths["scenes"].read_text(encoding="utf-8"))
    key = json.loads(paths["blind_key"].read_text(encoding="utf-8"))
    labels = {row["id"]: row["faults"] for path in paths["labels"] for row in read_jsonl(path)}
    cases = []
    for path in paths["chunks"]:
        for row in read_jsonl(path):
            if row["id"] not in labels or row["id"] not in key:
                raise Ticket03Error(f"{row['id']} has no label or no entry in the blind key")
            scene = scenes[row["scene_id"]]
            pack = key[row["id"]]["_pack"]
            case_id = f"p203-real-{pack}-options-{key[row['id']]['_call_id']}"
            item = {
                "narrator_mode": scene["mode"],
                "perspective": scene["perspective"],
                "tense": scene["tense"],
                "persona": scene["persona"],
                "previous": [],
                "option_count": row["option_count"],
                "scene": scene["scene"],
                "answer": row["answer"],
            }
            cases.append(case_of(case_id, f"p203-{pack}", item))
            for name in FAULT_NAMES:
                fault = labels[row["id"]][name]
                table.add(case_id, f"options_{name}", fault, BLIND_READER, (BLIND_READER, UNSTRATIFIED, fault))
    return cases


def scene_of_planted(item):
    scene = scene_without_options_closing(item["scene"])
    return item["scene"] if scene is None else scene


def planted_cases_and_labels(table, planted_path):
    records = [record for record in read_jsonl(planted_path) if not record["planted_for"] or record["planted_for"] in CRITERIA]
    copies = {record["base"] for record in records if record["planted_for"]}
    kept = [record for record in records if record["planted_for"] or record["case_id"] in copies]
    for record in kept:
        if record["planted_for"]:
            table.add(
                record["case_id"],
                record["planted_for"],
                True,
                reference_labels.PLANTED,
                (reference_labels.PLANTED, UNSTRATIFIED),
                unchanged_copy=record["base"],
            )
            table.notes[record["case_id"]] = record["note"]
    return [
        case_of(record["case_id"], f"{STORY_OF_PLANTED}-{record['mode']}", {**record["item"], "scene": scene_of_planted(record["item"])})
        for record in kept
    ]


def build_ticket03_reference(folder, blind_reading, seed):
    paths = _input_files(Path(folder).expanduser(), blind_reading)
    table = reference_labels.LabelTable()
    cases = real_cases_and_labels(table, paths) + planted_cases_and_labels(table, paths["planted"])
    halves = reference_labels.assign_halves(table.entries(), seed)
    meta = {
        "split": {
            "seed": seed,
            "rule": "per criterion, labels grouped by reader and fault; each group shuffled and dealt to the halves in turn (reference_labels.assign_halves)",
        },
        "readers": READERS,
        "criteria": {criterion: criterion_meta(table, criterion) for criterion in CRITERIA},
        "inputs_sha256": {name: reference_labels.input_checksum(path) for name, path in paths.items()},
    }
    return cases, table.rows(halves), meta


def criterion_meta(table, criterion):
    labels = [criteria[criterion] for criteria in table.labels.values() if criterion in criteria]
    real = [label for label in labels if label["reader"] == BLIND_READER]
    faults = sum(label["fault"] for label in real)
    return {
        "misses_estimable": True,
        "note": f"all {len(real)} real answers are labelled by the blind reading ({faults} {'fault' if faults == 1 else 'faults'}), each standing for itself; "
        f"{len(labels) - len(real)} planted faults come with their unchanged copies",
    }
