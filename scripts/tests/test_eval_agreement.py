"""Unit tests for scoring a checker against reference labels: the split into halves
(``reference_labels.py``), the row of judges.md and the pass rule (``agreement.py``), the
``loop.py agreement`` command, and the judge-reference set of prompt-evals ticket 07
(``ticket07_reference.py``).

The checker of the command test is a fake module that calls no model; it is named for a
real criterion, so the run records the checksums of that criterion's real judge files.
"""

from __future__ import annotations

import argparse
import contextlib
import io
import json
import sys
import tempfile
import types
import unittest
import unittest.mock
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS))
sys.path.insert(0, str(SCRIPTS / "eval"))

import agreement  # noqa: E402
import case_sets  # noqa: E402
import loop  # noqa: E402
import reference_labels  # noqa: E402
import scoring  # noqa: E402
import ticket07_reference  # noqa: E402
import trial_context  # noqa: E402
from files import jsonl_text, read_jsonl_if_present  # noqa: E402

Label = reference_labels.ReferenceLabel
SOURCE = case_sets.CaseSetSource(
    description="test reference", source="/x", source_commit="abc1234", source_commit_basis="test", made_by=None
)
CRITERION = "garbled_sentence"


def label(case, fault, *, reader="opus-first-run", stands_for=1.0, unchanged_copy=None, half=reference_labels.TUNING):
    return Label(case, CRITERION, fault, reader, half, stands_for, unchanged_copy)


def planted(case, copy):
    return label(case, True, reader=reference_labels.PLANTED, unchanged_copy=copy)


def verdict_row(fault, cost=0.0):
    return {"verdict": {"fault": fault}, "cost": cost}


def all_rules_met_row():
    labels = [planted("p1", "c1"), label("c1", False), label("f1", True), label("f2", True), label("n1", False)]
    verdicts = {"p1": verdict_row(True), "c1": verdict_row(False), "f1": verdict_row(True), "f2": verdict_row(True), "n1": verdict_row(False)}
    return agreement.count_row(CRITERION, "glm", "tuning", labels, verdicts, misses_estimable=True)


class SplitTests(unittest.TestCase):
    def test_each_group_is_dealt_to_both_halves_and_the_seed_fixes_the_split(self):
        entries = [("a", f"t{n}", "fault") for n in range(5)] + [("a", f"f{n}", "clean") for n in range(4)] + [("b", "x", "fault")]
        halves = reference_labels.assign_halves(entries, seed=7)
        self.assertEqual(halves, reference_labels.assign_halves(list(reversed(entries)), seed=7))
        for group in ("fault", "clean"):
            dealt = [halves[("a", case)] for criterion, case, g in entries if criterion == "a" and g == group]
            self.assertLessEqual(abs(dealt.count("tuning") - dealt.count("held-out")), 1)
        of_a = [half for (criterion, _), half in halves.items() if criterion == "a"]
        counts = [of_a.count(half) for half in reference_labels.HALVES]
        self.assertLessEqual(abs(counts[0] - counts[1]), 1)
        self.assertNotEqual(halves, reference_labels.assign_halves(entries, seed=8))


class CountRowTests(unittest.TestCase):
    def test_a_checker_that_meets_every_rule_passes(self):
        row = all_rules_met_row()
        self.assertEqual(row.result, "**passes**")
        self.assertIn("| garbled_sentence | glm | 100 % (1/1) | 0/1 | 100 % (2/2) | about 0 % (0/2) |", row.markdown())

    def test_precision_and_misses_weigh_each_label_by_what_it_stands_for(self):
        labels = [label("f1", True), label("n1", False, stands_for=3.0), label("f2", True, stands_for=4.0)]
        verdicts = {"f1": verdict_row(True), "n1": verdict_row(True), "f2": verdict_row(False)}
        row = agreement.count_row(CRITERION, "glm", "tuning", labels, verdicts, misses_estimable=True)
        self.assertAlmostEqual(row.precision.rate, 1 / 4)
        self.assertAlmostEqual(row.missed.rate, 4 / 5)
        self.assertIn("25 % (1/2 labels, weighted)", row.markdown())
        self.assertIn("about 80 % (1/2 labels, weighted)", row.markdown())
        self.assertIn("precision 25.0 % < 70 %", row.result)
        self.assertIn("missed 80.0 % > a third", row.result)

    def test_a_missing_verdict_is_a_miss_and_is_counted_but_never_a_flag(self):
        labels = [label("f1", True), label("f2", True)]
        verdicts = {"f1": verdict_row(True), "f2": {"verdict": {"fault": None, "invalid": "quote_not_in_text"}, "cost": 0.0}}
        row = agreement.count_row(CRITERION, "glm", "tuning", labels, verdicts, misses_estimable=True)
        self.assertEqual((row.missed.hits, row.missed.total), (1, 2))
        self.assertEqual(row.missing_verdicts, 1)
        self.assertEqual(row.precision.total, 1)

    def test_planted_faults_and_false_alarms_on_their_unchanged_copies(self):
        labels = [planted("p1", "c1"), planted("p2", "c2"), label("c1", False), label("c2", False)]
        verdicts = {"p1": verdict_row(True), "p2": verdict_row(False), "c1": verdict_row(True), "c2": verdict_row(False)}
        row = agreement.count_row(CRITERION, "glm", "tuning", labels, verdicts, misses_estimable=True)
        self.assertEqual((row.planted.hits, row.planted.total), (1, 2))
        self.assertEqual((row.false_alarms.hits, row.false_alarms.total), (1, 2))
        self.assertIn("planted 50.0 % < 80 %", row.result)

    def test_unknown_misses_cannot_pass_and_a_figure_the_half_cannot_show_is_not_a_failure(self):
        row = all_rules_met_row()
        row.misses_estimable = False
        self.assertEqual(row.result, "fails: misses unknown")
        self.assertIn("unknown (0 of 2 labelled faults)", row.markdown())

    def test_a_half_with_no_flag_on_a_labelled_output_and_no_labelled_fault_is_not_shown(self):
        labels = [planted("p1", "c1"), label("c1", False)]
        verdicts = {"p1": verdict_row(True), "c1": verdict_row(False)}
        row = agreement.count_row(CRITERION, "glm", "tuning", labels, verdicts, misses_estimable=True)
        self.assertEqual(
            row.result,
            "not shown: no flag on a labelled output in this half, so no precision; no labelled fault in this half, so no misses",
        )

    def test_a_real_failure_on_another_figure_still_fails_and_the_unshown_figure_is_named(self):
        labels = [planted("p1", "c1"), label("c1", False)]
        verdicts = {"p1": verdict_row(False), "c1": verdict_row(True)}
        row = agreement.count_row(CRITERION, "glm", "tuning", labels, verdicts, misses_estimable=True)
        self.assertTrue(row.result.startswith("fails: planted 0.0 % < 80 %"))
        self.assertIn("not shown: no labelled fault in this half, so no misses", row.result)

    def test_one_passing_repeat_and_two_failing_ones_fail_on_the_mean(self):
        passing = all_rules_met_row()
        labels = [planted("p1", "c1"), label("c1", False), label("f1", True)]
        verdicts = {"p1": verdict_row(False), "c1": verdict_row(False), "f1": verdict_row(False)}
        failing = agreement.count_row(CRITERION, "glm", "tuning", labels, verdicts, misses_estimable=True)
        mean = agreement.AgreementMeanRow(CRITERION, "glm", "tuning", (passing, failing, failing))
        self.assertAlmostEqual(mean.mean_of("planted"), 1 / 3)
        self.assertTrue(mean.result.startswith("fails: planted 33.3 % < 80 %"))
        self.assertIn("repeats: planted 100 % (1/1) / 0 % (0/1) / 0 % (0/1)", mean.markdown())

    def test_cost_is_per_100_real_outputs(self):
        labels = [planted("p1", "c1"), label("c1", False), label("f1", True)]
        verdicts = {"p1": verdict_row(True, 9.0), "c1": verdict_row(False, 0.01), "f1": verdict_row(True, 0.03)}
        row = agreement.count_row(CRITERION, "glm", "tuning", labels, verdicts, misses_estimable=True)
        self.assertAlmostEqual(row.cost_per_100, 2.0)


def reference_case(case_id, answer):
    return {
        "case_id": case_id,
        "kind": "narration",
        "story": "s1",
        "item": {
            "narrator_mode": "novel",
            "perspective": "third",
            "tense": "past",
            "persona": "Julian",
            "input": "Julian waits.",
            "previous": [{"kind": "narration", "text": "The gate stands open."}],
            "answer": answer,
        },
    }


def reference_row(case, fault, half, reader="opus-first-run", unchanged_copy=None):
    found = {"fault": fault, "reader": reader, "half": half, "stands_for": 1.0}
    if unchanged_copy:
        found["unchanged_copy"] = unchanged_copy
    return {"case": case, "note": "", "reference": {CRITERION: found}}


def make_reference_set(name):
    cases = [reference_case("r1", "Garbled the of."), reference_case("r2", "Clean."), reference_case("p1", "Planted the of."), reference_case("r3", "Garbled held out the of.")]
    rows = [
        reference_row("r1", True, "tuning"),
        reference_row("r2", False, "tuning"),
        reference_row("p1", True, "tuning", reader=reference_labels.PLANTED, unchanged_copy="r2"),
        reference_row("r3", True, "held-out"),
    ]
    meta = {"split": {"seed": 1}, "criteria": {CRITERION: {"misses_estimable": True, "note": "test"}}}
    case_sets.write_case_set(name, reference_labels.KIND, SOURCE, cases, jsonl_text(rows), reference=meta)


def fake_checker_module(calls):
    def check(item, ctx, model="fake-judge"):
        calls.append((item["case_id"], model))
        return {"fault": "the of" in item["answer"], "detail": model, "invalid": None}

    return types.SimpleNamespace(
        __name__="checkers.fake", CRITERION=CRITERION, KINDS={"narration"}, SCOPE="answer", JUDGE=scoring.Judge("fake-judge", False), check=check
    )


class FakeCheckers:
    def __init__(self, module):
        self.module = module

    def modules(self):
        return [self.module]


def agreement_args(out, **overrides):
    values = {"cases": "ref", "criterion": CRITERION, "model": None, "half": "tuning", "run": "r", "budget": 1.0, "repeats": 1, "workers": 2, "out": str(out)}
    return argparse.Namespace(**{**values, **overrides})


def no_model_context(trial_name, session_owner, budget, spent):
    return trial_context.TrialContext(None, budget, spent=spent, failure_limit=3)


class AgreementCommandTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        patch = unittest.mock.patch.object(case_sets, "CASES_ROOT", Path(directory.name) / "cases")
        patch.start()
        self.addCleanup(patch.stop)
        case_sets.CASES_ROOT.mkdir()
        self.rubrics_root = Path(directory.name) / "rubrics"
        self.rubrics_root.mkdir()
        self.out = Path(directory.name) / "run"
        make_reference_set("ref")
        self.calls = []
        self.checkers = FakeCheckers(fake_checker_module(self.calls))

    def agree(self, **overrides):
        lines = []
        row = loop.cmd_agreement(agreement_args(self.out, **overrides), make_ctx=no_model_context, out=lines.append, checkers=self.checkers)
        return row, "\n".join(lines)

    def test_the_command_judges_one_half_with_the_planted_copies_and_prints_the_row(self):
        row, printed = self.agree()
        self.assertEqual(sorted(case for case, _ in self.calls), ["p1", "r1", "r2"])
        self.assertIn(agreement.TABLE_HEAD, printed)
        self.assertIn(row.markdown(), printed)
        first = row.repeats[0]
        self.assertEqual((first.precision.hits, first.precision.total), (1, 1))
        setup = json.loads((self.out / agreement.SETUP_FILE).read_text(encoding="utf-8"))
        self.assertIn("checkers/_llm_judge.py", setup["judge_text_sha256"])
        self.assertIn("rubrics/garbled_sentence.md", setup["judge_text_sha256"])
        self.assertIn("rubrics/definitions.json", setup["judge_text_sha256"])

    def test_the_repeats_option_judges_each_case_that_many_times_and_the_key_carries_the_repeat(self):
        row, printed = self.agree(repeats=3)
        self.assertEqual(len(self.calls), 9)
        self.assertEqual(len(row.repeats), 3)
        self.assertIn("repeats: planted", printed)
        verdicts = read_jsonl_if_present(self.out / scoring.VERDICTS_FILE)
        self.assertEqual(len(verdicts), 9)
        self.assertEqual({one["repeat"] for one in verdicts}, {1, 2, 3})
        self.assertEqual(len({one["key"] for one in verdicts}), 9)

    def test_a_changed_rubric_refuses_the_same_run_name(self):
        self.with_rubrics()
        self.agree()
        (self.rubrics / f"{CRITERION}.md").write_text("changed rubric\n", encoding="utf-8")
        with self.assertRaisesRegex(agreement.AgreementRefused, "judge_text_sha256"):
            self.agree()

    def test_a_changed_case_file_refuses_the_same_run_name(self):
        self.agree()
        path = case_sets.CASES_ROOT / "ref" / case_sets.CASES_FILE
        stored = [json.loads(line) for line in path.read_text(encoding="utf-8").splitlines()]
        stored[0]["story"] = "another-story"
        path.write_text("".join(json.dumps(row) + "\n" for row in stored), encoding="utf-8")
        with self.assertRaisesRegex(agreement.AgreementRefused, "set_sha256"):
            self.agree()

    def test_a_changed_criterion_definition_refuses_the_same_run_name(self):
        self.with_rubrics()
        self.agree()
        definitions = json.loads((self.rubrics / "definitions.json").read_text(encoding="utf-8"))
        definitions["criteria"][0]["line"] = "Changed line."
        (self.rubrics / "definitions.json").write_text(json.dumps(definitions), encoding="utf-8")
        with self.assertRaisesRegex(agreement.AgreementRefused, "judge_text_sha256"):
            self.agree()

    def with_rubrics(self):
        """A copy of the judge text under ``tests``, so a test can change a rubric or a definition."""
        rubrics = Path(tempfile.mkdtemp(dir=self.rubrics_root))
        for name in ("definitions.json", f"{CRITERION}.md"):
            (rubrics / name).write_text((agreement.RUBRICS_DIR / name).read_text(encoding="utf-8"), encoding="utf-8")
        patch = unittest.mock.patch.object(agreement, "RUBRICS_DIR", rubrics)
        patch.start()
        self.addCleanup(patch.stop)
        self.rubrics = rubrics

    def test_the_other_half_adds_to_the_run_and_a_done_half_calls_no_judge_again(self):
        self.agree()
        self.agree()
        self.assertEqual(len(self.calls), 3)
        row, _ = self.agree(half="held-out")
        self.assertEqual([case for case, _ in self.calls[3:]], ["r3"])
        self.assertEqual(row.half, "held-out")

    def test_the_model_option_reaches_the_checker_and_a_changed_judge_needs_a_new_run(self):
        row, _ = self.agree(model="other-judge")
        self.assertEqual({model for _, model in self.calls}, {"other-judge"})
        self.assertEqual(row.judge, "other-judge")
        with self.assertRaisesRegex(agreement.AgreementRefused, "differs in judge"):
            self.agree(model="third-judge")

    def test_a_script_checker_takes_no_model(self):
        self.checkers.module.JUDGE = scoring.Judge(scoring.SCRIPT, True)
        with self.assertRaisesRegex(agreement.AgreementRefused, "takes no --model"):
            self.agree(model="glm")

    def test_a_reference_set_is_never_replayed(self):
        args = argparse.Namespace(connection="conn-go", reasoning_effort=None, cases="ref")
        with unittest.mock.patch.object(loop, "load_connection", return_value=None):
            with self.assertRaisesRegex(loop.LoopError, "loop.py agreement"):
                loop.cmd_run(args)

    def test_an_unknown_half_is_refused(self):
        case_set = case_sets.load_case_set("ref")
        with self.assertRaises(reference_labels.ReferenceSetError):
            reference_labels.labels_for(case_set, CRITERION, "both")


class Ticket07ReferenceTests(unittest.TestCase):
    def test_flagged_outputs_stand_for_themselves_and_the_clean_sample_for_its_stratum(self):
        pool = [f"o{n}" for n in range(6)]
        verdicts = {(CRITERION, case): {"hy4-flash": False, "glm-5.3-flash": False} for case in pool}
        verdicts[(CRITERION, "o0")]["glm-5.3-flash"] = True
        first_run = {"o0": {CRITERION: True}, "o1": {CRITERION: False}, "o2": {CRITERION: True}}
        table = reference_labels.LabelTable()
        meta = ticket07_reference.add_real_labels(table, CRITERION, pool, first_run, {}, verdicts)
        self.assertTrue(meta["misses_estimable"])
        self.assertEqual(table.labels["o0"][CRITERION]["stands_for"], 1.0)
        self.assertEqual(table.labels["o1"][CRITERION]["stands_for"], 2.5)
        self.assertNotIn("o3", table.labels)

    def test_a_flagged_output_without_a_label_is_refused(self):
        verdicts = {(CRITERION, "o0"): {"hy4-flash": True, "glm-5.3-flash": False}}
        with self.assertRaises(ticket07_reference.Ticket07Error):
            ticket07_reference.add_real_labels(reference_labels.LabelTable(), CRITERION, ["o0"], {}, {}, verdicts)

    def test_logic_error_keeps_only_the_whole_story_labels_and_its_misses_are_unknown(self):
        criterion = "logic_or_continuity_error"
        first_run = {"o0": {criterion: True}}
        step_2 = {"o1": {criterion: True}}
        table = reference_labels.LabelTable()
        meta = ticket07_reference.add_real_labels(table, criterion, ["o0", "o1"], first_run, step_2, {})
        self.assertFalse(meta["misses_estimable"])
        self.assertEqual(list(table.labels), ["o1"])
        self.assertEqual(table.labels["o1"][criterion]["reader"], ticket07_reference.STEP_2)

    def test_a_case_belongs_to_the_story_its_id_names(self):
        self.assertEqual(ticket07_reference.story_for("pt16-s1-0"), "pt16-s1")
        self.assertEqual(ticket07_reference.story_for("ap3-07~skips_ahead"), "ap3")
        self.assertEqual(ticket07_reference.story_for("par-12"), "parroting-trial")


if __name__ == "__main__":
    unittest.main()
