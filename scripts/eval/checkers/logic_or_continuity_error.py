"""Logic or continuity error: a fact, number, time or person in the Narration conflicts with the Narration itself
or with the story before it.

An LLM judge with the whole earlier story, because a conflict can be with any earlier Message.
"""

from __future__ import annotations

from scoring import Judge

from ._llm_judge import GLM_5_3_FLASH, WHOLE_STORY, judge_fault_verdict

CRITERION = "logic_or_continuity_error"
KINDS = {"narration"}
SCOPE = "answer"
JUDGE = Judge(GLM_5_3_FLASH, passed_check=False)


def check(item: dict, ctx, model: str = JUDGE.name) -> dict:
    return judge_fault_verdict(item, ctx, CRITERION, model=model, earlier_messages_shown=WHOLE_STORY)
