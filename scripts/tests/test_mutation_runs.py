"""Unit tests for scripts/mutation_runs.py: the run records, their retention and the status text."""

from __future__ import annotations

import os
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import mutation_runs  # noqa: E402
from mutation_config import parse_config  # noqa: E402

CONFIG = parse_config(
    """
    [[exclude]]
    file = "**/*_tests.rs"
    reason = "tests"
    [[exclude]]
    file = "src/test_support/**"
    reason = "test helpers"
    [[accepted]]
    file = "src/a.rs"
    function = "keep"
    mutation = "replace keep -> bool with true"
    reason = "equivalent: keep is always true here"
    """
)


def outcome(name: str, function: str, summary: str) -> dict:
    return {
        "scenario": {"Mutant": {"name": name, "file": name.split(":")[0], "function": {"function_name": function}}},
        "summary": summary,
    }


def record(**changes) -> mutation_runs.RunRecord:
    fields = dict(
        run_id="20261129-120000-changed",
        form=mutation_runs.FORM_CHANGED,
        commit="a" * 40,
        caller="/c",
        worktree="/w",
        target="/t",
        started="2026-11-29T12:00:00+0000",
        base="b" * 40,
        mutants=4,
    )
    fields.update(changes)
    return mutation_runs.RunRecord(**fields)


OUTCOMES = {
    "total_mutants": 4,
    "outcomes": [
        {"scenario": "Baseline", "summary": "Success"},
        outcome("src/a.rs:3:5: replace keep -> bool with true", "keep", "MissedMutant"),
        outcome("src/a.rs:9:5: replace drop_it -> bool with false", "drop_it", "MissedMutant"),
        outcome("src/a.rs:12:7: replace + with - in add", "add", "CaughtMutant"),
        outcome("src/b.rs:4:1: replace slow with ()", "slow", "Timeout"),
    ],
}


class RunRecordTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)

    def test_a_record_survives_a_save_and_a_load(self):
        saved = record(copied={"src/a.rs": "f" * 64}, deleted=["src/b.rs"], runner_pid=42)
        saved.save(self.root)
        self.assertEqual(mutation_runs.RunRecord.load(self.root), saved)

    def test_each_form_keeps_its_own_newest_runs(self):
        full = [f"202611{day:02}-000000-all" for day in range(1, 6)]
        changed = [f"202611{day:02}-120000-changed" for day in range(1, 13)]
        removed = mutation_runs.runs_to_remove(sorted(full + changed))
        self.assertEqual(removed, sorted(full[:2] + changed[:2]))

    def test_ten_short_runs_do_not_push_out_a_full_run(self):
        ids = ["20261101-000000-all"] + [f"202611{day:02}-000000-changed" for day in range(2, 14)]
        self.assertNotIn("20261101-000000-all", mutation_runs.runs_to_remove(ids))

    def test_run_ids_are_the_run_folders_oldest_first(self):
        for run_id in ("20261129-120000-all", "20261128-120000-changed"):
            (self.root / "runs" / run_id).mkdir(parents=True)
            record(run_id=run_id).save(self.root / "runs" / run_id)
        (self.root / "runs" / "half-made").mkdir()
        store = mutation_runs.RunStore(self.root)
        self.assertEqual(store.run_ids(), ["20261128-120000-changed", "20261129-120000-all"])

    def test_the_results_root_follows_the_override(self):
        with mock.patch.dict(os.environ, {mutation_runs.ROOT_ENV: str(self.root)}):
            self.assertEqual(mutation_runs.results_root(), self.root)

    def test_the_end_state_follows_the_cargo_mutants_exit_code(self):
        self.assertEqual(mutation_runs.end_state(0, stopped=False), "finished")
        self.assertEqual(mutation_runs.end_state(2, stopped=False), "finished")
        self.assertEqual(mutation_runs.end_state(4, stopped=False), "baseline failed")
        self.assertEqual(mutation_runs.end_state(1, stopped=False), "failed")
        self.assertEqual(mutation_runs.end_state(2, stopped=True), "stopped")

    def test_a_run_with_no_end_record_and_no_lock_died(self):
        self.assertEqual(mutation_runs.run_state(None, live=True), "running")
        self.assertTrue(mutation_runs.run_state(None, live=False).startswith("died"))
        self.assertEqual(mutation_runs.run_state({"state": "stopped"}, live=False), "stopped")


class StatusTests(unittest.TestCase):
    def render(self, state: str, outcomes: dict | None = OUTCOMES, **changes) -> list[str]:
        return mutation_runs.render_status(record(**changes), state, outcomes, CONFIG, Path("/r/run"))

    def test_a_running_run_shows_progress_and_no_survivor_list(self):
        lines = self.render("running")
        self.assertIn("  Progress: 4 of 4 mutants tested (caught 1, missed 2, unviable 0, timeout 1)", lines)
        self.assertFalse(any(line.startswith("Survivors") for line in lines))

    def test_an_ended_run_lists_the_survivors_that_are_not_accepted(self):
        lines = self.render("finished")
        start = lines.index("Survivors: 1 (1 accepted, not listed)")
        self.assertEqual(lines[start + 1], "  src/a.rs:9  drop_it: replace drop_it -> bool with false")
        self.assertIn("  src/b.rs:4  slow: replace slow with ()", lines)
        self.assertFalse(any("keep" in line for line in lines))

    def test_the_total_is_the_listed_count_not_the_count_cargo_mutants_has_reached(self):
        partial = {"total_mutants": 1, "outcomes": OUTCOMES["outcomes"][:2]}
        lines = self.render("running", outcomes=partial, mutants=22)
        self.assertIn("  Progress: 1 of 22 mutants tested (caught 0, missed 1, unviable 0, timeout 0)", lines)

    def test_a_run_before_its_first_outcome_counts_from_the_record(self):
        lines = self.render("running", outcomes=None)
        self.assertIn("  Progress: 0 of 4 mutants tested (caught 0, missed 0, unviable 0, timeout 0)", lines)

    def test_the_full_form_names_its_files_and_no_base(self):
        lines = self.render("finished", form=mutation_runs.FORM_ALL, base=None, files=["src/a.rs"])
        self.assertIn("  Form: all production code, commit aaaaaaaaaaaa", lines)
        self.assertIn("  Files: src/a.rs", lines)
        self.assertFalse(any(line.startswith("  Base") for line in lines))


class StatusTests(unittest.TestCase):
    def render(self, state: str, outcomes: dict | None = OUTCOMES, **changes) -> list[str]:
        return mutation_runs.render_status(record(**changes), state, outcomes, CONFIG, Path("/r/run"))

    def test_a_running_run_shows_progress_and_no_survivor_list(self):
        lines = self.render("running")
        self.assertIn("  Progress: 4 of 4 mutants tested (caught 1, missed 2, unviable 0, timeout 1)", lines)
        self.assertFalse(any(line.startswith("Survivors") for line in lines))

    def test_an_ended_run_lists_the_survivors_that_are_not_accepted(self):
        lines = self.render("finished")
        start = lines.index("Survivors: 1 (1 accepted, not listed)")
        self.assertEqual(lines[start + 1], "  src/a.rs:9  drop_it: replace drop_it -> bool with false")
        self.assertIn("  src/b.rs:4  slow: replace slow with ()", lines)
        self.assertFalse(any("keep" in line for line in lines))

    def test_the_total_is_the_listed_count_not_the_count_cargo_mutants_has_reached(self):
        partial = {"total_mutants": 1, "outcomes": OUTCOMES["outcomes"][:2]}
        lines = self.render("running", outcomes=partial, mutants=22)
        self.assertIn("  Progress: 1 of 22 mutants tested (caught 0, missed 1, unviable 0, timeout 0)", lines)

    def test_a_run_before_its_first_outcome_counts_from_the_record(self):
        lines = self.render("running", outcomes=None)
        self.assertIn("  Progress: 0 of 4 mutants tested (caught 0, missed 0, unviable 0, timeout 0)", lines)

    def test_the_full_form_names_its_files_and_no_base(self):
        lines = self.render("finished", form=mutation_runs.FORM_ALL, base=None, files=["src/a.rs"])
        self.assertIn("  Form: all production code, commit aaaaaaaaaaaa", lines)
        self.assertIn("  Files: src/a.rs", lines)
        self.assertFalse(any(line.startswith("  Base") for line in lines))

    def test_a_timeout_of_a_full_run_is_run_again_in_the_full_form(self):
        lines = self.render("finished", form=mutation_runs.FORM_ALL, base=None)
        self.assertTrue(any("mutants start --all --file <its file>" in line for line in lines))


if __name__ == "__main__":
    unittest.main()
