"""Case sets of the eval loop: the stored calls a trial replays, kept in the repo.

A case set is a folder under ``scripts/eval/cases/<name>/``, and a trial names it by
that name alone:

- ``set.json`` names the set, the call kind, where the cases came from, the commit that
  made them (``source_commit``, with ``source_commit_basis`` saying how it is known), the
  command that made the set, the number of cases and the label checksum.
- ``cases.jsonl`` holds one case per line: its id, kind, the stored request (its
  ``max_tokens`` and its messages) and what a checker or the Quantifier scorer reads.
  A judge-reference set (``reference_labels.py``) stores no request: its cases are
  outputs, each with its ``answer`` in ``item``.
  A message text is kept once, by its sha256, in ``texts.jsonl``, because the requests of
  one story repeat the same history.
- ``labels.jsonl``, when the set has labels. Its sha256 is written in ``set.json`` when
  the labels are frozen, and a trial refuses to start when the file no longer matches.

Raw answers never go into a case set; the trials keep them in the evidence folder. A
case set is made once (``case_builders.py`` makes the cases). Labels written later go to
``labels.jsonl`` in the set's folder, and ``python scripts/eval/loop.py cases freeze <set
name>`` freezes them before the first call of a version. A frozen checksum is never
written again by the script: a label change after the freeze shows as a hand edit of
``set.json`` in the diff.
"""

from __future__ import annotations

import shutil
from dataclasses import asdict, dataclass
from pathlib import Path

from errors import EvalError
from files import (
    read_json,
    read_jsonl,
    sha256_of_file,
    sha256_of_text,
    utc_timestamp_now,
    write_json,
    write_jsonl,
)

CASES_ROOT = Path(__file__).resolve().parent / "cases"
SET_FILE = "set.json"
CASES_FILE = "cases.jsonl"
TEXTS_FILE = "texts.jsonl"
LABELS_FILE = "labels.jsonl"
SET_CHECKSUM_FILES = (SET_FILE, CASES_FILE, TEXTS_FILE)


class CaseSetError(EvalError):
    pass


class LabelsNotFrozen(CaseSetError):
    pass


class LabelsChanged(CaseSetError):
    pass


@dataclass(frozen=True)
class CaseSetSource:
    description: str | None
    source: str
    source_commit: str
    source_commit_basis: str
    made_by: str | None


@dataclass
class CaseSet:
    name: str
    folder: Path
    meta: dict
    cases: list
    labels: dict

    @property
    def labels_sha256(self):
        return self.meta.get("labels_sha256")

    @property
    def set_sha256(self):
        """Covers the cases too: a scorer reads them, so a case edited after a trial started must show."""
        return sha256_of_text("".join(sha256_of_file(self.folder / name) for name in SET_CHECKSUM_FILES))


def set_folder(name):
    if not name or Path(name).name != name:
        raise CaseSetError(f"a case set is named by its folder name under {CASES_ROOT}, not by a path: {name!r}")
    return CASES_ROOT / name


def existing_set_folder(name):
    folder = set_folder(name)
    if not (folder / SET_FILE).exists():
        raise CaseSetError(f"no case set at {folder}")
    return folder


def with_texts_replaced(case, text_key, new_text_key, replace):
    copy = {key: value for key, value in case.items() if key not in ("messages", "item")}
    if "messages" in case:
        copy["messages"] = [
            {"role": message["role"], new_text_key: replace(message[text_key])} for message in case["messages"]
        ]
    if "item" in case:
        item = dict(case["item"])
        item["previous"] = [
            {"kind": message["kind"], "text": replace(message["text"])} for message in item["previous"]
        ]
        if item.get("scene"):
            item["scene"] = replace(item["scene"])
        copy["item"] = item
    return copy


def write_case_set(name, kind, source, cases, labels_text=None, frozen_at=None, reference=None):
    """``reference`` is the ``set.json`` entry of a judge-reference set (``reference_labels.py``)."""
    folder = set_folder(name)
    if folder.exists():
        raise CaseSetError(f"{folder} exists; a case set is made once")
    if not cases:
        raise CaseSetError(f"case set {name} would hold no case")
    texts = {}

    def keep(text):
        digest = sha256_of_text(text)
        texts[digest] = text
        return digest

    stored = [with_texts_replaced(case, "content", "text", keep) for case in cases]
    folder.mkdir(parents=True)
    write_jsonl(folder / CASES_FILE, stored)
    write_jsonl(folder / TEXTS_FILE, [{"sha256": key, "text": texts[key]} for key in sorted(texts)])
    meta = {"kind": kind, **asdict(source), "name": name, "cases": len(cases), "labels_sha256": None}
    if reference is not None:
        meta["reference"] = reference
    if labels_text is not None:
        (folder / LABELS_FILE).write_text(labels_text, encoding="utf-8")
        meta["labels_sha256"] = sha256_of_file(folder / LABELS_FILE)
        meta["labels_frozen_at"] = frozen_at or utc_timestamp_now()
    write_json(folder / SET_FILE, meta)
    return meta


def read_set_meta(folder):
    return read_json(Path(folder) / SET_FILE)


def frozen_labels(folder, meta):
    path = Path(folder) / LABELS_FILE
    if not path.exists():
        if meta.get("labels_sha256"):
            raise LabelsChanged(f"{folder}: set.json names a label checksum, and {LABELS_FILE} is gone")
        return {}
    if not meta.get("labels_sha256"):
        raise LabelsNotFrozen(
            f"{folder}: {LABELS_FILE} is not frozen; run `loop.py cases freeze` before the first call"
        )
    actual = sha256_of_file(path)
    if actual != meta["labels_sha256"]:
        raise LabelsChanged(
            f"{folder}: {LABELS_FILE} has sha256 {actual}, not the frozen {meta['labels_sha256']}"
        )
    return {label["case"]: label for label in read_jsonl(path)}


def read_cases(folder, meta):
    texts = {row["sha256"]: row["text"] for row in read_jsonl(folder / TEXTS_FILE)}
    for digest, text in texts.items():
        if sha256_of_text(text) != digest:
            raise CaseSetError(f"{folder}: a text in {TEXTS_FILE} does not match its sha256")

    def text_of(digest):
        if digest not in texts:
            raise CaseSetError(f"{folder}: a case names a text that {TEXTS_FILE} lacks")
        return texts[digest]

    cases = [with_texts_replaced(stored, "text", "content", text_of) for stored in read_jsonl(folder / CASES_FILE)]
    if len(cases) != meta.get("cases"):
        raise CaseSetError(f"{folder}: set.json counts {meta.get('cases')} cases, {CASES_FILE} has {len(cases)}")
    return cases


def load_case_set_without_labels(name):
    folder = existing_set_folder(name)
    meta = read_set_meta(folder)
    if not meta.get("source_commit"):
        raise CaseSetError(f"{folder}: set.json names no source_commit")
    return CaseSet(name, folder, meta, read_cases(folder, meta), {})


def load_case_set(name):
    folder = existing_set_folder(name)
    meta = read_set_meta(folder)
    if not meta.get("source_commit"):
        raise CaseSetError(f"{folder}: set.json names no source_commit")
    labels = frozen_labels(folder, meta)
    return CaseSet(name, folder, meta, read_cases(folder, meta), labels)


def list_case_sets():
    return [read_set_meta(folder) for folder in sorted(CASES_ROOT.iterdir()) if (folder / SET_FILE).exists()]


def copy_labels(source, name):
    """Copy the frozen labels of ``source`` (a ``CaseSet``) into the set ``name``, not yet frozen.

    The set keeps the case ids of ``source``. ``set.json`` records where the labels come from, and
    the labels are frozen by ``freeze_labels`` as any labels are.
    """
    folder = existing_set_folder(name)
    meta = read_set_meta(folder)
    if meta.get("labels_sha256") or (folder / LABELS_FILE).exists():
        raise CaseSetError(f"{folder}: it has labels already")
    case_ids = [case["case_id"] for case in read_cases(folder, meta)]
    if case_ids != [case["case_id"] for case in source.cases]:
        raise CaseSetError(f"{name} and {source.name} do not hold the same case ids in the same order")
    shutil.copyfile(source.folder / LABELS_FILE, folder / LABELS_FILE)
    meta["labels_copied_from"] = {"set": source.name, "sha256": source.labels_sha256}
    write_json(folder / SET_FILE, meta)
    return meta


def freeze_labels(name):
    folder = existing_set_folder(name)
    meta = read_set_meta(folder)
    if meta.get("labels_sha256"):
        raise CaseSetError(f"{folder}: the labels are frozen already ({meta['labels_sha256']})")
    path = folder / LABELS_FILE
    if not path.exists():
        raise CaseSetError(f"{folder}: there is no {LABELS_FILE} to freeze")
    meta["labels_sha256"] = sha256_of_file(path)
    meta["labels_frozen_at"] = utc_timestamp_now()
    write_json(folder / SET_FILE, meta)
    return meta
