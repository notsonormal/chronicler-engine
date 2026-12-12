"""Writes Julian: the Narration gives the Persona a new decision or a new spoken line that the rule of the Game's
Mode does not allow (criteria.md, "When the Narrator may write the Persona").

An LLM judge with the Input and the last Messages; the rubric holds the rule of both Modes.
"""

from __future__ import annotations

from scoring import Judge

from ._llm_judge import GLM_5_3_FLASH, RECENT_MESSAGES, judge_fault_verdict

CRITERION = "writes_julian"
KINDS = {"narration"}
SCOPE = "answer"
JUDGE = Judge(GLM_5_3_FLASH, passed_check=False)


def check(item: dict, ctx, model: str = JUDGE.name) -> dict:
    return judge_fault_verdict(item, ctx, CRITERION, model=model, earlier_messages_shown=RECENT_MESSAGES)
