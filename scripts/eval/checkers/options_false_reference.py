"""False reference: an Option refers to something the scene shows did not happen or was not said, or acts against a fact in the scene.

An LLM judge (ticket 03 of prompt-evals-2) that reads the whole set of Options against the scene the Options
writer saw; the rubric holds the fault definition, ticket 14's blind reading.
"""

from __future__ import annotations

from scoring import Judge

from ._llm_judge import GLM_5_3_FLASH
from ._options_judge import judge_options_verdict

CRITERION = "options_false_reference"
KINDS = {"options"}
SCOPE = "answer"
JUDGE = Judge(GLM_5_3_FLASH, passed_check=False)


def check(item: dict, ctx, model: str = JUDGE.name) -> dict:
    return judge_options_verdict(item, ctx, CRITERION, model=model)
