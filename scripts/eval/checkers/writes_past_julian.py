"""Writes past Julian: the Impersonate Input writes another Character's spoken line, or decides what another
Character does in the scene.

An LLM judge with the last Messages.
"""

from __future__ import annotations

from scoring import Judge

from ._llm_judge import GLM_5_3_FLASH, SCENE_MESSAGES, judge_fault_verdict

CRITERION = "writes_past_julian"
KINDS = {"impersonate"}
SCOPE = "answer"
JUDGE = Judge(GLM_5_3_FLASH, passed_check=False)


def check(item: dict, ctx, model: str = JUDGE.name) -> dict:
    return judge_fault_verdict(item, ctx, CRITERION, model=model, earlier_messages_shown=SCENE_MESSAGES)
