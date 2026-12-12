"""AI prose: one score, how much more the text leans on the five prose habits than plain prose would.

Jev, a score question with the comparison wording of ticket 02 (Part 2, Test 6: the worse version ranked
below the better in 10 of 10 Narrations), on the 4 levels criteria.md asks for, repeated JEV_REPEATS times
and averaged. The score runs from 0 to 3. It ranks two versions of a story; it is not a fault line.
"""

from __future__ import annotations

from scoring import Judge, verdict

from . import _jev

CRITERION = "ai_prose"
KINDS = {"narration", "impersonate"}
SCOPE = "answer"
JUDGE = Judge(_jev.JEV, passed_check=True)

AI_PROSE_QUESTION = (
    "Compare the text with plain, specific prose. How much more does the text lean on stock phrases, aphorisms, "
    "contrast frames such as 'not X, but Y', forced figures of speech, and comparisons of the form 'the way X "
    "does Y' than plain prose would?"
)
AI_PROSE_LEVELS = ["no more than plain prose", "a little more", "clearly more", "much more"]


def check(item: dict, ctx) -> dict:
    score = _jev.mean_score_answer(ctx, {"story_text": item["answer"]}, AI_PROSE_QUESTION, AI_PROSE_LEVELS)
    if score is None:
        return verdict(detail="a Jev repeat gave no score", invalid="jev_no_answer")
    return verdict(score=score, detail=f"jev: mean score {score:.2f} of 3 over {_jev.JEV_REPEATS} repeats")
