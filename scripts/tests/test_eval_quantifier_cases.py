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
sys.path.insert(0, str(SCRIPTS))
sys.path.insert(0, str(SCRIPTS / "eval"))

import case_builders  # noqa: E402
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
    entries = "" if history is None else f'  <Entry sender="Narrator">Older.</Entry>\n  <Entry sender="Julian">{history}</Entry>\n'
    characters = "".join(f'<Character id="{cid}" name="{cid.title()}">x</Character>\n' for cid in previous)
    user = (
        f"<CurrentRoom>\n  <Name>{current_room}</Name>\n</CurrentRoom>\n\n"
        f"<PreviousCharactersPresent>\n{characters}</PreviousCharactersPresent>\n\n"
        f'<RecentHistory>\n{entries}</RecentHistory>\n\n'
        f"<LatestMessage>\n  {latest}\n</LatestMessage>\n\n"
        "Base your decision on what happens in <LatestMessage>.\n"
    )
    system = SYSTEM_HEAD + CHARACTERS + f"<available_rooms>\n  {rooms}\n</available_rooms>\n"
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


def write_pack(directory, failed_call=None, more_calls=()):
    calls = [
        quantifier_call(2, request_of("Mansion Kitchen", MAP_ROOMS, ["carla"], LATEST[2])),
        quantifier_call(4, request_of("Mansion Kitchen", MAP_ROOMS + ADDED_ROOM, ["carla"], LATEST[4], "Julian goes to the quay.")),
        quantifier_call(6, request_of("The Quay", MAP_ROOMS + ADDED_ROOM, ["carla", "louise"], LATEST[6])),
        quantifier_call(8, request_of("The Quay", MAP_ROOMS + ADDED_ROOM, [], LATEST[8])),
        *more_calls,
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


def cases_of(path):
    return quantifier_cases.build_from_selection(quantifier_cases.read_selection(path))


def selection_file(directory, folder, rows):
    path = Path(directory) / "selection.json"
    path.write_text(json.dumps([{"pack": str(folder), "call": call, "stratum": stratum} for call, stratum in rows]), encoding="utf-8")
    return path


class CandidateTests(unittest.TestCase):
    def test_a_row_holds_what_the_request_shows_and_the_room_the_next_request_names(self):
        with tempfile.TemporaryDirectory() as directory:
            rows = quantifier_cases.candidate_rows(case_builders.load_pack(write_pack(directory)))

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
            rows = quantifier_cases.candidate_rows(case_builders.load_pack(write_pack(directory, failed_call=4)))

        self.assertEqual([row["call"] for row in rows], [2, 6, 8])


def input_call():
    """The Quantifier call of the Input ``Julian eats.``, from a Room the map does not list, with no history."""
    return quantifier_call(10, request_of("Garden", MAP_ROOMS, [], "Julian eats.", history=None))


class CandidateBranchTests(unittest.TestCase):
    def test_a_row_counts_the_narrations_before_its_latest_message_and_names_an_input(self):
        with tempfile.TemporaryDirectory() as directory:
            rows = quantifier_cases.candidate_rows(case_builders.load_pack(write_pack(directory, more_calls=[input_call()])))

        self.assertEqual([row["narrations_so_far"] for row in rows], [1, 2, 3, 4, 1])
        self.assertEqual([row["latest_message_is"] for row in rows], ["Narration"] * 4 + ["Input"])

    def test_a_pack_under_the_home_folder_is_named_from_the_home_folder(self):
        self.assertEqual(quantifier_cases.pack_from_home(Path.home() / "packs" / "a" / "trial-1"), "~/packs/a/trial-1")
        self.assertEqual(quantifier_cases.pack_from_home(Path("/outside/a")), "/outside/a")

    def test_a_current_room_that_the_request_does_not_list_is_marked(self):
        with tempfile.TemporaryDirectory() as directory:
            rows = quantifier_cases.candidate_rows(case_builders.load_pack(write_pack(directory, more_calls=[input_call()])))

        self.assertEqual([row["current_room_is_listed"] for row in rows], [True, True, True, True, False])

    def test_the_next_room_skips_a_call_that_failed(self):
        with tempfile.TemporaryDirectory() as directory:
            rows = quantifier_cases.candidate_rows(case_builders.load_pack(write_pack(directory, failed_call=4)))

        self.assertEqual(rows[0]["current_room_in_next_request"], "The Quay")


class BuildTests(unittest.TestCase):
    def test_the_chosen_calls_become_cases_in_the_order_of_the_selection_without_any_answer(self):
        with tempfile.TemporaryDirectory() as directory:
            folder = write_pack(directory)
            path = selection_file(directory, folder, [(6, "request"), (2, "random")])

            cases = cases_of(path)

        self.assertEqual([case["case_id"] for case in cases], ["c01", "c02"])
        first = cases[0]
        self.assertEqual((first["source_call_id"], first["selection"], first["story"]), (6, "request", "packs/third-a/trial-1"))
        self.assertEqual(first["pack"], str(folder.resolve()))
        self.assertIsInstance(first["owner_entry"], int)
        self.assertEqual(first["max_tokens"], 6144)
        self.assertEqual([m["role"] for m in first["messages"]], ["system", "user"])
        self.assertEqual(
            first["quantifier"],
            {
                "rooms": {"kitchen": "Mansion Kitchen", "library": "Library & Study", "added_the_quay": "The Quay"},
                "known_character_ids": ["carla", "louise"],
                "current_room": "The Quay",
                "objectives": {},
            },
        )
        self.assertNotIn(ANSWER_MARKER, json.dumps(cases))

    def test_a_selection_that_names_a_missing_or_failed_call_or_repeats_one_is_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            folder = write_pack(directory, failed_call=4)
            for rows, message in (([(4, "x")], "no Quantifier call with an answer has the id 4"), ([(99, "x")], "id 99"), ([(2, "x"), (2, "y")], "selected twice")):
                with self.subTest(rows=rows), self.assertRaisesRegex(case_sets.CaseSetError, message):
                    cases_of(selection_file(directory, folder, rows))
            bad = Path(directory) / "bad.json"
            bad.write_text(json.dumps([{"pack": str(folder), "call": 2}]), encoding="utf-8")
            with self.assertRaisesRegex(case_sets.CaseSetError, "has the keys"):
                quantifier_cases.read_selection(bad)

    def test_a_selection_row_with_a_field_of_the_wrong_type_is_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "selection.json"
            good = {"pack": "/p", "call": 2, "stratum": "random"}
            for field, value in (("call", "2"), ("call", True), ("pack", 5), ("stratum", None)):
                with self.subTest(field=field, value=value):
                    path.write_text(json.dumps([good | {field: value}]), encoding="utf-8")
                    with self.assertRaisesRegex(case_sets.CaseSetError, "a call id as a number"):
                        quantifier_cases.read_selection(path)
            path.write_text(json.dumps([good]), encoding="utf-8")
            self.assertEqual(quantifier_cases.read_selection(path), [good])


class SheetTests(unittest.TestCase):
    def test_the_sheet_shows_the_room_the_added_rooms_the_history_and_the_latest_message_and_no_answer(self):
        with tempfile.TemporaryDirectory() as directory:
            folder = write_pack(directory)
            cases = cases_of(selection_file(directory, folder, [(4, "request")]))

            sheet = quantifier_cases.case_sheet(cases[0])

        self.assertIn("## c01", sheet)
        self.assertIn("CurrentRoom: Mansion Kitchen", sheet)
        self.assertIn("added_the_quay (added Room): The Quay", sheet)
        self.assertIn("kitchen: Mansion Kitchen", sheet)
        self.assertIn("PreviousCharactersPresent: carla", sheet)
        self.assertIn("Julian: Julian goes to the quay.", sheet)
        self.assertIn(LATEST[4], sheet)
        self.assertNotIn(ANSWER_MARKER, sheet)

    def test_a_request_with_no_history_entry_says_none(self):
        with tempfile.TemporaryDirectory() as directory:
            folder = write_pack(directory, more_calls=[input_call()])
            cases = cases_of(selection_file(directory, folder, [(10, "random")]))

            sheet = quantifier_cases.case_sheet(cases[0])

        self.assertIn("Last entry of RecentHistory:\n(none)\n", sheet)
        self.assertIn("PreviousCharactersPresent: (none)", sheet)

    def test_sheets_of_a_set_of_another_kind_are_refused(self):
        narrations = case_sets.CaseSet("n", Path("."), {"kind": "narration"}, [], {})

        with self.assertRaisesRegex(case_sets.CaseSetError, "a sheet is for a quantifier set, and this one holds narration cases"):
            quantifier_cases.case_sheets(narrations)


def candidate(pack, call, room, next_room, latest="He sat."):
    return {"pack": pack, "call": call, "current_room": room, "current_room_in_next_request": next_room, "latest_message": latest}


MOVING = "He walked to the door, went outside and crossed the yard."


class SelectionTests(unittest.TestCase):
    def candidates(self):
        rows = []
        for pack in ("/b", "/a"):
            for call in range(1, 41):
                if call % 10 == 0:
                    rows.append(candidate(pack, call, "Hall", "Yard"))
                elif call % 10 == 5:
                    rows.append(candidate(pack, call, "Hall", "Hall", MOVING))
                else:
                    rows.append(candidate(pack, call, "Hall", "Hall" if call % 7 else None))
        return rows

    def test_every_call_after_which_the_engine_moved_is_in_and_the_draws_come_from_the_rest(self):
        rows = self.candidates()
        selection = quantifier_cases.select_calls(rows, seed=4, keyword_cases=5, random_cases=9)

        by_stratum = {}
        for chosen in selection:
            by_stratum.setdefault(chosen["stratum"], []).append((chosen["pack"], chosen["call"]))
        moved = {(row["pack"], row["call"]) for row in rows if row["current_room_in_next_request"] not in (None, "Hall")}
        keyword = {(row["pack"], row["call"]) for row in rows if row["latest_message"] == MOVING}
        self.assertEqual(set(by_stratum["engine-moved (inferred)"]), moved)
        self.assertEqual((len(by_stratum["request-keywords"]), len(by_stratum["random"])), (5, 9))
        self.assertTrue(set(by_stratum["request-keywords"]) <= keyword)
        self.assertFalse(set(by_stratum["random"]) & (moved | keyword))
        self.assertEqual(len(selection), len({(chosen["pack"], chosen["call"]) for chosen in selection}))

    def test_the_selection_follows_the_pack_order_of_the_candidates_and_then_the_call_id(self):
        selection = quantifier_cases.select_calls(self.candidates(), seed=4, keyword_cases=5, random_cases=9)

        self.assertEqual([chosen["pack"] for chosen in selection], sorted((chosen["pack"] for chosen in selection), reverse=True))
        for pack in ("/a", "/b"):
            calls = [chosen["call"] for chosen in selection if chosen["pack"] == pack]
            self.assertEqual(calls, sorted(calls))

    def test_the_same_seed_gives_the_same_selection_and_another_seed_another(self):
        draw = lambda seed: quantifier_cases.select_calls(self.candidates(), seed=seed, keyword_cases=5, random_cases=9)

        self.assertEqual(draw(4), draw(4))
        self.assertNotEqual(draw(4), draw(5))

    def test_a_stratum_that_the_candidates_cannot_fill_is_refused(self):
        with self.assertRaisesRegex(case_sets.CaseSetError, "99 random cases are asked for and the candidates hold"):
            quantifier_cases.select_calls(self.candidates(), seed=4, keyword_cases=5, random_cases=99)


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

    def test_select_writes_a_selection_that_the_set_builder_reads(self):
        candidates, selection = self.directory / "candidates.jsonl", self.directory / "selection.json"
        self.run_loop("cases", "quantifier-candidates", str(self.folder), "--out", str(candidates))

        code, shown = self.run_loop("cases", "select", str(candidates), "--out", str(selection), "--seed", "1", "--keyword-cases", "0", "--random-cases", "2")

        self.assertEqual(code, 0)
        self.assertIn("3 calls written", shown)
        rows = quantifier_cases.read_selection(selection)
        self.assertEqual([(row["call"], row["stratum"]) for row in rows if row["stratum"] != "random"], [(4, "engine-moved (inferred)")])
        self.assertEqual(len(rows), 3)
        self.assertEqual(len(quantifier_cases.build_from_selection(rows)), 3)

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

    def test_the_sheet_command_writes_the_sheet_to_the_file_that_out_names(self):
        path = selection_file(self.directory, self.folder, [(2, "random"), (4, "request")])
        self.run_loop("cases", "from-quantifier-packs", "--selection", str(path), "--name", "fresh", "--source-commit", "abc1234")
        out = self.directory / "sheet.md"

        code, shown = self.run_loop("cases", "sheet", "fresh", "--out", str(out))

        self.assertEqual(code, 0)
        self.assertIn(f"sheet of fresh written to {out}", shown)
        written = out.read_text(encoding="utf-8")
        self.assertIn("## c01", written)
        self.assertIn("## c02", written)
        self.assertNotIn("## c01", shown)


def candidate_with_objectives(pack, call, objectives):
    return {"pack": pack, "call": call, "objectives": objectives}


class DoneWhenSelectionTests(unittest.TestCase):
    def test_the_option_takes_every_done_when_candidate_or_only_the_sentences_of_a_file(self):
        candidates = [
            candidate_with_objectives("/p/a", 1, {}),
            candidate_with_objectives("/p/a", 2, {"1": "First sentence."}),
            candidate_with_objectives("/p/b", 3, {"1": "Second sentence."}),
            candidate_with_objectives("/p/b", 4, {}),
        ]
        with tempfile.TemporaryDirectory() as directory:
            sentences_path = Path(directory) / "sentences.json"
            sentences_path.write_text(json.dumps(["Second sentence."]), encoding="utf-8")

            every = quantifier_cases.select_done_when_calls(candidates)
            chosen = quantifier_cases.select_done_when_calls(candidates, sentences_path)

        self.assertEqual([(row["pack"], row["call"]) for row in every], [("/p/a", 2), ("/p/b", 3)])
        self.assertEqual([(row["pack"], row["call"]) for row in chosen], [("/p/b", 3)])
        self.assertTrue(all(row["stratum"] == "done-when" for row in every + chosen))

    def test_a_sentences_file_that_matches_nothing_or_is_not_a_list_is_refused(self):
        candidates = [candidate_with_objectives("/p/a", 2, {"1": "First sentence."})]
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "sentences.json"
            for content, message in (
                (json.dumps(["Other."]), "no candidate asks"),
                (json.dumps({"sentence": "First"}), "non-empty JSON list"),
                (json.dumps([]), "non-empty JSON list"),
            ):
                with self.subTest(content=content):
                    path.write_text(content, encoding="utf-8")
                    with self.assertRaisesRegex(case_sets.CaseSetError, message):
                        quantifier_cases.select_done_when_calls(candidates, path)


def done_label_case(case_id, owner_entry, pack, sentence="First sentence."):
    return {
        "case_id": case_id,
        "kind": "quantifier",
        "role": "quantifier",
        "story": "s",
        "max_tokens": 10,
        "messages": [{"role": "system", "content": "s"}, {"role": "user", "content": "u"}],
        "quantifier": {"rooms": {}, "known_character_ids": [], "current_room": None, "objectives": {"1": sentence}},
        "owner_entry": owner_entry,
        "pack": pack,
    }


def mark_row(pack, sentence, true_from, unclear=()):
    return {"pack": pack, "done_when": sentence, "true_from": true_from, "unclear": list(unclear), "note": "x"}


class MarksToLabelsTests(unittest.TestCase):
    def setUp(self):
        self.pack = str(Path.home() / "packs" / "a" / "trial-1")
        self.tilde_pack = "~/packs/a/trial-1"
        self.cases = [
            done_label_case("c01", 9, self.pack),
            done_label_case("c02", 10, self.pack),
            done_label_case("c03", 11, self.pack),
            done_label_case("c04", 12, self.pack),
            done_label_case("c05", 15, self.pack, "Never done."),
        ]
        self.marks = [
            mark_row(self.tilde_pack, "First sentence.", 10, [12, 20]),
            mark_row(self.tilde_pack, "Never done.", None, []),
        ]

    def test_each_rule_from_marks_to_labels(self):
        labels = quantifier_cases.labels_from_marks(self.cases, self.marks)

        self.assertEqual(
            labels,
            [
                {"case": "c01", "done": {"1": False}},
                {"case": "c02", "done": {"1": True}},
                {"case": "c03", "done": {"1": True}},
                {"case": "c04", "done": {"1": None}},
                {"case": "c05", "done": {"1": False}},
            ],
        )

    def test_an_extra_objective_is_labelled_with_its_own_mark(self):
        marks = self.marks + [mark_row(self.pack, "Cassie is free.", 10, [])]

        labels = quantifier_cases.labels_from_marks(self.cases[:2], marks, {"2": "Cassie is free."})

        self.assertEqual(labels[0]["done"], {"1": False, "2": False})
        self.assertEqual(labels[1]["done"], {"1": True, "2": True})

    def test_a_case_whose_objective_has_no_mark_is_refused_with_the_pack_and_sentence(self):
        with self.assertRaises(case_sets.CaseSetError) as caught:
            quantifier_cases.labels_from_marks(self.cases, self.marks[:1])

        self.assertIn(self.pack, str(caught.exception))
        self.assertIn("Never done.", str(caught.exception))

    def test_a_mark_row_must_hold_its_fields_and_be_unique(self):
        for row, message in (
            ({"pack": "p", "done_when": "x", "true_from": 1}, "lacks unclear"),
            (mark_row("p", "x", "1"), "true_from as a Message id or null"),
            (mark_row("p", "x", 1, ["1"]), "unclear as a list of Message ids"),
        ):
            with self.subTest(row=row), self.assertRaisesRegex(case_sets.CaseSetError, message):
                quantifier_cases.index_marks([row])
        with self.assertRaisesRegex(case_sets.CaseSetError, "appears twice"):
            quantifier_cases.index_marks([mark_row("/p", "x", 1), mark_row("/p/", "x", 2)])


class LabelsCommandTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.directory = Path(directory.name)
        patch = unittest.mock.patch.object(case_sets, "CASES_ROOT", self.directory / "cases")
        patch.start()
        self.addCleanup(patch.stop)
        (self.directory / "cases").mkdir()
        self.pack = self.directory / "packs" / "a" / "trial-1"
        self.pack.mkdir(parents=True)
        case_sets.write_case_set(
            "done-set",
            "quantifier",
            case_sets.CaseSetSource(description="fixture", source="/x", source_commit="abc1234", source_commit_basis="test", made_by=None),
            [done_label_case("c01", 10, str(self.pack))],
        )

    def run_loop(self, *argv):
        stdout = io.StringIO()
        with contextlib.redirect_stdout(stdout), unittest.mock.patch.object(sys, "argv", ["loop.py", *argv]):
            code = loop.main(list(argv))
        return code, stdout.getvalue()

    def test_the_command_writes_an_unfrozen_labels_file_from_marks(self):
        marks = self.directory / "marks.jsonl"
        marks.write_text(
            "".join(
                json.dumps(row) + "\n"
                for row in (
                    mark_row(str(self.pack), "First sentence.", 10, []),
                    mark_row(str(self.pack), "Cassie is free.", 5, []),
                )
            ),
            encoding="utf-8",
        )

        code, shown = self.run_loop(
            "cases", "labels", "done-set", "--marks", str(marks), "--objective", "2=Cassie is free."
        )

        self.assertEqual(code, 0)
        self.assertIn("1 labels written", shown)
        folder = case_sets.set_folder("done-set")
        rows = [json.loads(line) for line in (folder / case_sets.LABELS_FILE).read_text(encoding="utf-8").splitlines()]
        self.assertEqual(rows, [{"case": "c01", "done": {"1": True, "2": True}}])
        meta = case_sets.read_set_meta(folder)
        self.assertIsNone(meta["labels_sha256"])
        with self.assertRaises(case_sets.LabelsNotFrozen):
            case_sets.load_case_set("done-set")

    def test_the_command_refuses_a_missing_mark(self):
        marks = self.directory / "marks.jsonl"
        marks.write_text(json.dumps(mark_row(str(self.pack), "First sentence.", 10)) + "\n", encoding="utf-8")

        code, _ = self.run_loop("cases", "labels", "done-set", "--marks", str(marks), "--objective", "2=Cassie is free.")

        self.assertEqual(code, 1)
        self.assertFalse((case_sets.set_folder("done-set") / case_sets.LABELS_FILE).exists())

    def test_the_select_command_writes_a_done_when_selection(self):
        candidates = self.directory / "candidates.jsonl"
        candidates.write_text(
            "".join(
                json.dumps(row) + "\n"
                for row in (
                    {"pack": "/p/a", "call": 1, "objectives": {}},
                    {"pack": "/p/a", "call": 2, "objectives": {"1": "First sentence."}},
                )
            ),
            encoding="utf-8",
        )
        out = self.directory / "selection.json"

        code, shown = self.run_loop("cases", "select", str(candidates), "--out", str(out), "--seed", "1", "--done-when")

        self.assertEqual(code, 0)
        self.assertIn("1 calls written", shown)
        self.assertEqual(quantifier_cases.read_selection(out), [{"pack": "/p/a", "call": 2, "stratum": "done-when"}])


if __name__ == "__main__":
    unittest.main()
