"""Not a short Action (Interactive Fiction): the Impersonate Input is full prose instead of a short Action
as a player types one.

A script: more than SHORT_ACTION_MAX_WORDS words, more than one paragraph, or asterisks around actions
(ticket 01, I10). The 60-word limit was calibrated from Trial F's Interactive Fiction Actions (median 47
words, p75 54, against 128 median words for base prose, owner 2026-12-13). In a Novel Game the criterion
does not apply, and the Input passes.
"""

from __future__ import annotations

from scoring import Judge, SCRIPT, verdict

from ._story_text import word_count

CRITERION = "not_a_short_action"
KINDS = {"impersonate"}
SCOPE = "answer"
JUDGE = Judge(SCRIPT, passed_check=True)

SHORT_ACTION_MAX_WORDS = 60


def check(item: dict, ctx) -> dict:
    if item["narrator_mode"] != "interactive_fiction":
        return verdict(fault=False, detail="not applicable in Novel Mode")
    text = item["answer"].strip()
    reasons = []
    if word_count(text) > SHORT_ACTION_MAX_WORDS:
        reasons.append(f"{word_count(text)} words")
    if "\n\n" in text:
        reasons.append("more than one paragraph")
    if "*" in text:
        reasons.append("asterisks")
    return verdict(fault=bool(reasons), detail="script: " + (", ".join(reasons) or "a short Action"))
