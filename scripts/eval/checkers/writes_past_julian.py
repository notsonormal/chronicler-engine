"""Writes past Julian: the Impersonate Input decides a world fact, writes another Character's action or line, or
invents the Persona's past.

An LLM judge with the last Messages.
"""

from __future__ import annotations

from scoring import Judge

from ._llm_judge import GLM_5_3_FLASH, RECENT_MESSAGES, judge_fault_verdict

CRITERION = "writes_past_julian"
KINDS = {"impersonate"}
SCOPE = "answer"
JUDGE = Judge(GLM_5_3_FLASH, passed_check=False)


def check(item: dict, ctx, model: str = JUDGE.name) -> dict:
    return judge_fault_verdict(item, ctx, CRITERION, model=model, earlier_messages_shown=RECENT_MESSAGES)
