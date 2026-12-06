"""Unit tests for scripts/mutation_runs.py: the run records, their retention and the status text."""

from __future__ import annotations

import json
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


def full_record(run_id: str, **changes) -> mutation_runs.RunRecord:
    return record(run_id=run_id, form=mutation_runs.FORM_ALL, base=None, **changes)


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
        saved = record(snapshot_parent="c" * 40, runner_pid=42)
        saved.save(self.root)
        self.assertEqual(mutation_runs.RunRecord.load(self.root), saved)

    def test_a_record_with_a_field_this_code_does_not_know_still_loads(self):
        record().save(self.root)
        data = json.loads((self.root / mutation_runs.RUN_FILE).read_text())
        data["field_of_a_later_version"] = {"any": "shape"}
        (self.root / mutation_runs.RUN_FILE).write_text(json.dumps(data))
        self.assertEqual(mutation_runs.RunRecord.load(self.root), record())

    def test_a_record_with_no_function_filter_loads_with_none(self):
        saved = record(touched_functions=["src/a.rs: keep"])
        saved.save(self.root)
        data = json.loads((self.root / mutation_runs.RUN_FILE).read_text())
        del data["function_filter"]
        (self.root / mutation_runs.RUN_FILE).write_text(json.dumps(data))
        loaded = mutation_runs.RunRecord.load(self.root)
        self.assertEqual((loaded.touched_functions, loaded.function_filter), (["src/a.rs: keep"], []))

    def test_an_old_full_run_record_reads_its_functions_as_the_filter(self):
        record(form=mutation_runs.FORM_ALL, base=None, function_filter=["A::f"]).save(self.root)
        data = json.loads((self.root / mutation_runs.RUN_FILE).read_text())
        del data["function_filter"]
        data["functions"] = ["A::f"]
        (self.root / mutation_runs.RUN_FILE).write_text(json.dumps(data))
        loaded = mutation_runs.RunRecord.load(self.root)
        self.assertEqual((loaded.touched_functions, loaded.function_filter), ([], ["A::f"]))

    def test_each_retention_group_keeps_its_own_newest_runs(self):
        full = [full_record(f"202611{day:02}-000000-all") for day in range(1, 6)]
        short = [record(run_id=f"202611{day:02}-120000-changed") for day in range(1, 13)]
        removed = mutation_runs.runs_to_remove(full + short)
        self.assertEqual(removed, sorted([r.run_id for r in full[:2]] + [r.run_id for r in short[:2]]))

    def test_ten_short_runs_do_not_push_out_a_full_run(self):
        full = full_record("20261101-000000-all")
        short = [record(run_id=f"202611{day:02}-000000-changed") for day in range(2, 12)]
        self.assertEqual(mutation_runs.runs_to_remove([full, *short]), [])

    def test_a_scoped_full_run_counts_with_the_short_runs_and_not_with_the_full_ones(self):
        scoped = [
            full_record(f"202611{day:02}-000000-all", files=["src/a.rs"] if day % 2 else [], function_filter=[] if day % 2 else ["f"])
            for day in range(1, 5)
        ]
        full = [full_record(f"202612{day:02}-000000-all") for day in range(1, 4)]
        short = [record(run_id=f"202611{day:02}-120000-changed") for day in range(10, 17)]
        removed = mutation_runs.runs_to_remove([*scoped, *full, *short])
        self.assertEqual(removed, ["20261101-000000-all"])

    def test_an_unscoped_full_run_is_pushed_out_after_three_newer_ones(self):
        full = [full_record(f"202611{day:02}-000000-all") for day in range(1, 5)]
        self.assertEqual(mutation_runs.runs_to_remove(full), ["20261101-000000-all"])

    def test_the_store_removes_the_old_runs_by_their_records(self):
        store = mutation_runs.RunStore(self.root)
        for day in range(1, 5):
            run_id = f"202611{day:02}-000000-all"
            (store.runs / run_id).mkdir(parents=True)
            full_record(run_id).save(store.runs / run_id)
        short_id = "20261101-120000-changed"
        (store.runs / short_id).mkdir(parents=True)
        record(run_id=short_id).save(store.runs / short_id)
        store.remove_old_runs()
        self.assertEqual(store.run_ids(), ["20261101-120000-changed", "20261102-000000-all", "20261103-000000-all", "20261104-000000-all"])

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

    def test_an_accepted_delete_field_survivor_counts_as_accepted(self):
        mutation = "delete field input from struct NarrationValues expression in Job::plan"
        config = parse_config(
            f'[[accepted]]\nfile = "src/job.rs"\nfunction = "Job::plan"\nmutation = "{mutation}"\nreason = "equivalent"\n'
        )
        outcomes = {"outcomes": [outcome(f"src/job.rs:485:17: {mutation}", "Job::plan", "MissedMutant")]}
        lines = mutation_runs.render_status(record(), "finished", outcomes, config, Path("/r/run"))
        self.assertIn("Survivors: 0 (1 accepted, not listed)", lines)

    def test_the_total_is_the_listed_count_not_the_count_cargo_mutants_has_reached(self):
        partial = {"total_mutants": 1, "outcomes": OUTCOMES["outcomes"][:2]}
        lines = self.render("running", outcomes=partial, mutants=22)
        self.assertIn("  Progress: 1 of 22 mutants tested (caught 0, missed 1, unviable 0, timeout 0)", lines)

    def test_a_snapshot_run_names_the_head_it_was_taken_on(self):
        lines = self.render("finished", snapshot_parent="c" * 40)
        self.assertIn("  Form: changed functions, commit aaaaaaaaaaaa (snapshot of the working tree on cccccccccccc)", lines)
        self.assertIn("  Base: " + "b" * 12 + " (merge-base)", lines)

    def test_a_pinned_commit_names_no_snapshot(self):
        lines = self.render("finished")
        self.assertFalse(any("snapshot" in line for line in lines))

    def test_a_run_before_its_first_outcome_counts_from_the_record(self):
        lines = self.render("running", outcomes=None)
        self.assertIn("  Progress: 0 of 4 mutants tested (caught 0, missed 0, unviable 0, timeout 0)", lines)

    def test_the_full_form_names_its_files_and_no_base(self):
        lines = self.render("finished", form=mutation_runs.FORM_ALL, base=None, files=["src/a.rs"])
        self.assertIn("  Form: all production code, commit aaaaaaaaaaaa", lines)
        self.assertIn("  Files: src/a.rs", lines)
        self.assertFalse(any(line.startswith("  Base") for line in lines))

    def test_a_full_run_of_named_functions_names_them_as_its_filter(self):
        lines = self.render("finished", form=mutation_runs.FORM_ALL, base=None, function_filter=["A::f", "g"])
        self.assertIn("  Function filter: A::f, g", lines)
        self.assertFalse(any(line.startswith("  Changed functions") for line in lines))

    def test_a_changed_run_counts_its_changed_functions_and_has_no_filter(self):
        lines = self.render("finished", touched_functions=["src/a.rs: keep", "src/a.rs: add"])
        self.assertIn("  Changed functions: 2 (listed in /r/run/run.json)", lines)
        self.assertFalse(any("Function filter" in line for line in lines))

    def test_a_timeout_of_a_full_run_is_run_again_in_the_full_form(self):
        lines = self.render("finished", form=mutation_runs.FORM_ALL, base=None)
        self.assertTrue(any("mutants start --all --file <its file>" in line for line in lines))


if __name__ == "__main__":
    unittest.main()
