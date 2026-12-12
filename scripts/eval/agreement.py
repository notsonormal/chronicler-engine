"""Agreement of one checker with the reference labels of a judge-reference case set: its row of judges.md.

``loop.py agreement <set> --criterion <c> --run <name>`` runs the checker of one criterion,
with ``--model`` as its judge, on one half of the set (``reference_labels.py``): every
case with a label for the criterion in that half, and the unchanged copy of each planted
fault there. It prints the row of ``scoring.JUDGES_REPORT`` and whether the checker passes
the rule of its section "How a checker passes":

- **Planted**: the share of planted faults it flags. It must be at least ``PLANTED_CAUGHT``.
- **False alarms**: its flags on the unchanged copies of those planted faults.
- **Precision**: of the real outputs it flags, the share that the reference calls a fault.
  It must be at least ``PRECISION``.
- **Missed**: of the reference's faults, the share it does not flag (a missing verdict
  counts as not flagged). It must be at most ``MISSED``. When the set cannot estimate the
  misses of a criterion (``misses_estimable``), the checker cannot pass.

Precision and Missed weigh each label by what it stands for (``stands_for``) and show
the plain counts of labels beside the estimate. A verdict with no fault value (a cut-off
or unreadable judge answer, or a quote the text does not hold) is a missing verdict.
Cost is US dollars per 100 real outputs, from ``usage.opencode.list_cost``.

Each case is judged ``--repeats`` times (default 3, prompt-evals ticket 13), because one
run of a judge is noise. The verdict key carries the repeat, each repeat is counted as the
rules above count it, and the row judges the mean of the repeats. A half that holds no
flag on a labelled output, or no labelled fault, cannot show the judge right or wrong on
that figure: the Result says "not shown" for it instead of "fails", and a real failure on
another figure still fails.

The verdicts go to ``verdicts.jsonl`` in the run folder as they come, one per case and
repeat, so a stopped pass continues and a pass on the other half adds to the same run.
``agreement.json`` records the set and its checksums, the criterion, the judge model and
the sha256 of each file whose text the judge reads. A pass whose files differ from the
recorded ones is refused, because its verdicts would mix two judges: a changed rubric
gets a new run name.
"""

from __future__ import annotations

import dataclasses
import functools
import statistics
from dataclasses import dataclass
from pathlib import Path

import reference_labels
import scoring
from checkers import _llm_judge
from errors import EvalError
from files import read_json, read_jsonl_if_present, sha256_of_file, write_json

PLANTED_CAUGHT = 0.8
PRECISION = 0.7
MISSED = 1 / 3
SETUP_FILE = "agreement.json"
VERSION = "reference"
DEFAULT_REPEATS = 3
CHECKERS_DIR = scoring.EVAL_DIR / "checkers"
RUBRICS_DIR = scoring.EVAL_DIR / "rubrics"
SHARED_JUDGE_FILES = ("_llm_judge.py", "_story_text.py")
SHARED_RUBRIC_FILES = (_llm_judge.DEFINITIONS_FILE,)


class AgreementRefused(EvalError):
    pass


@dataclass(frozen=True)
class Share:
    """``weighted_hits`` of ``weighted_total`` estimate the share; ``hits`` of ``total`` count labels."""

    hits: int
    total: int
    weighted_hits: float
    weighted_total: float

    @property
    def rate(self):
        return self.weighted_hits / self.weighted_total if self.weighted_total else None

    @property
    def weighted(self):
        return abs(self.weighted_hits - self.hits) > 1e-9 or abs(self.weighted_total - self.total) > 1e-9

    def cell(self, about=""):
        if not self.total:
            return "n/a (0)"
        plain = f"{self.hits}/{self.total}"
        if self.weighted:
            return f"{about}{percent(self.rate)} ({plain} labels, weighted)"
        return f"{about}{percent(self.rate)} ({plain})"


def percent(rate, places=0):
    return f"{100 * rate:.{places}f} %"


def mean_cell(rate):
    return "not shown" if rate is None else f"{percent(rate)} (mean)"


def share_of(labels, counted):
    hits = [label for label in labels if counted(label)]
    return Share(len(hits), len(labels), sum(label.stands_for for label in hits), sum(label.stands_for for label in labels))


def rule_failures(planted, precision, missed, misses_estimable):
    """The rules of judges.md that these rates break. ``None`` is a figure the half cannot show."""
    reasons = []
    if planted is None:
        reasons.append("no planted faults to catch")
    elif planted < PLANTED_CAUGHT:
        reasons.append(f"planted {percent(planted, 1)} < {percent(PLANTED_CAUGHT)}")
    if precision is not None and precision < PRECISION:
        reasons.append(f"precision {percent(precision, 1)} < {percent(PRECISION)}")
    if not misses_estimable:
        reasons.append("misses unknown")
    elif missed is not None and missed > MISSED:
        reasons.append(f"missed {percent(missed, 1)} > a third")
    return reasons


def rule_unshown(precision, missed, misses_estimable):
    """The figures that the half holds no label to judge: the judge cannot be shown wrong on them."""
    reasons = []
    if precision is None:
        reasons.append("no flag on a labelled output in this half, so no precision")
    if misses_estimable and missed is None:
        reasons.append("no labelled fault in this half, so no misses")
    return reasons


def result_of(failures, unshown):
    if failures:
        hidden = "".join(f"; not shown: {reason}" for reason in unshown)
        return "fails: " + "; ".join(failures) + hidden
    if unshown:
        return "not shown: " + "; ".join(unshown)
    return "**passes**"


@dataclass
class AgreementRow:
    """One repeat of one criterion against one half: what the rules of judges.md count."""

    criterion: str
    judge: str
    half: str
    planted: Share
    false_alarms: Share
    precision: Share
    missed: Share
    misses_estimable: bool
    missing_verdicts: int
    cost_per_100: float | None
    repeat: int = 1

    def failures(self):
        return rule_failures(self.planted.rate, self.precision.rate, self.missed.rate, self.misses_estimable)

    def unshown(self):
        return rule_unshown(self.precision.rate, self.missed.rate, self.misses_estimable)

    @property
    def result(self):
        return result_of(self.failures(), self.unshown())

    def missed_cell(self):
        if not self.misses_estimable:
            return f"unknown ({self.missed.hits} of {self.missed.total} labelled faults)"
        return self.missed.cell(about="about ")

    def markdown(self):
        cost = "n/a" if self.cost_per_100 is None else f"${self.cost_per_100:.3f}"
        alarms = f"{self.false_alarms.hits}/{self.false_alarms.total}" if self.false_alarms.total else "–"
        return (
            f"| {self.criterion} | {self.judge} | {self.planted.cell()} | {alarms} | {self.precision.cell()} | "
            f"{self.missed_cell()} | {cost} | {self.result} |"
        )


@dataclass(frozen=True)
class AgreementMeanRow:
    """The row of judges.md for one criterion against one half: the mean of the repeats, which decides."""

    criterion: str
    judge: str
    half: str
    repeats: tuple

    def mean_of(self, figure):
        rates = [getattr(row, figure).rate for row in self.repeats]
        shown = [rate for rate in rates if rate is not None]
        return statistics.mean(shown) if shown else None

    @property
    def misses_estimable(self):
        return all(row.misses_estimable for row in self.repeats)

    def failures(self):
        return rule_failures(self.mean_of("planted"), self.mean_of("precision"), self.mean_of("missed"), self.misses_estimable)

    def unshown(self):
        return rule_unshown(self.mean_of("precision"), self.mean_of("missed"), self.misses_estimable)

    @property
    def result(self):
        return result_of(self.failures(), self.unshown())

    @property
    def cost_per_100(self):
        costs = [row.cost_per_100 for row in self.repeats if row.cost_per_100 is not None]
        return statistics.mean(costs) if costs else None

    def missed_cell(self):
        return "unknown" if not self.misses_estimable else self.mean_cell_of("missed", "n/a (0)")

    def mean_cell_of(self, figure, empty):
        if not any(getattr(row, figure).total for row in self.repeats):
            return empty
        return mean_cell(self.mean_of(figure))

    def repeats_line(self):
        figures = []
        for figure, name in (("planted", "planted"), ("false_alarms", "false alarms"), ("precision", "precision"), ("missed", "missed")):
            figures.append(f"{name} " + " / ".join(self.repeat_cell(row, figure) for row in self.repeats))
        return "repeats: " + "; ".join(figures)

    def repeat_cell(self, row, figure):
        share = getattr(row, figure)
        if figure == "false_alarms":
            return f"{share.hits}/{share.total}" if share.total else "–"
        if figure == "missed" and not row.misses_estimable:
            return "unknown"
        return share.cell()

    def markdown(self):
        cost = "n/a" if self.cost_per_100 is None else f"${self.cost_per_100:.3f}"
        row = (
            f"| {self.criterion} | {self.judge} | {self.mean_cell_of('planted', 'n/a (0)')} | "
            f"{self.mean_cell_of('false_alarms', '–')} | {self.mean_cell_of('precision', 'not shown')} | "
            f"{self.missed_cell()} | {cost} | {self.result} |"
        )
        return row if len(self.repeats) == 1 else row + "\n" + self.repeats_line()


TABLE_HEAD = (
    "| Criterion | Checker | Planted | False alarms | Precision | Missed | Cost | Result |\n"
    "|---|---|---|---|---|---|---|---|"
)


def fault_of(row):
    found = row.get("verdict") if row else None
    return found.get("fault") if found else None


def count_row(criterion, judge, half, labels, verdicts, misses_estimable, repeat=1):
    real = [label for label in labels if not label.planted]
    planted = [label for label in labels if label.planted]
    flagged = [label for label in real if fault_of(verdicts.get(label.case)) is True]
    faults = [label for label in real if label.fault]
    copies = [label.unchanged_copy for label in planted if label.unchanged_copy]
    valid_planted = [label for label in planted if fault_of(verdicts.get(label.case)) is not None]
    valid_copies = [case for case in copies if fault_of(verdicts.get(case)) is not None]
    alarms = [case for case in valid_copies if fault_of(verdicts.get(case)) is True]
    cases = {label.case for label in labels} | set(copies)
    costs = [verdicts[label.case].get("cost") or 0.0 for label in real if label.case in verdicts]
    return AgreementRow(
        criterion=criterion,
        judge=judge,
        half=half,
        planted=share_of(valid_planted, lambda label: fault_of(verdicts.get(label.case)) is True),
        false_alarms=Share(len(alarms), len(valid_copies), len(alarms), len(valid_copies)),
        precision=share_of(flagged, lambda label: label.fault),
        missed=share_of(faults, lambda label: fault_of(verdicts.get(label.case)) is not True),
        misses_estimable=misses_estimable,
        missing_verdicts=sum(1 for case in cases if fault_of(verdicts.get(case)) is None),
        cost_per_100=100 * sum(costs) / len(costs) if costs else None,
        repeat=repeat,
    )


def count_repeats(criterion, judge, half, labels, rows, misses_estimable, repeats):
    counted = []
    for repeat in range(1, repeats + 1):
        verdicts = {row["case_id"]: row for row in rows if row["repeat"] == repeat}
        counted.append(count_row(criterion, judge, half, labels, verdicts, misses_estimable, repeat))
    return AgreementMeanRow(criterion, judge, half, tuple(counted))


def judge_text_files(criterion):
    """``(name, path)``: the name is the one ``agreement.json`` records, from the eval folder."""
    files = [
        (f"checkers/{criterion}.py", CHECKERS_DIR / f"{criterion}.py"),
        *((f"checkers/{name}", CHECKERS_DIR / name) for name in SHARED_JUDGE_FILES),
        *((f"rubrics/{name}", RUBRICS_DIR / name) for name in SHARED_RUBRIC_FILES),
    ]
    rubric = RUBRICS_DIR / f"{criterion}.md"
    return files + ([("rubrics/" + rubric.name, rubric)] if rubric.exists() else [])


def judge_text_checksums(criterion):
    return {name: sha256_of_file(path) for name, path in judge_text_files(criterion)}


def with_model(checker, model):
    if model is None:
        return checker, checker.judge.name
    if checker.judge.name == scoring.SCRIPT:
        raise AgreementRefused(f"{checker.criterion} is checked by a script; it takes no --model")
    return dataclasses.replace(checker, check=functools.partial(checker.check, model=model)), model


def start_run(folder, setup):
    folder = Path(folder)
    path = folder / SETUP_FILE
    if path.exists():
        recorded = read_json(path)
        if recorded != setup:
            changed = sorted(key for key in set(recorded) | set(setup) if recorded.get(key) != setup.get(key))
            raise AgreementRefused(
                f"{folder} holds an agreement run that differs in {', '.join(changed)}; give the changed judge a new --run name"
            )
        return
    folder.mkdir(parents=True, exist_ok=True)
    write_json(path, setup)


def pending_verdicts(case_set, checker, labels, repeats):
    cases = {case["case_id"]: case for case in case_set.cases}
    wanted = [label.case for label in labels] + [label.unchanged_copy for label in labels if label.unchanged_copy]
    pending = []
    for repeat in range(1, repeats + 1):
        for case_id in dict.fromkeys(wanted):
            case = cases[case_id]
            item = scoring.item_of(case, case["item"]["answer"])
            pending.append(scoring.PendingVerdict(f"{checker.criterion}|{case_id}|r{repeat}", checker.criterion, VERSION, repeat, item, checker))
    return pending


def score_agreement(folder, case_set, checker, model, half, ctx, workers, repeats=DEFAULT_REPEATS):
    """``row`` is ``None`` until every verdict is in."""
    reference = reference_labels.criterion_reference(case_set, checker.criterion)
    labels = reference_labels.labels_for(case_set, checker.criterion, half)
    if not labels:
        raise AgreementRefused(f"case set {case_set.name} has no {half} label for {checker.criterion}")
    judged, judge = with_model(checker, model)
    start_run(
        folder,
        {
            "case_set": case_set.name,
            "set_sha256": case_set.set_sha256,
            "labels_sha256": case_set.labels_sha256,
            "criterion": checker.criterion,
            "judge": judge,
            "judge_text_sha256": judge_text_checksums(checker.criterion),
        },
    )
    pending = pending_verdicts(case_set, judged, labels, repeats)
    report = scoring.run_checks(folder, pending, ctx, workers)
    keys = {one.key for one in pending}
    rows = [row for row in read_jsonl_if_present(Path(folder) / scoring.VERDICTS_FILE) if row["key"] in keys]
    if report.stop or report.failed_at_provider or len(rows) < len(keys):
        return None, report
    return count_repeats(checker.criterion, judge, half, labels, rows, reference["misses_estimable"], repeats), report
