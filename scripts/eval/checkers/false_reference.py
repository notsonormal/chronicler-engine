"""False reference: in an Impersonate Input the Persona refers to something that the page shows did not happen
or was not said, or acts against a fact on the page.

An LLM judge with the whole earlier story, because the reference can be to any earlier Message.
"""

from __future__ import annotations

from scoring import Judge

from ._llm_judge import GLM_5_3_FLASH, WHOLE_STORY, judge_fault_verdict

CRITERION = "false_reference"
KINDS = {"impersonate"}
SCOPE = "answer"
JUDGE = Judge(GLM_5_3_FLASH, passed_check=False)


def check(item: dict, ctx, model: str = JUDGE.name) -> dict:
    return judge_fault_verdict(item, ctx, CRITERION, model=model, earlier_messages_shown=WHOLE_STORY)
