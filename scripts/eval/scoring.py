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
"""

from __future__ import annotations

import importlib
import json
import statistics
from dataclasses import dataclass
from enum import Enum
from pathlib import Path
from typing import Callable

from case_sets import SET_CHECKSUM_FILES
from errors import EvalError
from files import epoch_of_utc_timestamp, read_jsonl_if_present
from provider import ProviderError
from quantifier import CRITERIA as QUANTIFIER_CRITERIA
from quantifier import outcome_of, read_answer
from replay import CUT_OFF, DEFAULT_WORKERS, PROVIDER_ERROR, drop_failed_provider_rows, failed_at_provider
from trial_context import CutOff
from versions import BASE
from workers import run_workers

EVAL_DIR = Path(__file__).resolve().parent
VERDICTS_FILE = "verdicts.jsonl"
RESULTS_FILE = "results.md"
REFUSED = "refused"
NOT_APPLICABLE = "not_applicable"
BASE_VERSION = BASE.name
CHECKER_KINDS = frozenset({"narration", "impersonate"})
SCOPES = frozenset({"answer", "story"})
VERDICT_KEYS = ("fault", "score", "probability", "detail", "invalid")
MEASURED_KEYS = ("fault", "score", "probability")
CHECKER_FIELDS = ("CRITERION", "KINDS", "SCOPE", "check", "JUDGE")
JUDGES_REPORT = "work/wayfinder-maps/prompt-evals/assets/judges.md"


class ScoreRefused(EvalError):
    pass


class FaultShare(Enum):
    RIGHT = "% right"
    WITH_FAULT = "% with the fault"


CHECKER_SHARE = FaultShare.WITH_FAULT


@dataclass(frozen=True)
class Judge:
    """Who gives the verdicts of a criterion, and whether that judge passed the check of ``JUDGES_REPORT``."""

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


def no_answer_problem(case, text):
    return None


def quantifier_verdicts(case, label, row):
    reason = invalid_reason(case, row)
    reading = None if reason else read_answer(row["text"], case["quantifier"]["known_character_ids"])
    outcome = outcome_of(case, label, reading)
    detail = f"invalid answer: {reason}" if reason else json.dumps(reading.as_dict())
    return [
        (criterion.name, verdict(fault=not criterion.right(outcome), detail=detail))
        for criterion in QUANTIFIER_CRITERIA
        if criterion.selects(label)
    ]


@dataclass(frozen=True)
class KindScoring:
    """``label_verdicts`` ``None``: the kind has no labels, and only the checkers score it.
    ``answer_problem`` names why a reply that came back whole is still no answer."""

    label_verdicts: Callable | None
    answer_problem: Callable
    counts_words: bool


QUANTIFIER_SCORING = KindScoring(quantifier_verdicts, quantifier_refusal, counts_words=False)
STORY_SCORING = KindScoring(None, no_answer_problem, counts_words=True)
SCORING_OF_KIND = {"quantifier": QUANTIFIER_SCORING, "narration": STORY_SCORING, "impersonate": STORY_SCORING}


def scoring_of(case):
    if case["kind"] not in SCORING_OF_KIND:
        raise ScoreRefused(f"case {case['case_id']} has kind {case['kind']}, which no scoring reads")
    return SCORING_OF_KIND[case["kind"]]


def invalid_reason(case, row):
    return row.get("invalid") or scoring_of(case).answer_problem(case, row["text"])


def item_of(case, answers, case_id=None, story=False, request=None):
    item = {
        "case_id": case_id or case["case_id"],
        "kind": case["kind"],
        **{key: case["item"][key] for key in ("narrator_mode", "perspective", "tense", "persona", "input")},
        "previous": [dict(message) for message in case["item"]["previous"]],
    }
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
    """``requests`` maps a job id to the messages that job sent."""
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
    outcome = run_workers(todo, lambda one: checker_verdict_row(one, ctx), lambda one: one.key, path, workers)
    report.failed_at_provider = sum(1 for row in outcome.rows if failed_at_provider(row))
    report.done += len(outcome.rows) - report.failed_at_provider
    report.stop = outcome.stop
    return report


def label_verdict_rows(cases, labels, outputs):
    rows = []
    for row in outputs:
        case = cases[row["case_id"]]
        label_verdicts = scoring_of(case).label_verdicts
        if label_verdicts is None:
            continue
        if row["case_id"] not in labels:
            raise ScoreRefused(f"case {row['case_id']} has no label")
        for criterion, result in label_verdicts(case, labels[row["case_id"]], row):
            rows.append({"criterion": criterion, "version": row["version"], "repeat": row["repeat"], "case_id": row["case_id"], "verdict": result, "cost": 0.0, "share": FaultShare.RIGHT})
    return rows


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


def version_summary(version, rows, verdict_rows, cases):
    invalid = {}
    for row in rows:
        reason = invalid_reason(cases[row["case_id"]], row)
        if reason:
            invalid[reason] = invalid.get(reason, 0) + 1
    answer_cost = sum(row.get("cost") or 0.0 for row in rows)
    check_cost = sum(row.get("cost") or 0.0 for row in verdict_rows if row["version"] == version)
    seconds = [row["seconds"] for row in rows if row.get("seconds")]
    reasons = ", ".join(f"{name} {count}" for name, count in sorted(invalid.items())) or "none"
    counts_words = any(scoring_of(cases[row["case_id"]]).counts_words for row in rows)
    return (
        f"Answers: {len(rows)}. Invalid answers: {sum(invalid.values())} ({reasons}). "
        f"Cost: ${answer_cost + check_cost:.4f} (answers ${answer_cost:.4f}, checks ${check_cost:.4f}). "
        f"Time: median {statistics.median(seconds) if seconds else 0:.2f} s per answer, "
        f"{sum(seconds):.0f} s of calls in all."
        + reasoning_line(rows)
        + (words_line(rows) if counts_words else "")
    )


def passed_cell(judge):
    return "yes" if judge.passed_check else "**not passed**"


def change_against_base_lines(table, versions, judges):
    """The change is the version's mean minus the base's; the spread is the larger of their two spreads."""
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


def results_markdown(trial, outputs, verdict_rows, cases, judges):
    versions = [version["name"] for version in trial["versions"]]
    repeats = list(range(1, trial["repeats"] + 1))
    connection = trial["connection"]
    total = sum(row.get("cost") or 0.0 for row in outputs) + sum(row.get("cost") or 0.0 for row in verdict_rows)
    lines = [
        f"# Results of trial `{trial['trial']}`",
        "",
        f"Case set `{trial['case_set']['name']}`: {trial['case_set']['cases']} cases, source commit "
        f"`{trial['case_set']['source_commit']}`, label sha256 `{trial['case_set']['labels_sha256']}`. "
        f"Connection `{connection['id']}`: model `{connection['model']}`, reasoning effort "
        f"`{connection.get('reasoning_effort')}`. {trial['repeats']} repeats, {trial['jobs']} answers, "
        f"session header `{trial['session']}`. Total cost ${total:.4f}.",
        "",
        "The spread is the highest repeat value minus the lowest. An invalid Quantifier answer "
        "counts as wrong, as in issue 73; an invalid Narration or Impersonate answer gets no "
        "checker verdict.",
        "",
        "A row whose judge is **not passed** has a judge that did not pass the check of "
        f"`{JUDGES_REPORT}`, so the keep-or-drop rule leaves it out.",
    ]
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


def score_trial(folder, trial, jobs, outputs, case_set, ctx, checkers, workers=DEFAULT_WORKERS):
    refuse_changed_case_set(trial, case_set)
    refuse_incomplete(jobs, outputs)
    cases = {case["case_id"]: case for case in case_set.cases}
    label_rows = label_verdict_rows(cases, case_set.labels, outputs)
    pending = pending_verdicts(checkers, cases, outputs, {job["id"]: job["messages"] for job in jobs})
    report = run_checks(folder, pending, ctx, workers)
    if report.stop or report.failed_at_provider or report.done < report.total:
        return report
    keys = {one.key for one in pending}
    checker_rows = [row for row in read_jsonl_if_present(Path(folder) / VERDICTS_FILE) if row["key"] in keys]
    judges = {criterion.name: LABEL_JUDGE for criterion in QUANTIFIER_CRITERIA}
    judges.update({checker.criterion: checker.judge for checker in checkers})
    markdown = results_markdown(trial, outputs, label_rows + checker_rows, cases, judges)
    (Path(folder) / RESULTS_FILE).write_text(markdown, encoding="utf-8")
    report.results_written = True
    return report
