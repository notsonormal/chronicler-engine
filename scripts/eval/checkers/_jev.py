"""Jev calls the checkers share: repeated nouls and a repeated score, averaged.

Jev is always repeated, because the same request can give a different answer (ticket 02, Part 1). The
trial context (``trial_context.py``) owns the shape of the Jev questions.
"""

from __future__ import annotations

import statistics

JEV = "jev"
JEV_REPEATS = 3


def mean_noul_answers(ctx, state: dict, nouls: dict[str, str], repeats: int = JEV_REPEATS) -> dict[str, float] | None:
    values: dict[str, list[float]] = {name: [] for name in nouls}
    for _ in range(repeats):
        answers = ctx.jev(state, None, nouls=nouls) or {}
        for name in nouls:
            probability = (answers.get(name) or {}).get("noul")
            if not isinstance(probability, (int, float)):
                return None
            values[name].append(float(probability))
    return {name: statistics.mean(found) for name, found in values.items()}


def mean_score_answer(ctx, state: dict, question: str, levels: list[str], repeats: int = JEV_REPEATS) -> float | None:
    """The mean Jev score over the repeats; Jev scores an answer from 0 to len(levels) - 1."""
    scores = []
    for _ in range(repeats):
        answers = ctx.jev(state, question, choices=levels) or {}
        score = (answers.get("answer") or {}).get("score")
        if not isinstance(score, (int, float)):
            return None
        scores.append(float(score))
    return statistics.mean(scores)
