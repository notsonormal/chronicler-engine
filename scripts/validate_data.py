"""Validate JSON data files against schemas and check cross-file references."""

import json
import re
import sys
from pathlib import Path

import jsonschema
from jsonschema import ValidationError

SEED_DIRS = ("data", "tests/data")

# Must match the slot fields of Rust `AppSettings`.
CONNECTION_SLOTS = (
    "narration_connection_id",
    "quantifier_connection_id",
    "impersonate_connection_id",
    "options_connection_id",
)


def load_json(path):
    with open(path, encoding="utf-8") as f:
        return json.load(f)


def validate_group(files, schema, label):
    errors = 0
    for file_path in files:
        try:
            data = load_json(file_path)
            jsonschema.validate(instance=data, schema=schema)
            print(f"PASS: {file_path}")
        except ValidationError as e:
            print(f"FAIL: {file_path}\n{e.message}")
            errors += 1
    return errors


def persona_schema(char_schema):
    """Persona files use the filename as their key rather than an `id` field."""
    schema = json.loads(json.dumps(char_schema))
    schema["title"] = "Persona Card"
    schema["description"] = "Configuration for a Persona: the protagonist that the player plays."
    for field in ("id", "relationships"):
        del schema["properties"][field]
    schema["required"] = [field for field in schema["required"] if field != "id"]
    return schema


VALID_CARD_KEY = re.compile(r"\A[a-z][a-z0-9_]{0,63}\Z")


def check_character_relationships(char_file, char_id, relationships):
    errors = 0
    seen_targets = set()
    for idx, rel in enumerate(relationships):
        rel_with = (rel.get("with") or "").strip()
        rel_static = (rel.get("static") or "").strip()
        if not rel_with and not rel_static:
            continue
        if not rel_with:
            print(f"FAIL: {char_file}\n  Relationship[{idx}] is missing target 'with'")
            errors += 1
            continue
        if not rel_static:
            print(
                f"FAIL: {char_file}\n"
                f"  Relationship[{idx}] with '{rel_with}' has blank 'static' text"
            )
            errors += 1
        if char_id and rel_with == char_id:
            print(
                f"FAIL: {char_file}\n"
                f"  Relationship[{idx}] references the Character itself ('{char_id}')"
            )
            errors += 1
        if rel_with in seen_targets:
            print(
                f"FAIL: {char_file}\n"
                f"  Relationship[{idx}] duplicates target '{rel_with}'"
            )
            errors += 1
        else:
            seen_targets.add(rel_with)
    return errors


def check_card_key_and_name(
    card_file, card_key, raw_name, seen_keys, seen_names, kind_label, key_place, name_place
):
    errors = 0
    if not isinstance(card_key, str) or not VALID_CARD_KEY.match(card_key):
        print(f"FAIL: {card_file}\n  Invalid {kind_label} key '{card_key}'")
        errors += 1
    elif card_key in seen_keys:
        print(f"FAIL: {card_file}\n  Duplicate {kind_label} key '{card_key}' in {key_place}")
        errors += 1
    else:
        seen_keys.add(card_key)

    trimmed_name = raw_name.strip() if isinstance(raw_name, str) else ""
    if not trimmed_name:
        print(f"FAIL: {card_file}\n  {kind_label} name cannot be blank")
        errors += 1
    else:
        folded = trimmed_name.casefold()
        if folded in seen_names:
            print(
                f"FAIL: {card_file}\n"
                f"  Duplicate {kind_label} name '{trimmed_name}' in {name_place}"
            )
            errors += 1
        else:
            seen_names.add(folded)
    return errors


def check_world_characters(chars_dir):
    errors = 0
    seen_keys = set()
    seen_names = set()
    for char_file in sorted(chars_dir.glob("*.json")):
        char_data = load_json(char_file)
        char_id = char_data.get("id", "")
        errors += check_card_key_and_name(
            char_file,
            char_id,
            char_data.get("name", ""),
            seen_keys,
            seen_names,
            "Character",
            chars_dir,
            chars_dir,
        )
        errors += check_character_relationships(
            char_file, char_id, char_data.get("relationships") or []
        )
    return errors


def check_seed_personas(seed_dir):
    personas_dir = seed_dir / "personas"
    if not personas_dir.is_dir():
        return 0
    errors = 0
    seen_keys = set()
    free_names = set()
    for persona_file in sorted(personas_dir.glob("*.json")):
        persona_data = load_json(persona_file)
        errors += check_card_key_and_name(
            persona_file,
            persona_file.stem,
            persona_data.get("name", ""),
            seen_keys,
            free_names,
            "Persona",
            personas_dir,
            f"free Personas ({personas_dir})",
        )
    for entry in sorted(personas_dir.iterdir()):
        if not entry.is_dir():
            continue
        world_names = set()
        for persona_file in sorted(entry.glob("*.json")):
            persona_data = load_json(persona_file)
            errors += check_card_key_and_name(
                persona_file,
                persona_file.stem,
                persona_data.get("name", ""),
                seen_keys,
                world_names,
                "Persona",
                personas_dir,
                entry,
            )
    return errors


def check_world_triggers(triggers_file, triggers, valid_char_ids, valid_room_ids):
    errors = 0
    seen_keys = set()
    for idx, trigger in enumerate(triggers):
        key = trigger.get("key")
        if not isinstance(key, str) or not VALID_CARD_KEY.match(key):
            print(
                f"FAIL: {triggers_file}\n"
                f"  Trigger[{idx}] has invalid key '{key}' "
                "(must start with a-z, hold only a-z, 0-9, '_', at most 64 chars)"
            )
            errors += 1
        if key in seen_keys:
            print(f"FAIL: {triggers_file}\n  Trigger[{idx}] reuses key '{key}' within world")
            errors += 1
        elif key is not None:
            seen_keys.add(key)

        narration = trigger.get("narration") or {}
        if not str(narration.get("name") or "").strip():
            print(f"FAIL: {triggers_file}\n  Trigger[{idx}] ('{key}') has a blank name")
            errors += 1
        if not str(narration.get("narration_prompt") or "").strip():
            print(f"FAIL: {triggers_file}\n  Trigger[{idx}] ('{key}') has a blank direction")
            errors += 1

        requirement = trigger.get("requirement") or {}
        if requirement.get("operator") == "Lt" and requirement.get("threshold") == 0:
            print(
                f"FAIL: {triggers_file}\n"
                f"  Trigger[{idx}] ('{key}') uses 'fewer than 0 times', which can never be true"
            )
            errors += 1

        character_id = trigger.get("character_id")
        char_text = str(character_id or "")
        if not char_text.strip():
            print(f"FAIL: {triggers_file}\n  Trigger[{idx}] ('{key}') has a blank character_id")
            errors += 1
        elif char_text not in valid_char_ids:
            print(
                f"WARN: {triggers_file}\n"
                f"  Trigger[{idx}] ('{key}') references missing Character '{character_id}'"
            )

        room_id = trigger.get("room_id")
        if room_id is not None and room_id not in valid_room_ids:
            print(
                f"WARN: {triggers_file}\n"
                f"  Trigger[{idx}] ('{key}') references missing Room '{room_id}'"
            )
    return errors


def missing_scenario_characters(scenarios, chars_dir):
    missing = []
    for scenario in scenarios:
        for character_id in scenario.get("characters", []):
            character_file = chars_dir / f"{character_id}.json"
            if not character_file.exists():
                missing.append((scenario.get("id"), character_id, character_file))
    return missing


# Must match the image-line form the World schema documents.
IMAGE_LINE = re.compile(r"^\s*!\[([^\]]*)\]\(([^\s()]+)\)\s*$")
REMOTE_ADDRESS_PREFIXES = ("http://", "https://")


def image_line_paths(text):
    return [match.group(2) for match in map(IMAGE_LINE.match, text.splitlines()) if match]


def check_image_lines(base_dir, text, context):
    errors = 0
    for path in image_line_paths(text or ""):
        if not path.startswith(REMOTE_ADDRESS_PREFIXES):
            errors += check_asset(base_dir, path, context)
    return errors


def check_asset(base_dir, asset_path, context):
    if asset_path:
        full_path = base_dir / asset_path
        if not full_path.exists():
            print(f"FAIL: {context}\n  Asset not found: '{asset_path}'")
            return 1
    return 0


def persona_files(seed_dir):
    personas_dir = seed_dir / "personas"
    if not personas_dir.is_dir():
        return []
    return sorted(personas_dir.glob("**/*.json"))


def known_world_ids(seed_dirs):
    world_ids = set()
    for seed_dir in seed_dirs:
        for world_file in seed_dir.glob("worlds/*/world.json"):
            world_id = load_json(world_file).get("id")
            if world_id:
                world_ids.add(world_id)
    return world_ids


def check_persona_folders(seed_dir, valid_world_ids):
    personas_dir = seed_dir / "personas"
    if not personas_dir.is_dir():
        return 0
    errors = 0
    for entry in sorted(personas_dir.iterdir()):
        if not entry.is_dir():
            continue
        if entry.name not in valid_world_ids:
            print(f"FAIL: {entry}\n  Persona folder '{entry.name}' does not match any World")
            errors += 1
            continue
        for nested in sorted(entry.iterdir()):
            if nested.is_dir():
                print(f"FAIL: {nested}\n  Nested folder inside World Persona directory '{entry}'")
                errors += 1
    return errors


def validate_all():
    base_dir = Path(__file__).parent.parent
    data_dir = base_dir / "data"
    schemas_dir = data_dir / "schemas"

    if not schemas_dir.exists():
        print("Schemas directory not found.")
        sys.exit(1)

    world_schema = load_json(schemas_dir / "world.schema.json")
    map_schema = load_json(schemas_dir / "map.schema.json")
    char_schema = load_json(schemas_dir / "character.schema.json")
    triggers_schema = load_json(schemas_dir / "triggers.schema.json")
    settings_schema = load_json(schemas_dir / "settings.schema.json")

    errors = 0

    settings_file = data_dir / "settings.json"
    if settings_file.exists():
        errors += validate_group([settings_file], settings_schema, "settings")
    else:
        print(f"WARN: {settings_file} not found, skipping settings validation")

    seed_dirs = [base_dir / name for name in SEED_DIRS]
    for seed_dir in seed_dirs:
        errors += validate_group(seed_dir.glob("worlds/*/world.json"), world_schema, "worlds")
        errors += validate_group(seed_dir.glob("worlds/*/map.json"), map_schema, "maps")
        errors += validate_group(seed_dir.glob("worlds/*/triggers.json"), triggers_schema, "triggers")
        errors += validate_group(
            persona_files(seed_dir), persona_schema(char_schema), "personas"
        )
        errors += validate_group(seed_dir.glob("characters/**/*.json"), char_schema, "characters")

    if errors > 0:
        print(f"Data validation failed with {errors} errors.")
        sys.exit(1)

    valid_world_ids = known_world_ids(seed_dirs)
    for seed_dir in seed_dirs:
        errors += check_persona_folders(seed_dir, valid_world_ids)
        errors += check_seed_personas(seed_dir)

    if settings_file.exists():
        settings_data = load_json(settings_file)
        valid_connection_ids = {c["id"] for c in settings_data.get("connections", [])}
        for slot in CONNECTION_SLOTS:
            connection_id = settings_data.get(slot)
            if connection_id and connection_id not in valid_connection_ids:
                print(
                    f"FAIL: {settings_file}\n"
                    f"  {slot} '{connection_id}' not found in connections"
                )
                errors += 1
    print("Running relational validation...")
    for seed_dir in seed_dirs:
        for world_file in seed_dir.glob("worlds/*/world.json"):
            world_data = load_json(world_file)
            world_dir = world_file.parent
            world_id = world_data.get("id")

            map_file_name = world_data.get("map_file", "map.json")
            map_file = world_dir / map_file_name
            valid_room_ids = set()

            if map_file.exists():
                map_data = load_json(map_file)
                for region in map_data.get("overworld", {}).get("regions", []):
                    for room in region.get("rooms", []):
                        valid_room_ids.add(room.get("id"))
            else:
                print(f"FAIL: Map file missing for world {world_id}: {map_file}")
                errors += 1
                continue

            scenarios = world_data.get("scenarios", [])
            default_id = world_data.get("default_scenario_id")
            starting_room_id = (
                next((s["starting_room_id"] for s in scenarios if s["id"] == default_id), None)
                or (scenarios[0]["starting_room_id"] if scenarios else None)
                or "start"
            )
            if starting_room_id not in valid_room_ids:
                print(f"FAIL: {world_file}\n  starting_room_id '{starting_room_id}' not found in map")
                errors += 1

            errors += check_asset(base_dir, world_data.get("default_room_image"), f"{world_file}")
            errors += check_image_lines(
                base_dir, world_data.get("description"), f"{world_file} description"
            )
            for scenario in scenarios:
                errors += check_image_lines(
                    base_dir, scenario.get("text"), f"{world_file} Scenario {scenario.get('id')} text"
                )

            chars_dir_name = world_data.get("characters_dir", world_id)
            chars_dir = seed_dir / "characters" / chars_dir_name

            if map_file.exists():
                for region in map_data.get("overworld", {}).get("regions", []):
                    for room in region.get("rooms", []):
                        errors += check_asset(
                            base_dir,
                            room.get("image_path"),
                            f"Map {map_file.name} Room {room.get('id')}"
                        )

            for scenario_id, character_id, character_file in missing_scenario_characters(
                scenarios, chars_dir
            ):
                print(
                    f"FAIL: {world_file} Scenario {scenario_id}\n"
                    f"  References missing Character '{character_id}' ({character_file})"
                )
                errors += 1

            valid_char_ids = set()
            if chars_dir.exists():
                errors += check_world_characters(chars_dir)
                for char_file in chars_dir.glob("*.json"):
                    char_data = load_json(char_file)
                    if char_data.get("id"):
                        valid_char_ids.add(char_data["id"])
                    errors += check_asset(base_dir, char_data.get("profile_image"), f"{char_file}")
                    errors += check_asset(base_dir, char_data.get("headshot_image"), f"{char_file}")

            triggers_file = world_dir / "triggers.json"
            if triggers_file.exists():
                errors += check_world_triggers(
                    triggers_file,
                    load_json(triggers_file),
                    valid_char_ids,
                    valid_room_ids,
                )

        for char_file in persona_files(seed_dir):
            char_data = load_json(char_file)
            errors += check_asset(base_dir, char_data.get("profile_image"), f"{char_file}")
            errors += check_asset(base_dir, char_data.get("headshot_image"), f"{char_file}")

    if errors > 0:
        print(f"Relational validation failed with {errors} errors.")
        sys.exit(1)
    else:
        print("All data files validated successfully.")


if __name__ == "__main__":
    validate_all()
