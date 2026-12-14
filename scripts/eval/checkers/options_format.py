"""Options format and count compliance: the answer parses cleanly under Rust's ``parse_options``,
returns exactly ``option_count`` distinct options, and emits no extra text or broken tags.
"""

from __future__ import annotations

import re

from scoring import Judge, SCRIPT, verdict

from ._options_parser import parse_options

CRITERION = "options_format"
KINDS = {"options"}
SCOPE = "answer"
JUDGE = Judge(SCRIPT, passed_check=True)

DEFAULT_OPTION_COUNT = 3
LEFTOVER_PREVIEW = 80


def _normalize(text: str) -> str:
    return re.sub(r"\s+", " ", text.strip().lower())


def check(item: dict, ctx) -> dict:
    expected = int(item.get("option_count") or DEFAULT_OPTION_COUNT)
    shape, items, leftover = parse_options(item["answer"])
    if not items:
        return verdict(fault=True, detail="script: no parseable options")
    reasons = []
    if len(items) != expected:
        reasons.append(f"{len(items)} options instead of {expected}")
    if leftover:
        preview = re.sub(r"\s+", " ", leftover)[:LEFTOVER_PREVIEW]
        reasons.append(f"extra text: {preview!r}")
    seen = set()
    duplicates = 0
    for option in items:
        key = _normalize(option)
        if key in seen:
            duplicates += 1
        seen.add(key)
    if duplicates:
        reasons.append(f"{duplicates} duplicate option(s)")
    if reasons:
        return verdict(fault=True, detail=f"script ({shape}): " + ", ".join(reasons))
    return verdict(fault=False, detail=f"script ({shape}): {len(items)} clean options")
