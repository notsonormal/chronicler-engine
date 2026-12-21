"""The chains of an ``objective`` replay that stops asking after each Objective's first "yes".

An ``objective`` case asks the Objectives in ``quantifier.objectives``; its pack and
``owner_entry`` place it in one chain for each Objective of one version and one repeat.
``build_plan`` groups the frozen jobs into those chains, in Message order. ``ChainPlan.is_yes``
reads whether one stored answer says "yes" for the Objective of its chain through the same
answer reader and invalid reason as the table of ends: an invalid or unreadable answer is not
a "yes".
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Callable, NamedTuple

from objective_scoring import read_objective_answers
from scoring import invalid_reason


class ObjectiveChain(NamedTuple):
    pack: str
    objective_id: str
    sentence: str
    version: str
    repeat: int


@dataclass(frozen=True)
class ChainPlan:
    chains: dict
    job_chains: dict
    positions: dict
    is_yes: Callable


def build_plan(case_set, jobs):
    cases = {case["case_id"]: case for case in case_set.cases}
    jobs_by_id = {job["id"]: job for job in jobs}
    chains, job_chains = {}, {}
    for job in jobs:
        case = cases[job["case_id"]]
        keys = []
        for objective_id, sentence in case["quantifier"]["objectives"].items():
            key = ObjectiveChain(case["pack"], objective_id, sentence, job["version"], job["repeat"])
            keys.append(key)
            chains.setdefault(key, []).append(job["id"])
        job_chains[job["id"]] = tuple(keys)
    for key, ids in chains.items():
        ids.sort(
            key=lambda job_id: (
                cases[jobs_by_id[job_id]["case_id"]]["owner_entry"],
                jobs_by_id[job_id]["case_id"],
            )
        )
    positions = {
        (key, job_id): position
        for key, ids in chains.items()
        for position, job_id in enumerate(ids)
    }

    def is_yes(chain, job, row):
        case = cases[job["case_id"]]
        answers = read_objective_answers(
            {case["case_id"]: case}, [row], {job["id"]: job["messages"]}, invalid_reason
        )
        answer = answers[row["id"]].get(chain.objective_id)
        return bool(answer and answer.yes)

    return ChainPlan(chains, job_chains, positions, is_yes)
