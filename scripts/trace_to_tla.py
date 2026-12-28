#!/usr/bin/env python3
"""Turn an NDJSON step log into the TLA+ module TraceLog, on stdout.

    python3 scripts/trace_to_tla.py <log.ndjson>

Each line is `{"step": <name>, "fields": {...}}`. The module defines `Log`, a sequence of the
records `[step |-> "name", fields |-> [...]]`. A field is an integer, a string, a boolean, a list
or an object. A key must be a TLA+ identifier. TLC 1.7.4 has no JSON module, so this script reads
the log.
"""

import json
import re
import sys

IDENTIFIER = re.compile(r"^(?=.*[A-Za-z])[A-Za-z0-9_]+$")


def tla(value, where):
    if isinstance(value, bool):
        return "TRUE" if value else "FALSE"
    if isinstance(value, int):
        return str(value)
    if isinstance(value, str):
        return json.dumps(value, ensure_ascii=True)
    if isinstance(value, list):
        return "<<" + ", ".join(tla(item, where) for item in value) + ">>"
    if isinstance(value, dict):
        if not value:
            return "[unused \\in {} |-> 0]"
        for key in value:
            if not IDENTIFIER.match(key):
                raise ValueError(f"{where}: the key {key!r} is not a TLA+ identifier")
        return "[" + ", ".join(f"{k} |-> {tla(v, where)}" for k, v in value.items()) + "]"
    raise ValueError(f"{where}: a {type(value).__name__} has no TLA+ form here")


def module(path):
    entries = []
    with open(path, encoding="utf-8") as log:
        for number, text in enumerate(log, start=1):
            if not text.strip():
                continue
            where = f"{path}:{number}"
            entry = json.loads(text)
            if not isinstance(entry, dict) or set(entry) != {"step", "fields"}:
                raise ValueError(f"{where}: a line is an object with `step` and `fields`")
            entries.append(tla(entry, where))
    body = ",\n  ".join(entries)
    return (
        "---- MODULE TraceLog ----\n"
        "\\* Written by scripts/trace_to_tla.py. Do not edit.\n"
        f"Log == <<\n  {body}\n>>\n====\n"
    )


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    try:
        sys.stdout.write(module(sys.argv[1]))
    except (OSError, ValueError) as error:
        sys.exit(f"trace_to_tla: {error}")
