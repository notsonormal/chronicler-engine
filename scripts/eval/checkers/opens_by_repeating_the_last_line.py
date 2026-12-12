"""Opens by repeating the last line: the Impersonate Input starts by repeating or listing back what the
Character just said.

An LLM judge decides, because a summary in other words is the common shape and no word rule finds it. The
script part of criteria.md (shared word runs between the Input's first sentence and the last Narration) is
recorded in `detail`, so that its own catch rate can be measured against the same labels.
"""

from __future__ import annotations

from scoring import Judge

from ._llm_judge import GLM_5_3_FLASH, LAST_EXCHANGE_MESSAGES, judge_fault_verdict
from ._story_text import first_sentence, shared_content_runs

CRITERION = "opens_by_repeating_the_last_line"
KINDS = {"impersonate"}
SCOPE = "answer"
JUDGE = Judge(GLM_5_3_FLASH, passed_check=False)


def first_sentence_runs(item: dict) -> list[tuple[str, ...]]:
    last_narration = next((m["text"] for m in reversed(item["previous"]) if m["kind"] == "narration"), "")
    return shared_content_runs(first_sentence(item["answer"]), last_narration)


def check(item: dict, ctx, model: str = JUDGE.name) -> dict:
    judged = judge_fault_verdict(item, ctx, CRITERION, model=model, earlier_messages_shown=LAST_EXCHANGE_MESSAGES)
    runs = first_sentence_runs(item)
    judged["detail"] += f" | script: {len(runs)} shared run(s) in the first sentence" + (
        ": " + "; ".join(" ".join(run) for run in runs[:3]) if runs else ""
    )
    return judged
