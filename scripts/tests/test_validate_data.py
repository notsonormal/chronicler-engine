"""Regression tests for `scripts/validate_data.py`.

Run via ``python -m unittest discover scripts/tests`` or via ``build.py``.
"""

from __future__ import annotations

import contextlib
import io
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

    def test_empty_room_id_emits_a_warning_not_an_error(self) -> None:
        triggers = [self._trigger("empty_room", "gabriella", "")]
        with contextlib.redirect_stdout(io.StringIO()) as output:
            check_errors = vd.check_world_triggers(
                Path("triggers.json"), triggers, {"gabriella"}, {"entrance_hall"}
            )
        self.assertEqual(check_errors, 0)
        self.assertIn("WARN:", output.getvalue())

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


if __name__ == "__main__":
    unittest.main()
