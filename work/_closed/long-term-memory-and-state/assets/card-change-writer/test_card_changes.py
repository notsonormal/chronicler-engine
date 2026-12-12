"""Tests of the card change runner: the parse, apply and two-try rules, with recorded answers.

    python3 -m unittest discover -s work/wayfinder-maps/long-term-memory-and-state/assets/card-change-writer
"""

import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))
import card_changes  # noqa: E402

SEPARATE = {
    "name": "test",
    "kind": "separate",
    "writer_system": "system",
    "writer_user": "Messages #{first} to #{last}\n{cards}\n{scenes}\n{entries}",
}
JOINT = dict(SEPARATE, kind="joint")
SCENES = [
    {"from": 1, "to": 2, "time": "Day 1", "place": "Hall", "took_part": ["Ann", "Bo"], "others": [],
     "what_happened": "Ann met Bo."},
    {"from": 3, "to": 4, "time": "Day 1", "place": "Yard", "took_part": ["Bo"], "others": [],
     "what_happened": "Bo talked about Ann."},
]


def cards():
    return {
        "Ann": {"role": "Ann is the cook.", "scenario": "Ann has just arrived.", "secrets": None,
                "relationships": [{"with": "Cy", "text": "Ann fears Cy."}], "persona": False},
        "Bo": {"role": None, "scenario": "Bo is new here.", "secrets": None, "relationships": [],
               "persona": True},
        "Cy": {"role": "Cy is the guard.", "scenario": "Cy keeps the gate.", "secrets": "Cy drinks.",
               "relationships": [], "persona": False},
    }


def change(**fields):
    return {"card": "Ann", "field": "scenario", "replaces": "has just arrived", "text": "runs the kitchen",
            "message": 1, **fields}


class FakePack:
    """Four Messages and two history cuts: #1-#2 leave at the cut at #3, #3-#4 at the cut at #5."""

    story = [{"id": i, "text": f"Message {i}.", "impersonated": False} for i in range(1, 7)]
    narration = {6: None}

    def cuts(self, entry_id):
        return [3, 5]

    def cast(self):
        return "Bo", ["Ann", "Cy"]

    def transcript(self, entries):
        return "\n".join(e["text"] for e in entries)


def stub(calls):
    """A StubModel over answers written to a temporary file; it reads the file at once."""
    with tempfile.TemporaryDirectory() as folder:
        path = Path(folder) / "answers.json"
        path.write_text(json.dumps({"calls": calls}), encoding="utf-8")
        return card_changes.StubModel(path)


def call(candidate, answers, part_ids=(1, 2), scenes=SCENES):
    first, last = part_ids
    model = stub({f"{first}-{last}": answers})
    part = [e for e in FakePack.story if first <= e["id"] <= last]
    messages = card_changes.writer_messages(FakePack(), candidate, cards(), part, scenes, None)
    return card_changes.writer_call(model, candidate, messages, cards(), part, scenes)


class WriterCallTests(unittest.TestCase):
    def test_missing_passage_fails_then_retry_applies(self):
        record, new = call(SEPARATE, [{"changes": [change(replaces="is away")]}, {"changes": [change()]}])
        self.assertIsNone(record["failed"])
        self.assertIn("passage is not in Ann's scenario", record["failed_tries"][0]["failed"])
        self.assertEqual(new["Ann"]["scenario"], "Ann runs the kitchen.")

    def test_two_failed_tries_keep_the_cards(self):
        record, new = call(SEPARATE, ["not JSON", {"changes": [change(field="personality")]}])
        self.assertIn("`personality`, which cannot change", record["failed"])
        self.assertEqual(new, cards())

    def test_absent_character_change_is_dropped(self):
        record, new = call(SEPARATE, [{"changes": [change(message=3)]}], part_ids=(3, 4))
        self.assertIsNone(record["failed"])
        self.assertEqual(record["dropped"][0]["reason"], "Ann did not take part in the scene of #3 to #4")
        self.assertEqual(new, cards())

    def test_new_relationship_line_is_added(self):
        line = change(field="relationship", **{"with": "Bo"}, replaces="", text="Ann likes Bo.")
        _, new = call(SEPARATE, [{"changes": [line]}])
        self.assertEqual(new["Ann"]["relationships"][-1], {"with": "Bo", "text": "Ann likes Bo."})

    def test_second_line_toward_person_refused(self):
        line = change(field="relationship", **{"with": "Cy"}, replaces="", text="Ann trusts Cy.")
        record, new = call(SEPARATE, [{"changes": [line]}, {"changes": [line]}])
        self.assertIn("but Ann's card has one", record["failed"])
        self.assertEqual(new["Ann"]["relationships"], [{"with": "Cy", "text": "Ann fears Cy."}])

    def test_passage_applies_where_it_is(self):
        # Ticket 24, first runs on story A: Louise's goal, copied word for word from her
        # scenario, came as a line toward Julian, and both tries failed.
        moved = change(field="relationship", **{"with": "Bo"})
        record, new = call(SEPARATE, [{"changes": [moved]}])
        self.assertIsNone(record["failed"])
        self.assertEqual(new["Ann"]["scenario"], "Ann runs the kitchen.")
        self.assertEqual(new["Ann"]["relationships"], [{"with": "Cy", "text": "Ann fears Cy."}])
        self.assertEqual(record["changes"][0]["named_field"], "relationship")

    def test_later_change_names_earlier_text(self):
        later = change(replaces="runs the kitchen", text="runs the kitchen and the cellar", message=2)
        _, new = call(SEPARATE, [{"changes": [change(), later]}])
        self.assertEqual(new["Ann"]["scenario"], "Ann runs the kitchen and the cellar.")

    def test_joint_reads_took_part_from_entries(self):
        answer = {"entries": [dict(SCENES[0], took_part=["Bo"])], "card_changes": [change()]}
        record, new = call(JOINT, [answer], scenes=[])
        self.assertEqual(record["entries"][0]["took_part"], ["Bo"])
        self.assertEqual(record["dropped"][0]["reason"], "Ann did not take part in the scene of #1 to #2")
        self.assertEqual(new, cards())


class RunWriterTests(unittest.TestCase):
    def test_failed_cut_carries_messages_forward(self):
        model = stub({"1-2": ["no", "no"], "1-4": [{"changes": [change()]}]})
        with tempfile.TemporaryDirectory() as folder:
            records = card_changes.run_writer(FakePack(), SEPARATE, model, folder, cards(), SCENES)
            after_first = json.loads((Path(folder) / "cards-3.json").read_text(encoding="utf-8"))
            history = json.loads((Path(folder) / "changes.json").read_text(encoding="utf-8"))
        self.assertEqual([(r["first"], r["last"], bool(r["failed"])) for r in records],
                         [(1, 2, True), (1, 4, False)])
        self.assertEqual(after_first, cards())
        self.assertEqual([(c["cut"], c["after"]) for c in history], [(5, "Ann runs the kitchen.")])


if __name__ == "__main__":
    unittest.main()
