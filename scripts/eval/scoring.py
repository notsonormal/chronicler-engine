"""The scoring step: verdicts on every answer of a trial, and one results table per version.

The scorer refuses a trial whose ``outputs.jsonl`` does not hold exactly one answer for
each job, so a score is never made from a replay that stopped part way (issue 73 once
scored 834 of 960 rows). A row whose call failed at the provider is not an answer: the
scorer refuses it and asks for the same ``run`` command again. The scorer also refuses a
trial whose case set changed after the trial started, or whose labels were frozen after
the trial started.

Each call kind has its own way to be scored (``SCORING_OF_KIND``). A Quantifier case is
scored by the criteria of ``quantifier.py`` against its frozen label. A Narration or
Impersonate case is scored by the checkers in ``scripts/eval/checkers/``: each module
there names ``CRITERION``, ``KINDS``, ``SCOPE``, ``JUDGE`` and ``check(item, ctx)``
(checker contract of prompt-evals ticket 08). The ``item`` holds
``case_id``, ``kind``, ``narrator_mode`` (``"novel"`` or ``"interactive_fiction"``),
``perspective`` (``"second"`` or ``"third"``), ``tense``, ``persona``, ``input``,
``previous``, ``answer`` and ``request`` (the messages the job sent, after the version's
edits, so a checker can read what the prompt asked for). A checker with ``SCOPE ==
"story"`` gets the answers of one story, one version and one repeat together, as
``answers``, and no ``request``. A cut-off or failed answer gets no checker verdict; the
table counts it as invalid. A checker returns ``invalid: "not_applicable"`` for an answer
its criterion does not apply to (for example a length range the request did not ask for):
that verdict is neither a value nor a missing verdict, and a version whose verdicts are
all not applicable gets no line for the criterion. The table marks a criterion whose judge
has not passed the check of ``JUDGES_REPORT`` as not passed.

The verdicts go to ``verdicts.jsonl`` as they come, so a stopped scoring pass continues
where it stopped. A checker call that failed at the provider leaves a row that the next
scoring pass sends again, as the replay does. The table is written to ``results.md`` only
when every verdict is there. For each criterion and version it gives the value of each
repeat, their mean, and the spread (the highest repeat value minus the lowest); the
keep-or-drop rule of ``criteria.md`` reads the spread. With more than one version, a last
table gives each version's change against ``base`` and the larger of the two spreads.

``score_pack`` scores the answers a ``scripts/trial.py`` reading pack already holds, so a
played run can be read by the checkers without sending a call to the model that made it.
The pack's answers become the rows of a replay (``case_builders.pack_evidence``), under
the pack's own version name and one repeat, and the table is the trial's table with a
header that names the pack and the Connections it ran with. ``pack.json`` records which
pack, by path and file checksums, the folder holds, so it cannot mix the verdicts of two
packs.
"""

from __future__ import annotations

import importlib
import json
import statistics
from dataclasses import dataclass
from enum import Enum
from pathlib import Path
from typing import Callable, NamedTuple

from case_sets import SET_CHECKSUM_FILES
from errors import EvalError
from files import (
    epoch_of_utc_timestamp,
    read_json,
    read_jsonl_if_present,
    sha256_of_file,
    write_json,
)
from provider import ProviderError
from done_answer import QUOTE_KEPT_PLACES, QUOTE_NOWHERE, DoneReading, read_done_answer
from objective_request import OBJECTIVE_KIND
from objective_scoring import ObjectiveScoringError, read_objective_answers
from quantifier import ALL_CRITERIA, DONE_CRITERIA, QUESTION_NEW, QUESTION_TODAY
from quantifier import RequestShapeError, outcome_of, parse_quantifier_request, read_answer
from replay import (
    CUT_OFF,
    DEFAULT_WORKERS,
    OUTPUTS_FILE,
    PROVIDER_ERROR,
    TRIAL_FILE,
    drop_failed_provider_rows,
    failed_at_provider,
    is_skipped,
)
from trial_context import CutOff
from versions import BASE
from workers import StaticQueue, run_workers

EVAL_DIR = Path(__file__).resolve().parent
VERDICTS_FILE = "verdicts.jsonl"
RESULTS_FILE = "results.md"
PACK_SCORING_FILE = "pack.json"
PACK_SCORING_FILES = ("calls.jsonl", "story.json", "setup.json")
REFUSED = "refused"
NO_ANSWER = "no_answer"
NOT_APPLICABLE = "not_applicable"
BASE_VERSION = BASE.name
CHECKER_KINDS = frozenset({"narration", "impersonate", "options"})
SCOPES = frozenset({"answer", "story"})
VERDICT_KEYS = ("fault", "score", "probability", "detail", "invalid")
MEASURED_KEYS = ("fault", "score", "probability")
CHECKER_FIELDS = ("CRITERION", "KINDS", "SCOPE", "check", "JUDGE")
JUDGES_REPORT = "work/_closed/prompt-evals/assets/judges.md"


class ScoreRefused(EvalError):
    pass


class FaultShare(Enum):
    RIGHT = "% right"
    WITH_FAULT = "% with the fault"


CHECKER_SHARE = FaultShare.WITH_FAULT


@dataclass(frozen=True)
class Judge:
    name: str
    passed_check: bool


LABEL_JUDGE = Judge("frozen label", passed_check=True)
SCRIPT = "script"


@dataclass(frozen=True)
class Checker:
    criterion: str
    kinds: frozenset
    scope: str
    check: object
    judge: Judge


@dataclass(frozen=True)
class CheckerPackage:
    folder: Path
    name: str

    def modules(self):
        return [
            importlib.import_module(f"{self.name}.{path.stem}")
            for path in sorted(self.folder.glob("*.py"))
            if not path.stem.startswith("_")
        ]


CHECKERS = CheckerPackage(EVAL_DIR / "checkers", "checkers")


def checker_of(module):
    missing = [name for name in CHECKER_FIELDS if not hasattr(module, name)]
    if missing:
        raise ScoreRefused(f"checker {module.__name__} lacks {', '.join(missing)}")
    kinds = frozenset(module.KINDS)
    if not kinds or not kinds <= CHECKER_KINDS or module.SCOPE not in SCOPES:
        raise ScoreRefused(f"checker {module.__name__} has KINDS {sorted(kinds)} or SCOPE {module.SCOPE!r} outside the contract")
    if not isinstance(module.JUDGE, Judge):
        raise ScoreRefused(f"checker {module.__name__} needs JUDGE as a Judge such as Judge('script', passed_check=True)")
    return Checker(module.CRITERION, kinds, module.SCOPE, module.check, module.JUDGE)


def load_checkers(package=CHECKERS, only=None):
    checkers = [checker_of(module) for module in package.modules()]
    if only is None:
        return checkers
    unknown = set(only) - {checker.criterion for checker in checkers}
    if unknown:
        raise ScoreRefused(f"no checker for criteria {sorted(unknown)}")
    return [checker for checker in checkers if checker.criterion in only]


def refuse_changed_case_set(trial, case_set):
    recorded = trial["case_set"]
    if case_set.set_sha256 != recorded["set_sha256"]:
        raise ScoreRefused(f"case set {case_set.name} changed after the trial started ({', '.join(SET_CHECKSUM_FILES)})")
    if case_set.labels_sha256 != recorded["labels_sha256"]:
        raise ScoreRefused(f"the labels of {case_set.name} changed after the trial froze them")
    if case_set.labels_sha256:
        frozen_at = case_set.meta.get("labels_frozen_at")
        if not frozen_at or epoch_of_utc_timestamp(frozen_at) > trial["started"]:
            raise ScoreRefused(
                f"the labels of {case_set.name} were frozen at {frozen_at}, after the trial's first call"
            )


def refuse_incomplete(jobs, outputs):
    failed = sum(1 for row in outputs if failed_at_provider(row))
    if failed:
        raise ScoreRefused(
            f"outputs.jsonl holds {failed} rows whose call failed at the provider; "
            "run the same command again to send them, then score"
        )
    job_ids = [job["id"] for job in jobs]
    output_ids = [row["id"] for row in outputs]
    if len(output_ids) != len(job_ids):
        raise ScoreRefused(f"outputs.jsonl has {len(output_ids)} rows for {len(job_ids)} jobs")
    if sorted(output_ids) != sorted(job_ids):
        raise ScoreRefused("outputs.jsonl does not hold one row for each job")


def verdict(fault=None, score=None, probability=None, detail="", invalid=None):
    return {"fault": fault, "score": score, "probability": probability, "detail": detail, "invalid": invalid}


def quantifier_refusal(case, text):
    return REFUSED if read_answer(text, case["quantifier"]["known_character_ids"]).refused else None


def no_answer_problem(text):
    return NO_ANSWER if not (text or "").strip() else None


def request_texts(messages):
    if not messages:
        return "", ""
    system = next((message.get("content", "") for message in messages if message.get("role") == "system"), "")
    user = next(
        (message.get("content", "") for message in reversed(messages) if message.get("role") == "user"), ""
    )
    return system, user


def done_detail(item, reason, row, yes=None, after_quote=None, extra=None):
    yes = item is not None if yes is None else yes
    if after_quote is None:
        after_quote = yes and item is not None and item.place in QUOTE_KEPT_PLACES
    return json.dumps(
        {
            "answer": "yes" if yes else "no",
            "quote": item.quote if item else None,
            "quote_place": item.place if item else QUOTE_NOWHERE,
            "after_quote_rule": "yes" if after_quote else "no",
            "response": row.get("text"),
            "invalid": reason,
            **(extra or {}),
        }
    )


class DoneOutcome(NamedTuple):
    """One Objective's answer: its item (or None), "yes", "yes" after the quote rule, and extra detail."""

    item: object
    yes: bool
    after_quote: bool
    extra: dict | None = None


def done_criterion_rows(label, outcomes, row, reason, asks_quote=True):
    """One verdict for each "done" criterion of each Objective that the request asked (a key of ``outcomes``)."""
    rows = []
    for criterion in DONE_CRITERIA:
        if not criterion.selects(label) or criterion.objective_id not in outcomes:
            continue
        if criterion.needs_quote and not asks_quote:
            continue
        done = outcomes[criterion.objective_id]
        outcome = {"yes": done.yes, "after_quote": done.after_quote, "label": label["done"][criterion.objective_id]}
        detail = done_detail(done.item, reason, row, yes=done.yes, after_quote=done.after_quote, extra=done.extra)
        rows.append((criterion.name, verdict(fault=not criterion.right(outcome), detail=detail)))
    return rows


def done_verdicts(case, label, row, messages, reason):
    system, user = request_texts(messages)
    try:
        parsed = parse_quantifier_request(system, user)
    except RequestShapeError as error:
        raise ScoreRefused(f"case {case['case_id']} has a done label and its request cannot be read: {error}") from error
    asks_quote = parsed.question == QUESTION_NEW
    today_reading = None
    done_reading = DoneReading((), None)
    if not reason and asks_quote:
        done_reading = read_done_answer(row["text"], messages)
    elif not reason and parsed.question == QUESTION_TODAY:
        today_reading = read_answer(row["text"], case["quantifier"]["known_character_ids"])
    outcomes = {}
    for objective_id in parsed.objectives:
        if parsed.question == QUESTION_TODAY:
            yes = objective_id == "1" and bool(today_reading and today_reading.objective_done)
            outcomes[objective_id] = DoneOutcome(None, yes, yes)
        else:
            item = done_reading.item_for(objective_id)
            outcomes[objective_id] = DoneOutcome(item, item is not None, item is not None and item.place in QUOTE_KEPT_PLACES)
    return done_criterion_rows(label, outcomes, row, reason, asks_quote)


def objective_verdict_rows(cases, labels, outputs, requests):
    """The "done" criteria of each answer of an ``objective`` case, with the ``parts`` answers joined."""
    try:
        answers = read_objective_answers(cases, outputs, requests, invalid_reason)
    except ObjectiveScoringError as error:
        raise ScoreRefused(str(error)) from error
    rows = []
    for row in outputs:
        case = cases[row["case_id"]]
        if case["kind"] != OBJECTIVE_KIND:
            continue
        if row["case_id"] not in labels:
            raise ScoreRefused(f"case {row['case_id']} has no label")
        label = labels[row["case_id"]]
        if "done" not in label:
            raise ScoreRefused(f"case {row['case_id']} is an objective case and its label has no done field")
        outcomes = {
            objective_id: DoneOutcome(answer.item, answer.yes, answer.after_quote, answer.detail)
            for objective_id, answer in answers[row["id"]].items()
        }
        for criterion, result in done_criterion_rows(label, outcomes, row, invalid_reason(case, row)):
            rows.append({"criterion": criterion, "version": row["version"], "repeat": row["repeat"], "case_id": row["case_id"], "verdict": result, "cost": 0.0, "share": FaultShare.RIGHT})
    return rows


def quantifier_verdicts(case, label, row, messages=None):
    reason = invalid_reason(case, row)
    if "done" in label:
        return done_verdicts(case, label, row, messages, reason)
    reading = None if reason else read_answer(row["text"], case["quantifier"]["known_character_ids"])
    outcome = outcome_of(case, label, reading)
    detail = f"invalid answer: {reason}" if reason else json.dumps(reading.as_dict())
    return [
        (criterion.name, verdict(fault=not criterion.right(outcome), detail=detail))
        for criterion in ALL_CRITERIA
        if criterion.objective_id is None and criterion.selects(label)
    ]


@dataclass(frozen=True)
class KindScoring:
    label_verdicts: Callable | None
    answer_problem: Callable
    counts_words: bool


QUANTIFIER_SCORING = KindScoring(quantifier_verdicts, quantifier_refusal, counts_words=False)
OBJECTIVE_SCORING = KindScoring(None, lambda case, text: no_answer_problem(text), counts_words=False)
STORY_SCORING = KindScoring(None, lambda case, text: no_answer_problem(text), counts_words=True)
SCORING_OF_KIND = {
    "quantifier": QUANTIFIER_SCORING,
    OBJECTIVE_KIND: OBJECTIVE_SCORING,
    "narration": STORY_SCORING,
    "impersonate": STORY_SCORING,
    "options": STORY_SCORING,
}


def scoring_of(case):
    if case["kind"] not in SCORING_OF_KIND:
        raise ScoreRefused(f"case {case['case_id']} has kind {case['kind']}, which no scoring reads")
    return SCORING_OF_KIND[case["kind"]]


def invalid_reason(case, row):
    return row.get("invalid") or scoring_of(case).answer_problem(case, row["text"])


OPTIONS_ITEM_FIELDS = ("option_count", "scene")


def item_of(case, answers, case_id=None, story=False, request=None):
    item = {
        "case_id": case_id or case["case_id"],
        "kind": case["kind"],
        **{key: case["item"][key] for key in ("narrator_mode", "perspective", "tense", "persona", "input")},
        "previous": [dict(message) for message in case["item"]["previous"]],
    }
    for key in OPTIONS_ITEM_FIELDS:
        if key in case["item"]:
            item[key] = case["item"][key]
    if story:
        item["answers"] = answers
    else:
        item["answer"] = answers
        item["request"] = [dict(message) for message in request or []]
    return item


@dataclass
class PendingVerdict:
    key: str
    criterion: str
    version: str
    repeat: int
    item: dict
    checker: Checker


def pending_verdicts(checkers, cases, outputs, requests=None):
    requests = requests or {}
    pending = []
    valid = [row for row in outputs if invalid_reason(cases[row["case_id"]], row) is None]
    position = {case_id: index for index, case_id in enumerate(cases)}
    for checker in checkers:
        rows = [row for row in valid if cases[row["case_id"]]["kind"] in checker.kinds]
        if checker.scope == "answer":
            for row in rows:
                item = item_of(cases[row["case_id"]], row["text"], request=requests.get(row["id"]))
                pending.append(PendingVerdict(f"{checker.criterion}|{row['id']}", checker.criterion, row["version"], row["repeat"], item, checker))
            continue
        groups = {}
        for row in sorted(rows, key=lambda row: position[row["case_id"]]):
            groups.setdefault((cases[row["case_id"]]["story"], row["version"], row["repeat"]), []).append(row)
        for (story, version, repeat), group in groups.items():
            item = item_of(cases[group[0]["case_id"]], [row["text"] for row in group], story, story=True)
            key = f"{checker.criterion}|{story}|{version}|r{repeat}"
            pending.append(PendingVerdict(key, checker.criterion, version, repeat, item, checker))
    return pending


def checker_verdict_row(pending, ctx):
    row = {
        "key": pending.key,
        "criterion": pending.criterion,
        "version": pending.version,
        "repeat": pending.repeat,
        "case_id": pending.item["case_id"],
    }
    with ctx.metered() as tally:
        try:
            result = pending.checker.check(pending.item, ctx)
            row["verdict"] = {**verdict(), **{key: result.get(key) for key in VERDICT_KEYS if key in result}}
        except CutOff:
            row["verdict"] = verdict(detail="the judge answer was cut off at max_tokens", invalid=CUT_OFF)
        except ProviderError as error:
            row.update(verdict=None, invalid=PROVIDER_ERROR, error=str(error))
    return {**row, "cost": tally["cost"]}


@dataclass
class ScoringReport:
    total: int
    done: int
    failed_at_provider: int = 0
    stop: str | None = None
    results_written: bool = False


def run_checks(folder, pending, ctx, workers=DEFAULT_WORKERS):
    path = Path(folder) / VERDICTS_FILE
    pending_keys = {one.key for one in pending}
    done = {row["key"] for row in drop_failed_provider_rows(path)} & pending_keys
    report = ScoringReport(total=len(pending), done=len(done))
    todo = [one for one in pending if one.key not in done]
    outcome = run_workers(StaticQueue(todo), lambda one: checker_verdict_row(one, ctx), lambda one: one.key, path, workers)
    report.failed_at_provider = sum(1 for row in outcome.rows if failed_at_provider(row))
    report.done += len(outcome.rows) - report.failed_at_provider
    report.stop = outcome.stop
    return report


def label_verdict_rows(cases, labels, outputs, requests=None):
    rows = []
    requests = requests or {}
    for row in outputs:
        case = cases[row["case_id"]]
        label_verdicts = scoring_of(case).label_verdicts
        if label_verdicts is None:
            continue
        if row["case_id"] not in labels:
            raise ScoreRefused(f"case {row['case_id']} has no label")
        for criterion, result in label_verdicts(case, labels[row["case_id"]], row, requests.get(row["id"])):
            rows.append({"criterion": criterion, "version": row["version"], "repeat": row["repeat"], "case_id": row["case_id"], "verdict": result, "cost": 0.0, "share": FaultShare.RIGHT})
    return rows + objective_verdict_rows(cases, labels, outputs, requests)


def measured_key(results):
    return next((key for key in MEASURED_KEYS if any(result[key] is not None for result in results)), None)


def value_of(result, share):
    key = measured_key([result])
    if key is None:
        return None
    if key == "fault":
        return 100.0 * (result["fault"] if share is FaultShare.WITH_FAULT else not result["fault"])
    return float(result[key])


def measure_of(results, share):
    names = {"fault": share.value, "score": "mean score", "probability": "mean probability", None: "no verdict"}
    return names[measured_key(results)]


@dataclass
class CriterionLine:
    criterion: str
    judge: Judge
    measure: str
    per_repeat: list
    verdicts: int
    missing: int

    @property
    def mean(self):
        return statistics.mean(self.per_repeat) if self.per_repeat else None

    @property
    def spread(self):
        return max(self.per_repeat) - min(self.per_repeat) if self.per_repeat else None


def not_applicable(row):
    return (row.get("verdict") or {}).get("invalid") == NOT_APPLICABLE


def criterion_lines(verdict_rows, version, repeats, judges):
    lines = []
    names = list(dict.fromkeys(row["criterion"] for row in verdict_rows))
    for name in names:
        rows = [
            row
            for row in verdict_rows
            if row["criterion"] == name and row["version"] == version and not not_applicable(row)
        ]
        if not rows:
            continue
        share = rows[0].get("share", CHECKER_SHARE)
        per_repeat = []
        for repeat in repeats:
            values = [value_of(row["verdict"], share) for row in rows if row["repeat"] == repeat]
            values = [value for value in values if value is not None]
            if values:
                per_repeat.append(statistics.mean(values))
        missing = sum(1 for row in rows if value_of(row["verdict"], share) is None)
        lines.append(CriterionLine(name, judges[name], measure_of([row["verdict"] for row in rows], share), per_repeat, len(rows) - missing, missing))
    return lines


def table_value(value, places=1):
    return "–" if value is None else f"{value:.{places}f}"


def words_line(rows):
    counts = [len(row["text"].split()) for row in rows if row.get("text")]
    if not counts:
        return ""
    return f" Words per answer: median {statistics.median(counts):.0f}, longest {max(counts)}."


def reasoning_line(rows):
    tokens = [row["reasoning_tokens"] for row in rows if row.get("reasoning_tokens") is not None]
    if not tokens:
        return " Reasoning tokens: not reported."
    return f" Reasoning tokens per answer: median {statistics.median(tokens):.0f}, max {max(tokens)}."


def total_cost(*row_groups):
    return sum(row.get("cost") or 0.0 for rows in row_groups for row in rows)


def time_line(rows):
    seconds = [row["seconds"] for row in rows if row.get("seconds") is not None]
    if not seconds:
        return "Time: not recorded."
    return f"Time: median {statistics.median(seconds):.2f} s per answer, {sum(seconds):.0f} s of calls in all."


def version_summary(version, rows, verdict_rows, cases):
    invalid = {}
    for row in rows:
        reason = invalid_reason(cases[row["case_id"]], row)
        if reason:
            invalid[reason] = invalid.get(reason, 0) + 1
    answer_cost = total_cost(rows)
    checks = [row for row in verdict_rows if row["version"] == version]
    check_cost = total_cost(checks)
    reasons = ", ".join(f"{name} {count}" for name, count in sorted(invalid.items())) or "none"
    counts_words = any(scoring_of(cases[row["case_id"]]).counts_words for row in rows)
    return (
        f"Answers: {len(rows)}. Invalid answers: {sum(invalid.values())} ({reasons}). "
        f"Cost: ${total_cost(rows, checks):.4f} (answers ${answer_cost:.4f}, checks ${check_cost:.4f}). "
        + time_line(rows)
        + reasoning_line(rows)
        + (words_line(rows) if counts_words else "")
    )


def passed_cell(judge):
    return "yes" if judge.passed_check else "**not passed**"


def change_against_base_lines(table, versions, judges):
    lines = [
        "",
        f"## Change against `{BASE_VERSION}`",
        "",
        "Version mean minus base mean. Spread: the larger of the version's and the base's spread. "
        "Beyond: the change is larger than that spread.",
        "",
        "| Criterion | Judge passed | Version | Change | Spread | Beyond the spread |",
        "|---|---|---|---|---|---|",
    ]
    for criterion, by_version in table.items():
        base = by_version.get(BASE_VERSION)
        if base is None or base.mean is None:
            continue
        for version in versions:
            line = by_version.get(version)
            if version == BASE_VERSION or line is None or line.mean is None:
                continue
            change = line.mean - base.mean
            spread = max(line.spread, base.spread)
            lines.append(
                f"| {criterion} | {passed_cell(judges[criterion])} | `{version}` | {change:+.1f} | "
                f"{spread:.1f} | {'yes' if abs(change) > spread else 'no'} |"
            )
    return lines


SPREAD_NOTE = (
    "The spread is the highest repeat value minus the lowest. An invalid Quantifier answer "
    "counts as wrong, as in issue 73; an invalid Narration or Impersonate answer gets no "
    "checker verdict."
)
JUDGE_NOTE = (
    "A row whose judge is **not passed** has a judge that did not pass the check of "
    f"`{JUDGES_REPORT}`, so the keep-or-drop rule leaves it out."
)
PACK_NOTES = (JUDGE_NOTE,)
TRIAL_NOTES = (SPREAD_NOTE, JUDGE_NOTE)
PACK_CONNECTION_SLOTS = {
    "narration": "narration_connection",
    "impersonate": "impersonate_connection",
    "options": "options_connection",
}
SETUP_FIELDS_SHOWN = (
    ("world", "world"),
    ("persona", "persona"),
    ("narrator_mode", "narrator mode"),
    ("posture", "posture"),
    ("scenario", "scenario"),
)


def trial_header(trial, total):
    connection = trial["connection"]
    return [
        f"# Results of trial `{trial['trial']}`",
        "",
        f"Case set `{trial['case_set']['name']}`: {trial['case_set']['cases']} cases, source commit "
        f"`{trial['case_set']['source_commit']}`, label sha256 `{trial['case_set']['labels_sha256']}`. "
        f"Connection `{connection['id']}`: model `{connection['model']}`, reasoning effort "
        f"`{connection.get('reasoning_effort')}`. {trial['repeats']} repeats, {trial['jobs']} answers, "
        f"session header `{trial['session']}`. Total cost ${total:.4f}.",
    ]


def pack_setup_sentence(setup):
    shown = [f"{label} `{setup[key]}`" for key, label in SETUP_FIELDS_SHOWN if setup.get(key) is not None]
    return "Game " + ", ".join(shown) + "." if shown else "The pack records no game settings."


def pack_connection_sentence(setup, kinds):
    parts = []
    for kind in kinds:
        connection = setup.get(PACK_CONNECTION_SLOTS[kind]) or {}
        parts.append(
            f"{kind} model `{connection.get('model') or 'not recorded'}` with reasoning effort "
            f"`{connection.get('reasoning_effort') or 'not recorded'}`"
        )
    return "Answers written by " + " and ".join(parts) + "."


def pack_header(evidence, total):
    lines = [
        f"# Results of the pack `{evidence.folder}`",
        "",
        f"{len(evidence.outputs)} answers of kind {', '.join(sorted(evidence.kinds))}, read from the pack's "
        f"`calls.jsonl` and scored as version `{evidence.version}`: a pack holds one answer per call, so "
        f"there is one repeat. Total cost ${total:.4f}.",
    ]
    if evidence.failed_calls:
        lines += ["", f"{evidence.failed_calls} failed call(s) not scored."]
    stop = (evidence.run.get("stop") or {}).get("reason")
    if stop and stop != "budget":
        lines += ["", f"Stop reason: `{stop}`."]
    return lines + [
        "",
        pack_setup_sentence(evidence.setup),
        "",
        pack_connection_sentence(evidence.setup, evidence.kinds),
    ]


def results_document(header, outputs, verdict_rows, cases, judges, versions, repeats, notes=TRIAL_NOTES):
    lines = list(header)
    for note in notes:
        lines += ["", note]
    table = {}
    for version in versions:
        rows = [row for row in outputs if row["version"] == version]
        criteria = criterion_lines(verdict_rows, version, repeats, judges)
        lines += ["", f"## Version `{version}`", "", version_summary(version, rows, verdict_rows, cases), ""]
        if not criteria:
            lines.append("No criterion scored these answers.")
            continue
        lines += [
            "| Criterion | Judge | Judge passed | Measure | Mean | Repeats | Spread | Verdicts | Missing verdicts |",
            "|---|---|---|---|---|---|---|---|---|",
        ]
        for line in criteria:
            repeat_values = " / ".join(table_value(value) for value in line.per_repeat)
            lines.append(f"| {line.criterion} | {line.judge.name} | {passed_cell(line.judge)} | {line.measure} | {table_value(line.mean)} | {repeat_values} | {table_value(line.spread)} | {line.verdicts} | {line.missing} |")
            table.setdefault(line.criterion, {})[version] = line
    if len(versions) > 1 and table:
        lines += ["", "## All versions", "", "Mean (lowest–highest repeat).", ""]
        lines.append("| Criterion | Judge passed | " + " | ".join(f"`{version}`" for version in versions) + " |")
        lines.append("|---|---|" + "---|" * len(versions))
        for criterion, by_version in table.items():
            cells = []
            for version in versions:
                line = by_version.get(version)
                cells.append(
                    f"{table_value(line.mean)} ({table_value(min(line.per_repeat) if line.per_repeat else None)}–{table_value(max(line.per_repeat) if line.per_repeat else None)})"
                    if line
                    else "–"
                )
            judge = judges[criterion]
            lines.append(f"| {criterion} | {passed_cell(judge)} | " + " | ".join(cells) + " |")
        if BASE_VERSION in versions:
            lines += change_against_base_lines(table, versions, judges)
    return "\n".join(lines) + "\n"


def results_markdown(trial, outputs, verdict_rows, cases, judges):
    versions = [version["name"] for version in trial["versions"]]
    repeats = list(range(1, trial["repeats"] + 1))
    header = trial_header(trial, total_cost(outputs, verdict_rows))
    return results_document(header, outputs, verdict_rows, cases, judges, versions, repeats)


def pack_results_markdown(evidence, verdict_rows, cases, checkers):
    judges = {checker.criterion: checker.judge for checker in checkers}
    header = pack_header(evidence, total_cost(evidence.outputs, verdict_rows))
    document = results_document(
        header, evidence.outputs, verdict_rows, cases, judges, [evidence.version], [1], PACK_NOTES
    )
    breakdown = kind_breakdown(verdict_rows, cases, {checker.criterion: checker.scope for checker in checkers})
    if breakdown:
        document = document.rstrip("\n") + "\n\n" + breakdown + "\n"
    return document


def thirds(values):
    if len(values) < 3:
        return None
    edges = [round(index * len(values) / 3) for index in range(4)]
    return [statistics.mean(values[start:end]) for start, end in zip(edges, edges[1:])]


def kind_breakdown(verdict_rows, cases, scopes):
    if len({case["kind"] for case in cases.values()}) < 2:
        return ""
    position = {case_id: index for index, case_id in enumerate(cases)}
    answer_rows = [
        row
        for row in verdict_rows
        if scopes.get(row["criterion"]) == "answer" and row["case_id"] in cases
    ]
    criteria = list(dict.fromkeys(row["criterion"] for row in answer_rows))
    lines = [
        "## By kind",
        "",
        "Answers of one kind in story order, their thirds between early, mid and late.",
        "",
        "| Criterion | Kind | Verdicts | Mean | early / mid / late |",
        "|---|---|---|---|---|",
    ]
    rows_written = 0
    for criterion in criteria:
        matching = [row for row in answer_rows if row["criterion"] == criterion]
        for kind in dict.fromkeys(cases[row["case_id"]]["kind"] for row in matching):
            group = sorted(
                (row for row in matching if cases[row["case_id"]]["kind"] == kind),
                key=lambda row: position[row["case_id"]],
            )
            share = group[0].get("share", CHECKER_SHARE)
            values = [value_of(row["verdict"], share) for row in group]
            values = [value for value in values if value is not None]
            if not values:
                continue
            places = 1 if measured_key([row["verdict"] for row in group]) == "fault" else 2
            slices = thirds(values)
            slice_cell = " / ".join(f"{value:.{places}f}" for value in slices) if slices else "—"
            lines.append(
                f"| {criterion} | {kind} | {len(values)} | {statistics.mean(values):.{places}f} | {slice_cell} |"
            )
            rows_written += 1
    return "\n".join(lines) if rows_written else ""


def score_trial(folder, trial, jobs, outputs, case_set, ctx, checkers, workers=DEFAULT_WORKERS):
    refuse_changed_case_set(trial, case_set)
    refuse_incomplete(jobs, outputs)
    outputs = [row for row in outputs if not is_skipped(row)]
    cases = {case["case_id"]: case for case in case_set.cases}
    requests = {job["id"]: job["messages"] for job in jobs}
    label_rows = label_verdict_rows(cases, case_set.labels, outputs, requests)
    pending = pending_verdicts(checkers, cases, outputs, {job["id"]: job["messages"] for job in jobs})
    report = run_checks(folder, pending, ctx, workers)
    if report.stop or report.failed_at_provider or report.done < report.total:
        return report
    keys = {one.key for one in pending}
    checker_rows = [row for row in read_jsonl_if_present(Path(folder) / VERDICTS_FILE) if row["key"] in keys]
    judges = {criterion.name: LABEL_JUDGE for criterion in ALL_CRITERIA}
    judges.update({checker.criterion: checker.judge for checker in checkers})
    markdown = results_markdown(trial, outputs, label_rows + checker_rows, cases, judges)
    (Path(folder) / RESULTS_FILE).write_text(markdown, encoding="utf-8")
    report.results_written = True
    return report


def pack_identity(evidence):
    """A pack that changed after a pass makes the verdicts it holds stale."""
    return {
        "folder": str(evidence.folder),
        "version": evidence.version,
        "files_sha256": {name: sha256_of_file(evidence.folder / name) for name in PACK_SCORING_FILES},
    }


def start_pack_scoring(folder, evidence):
    """A scoring folder belongs to one pack: a call id of another pack would reuse its verdicts."""
    folder = Path(folder)
    path = folder / PACK_SCORING_FILE
    if not path.exists():
        replay_files = [name for name in (VERDICTS_FILE, TRIAL_FILE, OUTPUTS_FILE) if (folder / name).exists()]
        if replay_files:
            raise ScoreRefused(
                f"{folder} holds {', '.join(replay_files)} of a replayed trial; give this pack another --out"
            )
    identity = pack_identity(evidence)
    if path.exists():
        recorded = read_json(path)
        if recorded != identity:
            changed = sorted(key for key in set(recorded) | set(identity) if recorded.get(key) != identity.get(key))
            raise ScoreRefused(f"{folder} already scores another pack (changed: {', '.join(changed)}); give this one another --out")
        return
    folder.mkdir(parents=True, exist_ok=True)
    write_json(path, identity)


def score_pack(folder, evidence, cases, ctx, checkers, workers=DEFAULT_WORKERS):
    if not cases:
        raise ScoreRefused(f"{evidence.folder} holds no {' or '.join(evidence.kinds)} call to score")
    folder = Path(folder)
    start_pack_scoring(folder, evidence)
    by_id = {case["case_id"]: case for case in cases}
    requests = {row["id"]: by_id[row["case_id"]]["messages"] for row in evidence.outputs}
    pending = pending_verdicts(checkers, by_id, evidence.outputs, requests)
    report = run_checks(folder, pending, ctx, workers)
    if report.stop or report.failed_at_provider or report.done < report.total:
        return report
    keys = {one.key for one in pending}
    checker_rows = [row for row in read_jsonl_if_present(folder / VERDICTS_FILE) if row["key"] in keys]
    markdown = pack_results_markdown(evidence, checker_rows, by_id, checkers)
    (folder / RESULTS_FILE).write_text(markdown, encoding="utf-8")
    report.results_written = True
    return report
