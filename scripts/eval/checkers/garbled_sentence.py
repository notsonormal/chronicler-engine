"""Garbled sentence: the grammar or meaning of a sentence in the Narration breaks, so the reader must guess what
it says.

An LLM judge. It sees the Input and the last Messages, so that a reference to them does not read as garbled.
"""

from __future__ import annotations

from scoring import Judge

from ._llm_judge import GLM_5_3_FLASH, LAST_EXCHANGE_MESSAGES, judge_fault_verdict

CRITERION = "garbled_sentence"
KINDS = {"narration"}
SCOPE = "answer"
JUDGE = Judge(GLM_5_3_FLASH, passed_check=False)


def check(item: dict, ctx, model: str = JUDGE.name) -> dict:
    return judge_fault_verdict(item, ctx, CRITERION, model=model, earlier_messages_shown=LAST_EXCHANGE_MESSAGES)
