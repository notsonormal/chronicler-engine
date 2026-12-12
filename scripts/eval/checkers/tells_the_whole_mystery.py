"""Tells the whole mystery: a Character gives the full answer to a mystery in one turn.

An LLM judge with the Input and the last Messages.
"""

from __future__ import annotations

from scoring import Judge

from ._llm_judge import GLM_5_3_FLASH, RECENT_MESSAGES, judge_fault_verdict

CRITERION = "tells_the_whole_mystery"
KINDS = {"narration"}
SCOPE = "answer"
JUDGE = Judge(GLM_5_3_FLASH, passed_check=False)


def check(item: dict, ctx, model: str = JUDGE.name) -> dict:
    return judge_fault_verdict(item, ctx, CRITERION, model=model, earlier_messages_shown=RECENT_MESSAGES)
