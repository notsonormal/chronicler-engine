"""Interactive Fiction Options are short bare-imperative Actions, not multi-clause prose.

Applies only in Interactive Fiction Mode; returns ``not_applicable`` in Novel Mode.
"""

from __future__ import annotations

import re

from scoring import Judge, NOT_APPLICABLE, SCRIPT, verdict

from ._options_parser import parse_options
from ._story_text import word_count

CRITERION = "options_short_action"
KINDS = {"options"}
SCOPE = "answer"
JUDGE = Judge(SCRIPT, passed_check=True)

IF_OPTION_MAX_WORDS = 20
SENTENCE_BREAK = re.compile(r"[.!?][\"'”’)]?\s+\S")
# The period of "Mrs." or of an initial such as "E." does not end a sentence.
ABBREVIATION_PERIOD = re.compile(r"\b(Mrs|Mr|Ms|Dr|St|[A-Z])\.")


def _non_imperative_subject(option: str, persona: str) -> str | None:
    stripped = option.lstrip(" \"'“‘")
    lower = stripped.lower()
    if re.match(r"^you(?:\b|['’])", lower):
        return "starts with 'You'"
    name = (persona or "").strip()
    if name and re.match(rf"^{re.escape(name.lower())}(?:\b|['’])", lower):
        return f"starts with '{name}'"
    return None


def check(item: dict, ctx) -> dict:
    if item["narrator_mode"] != "interactive_fiction":
        return verdict(invalid=NOT_APPLICABLE, detail="not applicable in Novel Mode")
    _, items, _ = parse_options(item["answer"])
    if not items:
        return verdict(invalid=NOT_APPLICABLE, detail="no parsed options")
    persona = item.get("persona", "")
    problems = []
    for index, option in enumerate(items, 1):
        words = word_count(option)
        if words > IF_OPTION_MAX_WORDS:
            problems.append(f"#{index} {words} words")
        if SENTENCE_BREAK.search(ABBREVIATION_PERIOD.sub(r"\1", option)):
            problems.append(f"#{index} multiple sentences")
        subject = _non_imperative_subject(option, persona)
        if subject:
            problems.append(f"#{index} {subject}")
    if problems:
        return verdict(fault=True, detail="script: " + ", ".join(problems))
    return verdict(fault=False, detail="script: short bare-imperative Actions")
