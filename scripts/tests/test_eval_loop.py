"""Unit tests for the eval loop in scripts/eval/: the text-edit versions, the case sets and
their frozen labels, the case builders, the worker threads, the replay with its stops,
the scorer and its results table, and the ``run``, ``score`` and ``cases`` commands.

The provider is a fake behind the real trial context, so the budget, the failure count,
the limit of calls in flight and the cut-off rule work as they do in a trial. The case
sets go to a temporary folder that stands in for ``scripts/eval/cases/``. The checkers
are fake modules defined here.
"""

from __future__ import annotations

import argparse
import contextlib
import hashlib
import io
import json
import shlex
import shutil
import sqlite3
import subprocess
import sys
import tempfile
import threading
import time
import types
import unittest
import unittest.mock
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS))
sys.path.insert(0, str(SCRIPTS / "eval"))

from engine_support import REPO_ROOT, engine_at, fake_checkout, use_engine  # noqa: E402
import case_builders  # noqa: E402
import case_sets  # noqa: E402
import errors  # noqa: E402
import files  # noqa: E402
import first_yes  # noqa: E402
import full_story  # noqa: E402
import loop  # noqa: E402
import objective_ends  # noqa: E402
import objective_request as request  # noqa: E402
import provider  # noqa: E402
import reference_labels  # noqa: E402
import replay  # noqa: E402
import request_staleness  # noqa: E402
import scoring  # noqa: E402
import token_use  # noqa: E402
import trial as trial_script  # noqa: E402
import trial_context  # noqa: E402
import versions  # noqa: E402
import workers  # noqa: E402
from checkers._story_text import ends_on_question as text_ends_on_question  # noqa: E402


def setUpModule():
    unittest.enterModuleContext(engine_at())


GO_REPO = Path("/workspace/chronicler-engine-go")
SYSTEM = (
    "<role>scene quantifier</role>\nIMPORTANT: Base your decision ONLY on <LatestMessage>.\n\n"
    '<available_character_ids>\n  <Character id="carla" name="Carla"/>\n  <Character id="louise" name="Louise"/>\n'
    '</available_character_ids>\n\n<available_rooms>\n  <Room id="kitchen" name="Mansion Kitchen"/>\n'
    '  <Room id="guest_wing" name="Guest Wing"/>\n</available_rooms>\n'
)
CONNECTION = {"id": "conn-go", "provider": "OpenCodeGo", "model": "deepseek-v4.1-flash", "reasoning_effort": "none"}
STAY_ANSWER = '{"characters_present": ["carla"], "movement": {"type": null}}'
KITCHEN_ANSWER = '{"characters_present": ["carla"], "movement": {"type": "entering", "destination": "kitchen"}}'
SOURCE = case_sets.CaseSetSource(
    description="test cases", source="/x", source_commit="abc1234", source_commit_basis="test", made_by=None
)


def quantifier_case(case_id, latest):
    user = f"<CurrentRoom>\n  <Name>Guest Wing</Name>\n</CurrentRoom>\n<LatestMessage>{latest}</LatestMessage>"
    return {
        "case_id": case_id,
        "kind": "quantifier",
        "role": "quantifier",
        "story": "lt01",
        "max_tokens": 2048,
        "messages": [{"role": "system", "content": SYSTEM}, {"role": "user", "content": user}],
        "quantifier": {
            "rooms": {"kitchen": "Mansion Kitchen", "guest_wing": "Guest Wing"},
            "known_character_ids": ["carla", "louise"],
            "current_room": "Guest Wing",
            "objectives": {},
        },
    }


LABELS = (
    '{"case": "c01", "present": ["carla"], "move": "stay", "amb": false}\n'
    '{"case": "c02", "present": ["carla"], "move": "kitchen", "amb": false}\n'
)


def narration_case(case_id, story="pack-a"):
    return {
        "case_id": case_id,
        "kind": "narration",
        "role": "narrator",
        "story": story,
        "max_tokens": 2048,
        "messages": [
            {"role": "system", "content": "Narrate. CRITICAL! DO NOT parrot."},
            {"role": "assistant", "content": "The gate stands open."},
            {"role": "user", "content": f"<LastMessage>\nJulian asks {case_id}.\n</LastMessage>"},
        ],
        "item": {
            "narrator_mode": "novel",
            "perspective": "third",
            "tense": "past",
            "persona": "Julian",
            "input": f"Julian asks {case_id}.",
            "previous": [{"kind": "narration", "text": "The gate stands open."}],
        },
    }


def use_cases_root(test):
    directory = tempfile.TemporaryDirectory()
    test.addCleanup(directory.cleanup)
    patch = unittest.mock.patch.object(case_sets, "CASES_ROOT", Path(directory.name))
    patch.start()
    test.addCleanup(patch.stop)
    return Path(directory.name)


def make_set(name, cases, labels=LABELS):
    case_sets.write_case_set(name, cases[0]["kind"], SOURCE, cases, labels)
    return case_sets.CASES_ROOT / name


def sha256_hex(text):
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def chat_response(text, cost=0.01, finish="stop", reasoning=0):
    return {
        "choices": [{"finish_reason": finish, "message": {"content": text}}],
        "usage": {"opencode": {"list_cost": cost}, "completion_tokens_details": {"reasoning_tokens": reasoning}},
    }


class AnsweringProvider:
    def __init__(self, answer):
        self.answer = answer
        self.payloads = []

    def chat(self, payload, session=None):
        self.payloads.append(payload)
        outcome = self.answer(payload)
        if isinstance(outcome, Exception):
            raise outcome
        return outcome

    def jev(self, payload):
        self.payloads.append(payload)
        return {"answers": {"answer": {"noul": 0.9}}, "usage": {"opencode": {"list_cost": 0.001}}}


def quantifier_answer(payload):
    user = payload["messages"][-1]["content"]
    return chat_response(KITCHEN_ANSWER if "goes to the kitchen" in user else STAY_ANSWER)


def run_args(cases, out, **overrides):
    values = {
        "connection": "conn-go",
        "reasoning_effort": None,
        "cases": cases,
        "limit": None,
        "versions": None,
        "repeats": 2,
        "max_tokens": None,
        "kinds": None,
        "seed": 7,
        "trial": "t1",
        "out": str(out),
        "budget": loop.DEFAULT_BUDGET,
        "workers": 2,
        "stop_at_first_yes": False,
    }
    values.update(overrides)
    return argparse.Namespace(**values)


class FakeSettings:
    def __init__(self, test, directory):
        engine = fake_checkout(Path(directory) / "engine")
        (engine / "data" / "settings.json").write_text(json.dumps({"connections": [CONNECTION, {"id": "conn-or", "provider": "OpenRouter", "model": "x"}]}), encoding="utf-8")
        shutil.copytree(REPO_ROOT / "data" / "prompt_presets", engine / "data" / "prompt_presets", dirs_exist_ok=True)
        use_engine(test, engine)


def context_maker(fake, budget_override=None, failure_limit=3):
    def make(trial_name, session_owner, budget, spent):
        return trial_context.TrialContext(fake, budget_override or budget, spent=spent, failure_limit=failure_limit)

    return make


def quiet():
    return contextlib.redirect_stdout(io.StringIO())


class VersionTests(unittest.TestCase):
    def test_an_edit_replaces_its_base_text_and_leaves_the_rest(self):
        version = versions.Version("G2", (versions.TextEdit("IMPORTANT: Base your decision ONLY on", "Base your decision on"),))
        case = quantifier_case("c01", "x")
        messages = case["messages"]

        edited = versions.apply_version(version, case)

        self.assertIn("Base your decision on <LatestMessage>", edited[0]["content"])
        self.assertNotIn("IMPORTANT", edited[0]["content"])
        self.assertEqual(edited[1], messages[1])
        self.assertIn("IMPORTANT", messages[0]["content"])

    def test_an_edit_whose_base_text_is_missing_or_repeated_is_refused_with_the_case(self):
        case = quantifier_case("c07", "x")
        for find, count in (("not in the prompt", 0), ("Guest Wing", 2)):
            with self.subTest(find=find):
                with self.assertRaises(versions.VersionRefused) as caught:
                    versions.apply_version(versions.Version("V", (versions.TextEdit(find, "y"),)), case)
                self.assertIn(f"appears {count} times in case c07", str(caught.exception))

    def test_base_comes_first_and_a_name_is_used_once(self):
        loaded = versions.versions_from({"versions": [{"name": "G2", "edits": [{"find": "a", "replace": "b"}]}]})

        self.assertEqual([version.name for version in loaded], ["base", "G2"])
        for bad in ("base", "G2"):
            with self.subTest(name=bad), self.assertRaises(versions.VersionRefused):
                versions.versions_from({"versions": [{"name": "G2", "edits": [{"find": "a", "replace": "b"}]}, {"name": bad, "edits": [{"find": "a", "replace": "c"}]}]})

    def test_a_version_without_edits_is_refused(self):
        with self.assertRaises(versions.VersionRefused):
            versions.versions_from({"versions": [{"name": "empty", "edits": []}]})


class CaseSetTests(unittest.TestCase):
    def setUp(self):
        use_cases_root(self)

    def test_a_written_set_reads_back_with_its_texts_kept_once(self):
        folder = make_set("q", [quantifier_case("c01", "stays"), quantifier_case("c02", "goes to the kitchen")])

        loaded = case_sets.load_case_set("q")
        texts = files.read_jsonl(folder / case_sets.TEXTS_FILE)

        self.assertEqual([case["messages"] for case in loaded.cases], [quantifier_case("c01", "stays")["messages"], quantifier_case("c02", "goes to the kitchen")["messages"]])
        self.assertEqual(len(texts), 3)
        self.assertEqual(loaded.meta["source_commit"], "abc1234")
        self.assertEqual(loaded.labels["c02"]["move"], "kitchen")

    def test_the_earlier_messages_of_a_story_case_read_back_in_order(self):
        make_set("n", [narration_case("n1")], labels=None)

        loaded = case_sets.load_case_set("n")

        self.assertEqual(loaded.cases[0]["item"], narration_case("n1")["item"])
        self.assertIsNone(loaded.labels_sha256)

    def test_the_scene_of_an_options_case_is_kept_once_by_its_hash_and_reads_back(self):
        case = narration_case("o1")
        case["kind"] = "options"
        case["item"] = {**case["item"], "scene": "<CurrentRoom>Kitchen</CurrentRoom>", "option_count": 3}
        folder = make_set("o", [case], labels=None)

        stored = files.read_jsonl(folder / case_sets.CASES_FILE)[0]
        loaded = case_sets.load_case_set("o")

        self.assertNotIn("Kitchen", stored["item"]["scene"])
        self.assertEqual(loaded.cases[0]["item"]["scene"], "<CurrentRoom>Kitchen</CurrentRoom>")
        self.assertEqual(loaded.cases[0]["item"]["previous"], case["item"]["previous"])

    def test_a_case_set_is_made_once_and_never_empty(self):
        make_set("q", [quantifier_case("c01", "x")])

        with self.assertRaises(case_sets.CaseSetError) as again:
            make_set("q", [quantifier_case("c01", "x")])
        with self.assertRaises(case_sets.CaseSetError) as empty:
            case_sets.write_case_set("e", "quantifier", SOURCE, [])

        self.assertIn("made once", str(again.exception))
        self.assertIn("no case", str(empty.exception))

    def test_a_case_set_is_named_by_name_and_not_by_a_path(self):
        with self.assertRaises(case_sets.CaseSetError):
            case_sets.load_case_set("/tmp/q")

    def test_labels_changed_after_the_freeze_stop_the_load(self):
        folder = make_set("q", [quantifier_case("c01", "x")])
        (folder / case_sets.LABELS_FILE).write_text(LABELS.replace("stay", "kitchen", 1), encoding="utf-8")

        with self.assertRaises(case_sets.LabelsChanged):
            case_sets.load_case_set("q")

    def test_a_set_without_its_source_commit_is_refused(self):
        source = case_sets.CaseSetSource(description=None, source="/x", source_commit="", source_commit_basis="", made_by=None)
        case_sets.write_case_set("q", "quantifier", source, [quantifier_case("c01", "x")], LABELS)

        with self.assertRaises(case_sets.CaseSetError) as caught:
            case_sets.load_case_set("q")

        self.assertIn("source_commit", str(caught.exception))

    def test_labels_that_were_never_frozen_stop_the_load_until_freeze_runs_once(self):
        folder = make_set("q", [quantifier_case("c01", "x")], labels=None)
        (folder / case_sets.LABELS_FILE).write_text(LABELS, encoding="utf-8")

        with self.assertRaises(case_sets.LabelsNotFrozen):
            case_sets.load_case_set("q")
        meta = case_sets.freeze_labels("q")
        self.assertEqual(meta["labels_sha256"], sha256_hex(LABELS))
        self.assertEqual(len(case_sets.load_case_set("q").labels), 2)
        with self.assertRaises(case_sets.CaseSetError):
            case_sets.freeze_labels("q")


class Issue73BuilderTests(unittest.TestCase):
    def test_an_issue_73_quantifier_case_keeps_its_request_and_reads_its_map(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "cases.jsonl"
            stored = {"case": "c01", "run": "/x/evidence/lt03/redmist_julian", "call_id": "1231", "request": {"max_tokens": 2048, "model": "m", "messages": quantifier_case("c01", "x")["messages"]}}
            path.write_text(json.dumps(stored) + "\n", encoding="utf-8")

            built = case_builders.build_issue73_quantifier(path)

        self.assertEqual(built, [quantifier_case("c01", "x") | {"story": "lt03/redmist_julian", "source_call_id": 1231}])


def pack_call(call_id, agent, messages, answer, created_at=None):
    return {
        "id": call_id,
        "agent_name": agent,
        "backend_name": "OpenCodeGo",
        "model_name": "m",
        "system_prompt": "",
        "user_prompt": "",
        "raw_request_json": json.dumps({"max_tokens": 2048, "messages": messages}),
        "raw_response_json": "{}",
        "parsed_response": answer,
        "error_message": None,
        "created_at": created_at or f"2026-11-02T10:00:{call_id:02d}Z",
    }


def entry(entry_id, text, message_type, impersonated=False, timestamp=None):
    return {"id": entry_id, "text": text, "message_type": json.dumps(message_type), "impersonated": impersonated, "timestamp": timestamp or f"2026-11-02T10:00:{entry_id:02d}Z", "state": "{}"}


def write_pack_files(folder, setup, story, calls):
    folder.mkdir(parents=True)
    (folder / "setup.json").write_text(json.dumps(setup), encoding="utf-8")
    (folder / "run.json").write_text("{}", encoding="utf-8")
    (folder / "story.json").write_text(json.dumps(story), encoding="utf-8")
    (folder / "calls.jsonl").write_text("".join(json.dumps(call) + "\n" for call in calls), encoding="utf-8")
    personas = folder.parents[1] / "personas"
    personas.mkdir()
    (personas / "julian.json").write_text('{"name": "Julian"}', encoding="utf-8")
    return personas


def write_pack(directory, posture="second person, present tense", replies=None):
    opening, typed, reply, impersonated, reply_two = (
        "The gate stands open and the lamps are lit.",
        "Julian asks the porter about the gate.",
        "The porter shrugs and points at the steps.",
        "Julian climbs the steps and knocks twice.",
        "A maid opens the door a hand's width.",
    )
    reply, reply_two = replies or (reply, reply_two)
    story = [entry(1, opening, "Narration"), entry(3, typed, "Input"), entry(5, reply, "Narration"), entry(7, impersonated, "Input", True), entry(9, reply_two, "Narration")]
    system = {"role": "system", "content": "Narrate."}
    calls = [
        pack_call(4, "narrator", [system, {"role": "assistant", "content": opening}, {"role": "user", "content": f"<LastMessage>\n{typed}\n</LastMessage>"}], reply),
        pack_call(6, "narrator", [{"role": "system", "content": "You write the player character."}, {"role": "user", "content": reply}], impersonated),
        pack_call(8, "narrator", [system, {"role": "user", "content": f"<LastMessage>\n{impersonated}\n</LastMessage>"}], reply_two),
        pack_call(10, "quantifier", [system, {"role": "user", "content": f"<LatestMessage>{reply_two}</LatestMessage>"}], STAY_ANSWER),
    ]
    folder = Path(directory) / "redmist" / "trial-1"
    personas = write_pack_files(
        folder,
        {"persona": "julian", "narrator_mode": "interactive_fiction", "posture": posture},
        story,
        calls,
    )
    return folder, personas


def pack_timestamp(step):
    return f"2026-11-02T10:{step // 60:02d}:{step % 60:02d}Z"


def write_long_pack(directory, narrations=30):
    story, calls = [], []
    for number in range(1, narrations + 1):
        typed = f"Julian asks question {number} of the porter."
        answer = f"The porter answers question {number} and points at the steps."
        story += [
            entry(2 * number - 1, typed, "Input", timestamp=pack_timestamp(3 * number)),
            entry(2 * number, answer, "Narration", timestamp=pack_timestamp(3 * number + 1)),
        ]
        calls.append(
            pack_call(
                100 + number,
                "narrator",
                [{"role": "system", "content": "Narrate."}, {"role": "user", "content": f"<LastMessage>\n{typed}\n</LastMessage>"}],
                answer,
                created_at=pack_timestamp(3 * number + 2),
            )
        )
    folder = Path(directory) / "redmist" / "long-trial"
    personas = write_pack_files(
        folder,
        {"persona": "julian", "narrator_mode": "novel", "posture": "third person, past tense"},
        story,
        calls,
    )
    return folder, personas


class FromPackTests(unittest.TestCase):
    def test_a_pack_gives_narration_and_impersonate_cases_with_the_voice_of_the_game(self):
        with tempfile.TemporaryDirectory() as directory:
            folder, personas = write_pack(directory)

            cases = case_builders.build_from_pack(folder, points=5, personas=personas)

        by_id = {case["case_id"]: case for case in cases}
        self.assertEqual(sorted(by_id), ["impersonate-6", "narration-4", "narration-8"])
        narration = by_id["narration-8"]["item"]
        self.assertEqual((narration["narrator_mode"], narration["perspective"], narration["tense"], narration["persona"]), ("interactive_fiction", "second", "present", "Julian"))
        self.assertEqual(narration["input"], "Julian climbs the steps and knocks twice.")
        self.assertEqual([m["kind"] for m in narration["previous"]], ["narration", "input", "narration"])
        impersonate = by_id["impersonate-6"]["item"]
        self.assertIsNone(impersonate["input"])
        self.assertEqual(len(impersonate["previous"]), 3)
        self.assertEqual(by_id["narration-4"]["max_tokens"], 2048)
        self.assertEqual(by_id["narration-8"]["role"], "narrator")

    def test_a_case_holds_the_world_texts_of_the_engine_and_a_replay_warns_about_a_set_without_them(self):
        with tempfile.TemporaryDirectory() as directory:
            folder, personas = write_pack(directory)
            setup = json.loads((folder / "setup.json").read_text(encoding="utf-8"))
            (folder / "setup.json").write_text(json.dumps({**setup, "world": "w"}), encoding="utf-8")
            engine = fake_checkout(Path(directory) / "engine")
            world = engine / "data" / "worlds" / "w"
            world.mkdir(parents=True)
            (world / "world.json").write_text(json.dumps({"story_frame": "A storm."}), encoding="utf-8")
            use_engine(self, engine)

            cases = case_builders.build_from_pack(folder, points=5, personas=personas)

        self.assertEqual((cases[0]["item"]["story_frame"], cases[0]["item"]["writing_style"]), ("A storm.", ""))
        preset = versions.Preset("p", {"role": "Narrate.\n{{story_frame}}"})
        placing = [versions.BASE, versions.Version("p", preset=preset)]
        with_texts = types.SimpleNamespace(name="s", cases=cases)
        without = types.SimpleNamespace(name="s", cases=[{"case_id": "c", "item": {"persona": "Julian"}}])
        self.assertEqual(loop.missing_world_texts_warning(placing, with_texts), [])
        self.assertEqual(loop.missing_world_texts_warning([versions.BASE], without), [])
        self.assertIn("1 cases of s do not hold the World's story_frame", loop.missing_world_texts_warning(placing, without)[0])

    def test_persona_name_reads_a_world_persona_in_a_world_folder(self):
        with tempfile.TemporaryDirectory() as directory:
            personas = Path(directory)
            world_dir = personas / "redmist_estate"
            world_dir.mkdir()
            (world_dir / "julian.json").write_text('{"name": "Julian"}', encoding="utf-8")

            self.assertEqual(case_builders.persona_name("julian", personas=personas), "Julian")
            self.assertEqual(case_builders.persona_name("missing", personas=personas), "missing")

    def test_a_pack_whose_posture_does_not_read_is_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            folder, personas = write_pack(directory, posture="second, present")

            with self.assertRaises(case_sets.CaseSetError):
                case_builders.build_from_pack(folder, points=5, personas=personas)

    def test_named_call_ids_pick_those_calls_and_an_unknown_id_or_kind_is_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            folder, personas = write_pack(directory)

            cases = case_builders.build_from_pack(folder, ("narration",), call_ids=[8], personas=personas)
            with self.assertRaises(case_sets.CaseSetError):
                case_builders.build_from_pack(folder, ("narration",), call_ids=[10], personas=personas)
            with self.assertRaises(case_sets.CaseSetError):
                case_builders.build_from_pack(folder, ("quantifier",), personas=personas)

        self.assertEqual([case["case_id"] for case in cases], ["narration-8"])

    def test_points_spread_evenly_over_the_calls(self):
        calls = list(range(30))

        self.assertEqual(case_builders.spread_evenly(calls, 3, skip=5), [5, 17, 29])
        self.assertEqual(case_builders.spread_evenly(calls[:4], 10), [0, 1, 2, 3])

    def test_a_pack_read_with_no_points_gives_every_call_and_skips_none_of_the_first_five(self):
        with tempfile.TemporaryDirectory() as directory:
            folder, personas = write_long_pack(directory)

            every = case_builders.build_from_pack(folder, ("narration",), points=None, personas=personas)
            twenty = case_builders.build_from_pack(folder, ("narration",), personas=personas)

        self.assertEqual([case["source_call_id"] for case in every], list(range(101, 131)))
        self.assertEqual(len(twenty), 20)
        self.assertEqual(twenty[0]["source_call_id"], 106)

    def test_a_failed_call_is_left_out_of_the_cases(self):
        with tempfile.TemporaryDirectory() as directory:
            folder, _ = write_pack(directory)
            fail_call(folder, 6)

            cases, evidence = case_builders.build_pack_scoring_inputs(folder, ("narration", "impersonate"))

        self.assertEqual([case["case_id"] for case in cases], ["narration-4", "narration-8"])
        self.assertEqual(evidence.failed_calls, 1)
        self.assertEqual(evidence.version, case_builders.PACK_VERSION)
        self.assertEqual(evidence.setup["persona"], "julian")
        self.assertEqual(evidence.run, {})
        self.assertEqual(
            [(row["case_id"], row["text"], row["seconds"]) for row in evidence.outputs],
            [
                ("narration-4", "The porter shrugs and points at the steps.", None),
                ("narration-8", "A maid opens the door a hand's width.", None),
            ],
        )

    def test_a_pack_gives_options_cases_with_previous_including_owner_and_option_count(self):
        with tempfile.TemporaryDirectory() as directory:
            folder, personas = write_pack(directory)
            calls_path = folder / "calls.jsonl"
            options_call = pack_call(
                11,
                "options",
                [
                    {"role": "system", "content": "Suggest 4 options."},
                    {
                        "role": "user",
                        "content": "Scene.\n\nBased on the scene above, respond with options in the format the system instructions specify.",
                    },
                ],
                "1. Ask the maid.\n2. Step inside.\n3. Wait outside.\n4. Turn back.",
                created_at="2026-11-02T10:00:11Z",
            )
            calls_path.write_text(
                calls_path.read_text(encoding="utf-8") + json.dumps(options_call) + "\n",
                encoding="utf-8",
            )
            setup_path = folder / "setup.json"
            setup = json.loads(setup_path.read_text(encoding="utf-8"))
            setup["presets"] = {"options": {"option_count": 4}}
            setup_path.write_text(json.dumps(setup), encoding="utf-8")

            cases = case_builders.build_from_pack(folder, ("options",), points=5, personas=personas)

        self.assertEqual([case["case_id"] for case in cases], ["options-11"])
        item = cases[0]["item"]
        self.assertIsNone(item["input"])
        self.assertEqual(item["option_count"], 4)
        self.assertEqual(len(item["previous"]), 5)
        self.assertEqual(item["previous"][-1]["text"], "A maid opens the door a hand's width.")
        self.assertEqual(item["scene"], "Scene.")

    def test_a_blank_answer_is_no_answer(self):
        case = {"kind": "narration", "case_id": "narration-1"}

        self.assertEqual(scoring.invalid_reason(case, {"text": "  \n", "invalid": None}), scoring.NO_ANSWER)
        self.assertIsNone(scoring.invalid_reason(case, {"text": "The porter waits.", "invalid": None}))


def write_engine_database(path, calls, story):
    conn = sqlite3.connect(path)
    conn.executescript(
        "create table games (id integer primary key);"
        "create table messages (id integer primary key, game_id integer, message_type text, kind text,"
        " timestamp text, active_swipe_index integer);"
        "create table message_swipes (id integer primary key, message_id integer, swipe_index integer, text text,"
        " event_header text, impersonated integer, state text, maker text);"
        "create table llm_messages (id integer primary key, agent_name text, backend_name text, model_name text,"
        " system_prompt text, user_prompt text, raw_request_json text, raw_response_json text,"
        " parsed_response text, error_message text, created_at text);"
        "insert into games (id) values (1);"
    )
    for item in story:
        conn.execute(
            "insert into messages values (?, 1, ?, null, ?, 0)", (item["id"], item["message_type"], item["timestamp"])
        )
        conn.execute(
            "insert into message_swipes (message_id, swipe_index, text, impersonated, state) values (?, 0, ?, ?, '{}')",
            (item["id"], item["text"], int(item["impersonated"])),
        )
    for call in calls:
        conn.execute("insert into llm_messages values (:id, :agent_name, :backend_name, :model_name, :system_prompt,"
                     " :user_prompt, :raw_request_json, :raw_response_json, :parsed_response, :error_message, :created_at)", call)
    conn.commit()
    conn.close()


class FromCallsTests(unittest.TestCase):
    NARRATION = "The porter shrugs and points at the steps."
    IMPERSONATED = "Julian climbs the steps and knocks twice."

    def stored(self):
        system = {"role": "system", "content": "Narrate."}
        memory = [{"role": "system", "content": "Write the memory entries."}, {"role": "user", "content": "Messages 3 to 9"}]
        failed_memory = pack_call(5, "memory", memory, "") | {"error_message": "the model spent its whole token budget"}
        failed_memory["raw_request_json"] = json.dumps({"max_tokens": 2000, "messages": memory})
        retried_memory = dict(failed_memory, id=6)
        calls = [
            pack_call(3, "narrator", [system, {"role": "user", "content": "Julian asks."}], self.NARRATION),
            pack_call(4, "narrator", [{"role": "system", "content": "Write Julian's next message."}, {"role": "user", "content": self.NARRATION}], self.IMPERSONATED),
            failed_memory,
            retried_memory,
            pack_call(7, "trigger", [system, {"role": "user", "content": "The bell rings."}], "A bell rings."),
            pack_call(8, "options", [], "") | {"raw_request_json": ""},
        ]
        story = [entry(1, "The gate stands open.", "Narration"), entry(2, self.NARRATION, "Narration"), entry(9, self.IMPERSONATED, "Input", True)]
        return calls, story

    def test_a_database_gives_one_case_per_distinct_request_with_its_kind_failed_calls_included(self):
        calls, story = self.stored()
        with tempfile.TemporaryDirectory() as directory:
            database = Path(directory) / "eval08_third.db"
            write_engine_database(database, calls, story)

            cases = case_builders.build_from_calls([database])

        by_id = {case["case_id"]: case for case in cases}
        self.assertEqual(
            sorted(by_id),
            ["event-narration-eval08_third-7", "impersonate-eval08_third-4", "memory-eval08_third-5", "narration-eval08_third-3"],
        )
        memory = by_id["memory-eval08_third-5"]
        self.assertEqual((memory["max_tokens"], memory["role"], memory["source_call_id"]), (2000, "memory", 5))
        self.assertEqual(memory["messages"][1], {"role": "user", "content": "Messages 3 to 9"})

    def test_named_kinds_keep_only_those_and_an_unknown_kind_is_refused(self):
        calls, _ = self.stored()
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "third" / "trial-1" / "calls.jsonl"
            path.parent.mkdir(parents=True)
            path.write_text("".join(json.dumps(call) + "\n" for call in calls), encoding="utf-8")

            cases = case_builders.build_from_calls([path], ("memory", "event-narration"))
            with self.assertRaises(case_sets.CaseSetError):
                case_builders.build_from_calls([path], ("dialogue",))

        self.assertEqual([case["kind"] for case in cases], ["memory", "event-narration"])
        self.assertTrue(cases[0]["case_id"].endswith("-5"))

    def test_the_command_writes_a_set_named_by_the_kinds_it_holds(self):
        use_cases_root(self)
        calls, story = self.stored()
        with tempfile.TemporaryDirectory() as directory:
            database = Path(directory) / "second.db"
            write_engine_database(database, calls, story)
            args = argparse.Namespace(
                sources=[str(database)], name="stored", source_commit="cab4ef0d", source_commit_basis="test",
                kinds="memory,narration", description=None,
            )

            with quiet():
                loop.cmd_cases_from_calls(args)

        case_set = case_sets.load_case_set("stored")
        self.assertEqual(case_set.meta["kind"], "memory+narration")
        self.assertEqual(len(case_set.cases), 2)


def usage_response(text, reasoning, completion, finish="stop"):
    response = chat_response(text, cost=0.001, finish=finish, reasoning=reasoning)
    response["usage"]["completion_tokens"] = completion
    return response


class TokenUseTests(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        FakeSettings(self, self.directory.name)
        use_cases_root(self)
        make_set("mixed", [quantifier_case("c01", "stays"), narration_case("n01") | {"max_tokens": 2000}])
        self.out = Path(self.directory.name) / "trial"

    def test_the_trial_sends_the_replaced_max_tokens_and_records_it(self):
        fake = AnsweringProvider(quantifier_answer)

        with quiet():
            loop.cmd_run(run_args("mixed", self.out, max_tokens=16000), make_ctx=context_maker(fake))

        self.assertEqual({payload["max_tokens"] for payload in fake.payloads}, {16000})
        trial = json.loads((self.out / replay.TRIAL_FILE).read_text(encoding="utf-8"))
        self.assertEqual(trial["max_tokens_replaced_by"], 16000)

    def test_the_report_gives_each_kind_its_reasoning_answers_and_the_answers_over_the_stored_max_tokens(self):
        spent = {"c01": iter([(300, 340), (500, 560), (100, 130)]), "n01": iter([(1900, 2400), (40, 240), (40, 240)])}

        def answer(payload):
            case_id = "n01" if "Julian asks" in payload["messages"][-1]["content"] else "c01"
            reasoning, completion = next(spent[case_id])
            return usage_response(STAY_ANSWER, reasoning, completion)

        with quiet():
            loop.cmd_run(run_args("mixed", self.out, repeats=3, max_tokens=16000, workers=1), make_ctx=context_maker(AnsweringProvider(answer)))
        replay.append_jsonl(self.out / replay.OUTPUTS_FILE, {"id": "n01|base|r4", "case_id": "n01", "invalid": replay.PROVIDER_ERROR})
        lines = []

        uses = loop.cmd_tokens(argparse.Namespace(folder=str(self.out)), out=lines.append)

        by_kind = {use.kind: use for use in uses}
        quantifier, narration = by_kind["quantifier"], by_kind["narration"]
        self.assertEqual((quantifier.requests, quantifier.answers), (1, 3))
        self.assertEqual((quantifier.reasoning_median, quantifier.reasoning_p90, quantifier.largest_reasoning), (300, 500, 500))
        self.assertEqual((quantifier.largest_answer, quantifier.largest_completion, quantifier.over_stored_max_tokens), (60, 560, 0))
        self.assertEqual((narration.answers, narration.largest_reasoning, narration.largest_answer), (3, 1900, 500))
        self.assertEqual((narration.stored_max_tokens, narration.over_stored_max_tokens), ((2000,), 1))
        self.assertIn("max_tokens sent 16000, reasoning effort none", lines[0])
        self.assertEqual(len(lines), 4)

    def test_named_kinds_replay_only_the_cases_of_those_kinds(self):
        fake = AnsweringProvider(quantifier_answer)

        with quiet():
            loop.cmd_run(run_args("mixed", self.out, kinds="narration", repeats=5), make_ctx=context_maker(fake))

        self.assertEqual({row["case_id"] for row in replay.read_outputs(self.out)}, {"n01"})
        self.assertEqual(len(fake.payloads), 5)

    def test_the_report_refuses_a_case_set_changed_after_the_trial_started(self):
        with quiet():
            loop.cmd_run(run_args("mixed", self.out, repeats=1), make_ctx=context_maker(AnsweringProvider(quantifier_answer)))
        set_path = case_sets.CASES_ROOT / "mixed" / case_sets.SET_FILE
        meta = json.loads(set_path.read_text(encoding="utf-8"))
        set_path.write_text(json.dumps({**meta, "description": "changed"}, indent=1), encoding="utf-8")

        with self.assertRaises(scoring.ScoreRefused) as caught:
            loop.cmd_tokens(argparse.Namespace(folder=str(self.out)))

        self.assertIn("changed after the trial started", str(caught.exception))

    def test_the_ninetieth_percentile_is_the_nearest_rank(self):
        self.assertEqual(token_use.nearest_rank(list(range(1, 11)), 0.9), 9)
        self.assertEqual(token_use.nearest_rank([7], 0.9), 7)

    def test_a_skipped_row_is_not_counted_as_an_answer(self):
        case_set = types.SimpleNamespace(cases=[{"case_id": "c01", "kind": "quantifier", "max_tokens": 2048}])
        answered = {
            "id": "c01|base|r1",
            "case_id": "c01",
            "version": "base",
            "repeat": 1,
            "text": STAY_ANSWER,
            "finish_reason": "stop",
            "reasoning_tokens": 1,
            "response": {"usage": {"completion_tokens": 10}},
        }
        skipped = replay.skipped_row({"id": "c01|base|r2", "case_id": "c01", "version": "base", "repeat": 2})

        uses = token_use.kind_use(case_set, [answered, skipped])

        self.assertEqual([(use.kind, use.answers) for use in uses], [("quantifier", 1)])


class JobTests(unittest.TestCase):
    def test_each_case_runs_in_each_version_each_repeat_with_its_edits(self):
        use_cases_root(self)
        make_set("q", [quantifier_case("c01", "x"), quantifier_case("c02", "y")])
        case_set = case_sets.load_case_set("q")
        edit = versions.Version("G2", (versions.TextEdit("IMPORTANT: ", ""),))

        jobs = replay.build_jobs(case_set, [versions.BASE, edit], repeats=3, seed=1)

        self.assertEqual(len(jobs), 12)
        self.assertEqual(len({job["id"] for job in jobs}), 12)
        self.assertEqual(jobs, replay.build_jobs(case_set, [versions.BASE, edit], repeats=3, seed=1))
        self.assertEqual({job["role"] for job in jobs}, {"quantifier"})
        g2 = [job for job in jobs if job["version"] == "G2"]
        self.assertTrue(all("IMPORTANT" not in job["messages"][0]["content"] for job in g2))
        self.assertNotEqual([job["version"] for job in jobs], sorted(job["version"] for job in jobs))


class WorkerTests(unittest.TestCase):
    def test_an_uncaught_error_of_a_worker_becomes_the_stop_with_its_message(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "rows.jsonl"

            def work(item):
                if item == "b":
                    raise ValueError("bad item")
                return {"item": item}

            outcome = workers.run_workers(workers.StaticQueue(["a", "b", "c"]), work, lambda item: item, path, 1)

            self.assertEqual(outcome.stop, "ValueError on b: bad item")
            self.assertEqual(files.read_jsonl(path), [{"item": "a"}])

    def test_an_error_of_the_queue_becomes_the_stop_too(self):
        jobs = [{"id": "j1"}, {"id": "j2"}]

        def is_yes(chain, job, row):
            raise errors.EvalError("unreadable answer of j1")

        plan = first_yes.ChainPlan(
            chains={"chain": ["j1", "j2"]},
            job_chains={"j1": ["chain"], "j2": ["chain"]},
            positions={("chain", "j1"): 0, ("chain", "j2"): 1},
            is_yes=is_yes,
        )
        queue = replay.ChainQueue(jobs, plan, [{"id": "j1", "invalid": None}])
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "rows.jsonl"

            outcome = workers.run_workers(queue, lambda item: {"item": item}, lambda item: item["id"], path, 2)

            self.assertEqual(outcome.stop, "EvalError in the queue: unreadable answer of j1")
            self.assertEqual(outcome.rows, [])


class RunTests(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        FakeSettings(self, self.directory.name)
        use_cases_root(self)
        make_set("q", [quantifier_case("c01", "stays"), quantifier_case("c02", "goes to the kitchen")])
        self.out = Path(self.directory.name) / "trial"

    def run_trial(self, fake, budget=None, failure_limit=3, **overrides):
        with quiet():
            return loop.cmd_run(run_args("q", self.out, **overrides), make_ctx=context_maker(fake, budget, failure_limit))

    def test_a_replay_answers_every_job_with_the_connection_model_and_effort(self):
        fake = AnsweringProvider(quantifier_answer)

        report = self.run_trial(fake, reasoning_effort="low")

        rows = replay.read_outputs(self.out)
        self.assertEqual(len(rows), 4)
        self.assertEqual(report.lines()[-1], "complete")
        self.assertEqual({p["model"] for p in fake.payloads}, {"deepseek-v4.1-flash"})
        self.assertEqual({p["reasoning_effort"] for p in fake.payloads}, {"low"})
        trial = json.loads((self.out / replay.TRIAL_FILE).read_text(encoding="utf-8"))
        self.assertEqual(trial["connection"]["reasoning_effort_replaced"], "none")
        self.assertEqual(trial["case_set"]["labels_sha256"], sha256_hex(LABELS))

    def test_the_trial_records_the_case_set_by_name_and_its_set_checksum(self):
        self.run_trial(AnsweringProvider(quantifier_answer))

        recorded = json.loads((self.out / replay.TRIAL_FILE).read_text(encoding="utf-8"))["case_set"]
        self.assertNotIn("folder", recorded)
        self.assertEqual(recorded["name"], "q")
        self.assertEqual(recorded["set_sha256"], case_sets.load_case_set("q").set_sha256)

    def test_at_most_four_calls_are_in_flight_with_ten_workers(self):
        state = {"now": 0, "most": 0}
        lock = threading.Lock()

        def slow_answer(payload):
            with lock:
                state["now"] += 1
                state["most"] = max(state["most"], state["now"])
            time.sleep(0.05)
            with lock:
                state["now"] -= 1
            return quantifier_answer(payload)

        report = self.run_trial(AnsweringProvider(slow_answer), repeats=6, workers=10)

        self.assertEqual(report.answered, 12)
        self.assertEqual(state["most"], 4)

    def test_a_provider_failure_row_is_not_answered_and_the_replay_is_not_complete(self):
        calls = iter([provider.ProviderError("HTTP 500: down")])

        report = self.run_trial(AnsweringProvider(lambda payload: next(calls, quantifier_answer(payload))), workers=1)

        self.assertEqual(report.lines()[0], "3 of 4 jobs answered (3 in this replay), $0.0300 spent")
        self.assertEqual(report.lines()[1], "1 jobs failed at the provider; run the same command again to send them again")
        self.assertNotIn("complete", report.lines())

    def test_an_answer_without_a_list_cost_stops_the_replay(self):
        answer = chat_response(STAY_ANSWER)
        del answer["usage"]["opencode"]

        report = self.run_trial(AnsweringProvider(lambda payload: answer), workers=1)

        self.assertIn("list_cost", report.stop)
        self.assertEqual(report.answered, 0)
        self.assertEqual(replay.read_outputs(self.out), [])

    def test_a_cut_off_answer_is_kept_as_invalid(self):
        fake = AnsweringProvider(lambda payload: chat_response('{"characters_pre', finish="length"))

        self.run_trial(fake)

        self.assertEqual({row["invalid"] for row in replay.read_outputs(self.out)}, {"cut_off"})

    def test_the_budget_stop_reports_how_far_the_replay_got_and_the_next_replay_continues(self):
        fake = AnsweringProvider(lambda payload: chat_response(STAY_ANSWER, cost=0.6))

        report = self.run_trial(fake, budget=1.0, workers=1)

        self.assertEqual(report.answered, 2)
        self.assertIn("2 of 4 jobs answered", report.lines()[0])
        self.assertIn("the budget", report.stop)
        report = self.run_trial(fake, budget=5.0, workers=1)
        self.assertEqual((report.answered_before, report.answered), (2, 2))
        self.assertEqual(len(replay.read_outputs(self.out)), 4)

    def test_repeated_provider_failures_stop_the_replay_and_their_rows_are_sent_again(self):
        failing = AnsweringProvider(lambda payload: provider.ProviderError("HTTP 500: down"))

        report = self.run_trial(failing, workers=1, failure_limit=2)

        self.assertIn("2 provider failures in a row", report.stop)
        self.assertEqual(len(failing.payloads), 2)
        self.assertEqual([row["invalid"] for row in replay.read_outputs(self.out)], ["provider_error"])
        report = self.run_trial(AnsweringProvider(quantifier_answer))
        self.assertEqual(report.answered, 4)
        self.assertEqual({row["invalid"] for row in replay.read_outputs(self.out)}, {None})

    def test_changed_labels_stop_the_replay_before_the_first_call(self):
        (case_sets.CASES_ROOT / "q" / case_sets.LABELS_FILE).write_text(LABELS.replace("kitchen", "stay"), encoding="utf-8")
        fake = AnsweringProvider(quantifier_answer)

        with self.assertRaises(case_sets.LabelsChanged):
            self.run_trial(fake)

        self.assertEqual(fake.payloads, [])
        self.assertFalse(self.out.exists())

    def test_a_version_whose_edit_does_not_fit_stops_the_replay_before_the_first_call(self):
        path = Path(self.directory.name) / "versions.json"
        path.write_text(json.dumps({"versions": [{"name": "bad", "edits": [{"find": "nowhere", "replace": "x"}]}]}), encoding="utf-8")
        fake = AnsweringProvider(quantifier_answer)

        with self.assertRaises(versions.VersionRefused):
            self.run_trial(fake, versions=str(path))

        self.assertEqual(fake.payloads, [])

    def test_a_folder_of_another_trial_is_refused(self):
        self.run_trial(AnsweringProvider(quantifier_answer))

        with self.assertRaises(replay.TrialRefused):
            self.run_trial(AnsweringProvider(quantifier_answer), repeats=3)

    def test_a_preset_version_is_refused_up_front_when_a_case_is_of_an_unsupported_kind(self):
        make_set("mixed", [quantifier_case("c01", "x"), dict(narration_case("n01"), kind="impersonate")])
        path = Path(self.directory.name) / "preset.json"
        path.write_text(json.dumps({"versions": [{"name": "shipped", "preset": "data/prompt_presets/quantifier/default.json"}]}), encoding="utf-8")
        fake = AnsweringProvider(quantifier_answer)

        with quiet(), self.assertRaisesRegex(
            loop.LoopError, "kinds impersonate; a preset version takes only the kinds narration, quantifier"
        ):
            loop.cmd_run(run_args("mixed", self.out, versions=str(path)), make_ctx=context_maker(fake))

        self.assertEqual(fake.payloads, [])
        self.assertFalse(self.out.exists())

    def test_a_connection_of_another_provider_is_refused(self):
        with self.assertRaises(loop.LoopError):
            self.run_trial(AnsweringProvider(quantifier_answer), connection="conn-or")


def git_commit(repo, rel_path, content, message):
    target = Path(repo) / rel_path
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_text(content, encoding="utf-8")
    subprocess.run(["git", "add", rel_path], cwd=repo, check=True, capture_output=True)
    subprocess.run(["git", "commit", "-m", message], cwd=repo, check=True, capture_output=True)
    return subprocess.run(["git", "rev-parse", "--short", "HEAD"], cwd=repo, check=True, capture_output=True, text=True).stdout.strip()


def objective_case(case_id, pack, entry_id, sentence, latest):
    story = full_story.FullStory(
        entry_id,
        1,
        "<global_rules>\nStay in the story.\n</global_rules>",
        ({"role": "user", "content": "<Characters>Cards and lore.</Characters>"},),
        "I act.",
        latest,
    )
    return {
        "case_id": case_id,
        "kind": "objective",
        "role": "objective",
        "story": "/".join(pack.split("/")[-2:]),
        "source_call_id": 1,
        "max_tokens": 100,
        "messages": request.objective_messages(story, {"1": sentence}),
        "quantifier": {"objectives": {"1": sentence}},
        "owner_entry": entry_id,
        "pack": pack,
        "objective_key": "the_run",
    }


def objective_latest(payload):
    final = payload["messages"][-1]["content"]
    return final.split("<LatestMessage>\n", 1)[1].split("\n</LatestMessage>", 1)[0]


def objective_response(objectives_done):
    return chat_response(json.dumps({"objectives_done": objectives_done}))


YES = objective_response([{"id": "1", "quote": "the proof"}])
NO = objective_response([])


class ObjectiveFirstYesTests(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        FakeSettings(self, self.directory.name)
        use_cases_root(self)
        cases = [
            objective_case("a1", "/packs/a/trial-1", 1, "Objective A.", "story a1"),
            objective_case("a2", "/packs/a/trial-1", 2, "Objective A.", "story a2"),
            objective_case("a3", "/packs/a/trial-1", 3, "Objective A.", "story a3"),
            objective_case("b1", "/packs/b/trial-1", 1, "Objective B.", "story b1"),
            objective_case("b2", "/packs/b/trial-1", 2, "Objective B.", "story b2"),
            objective_case("b3", "/packs/b/trial-1", 3, "Objective B.", "story b3"),
        ]
        case_sets.write_case_set("objective-little", "objective", SOURCE, cases)
        self.out = Path(self.directory.name) / "trial"

    def run_objective(self, answers, out=None, **overrides):
        fake = AnsweringProvider(lambda payload: answers[objective_latest(payload)])
        values = {"cases": "objective-little", "out": str(out or self.out), "repeats": 1, "workers": 2, "stop_at_first_yes": True}
        values.update(overrides)
        with quiet():
            report = loop.cmd_run(run_args(**values), make_ctx=context_maker(fake))
        return report, fake

    def test_a_chain_stops_after_its_first_yes_and_other_chains_go_on(self):
        answers = {"story a1": chat_response("not json"), "story a2": YES, "story a3": YES, "story b1": NO, "story b2": NO, "story b3": NO}

        report, fake = self.run_objective(answers)

        calls = [objective_latest(payload) for payload in fake.payloads]
        self.assertEqual(sorted(calls), ["story a1", "story a2", "story b1", "story b2", "story b3"])
        self.assertLess(calls.index("story a1"), calls.index("story a2"))
        self.assertNotIn("story a3", calls)
        rows = {row["id"]: row for row in replay.read_outputs(self.out)}
        self.assertTrue(rows["a3|base|r1"]["skipped"])
        self.assertIsNone(rows["a3|base|r1"]["text"])
        self.assertEqual((report.answered, report.skipped, report.failed_at_provider), (5, 1, 0))
        self.assertIn("1 skipped", report.lines()[0])
        self.assertEqual(report.lines()[-1], "complete")

    def test_a_provider_failure_holds_its_chain_until_the_next_replay(self):
        answers = {
            "story a1": provider.ProviderError("HTTP 500: down"),
            "story a2": YES,
            "story a3": YES,
            "story b1": NO,
            "story b2": NO,
            "story b3": NO,
        }

        first, fake = self.run_objective(answers)

        calls = [objective_latest(payload) for payload in fake.payloads]
        self.assertEqual(sorted(calls), ["story a1", "story b1", "story b2", "story b3"])
        self.assertEqual((first.answered, first.failed_at_provider), (3, 1))
        rows = {row["id"]: row for row in replay.read_outputs(self.out)}
        self.assertEqual(rows["a1|base|r1"]["invalid"], replay.PROVIDER_ERROR)
        self.assertNotIn("a2|base|r1", rows)

        second, fake = self.run_objective({**answers, "story a1": NO})

        calls = [objective_latest(payload) for payload in fake.payloads]
        self.assertEqual(calls, ["story a1", "story a2"])
        rows = {row["id"]: row for row in replay.read_outputs(self.out)}
        self.assertTrue(rows["a3|base|r1"]["skipped"])
        self.assertEqual((second.answered, second.skipped, second.failed_at_provider), (2, 1, 0))
        self.assertEqual(second.lines()[-1], "complete")

    def test_the_option_is_refused_for_another_kind(self):
        make_set("quantifier-little", [quantifier_case("c01", "stays")])
        fake = AnsweringProvider(quantifier_answer)

        with quiet(), self.assertRaisesRegex(loop.LoopError, "objective"):
            loop.cmd_run(
                run_args("quantifier-little", self.out, repeats=1, stop_at_first_yes=True),
                make_ctx=context_maker(fake),
            )

        self.assertEqual(fake.payloads, [])
        self.assertFalse(self.out.exists())

    def test_the_option_is_refused_for_the_parts_form(self):
        path = Path(self.directory.name) / "versions.json"
        path.write_text(json.dumps({"versions": [{"name": "split", "form": "parts"}]}), encoding="utf-8")
        fake = AnsweringProvider(lambda payload: NO)

        with quiet(), self.assertRaisesRegex(loop.LoopError, "parts"):
            loop.cmd_run(
                run_args("objective-little", self.out, repeats=1, versions=str(path), stop_at_first_yes=True),
                make_ctx=context_maker(fake),
            )

        self.assertEqual(fake.payloads, [])
        self.assertFalse(self.out.exists())

    def test_the_command_line_names_the_option(self):
        args = loop.parser().parse_args(
            ["run", "--cases", "x", "--connection", "c", "--trial", "t", "--stop-at-first-yes"]
        )

        self.assertTrue(args.stop_at_first_yes)

    def test_a_chain_of_another_version_does_not_stop_this_one(self):
        path = Path(self.directory.name) / "versions.json"
        path.write_text(
            json.dumps({"versions": [{"name": "other", "edits": [{"find": "copied word for word", "replace": "copied exactly"}]}]}),
            encoding="utf-8",
        )
        base_answers = {"story a1": YES, "story a2": YES, "story a3": YES, "story b1": YES, "story b2": YES, "story b3": YES}
        other_answers = {"story a1": NO, "story a2": NO, "story a3": NO, "story b1": NO, "story b2": NO, "story b3": NO}

        def answer(payload):
            final = payload["messages"][-1]["content"]
            version = "other" if "copied exactly" in final else "base"
            return (other_answers if version == "other" else base_answers)[objective_latest(payload)]

        fake = AnsweringProvider(answer)
        with quiet():
            loop.cmd_run(
                run_args("objective-little", self.out, repeats=1, workers=2, versions=str(path), stop_at_first_yes=True),
                make_ctx=context_maker(fake),
            )

        calls = []
        for payload in fake.payloads:
            version = "other" if "copied exactly" in payload["messages"][-1]["content"] else "base"
            calls.append((version, objective_latest(payload)))
        self.assertEqual(sorted(c for c in calls if c[0] == "base"), [("base", "story a1"), ("base", "story b1")])
        self.assertEqual(
            sorted(c for c in calls if c[0] == "other"),
            [("other", f"story {name}") for name in ("a1", "a2", "a3", "b1", "b2", "b3")],
        )

    def test_the_chain_calls_in_message_order_not_case_id_order(self):
        cases = [
            objective_case("z1", "/packs/order/trial-1", 1, "Objective A.", "story z1"),
            objective_case("a1", "/packs/order/trial-1", 3, "Objective A.", "story a1"),
        ]
        case_sets.write_case_set("objective-order", "objective", SOURCE, cases)
        fake = AnsweringProvider(lambda payload: NO)

        with quiet():
            loop.cmd_run(
                run_args("objective-order", self.out, repeats=1, workers=1, stop_at_first_yes=True),
                make_ctx=context_maker(fake),
            )

        self.assertEqual([objective_latest(payload) for payload in fake.payloads], ["story z1", "story a1"])

    def test_changing_the_option_on_a_frozen_trial_is_refused(self):
        answers = {"story a1": NO, "story a2": YES, "story a3": YES, "story b1": NO, "story b2": NO, "story b3": NO}
        self.run_objective(answers)

        with self.assertRaisesRegex(replay.TrialRefused, "stop_at_first_yes"):
            self.run_objective(answers, stop_at_first_yes=False)

    def test_a_finished_chained_trial_continues_with_no_call(self):
        answers = {"story a1": NO, "story a2": YES, "story a3": YES, "story b1": NO, "story b2": NO, "story b3": NO}
        first, _ = self.run_objective(answers)

        second, fake = self.run_objective(answers)

        self.assertEqual(fake.payloads, [])
        self.assertEqual(first.lines()[-1], "complete")
        self.assertEqual((second.answered_before, second.skipped_before, second.answered, second.skipped), (5, 1, 0, 0))
        self.assertEqual(second.lines()[-1], "complete")

    def test_trial_columns_reads_a_skipped_row_as_not_yes(self):
        answers = {"story a1": NO, "story a2": YES, "story a3": YES, "story b1": NO, "story b2": NO, "story b3": NO}
        self.run_objective(answers)
        case_set = case_sets.load_case_set("objective-little")

        columns = objective_ends.trial_columns(self.out, case_set, "")

        self.assertEqual(set(columns["base"]), {"a1", "a2", "a3", "b1", "b2", "b3"})
        self.assertFalse(columns["base"]["a3"].yes)

    def test_score_trial_leaves_a_skipped_row_out_of_the_results(self):
        cases = [
            objective_case("c1", "/packs/s/trial-1", 1, "Objective A.", "story c1"),
            objective_case("c2", "/packs/s/trial-1", 2, "Objective A.", "story c2"),
            objective_case("c3", "/packs/s/trial-1", 3, "Objective A.", "story c3"),
        ]
        labels = "".join(json.dumps({"case": case_id, "done": {"1": False}}) + "\n" for case_id in ("c1", "c2", "c3"))
        case_sets.write_case_set("objective-scored", "objective", SOURCE, cases, labels)
        fake = AnsweringProvider(
            lambda payload: {"story c1": NO, "story c2": YES, "story c3": YES}[objective_latest(payload)]
        )
        with quiet():
            loop.cmd_run(
                run_args("objective-scored", self.out, repeats=1, workers=1, stop_at_first_yes=True),
                make_ctx=context_maker(fake),
            )
        trial_meta, jobs = replay.read_trial(self.out)
        outputs = replay.read_outputs(self.out)
        case_set = case_sets.load_case_set("objective-scored")

        report = scoring.score_trial(
            self.out,
            trial_meta,
            jobs,
            outputs,
            case_set,
            trial_context.TrialContext(AnsweringProvider(lambda payload: NO), 2.0),
            [],
        )

        self.assertTrue(report.results_written)
        text = (self.out / scoring.RESULTS_FILE).read_text(encoding="utf-8")
        self.assertIn("Answers: 2.", text)
        self.assertIn("Invalid answers: 0 (none).", text)


class RequestStalenessTests(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        FakeSettings(self, self.directory.name)
        use_cases_root(self)
        self.repo = Path(self.directory.name) / "engine"
        subprocess.run(["git", "init"], cwd=self.repo, check=True, capture_output=True)
        subprocess.run(["git", "config", "user.email", "test@example.com"], cwd=self.repo, check=True, capture_output=True)
        subprocess.run(["git", "config", "user.name", "Test"], cwd=self.repo, check=True, capture_output=True)
        self.base_commit = git_commit(self.repo, "src/application/agents/quantifier/prompt.rs", "v1", "initial quantifier prompt")
        self.quantifier_change = git_commit(self.repo, "src/application/agents/quantifier/prompt.rs", "v2", "add available rooms")
        self.head_commit = git_commit(self.repo, "src/unrelated.rs", "x", "unrelated change")
        self.out = Path(self.directory.name) / "trial"

    def write_quantifier_set(self, name, source_commit):
        source = case_sets.CaseSetSource(
            description="test", source="/x", source_commit=source_commit, source_commit_basis="test", made_by=None
        )
        case_sets.write_case_set(name, "quantifier", source, [quantifier_case("c01", "stays"), quantifier_case("c02", "goes to the kitchen")], LABELS)

    def test_warns_before_first_call_and_records_commits_when_mapped_request_code_changed(self):
        self.write_quantifier_set("stale", self.base_commit)
        events = []

        def answer(payload):
            events.append(("call", len(events)))
            return quantifier_answer(payload)

        fake = AnsweringProvider(answer)
        report = loop.cmd_run(
            run_args("stale", self.out, repeats=1),
            make_ctx=context_maker(fake),
            out=lambda line: events.append(("out", line)),
        )

        lines = [payload for kind, payload in events if kind == "out"]
        warning_index = next(i for i, (kind, payload) in enumerate(events) if kind == "out" and "warning:" in payload)
        first_call_index = next(i for i, (kind, _) in enumerate(events) if kind == "call")
        self.assertLess(warning_index, first_call_index)
        self.assertEqual(report.answered, 2)
        self.assertEqual(len(fake.payloads), 2)
        warning_text = "\n".join(lines)
        self.assertIn("add available rooms", warning_text)
        self.assertNotIn("unrelated change", warning_text)
        trial = json.loads((self.out / replay.TRIAL_FILE).read_text(encoding="utf-8"))
        self.assertEqual(trial["request_code_changed_since_set"], [f"{self.quantifier_change} add available rooms"])
        self.assertNotIn("request_code_check_error", trial)

    def test_no_warning_when_set_is_at_head_or_only_unrelated_paths_changed(self):
        for name, commit in (("at-head", self.head_commit), ("after-quantifier-change", self.quantifier_change)):
            with self.subTest(name=name):
                self.write_quantifier_set(name, commit)
                lines = []
                out = Path(self.directory.name) / f"trial-{name}"
                loop.cmd_run(
                    run_args(name, out, repeats=1),
                    make_ctx=context_maker(AnsweringProvider(quantifier_answer)),
                    out=lines.append,
                )

                self.assertFalse(any("warning:" in line for line in lines), lines)
                trial = json.loads((out / replay.TRIAL_FILE).read_text(encoding="utf-8"))
                self.assertEqual(trial["request_code_changed_since_set"], [])
                self.assertNotIn("request_code_check_error", trial)

    def test_warns_clearly_without_blocking_when_source_commit_is_unknown(self):
        self.write_quantifier_set("unknown", "deadbeef1234")
        lines = []
        fake = AnsweringProvider(quantifier_answer)
        report = loop.cmd_run(
            run_args("unknown", self.out, repeats=1),
            make_ctx=context_maker(fake),
            out=lines.append,
        )

        self.assertEqual(report.answered, 2)
        self.assertTrue(any("the rust engine does not know source_commit deadbeef1234" in line for line in lines), lines)
        trial = json.loads((self.out / replay.TRIAL_FILE).read_text(encoding="utf-8"))
        self.assertIsNone(trial["request_code_changed_since_set"])
        self.assertIn("does not know source_commit deadbeef1234", trial["request_code_check_error"])

    def test_warns_clearly_without_blocking_when_source_commit_is_missing(self):
        staleness = request_staleness.check_request_staleness("missing-set", None, ["quantifier"])

        self.assertIsNone(staleness.commits)
        self.assertEqual(staleness.error, "missing source_commit")
        lines = staleness.warning_lines()
        self.assertEqual(len(lines), 1)
        self.assertIn("missing source_commit for case set missing-set", lines[0])

    def test_warns_once_when_all_active_kinds_are_unmapped(self):
        staleness = request_staleness.check_request_staleness(
            "custom-set", self.head_commit, ["custom-kind"]
        )

        lines = staleness.warning_lines()
        self.assertIsNone(staleness.commits)
        self.assertEqual(len(lines), 1)
        self.assertIn("no request-code path map for kind(s) custom-kind", lines[0])

    def test_mixed_mapped_and_unmapped_kinds_only_name_mapped_kinds_as_changed(self):
        changed = request_staleness.check_request_staleness(
            "mixed-set", self.base_commit, ["quantifier", "custom-kind"]
        )
        changed_lines = changed.warning_lines()
        self.assertEqual(
            changed_lines[0],
            "warning: no request-code path map for kind(s) custom-kind in case set mixed-set",
        )
        self.assertEqual(
            changed_lines[1],
            f"warning: request code for quantifier changed since case set mixed-set ({self.base_commit}):",
        )
        self.assertIn("add available rooms", changed_lines[2])

        missing = request_staleness.check_request_staleness(
            "mixed-set", None, ["quantifier", "custom-kind"]
        )
        missing_lines = missing.warning_lines()
        self.assertEqual(
            missing_lines,
            [
                "warning: no request-code path map for kind(s) custom-kind in case set mixed-set",
                "warning: missing source_commit for case set mixed-set; cannot check whether request code changed since the set",
            ],
        )

    def test_every_call_kind_and_repo_case_set_maps_to_existing_paths(self):
        for engine, checkout in (("rust", REPO_ROOT), ("go", GO_REPO)):
            mapped = request_staleness.REQUEST_CODE_PATHS[engine]
            self.assertEqual(set(mapped), set(trial_script.CALL_KINDS))
            if not checkout.is_dir():
                continue
            for kind, paths in mapped.items():
                self.assertTrue(paths, f"{engine} {kind} has no mapped paths")
                for rel in paths:
                    self.assertTrue((checkout / rel).exists(), f"{engine} {kind}: missing path {rel}")
        for set_file in sorted((SCRIPTS / "eval" / "cases").glob("*/set.json")):
            meta = json.loads(set_file.read_text(encoding="utf-8"))
            if meta["kind"] == reference_labels.KIND:
                continue
            for kind in meta["kind"].split("+"):
                if kind not in request_staleness.SCRIPT_BUILT_KINDS:
                    self.assertIn(kind, request_staleness.RUST_REQUEST_CODE_PATHS, f"{set_file}: unmapped kind {kind}")

    def test_a_script_built_kind_has_no_request_code_to_compare(self):
        staleness = request_staleness.check_request_staleness("objective-set", "72a3c7c8", ["objective"])

        self.assertEqual((staleness.commits, staleness.error, staleness.warning_lines()), ([], None, []))


class RunChecksTests(unittest.TestCase):
    def test_a_verdicts_file_does_not_count_a_key_that_no_pending_verdict_has_as_done(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        folder = Path(directory.name)
        files.write_jsonl(folder / scoring.VERDICTS_FILE, [{"key": "other|c9", "verdict": {"fault": False}, "invalid": None}])
        checker = scoring.checker_of(checker_module("s", "spy", lambda item, ctx: {"fault": False}))
        pending = [scoring.PendingVerdict(f"spy|c{n}", "spy", "base", 1, {"case_id": f"c{n}"}, checker) for n in (1, 2)]

        report = scoring.run_checks(folder, pending, trial_context.TrialContext(None, 1.0), workers=1)

        self.assertEqual((report.done, report.total), (2, 2))
        self.assertEqual(len(files.read_jsonl(folder / scoring.VERDICTS_FILE)), 3)


class CommandLineTests(unittest.TestCase):
    def test_an_error_of_the_eval_modules_is_one_message_and_exit_code_1(self):
        use_cases_root(self)
        stderr = io.StringIO()

        with contextlib.redirect_stderr(stderr):
            code = loop.main(["cases", "freeze", "no-such-set"])

        self.assertEqual(code, 1)
        self.assertTrue(stderr.getvalue().startswith("error: "))
        self.assertNotIn("Traceback", stderr.getvalue())
        self.assertTrue(issubclass(provider.KeyMissing, errors.EvalError))

    def test_made_by_quotes_each_argument_so_it_reads_back_as_the_same_command(self):
        argv = ["loop.py", "cases", "from-pack", "/p", "--description", "Two words; and more"]

        with unittest.mock.patch.object(sys, "argv", argv):
            command = loop.made_by()

        self.assertEqual(shlex.split(command), ["python", "scripts/eval/loop.py", *argv[1:]])

    def test_the_session_names_the_trial_and_the_session_owner(self):
        self.assertEqual(loop.session_name("t1", "quantifier"), "eval-t1:quantifier")


def checker_module(name, criterion, check, scope="answer", kinds=("narration",), judge="script", judge_passed_check=True):
    module = types.ModuleType(name)
    module.CRITERION, module.KINDS, module.SCOPE, module.check = criterion, set(kinds), scope, check
    module.JUDGE = scoring.Judge(judge, passed_check=judge_passed_check)
    return module


class InMemoryCheckers:
    def __init__(self, *modules):
        self._modules = list(modules)

    def modules(self):
        return list(self._modules)


def ends_on_question(item, ctx):
    return {"fault": text_ends_on_question(item["answer"]), "score": None, "probability": None, "detail": "", "invalid": None}


def jev_prose(item, ctx):
    answers = ctx.jev(item["answer"], "How much more does the text lean on stock phrases?", ["no more", "a little", "much"])
    return {"fault": None, "score": 2.0 if "lamps" in item["answer"] else 1.0, "probability": answers["answer"]["noul"], "detail": "", "invalid": None}


def judge_that_cuts_off(item, ctx):
    ctx.chat("glm-5.3-flash", [{"role": "user", "content": item["answer"]}], 50, "low")
    return {"fault": False}


def question_rate(item, ctx):
    rate = sum(text_ends_on_question(answer) for answer in item["answers"]) / len(item["answers"])
    return {"fault": None, "score": rate, "probability": None, "detail": f"{len(item['answers'])} answers", "invalid": None}


class ScoreTests(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        FakeSettings(self, self.directory.name)
        use_cases_root(self)
        self.out = Path(self.directory.name) / "trial"

    def replay(self, cases, answer, labels=LABELS, repeats=2, workers=2):
        make_set("set", cases, labels)
        with quiet():
            loop.cmd_run(run_args("set", self.out, repeats=repeats, workers=workers), make_ctx=context_maker(AnsweringProvider(answer)))

    def score(self, modules=(), answer=None, budget=None, out=None, labels=None):
        fake = AnsweringProvider(answer or (lambda payload: chat_response("judge says no", finish="length")))
        args = argparse.Namespace(folder=str(self.out), criteria=None, workers=1, budget=budget, labels=labels)
        with quiet():
            report = loop.cmd_score(args, make_ctx=context_maker(fake), out=out or print, checkers=InMemoryCheckers(*modules))
        return report, fake

    def results(self):
        return (self.out / scoring.RESULTS_FILE).read_text(encoding="utf-8")

    def test_a_trial_of_an_unfrozen_set_scores_against_a_labels_file(self):
        self.replay([quantifier_case("c01", "stays"), quantifier_case("c02", "goes to the kitchen")], quantifier_answer, labels=None)
        labels_path = Path(self.directory.name) / "labels.jsonl"
        labels_path.write_text(LABELS, encoding="utf-8")

        report, _ = self.score(labels=str(labels_path))

        self.assertTrue(report.results_written)
        self.assertIn("Movement right, clear cases", self.results())

    def test_a_labels_file_is_refused_when_the_set_has_frozen_labels(self):
        self.replay([quantifier_case("c01", "stays"), quantifier_case("c02", "goes to the kitchen")], quantifier_answer)
        labels_path = Path(self.directory.name) / "labels.jsonl"
        labels_path.write_text(LABELS, encoding="utf-8")

        with self.assertRaisesRegex(loop.LoopError, "has frozen labels"):
            self.score(labels=str(labels_path))

    def test_the_scorer_refuses_an_output_file_whose_rows_differ_from_the_jobs(self):
        self.replay([quantifier_case("c01", "stays"), quantifier_case("c02", "goes to the kitchen")], quantifier_answer)
        path = self.out / replay.OUTPUTS_FILE
        rows = path.read_text(encoding="utf-8").splitlines()
        path.write_text("\n".join(rows[:-1]) + "\n", encoding="utf-8")

        with self.assertRaises(scoring.ScoreRefused) as caught:
            self.score()

        self.assertIn("3 rows for 4 jobs", str(caught.exception))
        self.assertFalse((self.out / scoring.RESULTS_FILE).exists())
        path.write_text("\n".join(rows[:-1] + [rows[0]]) + "\n", encoding="utf-8")
        with self.assertRaises(scoring.ScoreRefused):
            self.score()

    def test_the_quantifier_table_gives_each_criterion_per_repeat_with_its_spread(self):
        c01_answers = iter([STAY_ANSWER, "no idea"])

        def answer(payload):
            user = payload["messages"][-1]["content"]
            if "kitchen" in user:
                return chat_response(KITCHEN_ANSWER, reasoning=30)
            return chat_response(next(c01_answers), reasoning=10)

        self.replay([quantifier_case("c01", "stays"), quantifier_case("c02", "goes to the kitchen")], answer, repeats=2, workers=1)

        self.score()

        text = self.results()
        self.assertIn("| Movement right, clear cases | frozen label | yes | % right | 75.0 | 50.0 / 100.0 | 50.0 | 4 | 0 |", text)
        self.assertIn("Invalid answers: 1 (refused 1).", text)
        self.assertIn("Reasoning tokens per answer: median 20, max 30.", text)

    def test_checkers_score_valid_answers_and_a_cut_off_judge_is_a_missing_verdict(self):
        cases = [narration_case("n1"), narration_case("n2")]

        def answer(payload):
            last = payload["messages"][-1]["content"]
            if "n2" in last:
                return chat_response("She stops. Who asked?")
            return chat_response("The lamps are lit and the porter nods.")

        self.replay(cases, answer, labels=None)
        modules = [
            checker_module("q", "too_often_a_question", question_rate, scope="story"),
            checker_module("e", "ends_on_question", ends_on_question),
            checker_module("p", "ai_prose", jev_prose),
            checker_module("j", "garbled_sentence", judge_that_cuts_off),
        ]

        report, fake = self.score(modules)

        text = self.results()
        self.assertEqual((report.done, report.total), (2 + 4 + 4 + 4, 14))
        self.assertIn("| ends_on_question | script | yes | % with the fault | 50.0 | 50.0 / 50.0 | 0.0 | 4 | 0 |", text)
        self.assertIn("| ai_prose | script | yes | mean score | 1.5 |", text)
        self.assertIn("| garbled_sentence | script | yes | no verdict | – |  | – | 0 | 4 |", text)
        self.assertIn("| too_often_a_question | script | yes | mean score | 0.5 | 0.5 / 0.5 | 0.0 | 2 | 0 |", text)
        verdicts = files.read_jsonl(self.out / scoring.VERDICTS_FILE)
        cut = [row for row in verdicts if row["criterion"] == "garbled_sentence"]
        self.assertEqual({row["verdict"]["invalid"] for row in cut}, {"cut_off"})
        story_items = [row for row in verdicts if row["criterion"] == "too_often_a_question"]
        self.assertEqual({row["case_id"] for row in story_items}, {"pack-a"})
        self.assertGreater(sum(row["cost"] for row in verdicts if row["criterion"] == "ai_prose"), 0)

    def test_the_table_marks_a_criterion_whose_judge_did_not_pass_its_check_as_not_passed(self):
        self.replay([narration_case("n1")], lambda payload: chat_response("The porter nods."), labels=None, repeats=1)
        modules = [
            checker_module("e", "ends_on_question", ends_on_question),
            checker_module("g", "garbled_sentence", ends_on_question, judge="glm-5.3-flash", judge_passed_check=False),
        ]

        self.score(modules)

        text = self.results()
        self.assertIn("| ends_on_question | script | yes | % with the fault |", text)
        self.assertIn("| garbled_sentence | glm-5.3-flash | **not passed** | % with the fault |", text)
        self.assertIn(scoring.JUDGES_REPORT, text)

    def test_a_checker_gets_the_item_of_the_contract(self):
        seen = []
        self.replay([narration_case("n1")], lambda payload: chat_response("The porter nods."), labels=None, repeats=1)

        self.score([checker_module("s", "spy", lambda item, ctx: seen.append(item) or {"fault": False})])

        self.assertEqual(
            seen,
            [{"case_id": "n1", "kind": "narration", "narrator_mode": "novel", "perspective": "third", "tense": "past", "persona": "Julian", "input": "Julian asks n1.", "previous": [{"kind": "narration", "text": "The gate stands open."}], "answer": "The porter nods.", "request": narration_case("n1")["messages"]}],
        )

    def test_the_item_of_an_options_case_keeps_the_scene_and_the_option_count(self):
        case = narration_case("o1")
        case["kind"] = "options"
        case["item"] = {**case["item"], "input": None, "option_count": 4, "scene": "<CurrentRoom>Kitchen</CurrentRoom>"}

        item = scoring.item_of(case, "1. Ask.\n2. Wait.", request=case["messages"])
        story_item = scoring.item_of(case, ["1. Ask."], "o1-story", story=True)
        plain = scoring.item_of(narration_case("n1"), "The porter nods.")

        self.assertEqual((item["option_count"], item["scene"]), (4, "<CurrentRoom>Kitchen</CurrentRoom>"))
        self.assertEqual((story_item["option_count"], story_item["scene"]), (4, "<CurrentRoom>Kitchen</CurrentRoom>"))
        self.assertNotIn("scene", plain)
        self.assertNotIn("option_count", plain)

    def test_a_checker_reads_the_request_after_the_versions_edit(self):
        seen = []
        make_set("set", [narration_case("n1")], None)
        versions_path = Path(self.directory.name) / "versions.json"
        versions_path.write_text(
            json.dumps(
                {
                    "versions": [
                        {
                            "name": "calm",
                            "edits": [{"find": "CRITICAL! DO NOT parrot.", "replace": "Answer in your own words."}],
                        }
                    ]
                }
            ),
            encoding="utf-8",
        )
        with quiet():
            loop.cmd_run(
                run_args("set", self.out, repeats=1, versions=str(versions_path)),
                make_ctx=context_maker(AnsweringProvider(lambda payload: chat_response("The porter nods."))),
            )

        self.score([checker_module("s", "spy", lambda item, ctx: seen.append((item["request"][0]["content"])) or {"fault": False})])

        self.assertEqual(sorted(seen), ["Narrate. Answer in your own words.", "Narrate. CRITICAL! DO NOT parrot."])

    def test_a_not_applicable_verdict_is_neither_a_value_nor_missing(self):
        self.replay([narration_case("n1"), narration_case("n2")], lambda payload: chat_response("The porter nods."), labels=None, repeats=1)

        def applies_to_n1(item, ctx):
            if item["case_id"] == "n1":
                return {"fault": True}
            return {"invalid": scoring.NOT_APPLICABLE}

        self.score(
            [
                checker_module("a", "applies_to_n1", applies_to_n1),
                checker_module("n", "never_applies", lambda item, ctx: {"invalid": scoring.NOT_APPLICABLE}),
            ]
        )

        text = self.results()
        self.assertIn("| applies_to_n1 | script | yes | % with the fault | 100.0 | 100.0 | 0.0 | 1 | 0 |", text)
        self.assertNotIn("never_applies", text)

    def test_the_change_against_base_takes_the_larger_spread(self):
        make_set("set", [narration_case("n1"), narration_case("n2")], None)
        versions_path = Path(self.directory.name) / "versions.json"
        versions_path.write_text(
            json.dumps(
                {
                    "versions": [
                        {"name": "calm", "edits": [{"find": "CRITICAL! DO NOT parrot.", "replace": "Calm."}]}
                    ]
                }
            ),
            encoding="utf-8",
        )
        answers = {"base": iter(["Who?", "Who?", "Who?", "He nods."]), "calm": iter(["He nods."] * 4)}

        def answer(payload):
            version = "calm" if "Calm." in payload["messages"][0]["content"] else "base"
            return chat_response(next(answers[version]))

        with quiet():
            loop.cmd_run(
                run_args("set", self.out, repeats=2, workers=1, versions=str(versions_path)),
                make_ctx=context_maker(AnsweringProvider(answer)),
            )

        self.score([checker_module("e", "ends_on_question", ends_on_question)])

        text = self.results()
        self.assertIn("## Change against `base`", text)
        self.assertIn("| ends_on_question | yes | `calm` | -75.0 | 50.0 | yes |", text)

    def test_a_scoring_pass_stopped_by_the_budget_writes_no_table_and_continues_later(self):
        self.replay([narration_case("n1"), narration_case("n2")], lambda payload: chat_response("Plain.", cost=0.9), labels=None, repeats=1)
        module = checker_module("p", "ai_prose", jev_prose)

        def jev_costly(self_, payload):
            return {"answers": {"answer": {"noul": 0.5}}, "usage": {"opencode": {"list_cost": 0.5}}}

        with unittest.mock.patch.object(AnsweringProvider, "jev", jev_costly):
            stopped, _ = self.score([module])
            finished, _ = self.score([module], budget=5.0)

        self.assertIn("budget", stopped.stop)
        self.assertEqual((stopped.done, stopped.total), (1, 2))
        self.assertEqual((finished.done, finished.stop), (2, None))
        self.assertIn("| ai_prose | script | yes | mean score |", self.results())

    def test_a_checker_that_raises_stops_the_scoring_with_its_message_and_writes_no_table(self):
        self.replay([narration_case("n1")], lambda payload: chat_response("Plain."), labels=None, repeats=1)

        def broken(item, ctx):
            raise KeyError("no_such_field")

        lines = []
        report, _ = self.score([checker_module("b", "broken", broken)], out=lines.append)

        self.assertIn("no_such_field", report.stop)
        self.assertFalse(any(line.startswith("results:") for line in lines))
        self.assertFalse((self.out / scoring.RESULTS_FILE).exists())
        self.assertEqual(files.read_jsonl(self.out / scoring.VERDICTS_FILE) if (self.out / scoring.VERDICTS_FILE).exists() else [], [])

    def test_a_checker_whose_call_fails_at_the_provider_is_not_marked_as_scored(self):
        self.replay([narration_case("n1")], lambda payload: chat_response("Plain."), labels=None, repeats=1)

        def judged(item, ctx):
            return {"fault": ctx.chat("judge", [], 10, None)["text"] == "yes"}

        module = checker_module("f", "judged", judged)
        lines = []
        failed, _ = self.score([module], answer=lambda payload: provider.ProviderError("HTTP 500: down"), out=lines.append)
        self.assertEqual((failed.done, failed.failed_at_provider, failed.results_written), (0, 1, False))
        self.assertFalse((self.out / scoring.RESULTS_FILE).exists())
        self.assertIn("1 checker calls failed at the provider; run the same command again to send them again", lines)

        finished, _ = self.score([module], answer=lambda payload: chat_response("yes"))

        self.assertEqual((finished.done, finished.failed_at_provider, finished.results_written), (1, 0, True))
        self.assertEqual(len(files.read_jsonl(self.out / scoring.VERDICTS_FILE)), 1)

    def test_the_scorer_refuses_outputs_with_provider_failures_and_says_to_run_again(self):
        calls = iter([provider.ProviderError("HTTP 500: down")])
        self.replay([narration_case("n1")], lambda payload: next(calls, chat_response("Plain.")), labels=None, repeats=2)

        with self.assertRaises(scoring.ScoreRefused) as caught:
            self.score()

        self.assertIn("run the same command again", str(caught.exception))

    def test_a_case_set_changed_after_the_trial_started_is_refused(self):
        self.replay([narration_case("n1")], lambda payload: chat_response("Plain."), labels=None, repeats=1)
        set_path = case_sets.CASES_ROOT / "set" / case_sets.SET_FILE
        meta = json.loads(set_path.read_text(encoding="utf-8"))
        set_path.write_text(json.dumps({**meta, "description": "changed"}, indent=1), encoding="utf-8")

        with self.assertRaises(scoring.ScoreRefused) as caught:
            self.score()

        self.assertIn("changed after the trial started", str(caught.exception))

    def test_a_case_changed_after_the_trial_started_is_refused(self):
        self.replay([narration_case("n1")], lambda payload: chat_response("Plain."), labels=None, repeats=1)
        cases_path = case_sets.CASES_ROOT / "set" / case_sets.CASES_FILE
        cases_path.write_text(cases_path.read_text(encoding="utf-8").replace('"persona": "Julian"', '"persona": "Carla"'), encoding="utf-8")

        with self.assertRaises(scoring.ScoreRefused) as caught:
            self.score()

        self.assertIn("changed after the trial started", str(caught.exception))

    def test_labels_frozen_after_the_trial_started_are_refused(self):
        self.replay([quantifier_case("c01", "stays"), quantifier_case("c02", "goes to the kitchen")], quantifier_answer)
        set_path = case_sets.CASES_ROOT / "set" / case_sets.SET_FILE
        meta = json.loads(set_path.read_text(encoding="utf-8"))
        set_path.write_text(json.dumps({**meta, "labels_frozen_at": "2999-01-01T00:00:00Z"}, indent=1), encoding="utf-8")
        trial_path = self.out / replay.TRIAL_FILE
        trial = json.loads(trial_path.read_text(encoding="utf-8"))
        trial["case_set"]["set_sha256"] = case_sets.load_case_set("set").set_sha256
        trial_path.write_text(json.dumps(trial), encoding="utf-8")

        with self.assertRaises(scoring.ScoreRefused) as caught:
            self.score()

        self.assertIn("after the trial's first call", str(caught.exception))

    def test_a_checker_module_outside_the_contract_is_refused(self):
        with self.assertRaises(scoring.ScoreRefused):
            scoring.checker_of(checker_module("x", "c", ends_on_question, scope="paragraph"))
        without_judge = checker_module("x", "c", ends_on_question)
        del without_judge.JUDGE
        with self.assertRaises(scoring.ScoreRefused):
            scoring.checker_of(without_judge)
        named_without_a_judge = checker_module("x", "c", ends_on_question)
        named_without_a_judge.JUDGE = "jev"
        with self.assertRaises(scoring.ScoreRefused):
            scoring.checker_of(named_without_a_judge)
        with self.assertRaises(scoring.ScoreRefused):
            scoring.checker_of(checker_module("x", "c", ends_on_question, kinds=("quantifier",)))

    def test_checker_modules_load_from_their_package_by_criterion(self):
        with tempfile.TemporaryDirectory() as directory:
            folder = Path(directory) / "fake_checkers_pkg"
            folder.mkdir()
            (folder / "__init__.py").write_text("", encoding="utf-8")
            (folder / "wrong_person.py").write_text(
                '"""Fake."""\nfrom scoring import Judge\n\nCRITERION = "wrong_person"\nKINDS = {"narration", "impersonate"}\nSCOPE = "answer"\nJUDGE = Judge("jev", passed_check=True)\n\n\ndef check(item, ctx):\n    return {"fault": False}\n',
                encoding="utf-8",
            )
            sys.path.insert(0, directory)
            self.addCleanup(sys.path.remove, directory)
            package = scoring.CheckerPackage(folder, "fake_checkers_pkg")

            loaded = scoring.load_checkers(package)
            with self.assertRaises(scoring.ScoreRefused):
                scoring.load_checkers(package, {"no_such"})

        self.assertEqual([checker.criterion for checker in loaded], ["wrong_person"])


def rewrite_calls(pack, change):
    path = pack / "calls.jsonl"
    calls = [json.loads(line) for line in path.read_text(encoding="utf-8").splitlines() if line.strip()]
    path.write_text("".join(json.dumps(change(call)) + "\n" for call in calls), encoding="utf-8")


def cut_off_call(pack, call_id):
    response = {"choices": [{"finish_reason": "length"}], "usage": {"opencode": {"list_cost": 0.02}}}
    rewrite_calls(pack, lambda call: {**call, "raw_response_json": json.dumps(response)} if call["id"] == call_id else call)


def fail_call(pack, call_id):
    rewrite_calls(
        pack,
        lambda call: {**call, "error_message": "HTTP 500: down", "parsed_response": ""} if call["id"] == call_id else call,
    )


def append_impersonate(pack, answer):
    story_path = pack / "story.json"
    story = json.loads(story_path.read_text(encoding="utf-8"))
    story.append(entry(11, answer, "Input", True))
    story_path.write_text(json.dumps(story), encoding="utf-8")
    call = pack_call(12, "narrator", [{"role": "system", "content": "You write the player character."}, {"role": "user", "content": "A maid opens the door."}], answer)
    calls_path = pack / "calls.jsonl"
    calls_path.write_text(calls_path.read_text(encoding="utf-8") + json.dumps(call) + "\n", encoding="utf-8")


def make_pack_evidence(cases, kinds=("narration", "impersonate"), run=None, failed_calls=0):
    outputs = [
        {
            "id": f"{case_id}|pack|r1",
            "case_id": case_id,
            "version": case_builders.PACK_VERSION,
            "repeat": 1,
            "seconds": None,
            "text": "The porter waits at the steps.",
            "finish_reason": "stop",
            "cost": 0.01,
            "reasoning_tokens": 0,
            "invalid": None,
            "response": "{}",
        }
        for case_id in cases
    ]
    return case_builders.PackEvidence(
        folder=Path("/packs/redmist/trial-1"),
        version=case_builders.PACK_VERSION,
        kinds=kinds,
        setup={"persona": "julian"},
        run=run or {},
        outputs=outputs,
        failed_calls=failed_calls,
    )


def answer_verdict(case_id, criterion, **fields):
    return {
        "criterion": criterion,
        "version": case_builders.PACK_VERSION,
        "repeat": 1,
        "case_id": case_id,
        "verdict": scoring.verdict(**fields),
        "cost": 0.0,
    }


class PackDocumentTests(unittest.TestCase):
    def test_the_header_names_the_connection_that_wrote_each_kind(self):
        setup = {
            "persona": "julian",
            "narration_connection": {"model": "deepseek-v4.1-flash", "reasoning_effort": "none"},
            "impersonate_connection": {"model": "glm-5.3-flash", "reasoning_effort": "high"},
        }

        sentence = scoring.pack_connection_sentence(setup, ("narration", "impersonate"))

        self.assertEqual(
            sentence,
            "Answers written by narration model `deepseek-v4.1-flash` with reasoning effort `none` "
            "and impersonate model `glm-5.3-flash` with reasoning effort `high`.",
        )

    def test_the_header_names_the_options_connection(self):
        setup = {"options_connection": {"model": "deepseek-v4.1-flash", "reasoning_effort": "low"}}

        sentence = scoring.pack_connection_sentence(setup, ("options",))

        self.assertEqual(sentence, "Answers written by options model `deepseek-v4.1-flash` with reasoning effort `low`.")

    def test_the_header_reports_failed_calls_and_a_stop_that_was_not_the_budget(self):
        cases = {"narration-1": {"case_id": "narration-1", "kind": "narration"}}
        stopped = make_pack_evidence(cases, kinds=("narration",), run={"stop": {"reason": "token_limit"}}, failed_calls=2)
        budget = make_pack_evidence(cases, kinds=("narration",), run={"stop": {"reason": "budget"}})

        header = scoring.pack_header(stopped, 0.0)

        self.assertIn("2 failed call(s) not scored.", header)
        self.assertIn("Stop reason: `token_limit`.", header)
        self.assertNotIn("Stop reason", scoring.pack_header(budget, 0.0))

    def test_the_by_kind_section_gives_each_kind_its_thirds_in_story_order(self):
        cases = {f"narration-{index}": {"case_id": f"narration-{index}", "kind": "narration"} for index in range(1, 7)}
        cases["impersonate-7"] = {"case_id": "impersonate-7", "kind": "impersonate"}
        verdicts = [
            answer_verdict(case_id, "ends_on_question", fault=fault)
            for case_id, fault in zip(list(cases)[:6], [True, True, True, False, False, False])
        ]
        verdicts.append(answer_verdict("impersonate-7", "ends_on_question", fault=True))
        verdicts += [
            answer_verdict(case_id, "stock_phrase_use", score=score)
            for case_id, score in zip(list(cases)[:6], [0.5, 0.3, 0.9, 1.0, 0.5, 0.1])
        ]
        checkers = [
            scoring.checker_of(checker_module("e", "ends_on_question", ends_on_question, kinds=("narration", "impersonate"))),
            scoring.checker_of(checker_module("s", "stock_phrase_use", ends_on_question, kinds=("narration",))),
        ]

        text = scoring.pack_results_markdown(make_pack_evidence(cases), verdicts, cases, checkers)

        self.assertIn("## By kind", text)
        self.assertIn("| ends_on_question | narration | 6 | 50.0 | 100.0 / 50.0 / 0.0 |", text)
        self.assertIn("| ends_on_question | impersonate | 1 | 100.0 | — |", text)
        self.assertIn("| stock_phrase_use | narration | 6 | 0.55 | 0.40 / 0.95 / 0.30 |", text)

    def test_a_pack_of_one_kind_gets_no_by_kind_section(self):
        cases = {"narration-1": {"case_id": "narration-1", "kind": "narration"}}
        verdicts = [answer_verdict("narration-1", "ends_on_question", fault=False)]
        checkers = [scoring.checker_of(checker_module("e", "ends_on_question", ends_on_question))]

        text = scoring.pack_results_markdown(make_pack_evidence(cases, kinds=("narration",)), verdicts, cases, checkers)

        self.assertNotIn("## By kind", text)


class ScorePackTests(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        self.pack, _ = write_pack(self.directory.name, replies=("Who is asking?", "A maid opens the door a hand's width."))
        self.out = Path(self.directory.name) / "scoring" / "run-1"

    def score(self, modules, **overrides):
        values = {
            "pack": str(self.pack),
            "out": str(self.out),
            "kinds": "narration,impersonate",
            "criteria": None,
            "passing_only": False,
            "workers": 1,
            "budget": loop.DEFAULT_BUDGET,
        }
        values.update(overrides)
        lines = []
        fake = AnsweringProvider(lambda payload: chat_response("judge says no", finish="length"))
        with quiet():
            report = loop.cmd_score_pack(
                argparse.Namespace(**values), make_ctx=context_maker(fake), out=lines.append, checkers=InMemoryCheckers(*modules)
            )
        return report, lines

    def results(self):
        return (self.out / scoring.RESULTS_FILE).read_text(encoding="utf-8")

    def test_every_answer_of_the_pack_is_scored_and_a_cut_off_answer_gets_no_verdict(self):
        append_impersonate(self.pack, 'You ask, "Is the master home?"')
        cut_off_call(self.pack, 8)
        modules = [
            checker_module("e", "ends_on_question", ends_on_question, kinds=("narration", "impersonate")),
            checker_module("q", "too_often_a_question", question_rate, scope="story", kinds=("impersonate",)),
        ]

        report, lines = self.score(modules)

        text = self.results()
        self.assertEqual((report.done, report.total, report.results_written), (4, 4, True))
        self.assertIn("4 of 4 checker verdicts", lines[0])
        self.assertIn(f"results: {self.out / scoring.RESULTS_FILE}", lines)
        self.assertIn("# Results of the pack", text)
        self.assertIn("4 answers of kind impersonate, narration", text)
        self.assertIn("Game persona `julian`, narrator mode `interactive_fiction`, posture `second person, present tense`.", text)
        self.assertIn("Answers written by narration model `not recorded` with reasoning effort `not recorded`", text)
        self.assertNotIn("Quantifier", text)
        self.assertNotIn("spread", text)
        self.assertIn("Invalid answers: 1 (cut_off 1).", text)
        self.assertIn("Time: not recorded.", text)
        self.assertIn("| ends_on_question | script | yes | % with the fault | 66.7 | 66.7 | 0.0 | 3 | 0 |", text)
        self.assertIn("| too_often_a_question | script | yes | mean score | 0.5 | 0.5 | 0.0 | 1 | 0 |", text)
        verdicts = files.read_jsonl(self.out / scoring.VERDICTS_FILE)
        story_rows = [row for row in verdicts if row["criterion"] == "too_often_a_question"]
        self.assertEqual(len(story_rows), 1)
        self.assertTrue(story_rows[0]["case_id"].endswith("redmist/trial-1"))
        self.assertEqual(story_rows[0]["verdict"]["detail"], "2 answers")
        scored = {row["case_id"] for row in verdicts if row["criterion"] == "ends_on_question"}
        self.assertEqual(scored, {"narration-4", "impersonate-6", "impersonate-12"})

    def test_a_second_pass_continues_from_the_verdicts_the_first_one_left(self):
        judged = []

        def counted(item, ctx):
            judged.append(item["case_id"])
            return {"fault": False}

        module = checker_module("e", "ends_on_question", counted, kinds=("narration",))
        first, _ = self.score([module])
        second, _ = self.score([module])

        self.assertEqual((first.done, first.total), (2, 2))
        self.assertEqual(judged, ["narration-4", "narration-8"])
        self.assertEqual((second.done, second.total, second.results_written), (2, 2, True))
        self.assertEqual(len(files.read_jsonl(self.out / scoring.VERDICTS_FILE)), 2)

    def test_passing_only_keeps_the_checkers_whose_judge_passed_its_check(self):
        modules = [
            checker_module("e", "ends_on_question", ends_on_question, kinds=("narration",)),
            checker_module("g", "garbled_sentence", ends_on_question, kinds=("narration",), judge="glm-5.3-flash", judge_passed_check=False),
        ]

        report, _ = self.score(modules, passing_only=True)

        text = self.results()
        self.assertIn("| ends_on_question | script | yes |", text)
        self.assertNotIn("garbled_sentence", text)
        self.assertEqual({row["criterion"] for row in files.read_jsonl(self.out / scoring.VERDICTS_FILE)}, {"ends_on_question"})
        self.assertEqual((report.done, report.total), (2, 2))

    def test_a_pack_without_a_call_of_the_kinds_is_refused(self):
        keep = [call for call in files.read_jsonl(self.pack / "calls.jsonl") if call["id"] != 6]
        files.write_jsonl(self.pack / "calls.jsonl", keep)

        with self.assertRaises(scoring.ScoreRefused):
            self.score([checker_module("q", "too_often_a_question", question_rate, scope="story", kinds=("impersonate",))], kinds="impersonate")

    def test_a_second_pass_of_another_kind_adds_its_verdicts_to_the_same_folder(self):
        module = checker_module("e", "ends_on_question", ends_on_question, kinds=("narration",))
        either_kind = checker_module("e", "ends_on_question", ends_on_question, kinds=("narration", "impersonate"))
        self.score([module], kinds="narration")

        second_kind, _ = self.score([either_kind], kinds="impersonate")

        self.assertEqual((second_kind.done, second_kind.total), (1, 1))
        self.assertEqual(
            {row["case_id"] for row in files.read_jsonl(self.out / scoring.VERDICTS_FILE)},
            {"narration-4", "narration-8", "impersonate-6"},
        )

    def test_a_folder_that_scores_another_pack_is_refused(self):
        module = checker_module("e", "ends_on_question", ends_on_question, kinds=("narration",))
        self.score([module], kinds="narration")
        other_directory = tempfile.TemporaryDirectory(dir=self.directory.name)
        self.addCleanup(other_directory.cleanup)
        other, _ = write_pack(other_directory.name, replies=("I do not know.", "A maid opens the door a hand's width."))

        with self.assertRaises(scoring.ScoreRefused) as caught:
            self.score([module], pack=str(other))

        self.assertIn("changed: files_sha256, folder", str(caught.exception))

    def test_a_pack_that_changed_after_its_first_pass_is_refused(self):
        module = checker_module("e", "ends_on_question", ends_on_question, kinds=("narration",))
        self.score([module], kinds="narration")
        setup_path = self.pack / "setup.json"
        setup = json.loads(setup_path.read_text(encoding="utf-8"))
        setup_path.write_text(json.dumps({**setup, "posture": "third person, past tense"}), encoding="utf-8")

        with self.assertRaises(scoring.ScoreRefused) as caught:
            self.score([module], kinds="narration")

        self.assertIn("changed: files_sha256", str(caught.exception))

    def test_a_folder_that_holds_a_replayed_trial_is_refused_before_a_pack_is_recorded(self):
        self.out.mkdir(parents=True)
        (self.out / replay.TRIAL_FILE).write_text("{}", encoding="utf-8")

        with self.assertRaises(scoring.ScoreRefused) as caught:
            self.score([checker_module("e", "ends_on_question", ends_on_question, kinds=("narration",))])

        self.assertIn(f"{self.out} holds trial.json of a replayed trial", str(caught.exception))
        self.assertFalse((self.out / scoring.PACK_SCORING_FILE).exists())

    def test_passing_only_with_no_checker_left_is_refused_before_the_folder_is_made(self):
        modules = [checker_module("g", "garbled_sentence", ends_on_question, kinds=("narration",), judge="glm-5.3-flash", judge_passed_check=False)]

        with self.assertRaises(loop.LoopError):
            self.score(modules, passing_only=True)

        self.assertFalse(self.out.exists())

    def test_a_failed_call_is_not_scored_and_the_results_say_how_many_were_left_out(self):
        fail_call(self.pack, 6)

        report, _ = self.score([checker_module("e", "ends_on_question", ends_on_question, kinds=("narration", "impersonate"))])

        text = self.results()
        self.assertIn("2 answers of kind", text)
        self.assertIn("1 failed call(s) not scored.", text)
        self.assertNotIn("impersonate-6", {row["case_id"] for row in files.read_jsonl(self.out / scoring.VERDICTS_FILE)})
        self.assertEqual((report.done, report.total), (2, 2))

    def test_the_spent_cost_of_a_folder_that_holds_only_verdicts(self):
        folder = Path(self.directory.name) / "only-verdicts"
        folder.mkdir()
        files.write_jsonl(folder / scoring.VERDICTS_FILE, [{"key": "k", "cost": 0.25}])

        self.assertEqual(loop.spent_in(folder), 0.25)

    def test_the_command_takes_the_pack_its_folder_and_the_checkers_to_keep(self):
        args = loop.parser().parse_args(["score-pack", "/p", "--out", "/o"])
        passing = loop.parser().parse_args(["score-pack", "/p", "--out", "/o", "--passing-only", "--criteria", "ends_on_question"])

        self.assertEqual((args.pack, args.out, args.kinds, args.passing_only), ("/p", "/o", "narration,impersonate", False))
        self.assertEqual((args.workers, args.budget), (replay.DEFAULT_WORKERS, loop.DEFAULT_BUDGET))
        self.assertIs(args.handler, loop.cmd_score_pack)
        self.assertEqual((passing.passing_only, passing.criteria), (True, "ends_on_question"))


if __name__ == "__main__":
    unittest.main()
