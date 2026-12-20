"""Regression tests for `scripts/validate_data.py`.

Run via ``python -m unittest discover scripts/tests`` or via ``build.py``.
"""

from __future__ import annotations

import contextlib
import io
import json
import sys
import tempfile
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT / "scripts"))

import validate_data as vd  # noqa: E402


class ScenarioCharacterTests(unittest.TestCase):
    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self._tmp.cleanup)
        self.chars_dir = Path(self._tmp.name)
        (self.chars_dir / "carla.json").write_text("{}", encoding="utf-8")

    def test_reads_the_key_characters(self) -> None:
        scenario = {"id": "s1", "characters": ["carla"]}
        self.assertEqual(vd.missing_scenario_characters([scenario], self.chars_dir), [])

    def test_an_unknown_character_id_is_reported(self) -> None:
        scenario = {"id": "s1", "characters": ["carla", "nobody"]}
        self.assertEqual(
            vd.missing_scenario_characters([scenario], self.chars_dir),
            [("s1", "nobody", self.chars_dir / "nobody.json")],
        )

    def test_a_scenario_without_characters_names_no_character(self) -> None:
        self.assertEqual(vd.missing_scenario_characters([{"id": "s1"}], self.chars_dir), [])


class ImageLineTests(unittest.TestCase):
    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self._tmp.cleanup)
        self.base_dir = Path(self._tmp.name)
        (self.base_dir / "data" / "images").mkdir(parents=True)
        (self.base_dir / "data" / "images" / "home.png").write_bytes(b"")

    def test_only_a_line_that_holds_one_image_is_an_image_line(self) -> None:
        text = "Intro\n\n![Home](data/images/home.png)\n\nA ![cat](data/images/cat.png) inline."
        self.assertEqual(vd.image_line_paths(text), ["data/images/home.png"])

    def test_an_image_line_whose_file_exists_passes(self) -> None:
        self.assertEqual(
            vd.check_image_lines(self.base_dir, "![Home](data/images/home.png)", "ctx"), 0
        )

    def test_a_local_image_line_whose_file_is_missing_fails(self) -> None:
        text = "![Gone](data/images/gone.png)\n![Up](assets/gone.png)"
        with contextlib.redirect_stdout(io.StringIO()) as output:
            self.assertEqual(vd.check_image_lines(self.base_dir, text, "ctx"), 2)
        self.assertIn("Asset not found: 'data/images/gone.png'", output.getvalue())

    def test_a_remote_image_line_is_not_checked(self) -> None:
        text = "![Remote](https://example.com/a.png)\n![Plain](http://example.com/b.png)"
        self.assertEqual(vd.check_image_lines(self.base_dir, text, "ctx"), 0)


class SchemaTests(unittest.TestCase):
    SCHEMAS = REPO_ROOT / "data" / "schemas"
    SHEET = {"name": "N", "description": "d", "personality": "p", "scenario": "s"}

    def errors(self, schema, instance):
        return list(vd.jsonschema.Draft7Validator(schema).iter_errors(instance))

    def test_the_world_schema_names_the_start_settings_and_refuses_an_unknown_key(self) -> None:
        schema = vd.load_json(self.SCHEMAS / "world.schema.json")
        world = {"id": "w", "name": "W", "description": "d", "global_rules": []}
        start = {
            "narrator_mode": "interactive_fiction",
            "narrative_perspective": "second",
            "narrative_tense": "present",
            "options_always_on": True,
        }
        self.assertEqual(self.errors(schema, {**world, **start}), [])
        self.assertNotEqual(self.errors(schema, {**world, "narrator": "novel"}), [])

    def test_a_persona_file_refuses_the_fields_only_a_character_has(self) -> None:
        character_schema = vd.load_json(self.SCHEMAS / "character.schema.json")
        schema = vd.persona_schema(character_schema)
        self.assertEqual(self.errors(schema, self.SHEET), [])
        character_only = {"id": "x", "relationships": []}
        self.assertEqual(self.errors(character_schema, {**self.SHEET, **character_only}), [])
        for field, value in character_only.items():
            self.assertNotEqual(self.errors(schema, {**self.SHEET, field: value}), [], field)

    def test_a_character_file_refuses_triggers(self) -> None:
        character_schema = vd.load_json(self.SCHEMAS / "character.schema.json")
        self.assertNotEqual(
            self.errors(character_schema, {**self.SHEET, "id": "x", "triggers": []}),
            [],
        )

    def test_minimal_card_schema_accepts_secrets_and_refuses_summary_and_dynamic(self) -> None:
        character_schema = vd.load_json(self.SCHEMAS / "character.schema.json")
        persona = vd.persona_schema(character_schema)
        self.assertEqual(
            self.errors(character_schema, {**self.SHEET, "id": "x", "secrets": "Hidden."}),
            [],
        )
        self.assertEqual(self.errors(persona, {**self.SHEET, "secrets": "Hidden."}), [])
        self.assertNotEqual(
            self.errors(character_schema, {**self.SHEET, "id": "x", "summary": "Old."}),
            [],
        )
        self.assertNotEqual(self.errors(persona, {**self.SHEET, "summary": "Old."}), [])
        self.assertNotEqual(
            self.errors(
                character_schema,
                {
                    **self.SHEET,
                    "id": "x",
                    "relationships": [{"with": "y", "static": "S", "dynamic": "D"}],
                },
            ),
            [],
        )

    def test_the_triggers_schema_accepts_world_triggers_and_requires_key_and_character_id(
        self,
    ) -> None:
        triggers_schema = vd.load_json(self.SCHEMAS / "triggers.schema.json")
        valid = [
            {
                "key": "gabriella_introduction",
                "character_id": "gabriella",
                "requirement": {"operator": "Eq", "threshold": 0},
                "narration": {"name": "Gabriella Introduction", "narration_prompt": "Hi"},
                "repeat": False,
                "room_id": "entrance_hall",
            }
        ]
        self.assertEqual(self.errors(triggers_schema, valid), [])
        without_key = [{k: v for k, v in valid[0].items() if k != "key"}]
        without_char = [{k: v for k, v in valid[0].items() if k != "character_id"}]
        without_req = [{k: v for k, v in valid[0].items() if k != "requirement"}]
        load_only = [
            {
                "key": "enter_valley",
                "repeat": True,
                "region_id": "valley_road",
                "loads": {"characters": ["katryn"], "lore": ["rosa_complex"]},
            }
        ]
        both_places = [{**load_only[0], "room_id": "entrance_hall"}]
        with_null_room = [{**valid[0], "room_id": None}]
        with_empty_room = [{**valid[0], "room_id": ""}]
        self.assertNotEqual(self.errors(triggers_schema, without_key), [])
        self.assertNotEqual(self.errors(triggers_schema, without_char), [])
        self.assertNotEqual(self.errors(triggers_schema, without_req), [])
        self.assertEqual(self.errors(triggers_schema, load_only), [])
        self.assertNotEqual(self.errors(triggers_schema, both_places), [])
        self.assertEqual(self.errors(triggers_schema, with_null_room), [])
        self.assertNotEqual(self.errors(triggers_schema, with_empty_room), [])

        valid_nudge = [
            {
                "key": "laurie_tired",
                "repeat": False,
                "nudge": "Laurie yawns and asks about bed.",
                "every": 3,
                "loads": {"lore": ["sleepy_house"]},
            }
        ]
        self.assertEqual(self.errors(triggers_schema, valid_nudge), [])
        self.assertEqual(
            self.errors(
                triggers_schema,
                [{k: v for k, v in valid_nudge[0].items() if k != "every"}],
            ),
            [],
        )
        both_narration_and_nudge = [
            {
                **valid_nudge[0],
                "narration": {"name": "Both", "narration_prompt": "Hi"},
            }
        ]
        every_zero = [{**valid_nudge[0], "every": 0}]
        every_without_nudge = [
            {k: v for k, v in valid_nudge[0].items() if k != "nudge"}
        ]
        blank_nudge = [{**valid_nudge[0], "nudge": ""}]
        self.assertNotEqual(self.errors(triggers_schema, both_narration_and_nudge), [])
        self.assertNotEqual(self.errors(triggers_schema, every_zero), [])
        self.assertNotEqual(self.errors(triggers_schema, every_without_nudge), [])
        self.assertNotEqual(self.errors(triggers_schema, blank_nudge), [])

    def test_the_lorebook_schema_and_scenario_fired_triggers(self) -> None:
        lorebook_schema = vd.load_json(self.SCHEMAS / "lorebook.schema.json")
        world_schema = vd.load_json(self.SCHEMAS / "world.schema.json")
        map_schema = vd.load_json(self.SCHEMAS / "map.schema.json")
        valid_lb = {
            "character_modes": [
                {"character_id": "katryn", "mode": "keyed"},
                {"character_id": "laurie", "mode": "always_on", "keys": ["Laurie"]},
            ],
            "entries": [
                {
                    "key": "rosa_complex",
                    "name": "R.O.S.A. Complex",
                    "text": "Hidden facility.",
                    "mode": "keyed",
                    "keys": ["R.O.S.A. complex"],
                }
            ],
        }
        self.assertEqual(self.errors(lorebook_schema, valid_lb), [])
        self.assertEqual(self.errors(lorebook_schema, {}), [])
        self.assertNotEqual(
            self.errors(lorebook_schema, {**valid_lb, "extra": 1}), []
        )
        self.assertNotEqual(
            self.errors(
                lorebook_schema,
                {"character_modes": [{"character_id": "katryn", "mode": "invalid"}]},
            ),
            [],
        )

        world = {
            "id": "w",
            "name": "W",
            "description": "d",
            "global_rules": [],
            "scenarios": [
                {
                    "id": "ch3",
                    "name": "Chapter 3",
                    "description": "Later start",
                    "starting_room_id": "monikas",
                    "text": "Morning.",
                    "fired_triggers": ["ch1_intro"],
                }
            ],
        }
        self.assertEqual(self.errors(world_schema, world), [])
        self.assertNotEqual(
            self.errors(
                map_schema,
                {
                    "overworld": {
                        "id": "m",
                        "name": "M",
                        "regions": [
                            {
                                "id": "r1",
                                "name": "R1",
                                "rooms": [
                                    {
                                        "id": "room1",
                                        "name": "Room 1",
                                        "description": "d",
                                        "exits": {},
                                        "region_id": "r1",
                                    }
                                ],
                            }
                        ],
                    }
                },
            ),
            [],
        )


class WorldTriggerTests(unittest.TestCase):
    @staticmethod
    def _trigger(key: str, character_id: str, room_id: str | None = None) -> dict:
        data = {
            "key": key,
            "character_id": character_id,
            "requirement": {"operator": "Eq", "threshold": 0},
            "narration": {"name": "Intro", "narration_prompt": "Hello"},
            "repeat": False,
        }
        if room_id is not None:
            data["room_id"] = room_id
        return data

    def test_valid_triggers_pass_without_warning(self) -> None:
        triggers = [self._trigger("gabriella_intro", "gabriella", "entrance_hall")]
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_world_triggers(
                Path("triggers.json"), triggers, {"gabriella"}, {"entrance_hall"}
            )
        self.assertEqual(errors, 0)
        self.assertEqual(output.getvalue(), "")

    def test_duplicate_keys_within_a_world_fail(self) -> None:
        triggers = [
            self._trigger("intro", "gabriella"),
            self._trigger("intro", "carla"),
        ]
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_world_triggers(
                Path("triggers.json"), triggers, {"gabriella", "carla"}, set()
            )
        self.assertEqual(errors, 1)
        self.assertIn("FAIL:", output.getvalue())
        self.assertIn("intro", output.getvalue())

    def test_missing_character_emits_a_warning_not_an_error(self) -> None:
        triggers = [self._trigger("ghost_intro", "ghost")]
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_world_triggers(
                Path("triggers.json"), triggers, {"gabriella"}, set()
            )
        self.assertEqual(errors, 0)
        self.assertIn("WARN:", output.getvalue())
        self.assertIn("ghost", output.getvalue())

    def test_missing_room_emits_a_warning_not_an_error(self) -> None:
        triggers = [self._trigger("hall_intro", "gabriella", "missing_hall")]
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_world_triggers(
                Path("triggers.json"), triggers, {"gabriella"}, {"entrance_hall"}
            )
        self.assertEqual(errors, 0)
        self.assertIn("WARN:", output.getvalue())
        self.assertIn("missing_hall", output.getvalue())

    def test_nudge_rules_reject_event_conflict_blank_and_bad_every(self) -> None:
        triggers = [
            {
                **self._trigger("both", "gabriella"),
                "nudge": "Laurie yawns.",
            },
            {
                "key": "blank_nudge",
                "repeat": False,
                "nudge": "   ",
            },
            {
                "key": "zero_every",
                "repeat": False,
                "nudge": "Laurie yawns.",
                "every": 0,
            },
            {
                "key": "every_no_nudge",
                "repeat": False,
                "every": 2,
            },
        ]
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_world_triggers(
                Path("triggers.json"), triggers, {"gabriella"}, set()
            )
        self.assertEqual(errors, 4, output.getvalue())
        self.assertIn("cannot have both a narration and a nudge", output.getvalue())
        self.assertIn("blank nudge", output.getvalue())
        self.assertIn("less than 1", output.getvalue())
        self.assertIn("'every' without a nudge", output.getvalue())

    def test_empty_room_id_emits_a_warning_not_an_error(self) -> None:
        triggers = [self._trigger("empty_room", "gabriella", "")]
        with contextlib.redirect_stdout(io.StringIO()) as output:
            check_errors = vd.check_world_triggers(
                Path("triggers.json"), triggers, {"gabriella"}, {"entrance_hall"}
            )
        self.assertEqual(check_errors, 0)
        self.assertIn("WARN:", output.getvalue())

    def test_invalid_trigger_key_fails(self) -> None:
        for bad_key in ["BadKey", "1st_meeting", "has-hyphen", "a" * 65, "trailing\n"]:
            triggers = [self._trigger(bad_key, "gabriella", "entrance_hall")]
            with contextlib.redirect_stdout(io.StringIO()) as output:
                errors = vd.check_world_triggers(
                    Path("triggers.json"), triggers, {"gabriella"}, {"entrance_hall"}
                )
            self.assertEqual(errors, 1, bad_key)
            self.assertIn("FAIL:", output.getvalue())

    def test_blank_or_null_trigger_fields_fail(self) -> None:
        blank_name = self._trigger("t1", "gabriella", "entrance_hall")
        blank_name["narration"]["name"] = "   "
        null_name = self._trigger("t1b", "gabriella", "entrance_hall")
        null_name["narration"]["name"] = None
        blank_dir = self._trigger("t2", "gabriella", "entrance_hall")
        blank_dir["narration"]["narration_prompt"] = "\t\n"
        blank_char = self._trigger("t3", "   ", "entrance_hall")
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_world_triggers(
                Path("triggers.json"),
                [blank_name, null_name, blank_dir, blank_char],
                {"gabriella"},
                {"entrance_hall"},
            )
        self.assertEqual(errors, 4)
        self.assertIn("blank name", output.getvalue())
        self.assertIn("blank direction", output.getvalue())
        self.assertIn("blank character_id", output.getvalue())

    def test_fewer_than_zero_trigger_fails_while_eq_and_gte_zero_pass(self) -> None:
        lt_zero = self._trigger("t_lt", "gabriella", "entrance_hall")
        lt_zero["requirement"] = {"operator": "Lt", "threshold": 0}
        eq_zero = self._trigger("t_eq", "gabriella", "entrance_hall")
        eq_zero["requirement"] = {"operator": "Eq", "threshold": 0}
        gte_zero = self._trigger("t_gte", "gabriella", "entrance_hall")
        gte_zero["requirement"] = {"operator": "Gte", "threshold": 0}
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_world_triggers(
                Path("triggers.json"),
                [lt_zero, eq_zero, gte_zero],
                {"gabriella"},
                {"entrance_hall"},
            )
        self.assertEqual(errors, 1)
        self.assertIn("fewer than 0 times", output.getvalue())

    def test_missing_region_and_always_on_loads_warn_while_unknown_loads_fail(self) -> None:
        triggers = [
            {
                "key": "load_bad",
                "repeat": False,
                "region_id": "missing_region",
                "loads": {"characters": ["laurie", "ghost"], "lore": ["plot", "missing_lore"]},
            }
        ]
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_world_triggers(
                Path("triggers.json"),
                triggers,
                {"laurie"},
                set(),
                valid_region_ids={"valley"},
                char_modes={"laurie": "always_on"},
                lore_modes={"plot": "always_on"},
            )
        out = output.getvalue()
        self.assertEqual(errors, 2)
        self.assertIn("WARN:", out)
        self.assertIn("missing_region", out)
        self.assertIn("always_on Character 'laurie'", out)
        self.assertIn("always_on lore entry 'plot'", out)
        self.assertIn("FAIL:", out)
        self.assertIn("ghost", out)
        self.assertIn("missing_lore", out)


class LorebookAndScenarioValidationTests(unittest.TestCase):
    def test_lorebook_invalid_character_mode_fails(self) -> None:
        lorebook = {
            "character_modes": [
                {"character_id": "missing_char", "mode": "keyed"},
            ],
            "entries": [],
        }
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors, _, _ = vd.check_world_lorebook(
                Path("lorebook.json"), lorebook, {"laurie"}
            )
        self.assertEqual(errors, 1)
        self.assertIn("FAIL:", output.getvalue())
        self.assertIn("missing_char", output.getvalue())

    def test_scenario_fired_triggers_checks_missing_and_repeating(self) -> None:
        triggers_by_key = {
            "one_shot": {"key": "one_shot", "repeat": False},
            "repeating": {"key": "repeating", "repeat": True},
        }
        scenarios = [
            {"id": "s1", "fired_triggers": ["one_shot", "repeating", "missing_t"]}
        ]
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_scenario_fired_triggers(
                Path("world.json"), scenarios, triggers_by_key
            )
        out = output.getvalue()
        self.assertEqual(errors, 1)
        self.assertIn("FAIL:", out)
        self.assertIn("missing_t", out)
        self.assertIn("WARN:", out)
        self.assertIn("repeating", out)

    def test_unreachable_keyed_lore_entry_warns_while_keyed_char_uses_name(self) -> None:
        lorebook = {
            "character_modes": [
                {"character_id": "katryn", "mode": "keyed", "keys": []},
            ],
            "entries": [
                {
                    "key": "unreachable",
                    "name": "Unreachable",
                    "text": "Text",
                    "mode": "keyed",
                    "keys": [],
                },
                {
                    "key": "triggered_lore",
                    "name": "Triggered",
                    "text": "Text",
                    "mode": "keyed",
                    "keys": [],
                },
            ],
        }
        triggers = [{"key": "t1", "repeat": False, "loads": {"lore": ["triggered_lore"]}}]
        with contextlib.redirect_stdout(io.StringIO()) as output:
            vd.check_unreachable_keyed_entries(
                Path("lorebook.json"), lorebook, triggers, char_names={"katryn": "Katryn"}
            )
        out = output.getvalue()
        self.assertIn("unreachable", out)
        self.assertNotIn("triggered_lore", out)
        self.assertNotIn("katryn", out)


class ObjectiveValidationTests(unittest.TestCase):
    SCHEMAS = REPO_ROOT / "data" / "schemas"

    @staticmethod
    def _objectives(*extra: dict) -> list[dict]:
        return [
            {
                "key": "arrive",
                "direction": "Pressure.",
                "done_when": "The Persona arrived.",
                "needs": [],
                "material": [],
            },
            {
                "key": "leave",
                "direction": "More pressure.",
                "done_by": "door_closes",
                "needs": ["arrive"],
            },
            *extra,
        ]

    def check(self, objectives, triggers_by_key=None, lore_modes=None) -> tuple[int, str]:
        triggers = {"door_closes": {"key": "door_closes", "objective": "leave"}, **(triggers_by_key or {})}
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_world_objectives(
                Path("objectives.json"), objectives, triggers, lore_modes=lore_modes
            )
        return errors, output.getvalue()

    def test_a_valid_list_passes_and_the_last_may_have_no_way_to_be_done(self) -> None:
        errors, out = self.check(self._objectives({"key": "end", "direction": "The end."}))
        self.assertEqual((errors, out), (0, ""))

    def test_a_bad_duplicate_or_blank_key_or_direction_fails(self) -> None:
        last = {"key": "Bad Key", "direction": " "}
        errors, out = self.check(self._objectives(last))
        self.assertEqual(errors, 2)
        self.assertIn("invalid key", out)
        self.assertIn("blank direction", out)
        errors, out = self.check(self._objectives({"key": "arrive", "direction": "x"}))
        self.assertEqual(errors, 1)
        self.assertIn("reuses a key", out)

    def test_both_or_neither_way_to_be_done_fails_before_the_last(self) -> None:
        both = {"key": "a", "direction": "x", "done_when": "y", "done_by": "door_closes"}
        neither = {"key": "b", "direction": "x"}
        errors, out = self.check(
            [both, neither, {"key": "c", "direction": "x"}],
            {"door_closes": {"key": "door_closes", "objective": "a"}},
        )
        self.assertEqual(errors, 2)
        self.assertIn("both done_when and done_by", out)
        self.assertIn("neither done_when nor done_by", out)

    def test_done_by_must_name_a_trigger_of_that_objective(self) -> None:
        objectives = self._objectives({"key": "end", "direction": "x"})
        errors, out = self.check(objectives, {"door_closes": {"key": "door_closes", "objective": "end"}})
        self.assertEqual(errors, 1)
        self.assertIn("belongs to Objective 'end'", out)
        errors, out = self.check(objectives, {"door_closes": {"key": "door_closes", "objective": "leave"}})
        self.assertEqual((errors, out), (0, ""))
        errors, out = self.check(objectives, {"door_closes": {"key": "door_closes"}})
        self.assertEqual(errors, 1)
        self.assertIn("names no Objective", out)
        errors, out = self.check([{"key": "a", "direction": "x", "done_by": "nothing"}])
        self.assertEqual(errors, 1)
        self.assertIn("unknown Trigger 'nothing'", out)

    def test_needs_unknown_key_and_cycles_fail(self) -> None:
        missing = [{"key": "a", "direction": "x", "needs": ["ghost"]}]
        errors, out = self.check(missing)
        self.assertEqual(errors, 1)
        self.assertIn("needs unknown Objective 'ghost'", out)

        self_loop = [{"key": "a", "direction": "x", "needs": ["a"]}]
        errors, out = self.check(self_loop)
        self.assertEqual(errors, 1)
        self.assertIn("cycle", out)

        two_step = [
            {"key": "a", "direction": "x", "done_when": "a", "needs": ["b"]},
            {"key": "b", "direction": "y", "done_when": "b", "needs": ["a"]},
        ]
        errors, out = self.check(two_step)
        self.assertEqual(errors, 1)
        self.assertIn("a -> b -> a", out)

    def test_material_checks_lore_keys_and_warns_on_always_on(self) -> None:
        objectives = [
            {
                "key": "a",
                "direction": "x",
                "material": ["missing_lore", "always_lore", "keyed_lore"],
            }
        ]
        lore_modes = {"always_lore": "always_on", "keyed_lore": "keyed"}
        errors, out = self.check(objectives, lore_modes=lore_modes)
        self.assertEqual(errors, 1)
        self.assertIn("unknown lore entry 'missing_lore'", out)
        self.assertIn("WARN:", out)
        self.assertIn("always_lore", out)

    def check_references(self, objectives, triggers, scenarios) -> tuple[int, str]:
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_objective_references(Path("world.json"), objectives, triggers, scenarios)
        return errors, output.getvalue()

    def test_a_trigger_or_scenario_objective_that_the_world_lacks_fails(self) -> None:
        objectives = [{"key": "arrive"}]
        triggers = [{"key": "t", "objective": "gone"}, {"key": "u", "objective": "arrive"}]
        scenarios = [{"id": "s1", "objectives": ["gone", "arrive"]}, {"id": "s2", "objectives": ["arrive"]}]
        errors, out = self.check_references(objectives, triggers, scenarios)
        self.assertEqual(errors, 2)
        self.assertIn("Trigger 't' names Objective 'gone'", out)
        self.assertIn("Scenario s1", out)
        errors, out = self.check_references([], triggers[:1], scenarios[:1])
        self.assertEqual(errors, 3)
        self.assertIn("the World has no Objectives", out)

    def test_after_needs_an_objective_and_a_repeating_one_warns(self) -> None:
        objectives = [{"key": "arrive"}]
        errors, out = self.check_references(objectives, [{"key": "t", "after": 2}], [])
        self.assertEqual(errors, 1)
        self.assertIn("'after' without an Objective", out)
        repeating = {"key": "t", "objective": "arrive", "after": 2, "repeat": True}
        errors, out = self.check_references(objectives, [repeating], [])
        self.assertEqual(errors, 0)
        self.assertIn("WARN:", out)

    def test_material_marks_keyed_lore_entry_as_reachable(self) -> None:
        lorebook = {
            "entries": [
                {"key": "mat", "name": "Mat", "text": "Text", "mode": "keyed", "keys": []}
            ]
        }
        with contextlib.redirect_stdout(io.StringIO()) as output:
            vd.check_unreachable_keyed_entries(
                Path("lorebook.json"),
                lorebook,
                [],
                objectives=[{"key": "a", "material": ["mat"]}],
            )
        self.assertEqual(output.getvalue(), "")

    def test_the_schemas_accept_the_new_fields_and_refuse_a_wrong_shape(self) -> None:
        objectives = vd.load_json(self.SCHEMAS / "objectives.schema.json")
        world = vd.load_json(self.SCHEMAS / "world.schema.json")
        validator = vd.jsonschema.Draft7Validator
        self.assertEqual(list(validator(objectives).iter_errors(self._objectives())), [])
        extra = [{"key": "a", "direction": "x", "hint": "y"}]
        self.assertNotEqual(list(validator(objectives).iter_errors(extra)), [])
        bad_needs = [{"key": "a", "direction": "x", "needs": "arrive"}]
        self.assertNotEqual(list(validator(objectives).iter_errors(bad_needs)), [])
        triggers = vd.load_json(self.SCHEMAS / "triggers.schema.json")
        timed = [{"key": "t", "repeat": False, "objective": "arrive", "after": 3}]
        self.assertEqual(list(validator(triggers).iter_errors(timed)), [])
        self.assertNotEqual(
            list(validator(triggers).iter_errors([{**timed[0], "after": -1}])), []
        )
        world_doc = {
            "id": "w",
            "name": "W",
            "description": "d",
            "global_rules": [],
            "scenarios": [
                {
                    "id": "s",
                    "name": "S",
                    "description": "d",
                    "starting_room_id": "r",
                    "text": "t",
                    "objectives": ["arrive"],
                }
            ],
        }
        self.assertEqual(list(validator(world).iter_errors(world_doc)), [])
        old_world = {**world_doc, "scenarios": [{**world_doc["scenarios"][0], "objective": "arrive"}]}
        self.assertNotEqual(list(validator(world).iter_errors(old_world)), [])


class PersonaFolderTests(unittest.TestCase):
    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self._tmp.cleanup)
        self.seed_dir = Path(self._tmp.name)
        (self.seed_dir / "personas" / "known_world").mkdir(parents=True)
        (self.seed_dir / "personas" / "free.json").write_text("{}", encoding="utf-8")
        (self.seed_dir / "personas" / "known_world" / "native.json").write_text(
            "{}", encoding="utf-8"
        )

    def test_persona_files_includes_free_and_world_personas(self) -> None:
        found = [path.relative_to(self.seed_dir).as_posix() for path in vd.persona_files(self.seed_dir)]
        self.assertEqual(found, ["personas/free.json", "personas/known_world/native.json"])

    def test_known_world_persona_folder_passes(self) -> None:
        self.assertEqual(vd.check_persona_folders(self.seed_dir, {"known_world"}), 0)

    def test_unknown_world_persona_folder_fails(self) -> None:
        (self.seed_dir / "personas" / "no_such_world").mkdir()
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_persona_folders(self.seed_dir, {"known_world"})
        self.assertEqual(errors, 1)
        self.assertIn("no_such_world", output.getvalue())

    def test_nested_folder_inside_world_persona_folder_fails(self) -> None:
        (self.seed_dir / "personas" / "known_world" / "nested").mkdir()
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_persona_folders(self.seed_dir, {"known_world"})
        self.assertEqual(errors, 1)
        self.assertIn("Nested folder", output.getvalue())


class CharacterRuleTests(unittest.TestCase):
    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self._tmp.cleanup)
        self.chars_dir = Path(self._tmp.name)

    def _write_char(
        self,
        filename: str,
        char_id: str,
        name: str,
        relationships: list[dict] | None = None,
    ) -> None:
        payload = {
            "id": char_id,
            "name": name,
            "description": "Desc",
            "personality": "Calm",
            "scenario": "Waiting",
            "relationships": relationships or [],
        }
        (self.chars_dir / filename).write_text(json.dumps(payload), encoding="utf-8")

    def test_valid_characters_including_missing_target_relationship_pass(self) -> None:
        self._write_char(
            "gabriella.json",
            "gabriella",
            "Gabriella",
            [{"with": "ghost_char", "static": "Still remembers him."}],
        )
        self._write_char("marcus.json", "marcus", "Marcus")
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_world_characters(self.chars_dir)
        self.assertEqual(errors, 0, output.getvalue())

    def test_duplicate_character_name_ignoring_case_and_spaces_fails(self) -> None:
        self._write_char("a.json", "alpha", "  Gabriella ")
        self._write_char("b.json", "beta", "gabriella")
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_world_characters(self.chars_dir)
        self.assertEqual(errors, 1)
        self.assertIn("Duplicate Character name", output.getvalue())

    def test_blank_character_name_fails(self) -> None:
        self._write_char("a.json", "alpha", "   \t ")
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_world_characters(self.chars_dir)
        self.assertEqual(errors, 1)
        self.assertIn("cannot be blank", output.getvalue())

    def test_invalid_character_key_fails(self) -> None:
        for bad_key in ("Gabriella", "bad-key", "9lives", "_lead", "a" * 65):
            with self.subTest(bad_key=bad_key):
                for file in self.chars_dir.glob("*.json"):
                    file.unlink()
                self._write_char("bad.json", bad_key, "Valid Name")
                with contextlib.redirect_stdout(io.StringIO()) as output:
                    errors = vd.check_world_characters(self.chars_dir)
                self.assertEqual(errors, 1, output.getvalue())
                self.assertIn("Invalid Character key", output.getvalue())

    def test_self_duplicate_and_blank_static_relationships_fail(self) -> None:
        self._write_char(
            "gabriella.json",
            "gabriella",
            "Gabriella",
            [
                {"with": "gabriella", "static": "Knows herself"},
                {"with": "marcus", "static": "Cousin"},
                {"with": "marcus", "static": "Duplicate"},
                {"with": "carla", "static": "   "},
            ],
        )
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_world_characters(self.chars_dir)
        self.assertEqual(errors, 3, output.getvalue())


class PersonaRuleTests(unittest.TestCase):
    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self._tmp.cleanup)
        self.seed_dir = Path(self._tmp.name)
        (self.seed_dir / "personas" / "world_a").mkdir(parents=True)
        (self.seed_dir / "personas" / "world_b").mkdir(parents=True)

    def _write_persona(self, rel_path: str, name: str) -> None:
        payload = {
            "name": name,
            "description": "Desc",
            "personality": "Calm",
            "scenario": "Waiting",
        }
        (self.seed_dir / "personas" / rel_path).write_text(
            json.dumps(payload), encoding="utf-8"
        )

    def test_valid_personas_may_share_name_across_free_and_worlds(self) -> None:
        self._write_persona("julian_free.json", "Julian")
        self._write_persona("world_a/julian_a.json", "Julian")
        self._write_persona("world_b/julian_b.json", "Julian")
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_seed_personas(self.seed_dir)
        self.assertEqual(errors, 0, output.getvalue())

    def test_duplicate_persona_key_across_free_and_world_fails(self) -> None:
        self._write_persona("julian.json", "Free Julian")
        self._write_persona("world_a/julian.json", "World Julian")
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_seed_personas(self.seed_dir)
        self.assertEqual(errors, 1, output.getvalue())
        self.assertIn("Duplicate Persona key 'julian'", output.getvalue())

    def test_duplicate_persona_name_in_same_place_fails(self) -> None:
        self._write_persona("a.json", "  Wanderer ")
        self._write_persona("b.json", "wanderer")
        self._write_persona("world_a/c.json", "Julian")
        self._write_persona("world_a/d.json", "JULIAN")
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_seed_personas(self.seed_dir)
        self.assertEqual(errors, 2, output.getvalue())
        self.assertIn("Duplicate Persona name", output.getvalue())

    def test_blank_name_and_invalid_key_fail(self) -> None:
        self._write_persona("Bad-Key.json", "   \t ")
        with contextlib.redirect_stdout(io.StringIO()) as output:
            errors = vd.check_seed_personas(self.seed_dir)
        self.assertEqual(errors, 2, output.getvalue())
        self.assertIn("Invalid Persona key 'Bad-Key'", output.getvalue())
        self.assertIn("Persona name cannot be blank", output.getvalue())


if __name__ == "__main__":
    unittest.main()
