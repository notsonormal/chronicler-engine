"""Unit tests for scripts/eval/quantifier_cases.py: the candidates, the cases and the sheet
of the Quantifier calls of a reading pack, and their ``loop.py cases`` commands.

The pack is written by hand in the shape of ``scripts/trial.py``'s files: four Quantifier
calls, one of them failed, whose requests list an added Room from the second call on. Each
stored answer carries a marker that must never reach a case or a sheet.
"""

from __future__ import annotations

import contextlib
import io
import json
import sys
import tempfile
import unittest
import unittest.mock
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS / "eval"))

import case_sets  # noqa: E402
import loop  # noqa: E402
import quantifier_cases  # noqa: E402

ANSWER_MARKER = "STORED-ANSWER-MARKER"
SYSTEM_HEAD = "<role>\n    You are a scene quantifier.\n</role>\n\n"
CHARACTERS = '<available_character_ids>\n  <Character id="carla" name="Carla"/>\n  <Character id="louise" name="Louise"/>\n</available_character_ids>\n\n'
MAP_ROOMS = '<Room id="kitchen" name="Mansion Kitchen"/>\n  <Room id="library" name="Library &amp; Study"/>'
ADDED_ROOM = '\n  <Room id="added_the_quay" name="The Quay"/>'
LATEST = {
    2: "He ate in the kitchen.",
    4: "He walked down to the quay.",
    6: "He stayed on the quay and watched the boats.",
    8: "He went back to the kitchen.",
}
STORY_TEXT = {
    1: ("Narration", "The kitchen is warm."),
    3: ("Input", "Julian eats."),
    5: ("Narration", LATEST[4]),
    7: ("Input", "Julian watches."),
    9: ("Narration", LATEST[6]),
    11: ("Narration", LATEST[8]),
}


def request_of(current_room, rooms, previous, latest, history="Julian looks about."):
    characters = "".join(f'<Character id="{cid}" name="{cid.title()}">x</Character>\n' for cid in previous)
    user = (
        f"<CurrentRoom>\n  <Name>{current_room}</Name>\n</CurrentRoom>\n\n"
        f"<PreviousCharactersPresent>\n{characters}</PreviousCharactersPresent>\n\n"
        f'<RecentHistory>\n  <Entry sender="Narrator">Older.</Entry>\n  <Entry sender="Julian">{history}</Entry>\n</RecentHistory>\n\n'
        f"<LatestMessage>\n  {latest}\n</LatestMessage>\n\n"
        "Base your decision on what happens in <LatestMessage>.\n"
    )
    system = SYSTEM_HEAD + CHARACTERS + f"<available_rooms>\n  {rooms}\n</available_rooms>"
    return [{"role": "system", "content": system}, {"role": "user", "content": user}]


def quantifier_call(call_id, messages, error=None):
    return {
        "id": call_id,
        "agent_name": "quantifier",
        "backend_name": "OpenCodeGo",
        "model_name": "m",
        "system_prompt": "",
        "user_prompt": "",
        "raw_request_json": json.dumps({"max_tokens": 6144, "messages": messages}),
        "raw_response_json": "{}",
        "parsed_response": ANSWER_MARKER,
        "error_message": error,
        "created_at": f"2026-11-02T10:00:{call_id:02d}Z",
    }


def story_entry(entry_id, kind, text):
    return {
        "id": entry_id,
        "text": text,
        "message_type": json.dumps(kind),
        "impersonated": False,
        "timestamp": f"2026-11-02T10:00:{entry_id:02d}Z",
        "state": "{}",
    }


def write_pack(directory, failed_call=None):
    calls = [
        quantifier_call(2, request_of("Mansion Kitchen", MAP_ROOMS, ["carla"], LATEST[2])),
        quantifier_call(4, request_of("Mansion Kitchen", MAP_ROOMS + ADDED_ROOM, ["carla"], LATEST[4], "Julian goes to the quay.")),
        quantifier_call(6, request_of("The Quay", MAP_ROOMS + ADDED_ROOM, ["carla", "louise"], LATEST[6])),
        quantifier_call(8, request_of("The Quay", MAP_ROOMS + ADDED_ROOM, [], LATEST[8])),
    ]
    if failed_call is not None:
        next(call for call in calls if call["id"] == failed_call)["error_message"] = "429"
    folder = Path(directory) / "packs" / "third-a" / "trial-1"
    folder.mkdir(parents=True)
    (folder / "setup.json").write_text(json.dumps({"persona": "julian"}), encoding="utf-8")
    (folder / "run.json").write_text("{}", encoding="utf-8")
    story = [story_entry(entry_id, kind, text) for entry_id, (kind, text) in STORY_TEXT.items()]
    (folder / "story.json").write_text(json.dumps(story), encoding="utf-8")
    (folder / "calls.jsonl").write_text("".join(json.dumps(call) + "\n" for call in calls), encoding="utf-8")
    return folder


def selection_file(directory, folder, rows):
    path = Path(directory) / "selection.json"
    path.write_text(json.dumps([{"pack": str(folder), "call": call, "stratum": stratum} for call, stratum in rows]), encoding="utf-8")
    return path


class CandidateTests(unittest.TestCase):
    def test_a_row_holds_what_the_request_shows_and_the_room_the_next_request_names(self):
        with tempfile.TemporaryDirectory() as directory:
            rows = quantifier_cases.candidate_rows(quantifier_cases.trial.load_pack(write_pack(directory)))

        self.assertEqual([row["call"] for row in rows], [2, 4, 6, 8])
        first, second, third, last = rows
        self.assertEqual((first["current_room"], first["current_room_is_listed"], first["added_rooms"]), ("Mansion Kitchen", True, []))
        self.assertEqual(first["current_room_in_next_request"], "Mansion Kitchen")
        self.assertEqual(second["current_room_in_next_request"], "The Quay")
        self.assertEqual((second["rooms_listed"], second["added_rooms"]), (3, ["added_the_quay"]))
        self.assertEqual(third["previous_characters"], ["carla", "louise"])
        self.assertEqual(third["latest_message"], LATEST[6])
        self.assertIsNone(last["current_room_in_next_request"])
        self.assertEqual([row["latest_message_is"] for row in rows], ["Narration", "Narration", "Narration", "Narration"])

    def test_a_call_that_failed_is_not_a_candidate(self):
        with tempfile.TemporaryDirectory() as directory:
            rows = quantifier_cases.candidate_rows(quantifier_cases.trial.load_pack(write_pack(directory, failed_call=4)))

        self.assertEqual([row["call"] for row in rows], [2, 6, 8])


class BuildTests(unittest.TestCase):
    def test_the_chosen_calls_become_cases_in_the_order_of_the_selection_without_any_answer(self):
        with tempfile.TemporaryDirectory() as directory:
            folder = write_pack(directory)
            path = selection_file(directory, folder, [(6, "request"), (2, "random")])

            cases = quantifier_cases.build_from_selection_file(path)

        self.assertEqual([case["case_id"] for case in cases], ["c01", "c02"])
        first = cases[0]
        self.assertEqual((first["source_call_id"], first["selection"], first["story"]), (6, "request", "packs/third-a/trial-1"))
        self.assertEqual(first["max_tokens"], 6144)
        self.assertEqual([m["role"] for m in first["messages"]], ["system", "user"])
        self.assertEqual(
            first["quantifier"],
            {
                "rooms": {"kitchen": "Mansion Kitchen", "library": "Library & Study", "added_the_quay": "The Quay"},
                "known_character_ids": ["carla", "louise"],
                "current_room": "The Quay",
            },
        )
        self.assertNotIn(ANSWER_MARKER, json.dumps(cases))

    def test_a_selection_that_names_a_missing_or_failed_call_or_repeats_one_is_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            folder = write_pack(directory, failed_call=4)
            for rows, message in (([(4, "x")], "no Quantifier call with an answer has the id 4"), ([(99, "x")], "id 99"), ([(2, "x"), (2, "y")], "selected twice")):
                with self.subTest(rows=rows), self.assertRaisesRegex(case_sets.CaseSetError, message):
                    quantifier_cases.build_from_selection_file(selection_file(directory, folder, rows))
            bad = Path(directory) / "bad.json"
            bad.write_text(json.dumps([{"pack": str(folder), "call": 2}]), encoding="utf-8")
            with self.assertRaisesRegex(case_sets.CaseSetError, "has the keys"):
                quantifier_cases.read_selection(bad)


class SheetTests(unittest.TestCase):
    def test_the_sheet_shows_the_room_the_added_rooms_the_history_and_the_latest_message_and_no_answer(self):
        with tempfile.TemporaryDirectory() as directory:
            folder = write_pack(directory)
            cases = quantifier_cases.build_from_selection_file(selection_file(directory, folder, [(4, "request")]))

            sheet = quantifier_cases.case_sheet(cases[0])

        self.assertIn("## c01", sheet)
        self.assertIn("CurrentRoom: Mansion Kitchen", sheet)
        self.assertIn("added_the_quay (added Room): The Quay", sheet)
        self.assertIn("kitchen: Mansion Kitchen", sheet)
        self.assertIn("PreviousCharactersPresent: carla", sheet)
        self.assertIn("Julian: Julian goes to the quay.", sheet)
        self.assertIn(LATEST[4], sheet)
        self.assertNotIn(ANSWER_MARKER, sheet)


class CommandTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.directory = Path(directory.name)
        patch = unittest.mock.patch.object(case_sets, "CASES_ROOT", self.directory / "cases")
        patch.start()
        self.addCleanup(patch.stop)
        (self.directory / "cases").mkdir()
        self.folder = write_pack(self.directory)

    def run_loop(self, *argv):
        stdout = io.StringIO()
        with contextlib.redirect_stdout(stdout), unittest.mock.patch.object(sys, "argv", ["loop.py", *argv]):
            code = loop.main(list(argv))
        return code, stdout.getvalue()

    def test_candidates_are_written_as_rows_of_a_file(self):
        out = self.directory / "candidates.jsonl"

        code, shown = self.run_loop("cases", "quantifier-candidates", str(self.folder), "--out", str(out))

        self.assertEqual(code, 0)
        self.assertIn("4 Quantifier calls of 1 packs", shown)
        self.assertEqual([json.loads(line)["call"] for line in out.read_text(encoding="utf-8").splitlines()], [2, 4, 6, 8])

    def test_a_set_is_made_labelled_by_hand_and_frozen_before_a_trial_can_load_it(self):
        path = selection_file(self.directory, self.folder, [(2, "random"), (4, "request")])

        code, _ = self.run_loop("cases", "from-quantifier-packs", "--selection", str(path), "--name", "fresh", "--source-commit", "abc1234")
        self.assertEqual(code, 0)
        meta = case_sets.read_set_meta(case_sets.set_folder("fresh"))
        self.assertEqual((meta["kind"], meta["cases"], meta["source_commit"], meta["labels_sha256"]), ("quantifier", 2, "abc1234", None))
        self.assertIn("from-quantifier-packs --selection", meta["made_by"])

        labels = '{"case": "c01", "present": ["carla"], "move": "stay", "amb": false}\n{"case": "c02", "present": ["carla"], "move": "offmap", "amb": false}\n'
        (case_sets.set_folder("fresh") / case_sets.LABELS_FILE).write_text(labels, encoding="utf-8")
        with self.assertRaises(case_sets.LabelsNotFrozen):
            case_sets.load_case_set("fresh")
        code, shown = self.run_loop("cases", "freeze", "fresh")
        self.assertEqual(code, 0)
        self.assertEqual(sorted(case_sets.load_case_set("fresh").labels), ["c01", "c02"])

    def test_the_sheet_command_prints_the_chosen_cases_only(self):
        path = selection_file(self.directory, self.folder, [(2, "random"), (4, "request")])
        self.run_loop("cases", "from-quantifier-packs", "--selection", str(path), "--name", "fresh", "--source-commit", "abc1234")

        code, shown = self.run_loop("cases", "sheet", "fresh", "--ids", "c02")

        self.assertEqual(code, 0)
        self.assertIn("## c02", shown)
        self.assertNotIn("## c01", shown)
        code, _ = self.run_loop("cases", "sheet", "fresh", "--ids", "c09")
        self.assertEqual(code, 1)


if __name__ == "__main__":
    unittest.main()
