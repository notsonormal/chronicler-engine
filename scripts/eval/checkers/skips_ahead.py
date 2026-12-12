"""Skips ahead: the Narration moves the Persona to another place, or through a span of time, that his Input
did not ask for.

One LLM judge decides both the move and the time skip. criteria.md names Jev for the move, but a checker item
carries no Room list, and "did the Input ask for this move" is a step of indirection, which Jev cannot do
(ticket 02, Part 1). The judge sees the Input and the last Messages.
"""

from __future__ import annotations

from scoring import Judge

from ._llm_judge import GLM_5_3_FLASH, LAST_EXCHANGE_MESSAGES, judge_fault_verdict

CRITERION = "skips_ahead"
KINDS = {"narration"}
SCOPE = "answer"
JUDGE = Judge(GLM_5_3_FLASH, passed_check=False)


def check(item: dict, ctx, model: str = JUDGE.name) -> dict:
    return judge_fault_verdict(item, ctx, CRITERION, model=model, earlier_messages_shown=LAST_EXCHANGE_MESSAGES)
