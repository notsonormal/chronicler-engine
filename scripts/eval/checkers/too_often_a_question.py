"""Too often a question (per story): the share of a story's Impersonate Inputs that end on a question.

A script reads the last sentence of each Input (`ends_on_question`). One question is fine, so the verdict is
the rate as a score, with no fault line: the eval loop compares the rates of two prompt versions.
"""

from __future__ import annotations

from scoring import Judge, SCRIPT, verdict

from ._story_text import ends_on_question

CRITERION = "too_often_a_question"
KINDS = {"impersonate"}
SCOPE = "story"
JUDGE = Judge(SCRIPT, passed_check=True)


def check(item: dict, ctx) -> dict:
    answers = item["answers"]
    questions = sum(ends_on_question(answer) for answer in answers)
    return verdict(score=questions / len(answers), detail=f"script: {questions} of {len(answers)} end on a question")
