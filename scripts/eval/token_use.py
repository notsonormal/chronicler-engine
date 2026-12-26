"""The token use of a trial's answers, per call kind: how much each kind reasons and writes.

``python scripts/eval/loop.py tokens <trial folder>`` prints one row per kind of the case
set: the requests and answers, the reasoning tokens (median, 90th percentile, largest),
the largest answer and the largest whole completion (reasoning plus answer), the finish
reasons, and how many answers would not fit the ``max_tokens`` that the stored request
sent. A trial that sends a higher ``--max-tokens`` measures how much room each kind needs.

The completion is the provider's ``completion_tokens``, and the answer is the completion
without its ``reasoning_tokens``. A provider failure row has no usage and is left out.
"""

from __future__ import annotations

import math
import statistics
from dataclasses import dataclass

from replay import failed_at_provider, is_skipped


def reasoning_and_answer_tokens(row):
    usage = (row.get("response") or {}).get("usage") or {}
    completion = usage.get("completion_tokens") or 0
    reasoning = row.get("reasoning_tokens") or 0
    return reasoning, completion - reasoning


def nearest_rank(values, part):
    ordered = sorted(values)
    return ordered[max(math.ceil(part * len(ordered)), 1) - 1]


@dataclass
class KindUse:
    kind: str
    requests: int
    answers: int
    reasoning_median: float
    reasoning_p90: int
    largest_reasoning: int
    largest_answer: int
    largest_completion: int
    finish_reasons: dict
    stored_max_tokens: tuple
    over_stored_max_tokens: int

    def row(self):
        finishes = ", ".join(f"{reason} {count}" for reason, count in sorted(self.finish_reasons.items()))
        budgets = "/".join(str(value) for value in self.stored_max_tokens)
        return (
            f"| {self.kind} | {self.requests} | {self.answers} | {self.reasoning_median:g} | {self.reasoning_p90} "
            f"| {self.largest_reasoning} | {self.largest_answer} | {self.largest_completion} | {finishes} "
            f"| {budgets} | {self.over_stored_max_tokens} |"
        )


HEADER = (
    "| kind | requests | answers | reasoning median | reasoning p90 | reasoning largest | answer largest "
    "| completion largest | finish reasons | stored max_tokens | over the stored max_tokens |\n"
    "|---|---|---|---|---|---|---|---|---|---|---|"
)


def kind_use(case_set, outputs):
    cases = {case["case_id"]: case for case in case_set.cases}
    by_kind = {}
    for row in outputs:
        if failed_at_provider(row) or is_skipped(row):
            continue
        by_kind.setdefault(cases[row["case_id"]]["kind"], []).append(row)
    uses = []
    for kind, rows in sorted(by_kind.items()):
        spent = [reasoning_and_answer_tokens(row) for row in rows]
        reasoning = [tokens for tokens, _ in spent]
        stored = [cases[row["case_id"]]["max_tokens"] for row in rows]
        finishes = {}
        for row in rows:
            finishes[row["finish_reason"]] = finishes.get(row["finish_reason"], 0) + 1
        uses.append(
            KindUse(
                kind=kind,
                requests=len({row["case_id"] for row in rows}),
                answers=len(rows),
                reasoning_median=statistics.median(reasoning),
                reasoning_p90=nearest_rank(reasoning, 0.9),
                largest_reasoning=max(reasoning),
                largest_answer=max(answer for _, answer in spent),
                largest_completion=max(sum(pair) for pair in spent),
                finish_reasons=finishes,
                stored_max_tokens=tuple(sorted(set(stored))),
                over_stored_max_tokens=sum(
                    1 for (r, a), budget in zip(spent, stored) if budget is not None and r + a > budget
                ),
            )
        )
    return uses


def report_lines(uses):
    return [HEADER, *(use.row() for use in uses)]
