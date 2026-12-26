"""Unit tests for the judge-reference set of prompt-evals ticket 03 (``ticket03_reference.py``), on fake inputs in a temp folder."""

from __future__ import annotations

import json
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS))
sys.path.insert(0, str(SCRIPTS / "eval"))

import reference_labels  # noqa: E402
import ticket03_reference  # noqa: E402
from files import write_jsonl  # noqa: E402

FAULT_FREE = {name: False for name in ticket03_reference.FAULT_NAMES}


def planted_record(case_id, planted_for, base):
    item = {
        "narrator_mode": "novel",
        "perspective": "third",
        "tense": "past",
        "persona": "Julian",
        "input": None,
        "previous": [{"kind": "narration", "text": "Rain."}],
        "option_count": 3,
        "scene": "a scene\n\nBased on the scene above, respond with options in the format the system instructions specify.",
        "answer": f"<suggestion>{case_id}</suggestion>",
    }
    return {"case_id": case_id, "planted_for": planted_for, "base": base, "mode": "third", "note": "a note", "item": item, **{k: item[k] for k in ("narrator_mode", "perspective", "tense", "persona")}}


class Ticket03ReferenceTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        root = Path(self.temp.name)
        self.evidence = root / "evidence"
        self.blind = root / "blind"
        (self.evidence / "planted").mkdir(parents=True)
        (self.blind / "chunks").mkdir(parents=True)
        (self.blind / "labels").mkdir()
        write_jsonl(
            self.evidence / "planted/planted.jsonl",
            [
                planted_record("base-a", None, "base-a"),
                planted_record("base-b", None, "base-b"),
                planted_record("plant-outcome-a", "options_writes_outcome", "base-a"),
                planted_record("plant-genre-b", "options_off_genre", "base-b"),
            ],
        )
        (self.evidence / "blind-key.json").write_text(
            json.dumps({"O001": {"_pack": "if", "_call_id": 7}, "O002": {"_pack": "novel", "_call_id": 9}}), encoding="utf-8"
        )
        (self.blind / "scenes.json").write_text(
            json.dumps({"S1": {"mode": "if", "perspective": "second", "tense": "present", "persona": "Julian", "scene": "the scene text"}}),
            encoding="utf-8",
        )
        write_jsonl(
            self.blind / "chunks/options-01.jsonl",
            [{"id": id_, "scene_id": "S1", "answer": f"answer {id_}", "option_count": 3} for id_ in ("O001", "O002")],
        )
        write_jsonl(
            self.blind / "labels/options-01.jsonl",
            [
                {"id": "O001", "faults": {**FAULT_FREE, "off_genre": True}},
                {"id": "O002", "faults": FAULT_FREE},
            ],
        )

    def build(self):
        return ticket03_reference.build_ticket03_reference(self.evidence, self.blind, seed=1)

    def test_every_real_answer_is_labelled_for_all_six_criteria_and_renders_as_a_pack_case(self):
        cases, rows, _ = self.build()
        real = {case["case_id"]: case for case in cases if case["case_id"].startswith("p203-real-")}
        self.assertEqual(sorted(real), ["p203-real-if-options-7", "p203-real-novel-options-9"])
        item = real["p203-real-if-options-7"]["item"]
        self.assertEqual(
            (item["narrator_mode"], item["perspective"], item["tense"], item["scene"], item["previous"], item["option_count"]),
            ("if", "second", "present", "the scene text", [], 3),
        )
        row = next(row for row in rows if row["case"] == "p203-real-if-options-7")
        self.assertEqual(sorted(row["reference"]), sorted(ticket03_reference.CRITERIA))
        faults = {criterion for criterion, label in row["reference"].items() if label["fault"]}
        self.assertEqual(faults, {"options_off_genre"})

    def test_a_planted_fault_is_labelled_for_its_criterion_only_and_its_unchanged_copy_is_a_case_without_a_label(self):
        cases, rows, _ = self.build()
        by_case = {row["case"]: row["reference"] for row in rows}
        self.assertEqual(list(by_case["plant-outcome-a"]), ["options_writes_outcome"])
        label = by_case["plant-outcome-a"]["options_writes_outcome"]
        self.assertEqual((label["fault"], label["reader"], label["unchanged_copy"]), (True, reference_labels.PLANTED, "base-a"))
        self.assertNotIn("base-a", by_case)
        self.assertIn("base-a", {case["case_id"] for case in cases})

    def test_a_planted_scene_loses_the_options_writers_closing_line_and_a_scene_without_one_stays(self):
        records = [planted_record("plant-outcome-a", "options_writes_outcome", "base-a"), planted_record("base-a", None, "base-a")]
        records[1]["item"]["scene"] = "a scene without closing line"
        write_jsonl(self.evidence / "planted/planted.jsonl", records)
        cases, _, _ = self.build()
        scenes = {case["case_id"]: case["item"]["scene"] for case in cases}
        self.assertEqual(scenes["plant-outcome-a"], "a scene")
        self.assertEqual(scenes["base-a"], "a scene without closing line")

    def test_a_planted_fault_of_a_criterion_no_judge_reads_is_left_out_with_its_unchanged_copy(self):
        write_jsonl(
            self.evidence / "planted/planted.jsonl",
            [planted_record("base-c", None, "base-c"), planted_record("plant-count-c", "options_wrong_count", "base-c")],
        )
        cases, rows, _ = self.build()
        self.assertEqual({case["case_id"] for case in cases if case["case_id"].startswith(("plant", "base"))}, set())
        self.assertNotIn("plant-count-c", {row["case"] for row in rows})

    def test_the_meta_counts_real_faults_and_records_input_checksums(self):
        _, _, meta = self.build()
        self.assertEqual(set(meta["criteria"]), set(ticket03_reference.CRITERIA))
        self.assertIn("all 2 real answers", meta["criteria"]["options_off_genre"]["note"])
        self.assertIn("(1 fault)", meta["criteria"]["options_off_genre"]["note"])
        self.assertIn("(0 faults)", meta["criteria"]["options_wrong_voice"]["note"])
        self.assertEqual(set(meta["inputs_sha256"]), {"planted", "blind_key", "scenes", "chunks", "labels"})

    def test_a_real_answer_without_a_label_is_refused(self):
        write_jsonl(self.blind / "labels/options-01.jsonl", [{"id": "O001", "faults": FAULT_FREE}])
        with self.assertRaises(ticket03_reference.Ticket03Error):
            self.build()


if __name__ == "__main__":
    unittest.main()
