"""Join the answers of the ``parts`` form into the answer of each Objective, and the end of each Objective.

A ``parts`` version asks one Objective for each part of the endings of a sentence
(``objective_request.py``), in one call for each Message of a window. For each Objective of each
run its cases go in Message order. A part is "yes" from its first "yes" on, and the Objective's
answer at a case is "yes" when every part of one ending is "yes" (decisions 27 and 28 of ticket 21).
``join_parts`` returns the answer of each case, plus the case where each part was first "yes".

``quote_kept`` marks a "yes" whose quote is in ``LatestMessage`` or a ``Narrator entry``
(``done_answer.QUOTE_KEPT_PLACES``). A part is kept from its first kept "yes" on, and
the Objective's answer after the quote rule is "yes" when every part of one ending is kept.
An answer that could not be read, or that was cut off, is no "yes" for any part.

``end_of`` reads the first case whose answer is "yes", and ``classify_end`` puts it against the
labels: ``early`` (its case is labelled "not done"), ``on time`` (it is labelled unclear, or it
is the first case labelled "done"), ``late by N Narrations``, ``missed`` (no end although the mark
has a ``true_from``) and ``right no`` (no end, and ``true_from`` is null).
"""

from __future__ import annotations

from typing import NamedTuple

from done_answer import QUOTE_KEPT_PLACES, DoneReading, read_done_answer
from errors import EvalError
from objective_request import ObjectiveRequestError, ending_ids, parse_objective_request, parts_objectives

EARLY = "early"
ON_TIME = "on time"
MISSED = "missed"
RIGHT_NO = "right no"


class ObjectiveScoringError(EvalError):
    pass


class PartAnswer(NamedTuple):
    """What one case's answer says of one part: ``yes`` and where its quote is, or ``None``."""

    yes: bool
    kept: bool
    quote: str | None
    place: str | None


class JoinedAnswer(NamedTuple):
    yes: bool
    after_quote: bool
    parts: dict


def join_parts(cases_in_order, answers, ending_ids):
    """The joined answer of each case.

    ``cases_in_order``: case ids in Message order. ``answers``: case id to ``{part id: PartAnswer}``
    for the parts the answer said "yes" to (a case with no answer is an empty map).
    ``ending_ids``: the list of the part ids of each ending. Returns case id to ``JoinedAnswer``,
    whose ``parts`` maps a part id to ``{"first_yes": case id or None, "yes": bool, "kept": bool}`` at that case.
    """
    first_yes, first_kept = {}, {}
    joined = {}
    ids = [part_id for ending in ending_ids for part_id in ending]
    for case_id in cases_in_order:
        for part_id, answer in answers.get(case_id, {}).items():
            if answer.yes:
                first_yes.setdefault(part_id, case_id)
                if answer.kept:
                    first_kept.setdefault(part_id, case_id)
        joined[case_id] = JoinedAnswer(
            yes=any(all(part_id in first_yes for part_id in ending) for ending in ending_ids),
            after_quote=any(all(part_id in first_kept for part_id in ending) for ending in ending_ids),
            parts={
                part_id: {
                    "first_yes": first_yes.get(part_id),
                    "yes": part_id in first_yes,
                    "kept": part_id in first_kept,
                    "this_case": answers.get(case_id, {}).get(part_id),
                }
                for part_id in ids
            },
        )
    return joined


def end_of(cases_in_order, yes_of):
    """The first case id whose answer is "yes", or None."""
    return next((case_id for case_id in cases_in_order if yes_of(case_id)), None)


def classify_end(cases_in_order, labels, end, true_from):
    """The kind of end of an Objective in one version: against the labels of its cases (``done`` of Objective 1)."""
    if end is None:
        return MISSED if true_from is not None else RIGHT_NO
    label = labels[end]
    if label is False:
        return EARLY
    first_done = next((case_id for case_id in cases_in_order if labels[case_id] is True), None)
    if label is None or end == first_done:
        return ON_TIME
    late_by = cases_in_order.index(end) - cases_in_order.index(first_done)
    return f"late by {late_by} Narration" + ("" if late_by == 1 else "s")


class ObjectiveAnswer(NamedTuple):
    """The answer of one Objective at one case: "yes", "yes" after the quote rule, its item and the detail."""

    yes: bool
    after_quote: bool
    item: object
    detail: dict


def is_parts_request(case, asked):
    """A request is of the ``parts`` form when it asks exactly the parts of the case's endings, two or more."""
    endings = case.get("endings")
    if not endings:
        return False
    parts = parts_objectives(endings)
    return len(parts) > 1 and dict(asked) == parts


def request_objectives(case, messages):
    if not messages:
        raise ObjectiveScoringError(f"case {case['case_id']}: the scorer got no request for its answer")
    try:
        return parse_objective_request(messages).objectives
    except ObjectiveRequestError as error:
        raise ObjectiveScoringError(f"case {case['case_id']}: its request cannot be read: {error}") from error


def read_objective_answers(cases, outputs, requests, reason_of):
    """The answer of each Objective of each answer of an ``objective`` case, by output row id.

    ``whole`` and ``list`` answers are read one by one. The answers of the ``parts`` form are
    joined over the cases of each Objective (its pack and sentence) of each version and repeat, in
    Message order. ``reason_of(case, row)`` says why an answer is no answer, or None.
    """
    answers, groups = {}, {}
    readings = {}
    for row in outputs:
        case = cases[row["case_id"]]
        if case["kind"] != "objective":
            continue
        messages = requests.get(row["id"])
        asked = request_objectives(case, messages)
        reason = reason_of(case, row)
        reading = DoneReading((), None) if reason else read_done_answer(row["text"], messages)
        readings[row["id"]] = reading
        if is_parts_request(case, asked):
            key = (row["version"], row["repeat"], case["pack"], case["quantifier"]["objectives"]["1"])
            groups.setdefault(key, []).append(row)
            continue
        quotes = {"quotes": [item.as_dict() for item in reading.objectives], "json_error": reading.json_error}
        answers[row["id"]] = {
            objective_id: ObjectiveAnswer(
                reading.item_for(objective_id) is not None,
                reading.item_for(objective_id) is not None and reading.item_for(objective_id).place in QUOTE_KEPT_PLACES,
                reading.item_for(objective_id),
                quotes,
            )
            for objective_id in asked
        }
    for group in groups.values():
        group.sort(key=lambda row: cases[row["case_id"]]["owner_entry"])
        order = [row["case_id"] for row in group]
        by_part = {
            row["case_id"]: {
                item.id: PartAnswer(True, item.place in QUOTE_KEPT_PLACES, item.quote, item.place)
                for item in readings[row["id"]].objectives
            }
            for row in group
        }
        joined = join_parts(order, by_part, ending_ids(cases[order[0]]["endings"]))
        for row in group:
            state = joined[row["case_id"]]
            parts = {
                part_id: {**{key: value for key, value in part.items() if key != "this_case"}, "this_case": part["this_case"] and part["this_case"]._asdict()}
                for part_id, part in state.parts.items()
            }
            answers[row["id"]] = {"1": ObjectiveAnswer(state.yes, state.after_quote, None, {"parts": parts})}
    return answers
