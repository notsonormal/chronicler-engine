"""The files of the eval loop: JSONL rows, JSON metadata files and their sha256 checksums.

Every JSONL file of a case set or a trial is written here, so a checksum taken of one
file is taken of the same serialization everywhere. A row is one JSON object per line,
with sorted keys and the text kept as it is (no ASCII escapes).
"""

from __future__ import annotations

import hashlib
import json
from datetime import datetime, timezone
from pathlib import Path

TIMESTAMP_FORMAT = "%Y-%m-%dT%H:%M:%SZ"


def sha256_of_text(text):
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def sha256_of_file(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def jsonl_line(row):
    return json.dumps(row, ensure_ascii=False, sort_keys=True) + "\n"


def jsonl_text(rows):
    return "".join(jsonl_line(row) for row in rows)


def write_jsonl(path, rows):
    Path(path).write_text(jsonl_text(rows), encoding="utf-8")


def append_jsonl(path, row):
    """The caller holds the lock of its workers: two threads must not write one file at once."""
    with open(path, "a", encoding="utf-8") as handle:
        handle.write(jsonl_line(row))


def read_jsonl(path):
    lines = Path(path).read_text(encoding="utf-8").splitlines()
    return [json.loads(line) for line in lines if line.strip()]


def read_jsonl_if_present(path):
    return read_jsonl(path) if Path(path).exists() else []


def write_json(path, data):
    Path(path).write_text(json.dumps(data, indent=1, ensure_ascii=False) + "\n", encoding="utf-8")


def read_json(path):
    return json.loads(Path(path).read_text(encoding="utf-8"))


def utc_timestamp_now():
    return datetime.now(timezone.utc).strftime(TIMESTAMP_FORMAT)


def epoch_of_utc_timestamp(text):
    return datetime.strptime(text, TIMESTAMP_FORMAT).replace(tzinfo=timezone.utc).timestamp()
