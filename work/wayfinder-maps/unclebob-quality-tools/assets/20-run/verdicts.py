#!/usr/bin/env python3
"""Ticket 20, phase 2: a keep or delete verdict for every test outside the smallest set.

Usage: verdicts.py   (reads cover.json and pairs.json beside this script, writes verdicts.tsv)

The delete verdicts are the list DELETES below. Each one comes from reading the test's body
beside the test that re-checks it: the near-copy pairs that pairs.py found (a same-file dominator
with an equal caught set and a body similarity of 0.7 or more, or any similarity of 0.9 or more),
and every zero-catch test. The keep verdicts come from the rules in keep_reason(), in order.
A test that is not named in DELETES is a keep.

verdicts.tsv columns: test id, class, verdict, group, reason, time in seconds.
verdict_tables.md: the delete table (one row per test) and the keep lists (by group, then by
test file), pasted into ../20-redundant-tests.md.
"""
from __future__ import annotations

import json
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent

SAME_STORE = "the {twin} twin is the same body on the same SQLite :memory: store"
SERDE_FORM = "re-tests serde's derive on a one-field form struct; the HTTP tests post the real form"

# (test name, file when the name is not unique, reason)
DELETES: list[tuple[str, str | None, str]] = [
    # LLM providers and transport
    ("test_mock_backend_name", None, "test_mock_backend_reports_the_model_it_was_given asserts the same name() == \"Mock\""),
    ("test_mock_complete_very_long_input", None, "test_mock_complete_multiline pins the same echo of the user prompt; the mock ignores length"),
    ("test_empty_json_object_is_a_parse_error", None, "test_missing_choices_is_a_parse_error also sends a JSON object without choices, and asserts more"),
    ("test_whitespace_only_input_is_a_parse_error", None, "its own comment says it takes the malformed-JSON path that test_malformed_json_is_a_parse_error pins"),
    ("test_missing_message_is_a_parse_error", None, "test_null_message_is_a_parse_error pins the same absent-message branch (serde reads null and missing alike for an Option)"),
    # storage unit tests
    ("test_config_error_variant", None, "test-support override plumbing; test_internal_error_variant pins the same path with the other variant"),
    ("test_db_message_swipes_table_exists", None, "every swipe round trip in the storage tests fails without the table"),
    ("test_db_llm_messages_table_exists", None, "every llm_messages round trip (test_save_llm_message_sqlite and others) fails without the table"),
    ("test_db_prompt_presets_table_exists", None, "every preset round trip in presets_tests.rs fails without the table"),
    ("test_update_game_display_name_persists", None, "test_update_game_display_name_persists_sqlite is the same body on the same SQLite :memory: store (plus a seeded Game row)"),
    ("test_llm_message_agent_name", None, "test_sqlite_save_and_list (tests/storage) round-trips every field of the record, this one included"),
    ("test_llm_message_backend_name", None, "test_sqlite_save_and_list (tests/storage) round-trips every field of the record, this one included"),
    ("test_llm_message_model_name", None, "test_sqlite_save_and_list (tests/storage) round-trips every field of the record, this one included"),
    ("test_llm_message_system_prompt", None, "test_sqlite_save_and_list (tests/storage) round-trips every field of the record, this one included"),
    ("test_llm_message_user_prompt", None, "test_sqlite_save_and_list (tests/storage) round-trips every field of the record, this one included"),
    ("test_llm_message_error_message_some", None, "test_sqlite_error_message_preserved (tests/storage) pins the same Some(error) round trip"),
    ("test_llm_message_raw_json_blobs", None, "SQLite TEXT has no length limit to guard; test_sqlite_save_and_list round-trips both JSON fields exactly"),
    ("test_llm_message_cap_prunes", None, "test_sqlite_global_cap_prunes_oldest (tests/storage) is the same 55-record body and also asserts the newest record"),
    ("test_llm_message_cap_prunes_oldest", None, "test_sqlite_global_cap_prunes_oldest (tests/storage, the home of storage CRUD tests) is the same body with the same assertions"),
    ("test_list_latest_llm_messages_limit_applied", None, "test_sqlite_list_latest_limit (tests/storage) applies the same limit and also asserts which records come back"),
    ("test_save_llm_message", None, "test_save_llm_message_sqlite is the same body on the same SQLite :memory: store"),
    ("test_list_personas_seeded", None, "test_seed_persona_idempotent seeds and lists the same way and asserts the same list"),
    ("test_save_settings_updates_existing", None, SAME_STORE.format(twin="_sqlite")),
    ("test_save_then_get_settings_preserves_agents", None, SAME_STORE.format(twin="_sqlite")),
    ("test_save_then_get_settings_preserves_connection_fields", None, SAME_STORE.format(twin="_sqlite")),
    ("test_save_then_get_settings_preserves_text_check", None, SAME_STORE.format(twin="_sqlite")),
    ("test_save_then_get_settings_roundtrip", None, SAME_STORE.format(twin="_sqlite")),
    ("test_seed_settings_does_not_overwrite_an_existing_row", None, SAME_STORE.format(twin="_sqlite")),
    ("test_seed_settings_idempotent", None, SAME_STORE.format(twin="_sqlite")),
    ("test_update_settings_applies_the_closure_and_persists", None, SAME_STORE.format(twin="_sqlite")),
    ("test_update_settings_error_aborts_the_write", None, SAME_STORE.format(twin="_sqlite")),
    # HTTP handler unit tests
    ("test_action_check_handler_check_result_none", None, "asserts only status 200; the other check-handler tests make the same call and assert more"),
    ("test_action_handler_started", None, "asserts only status 200; the dispatch tests call the same handler and also check the empty answer"),
    ("test_action_handler_guide_command_dispatches", None, "same handler call and assertion as test_action_handler_impersonate_command_dispatches; action_tests.rs pins the command parse"),
    ("test_action_handler_narrator_command_dispatches", None, "same handler call and assertion as test_action_handler_impersonate_command_dispatches; action_tests.rs pins the command parse"),
    ("test_action_form_deserialization", None, SERDE_FORM),
    ("test_action_form_deserialize_unicode", None, SERDE_FORM),
    ("test_action_form_with_whitespace_command", None, SERDE_FORM),
    ("test_action_form_empty_command", None, SERDE_FORM),
    ("test_action_form_with_special_characters", None, SERDE_FORM),
    ("test_action_form_roundtrip", None, "JSON round trip of a form struct that only ever arrives URL-encoded; re-tests serde's derive"),
    ("test_edit_history_form_deserialization", None, SERDE_FORM),
    ("test_edit_history_form_empty_text", None, SERDE_FORM),
    ("test_edit_history_form_with_newlines", None, SERDE_FORM),
    ("test_edit_history_form_roundtrip", None, "JSON round trip of a form struct that only ever arrives URL-encoded; re-tests serde's derive"),
    ("test_debug_state_handler_has_current_room", None, "its extra assertion (`!x.is_empty() || x.is_empty()`) is always true; test_debug_state_handler_returns_ok checks the same is_ok()"),
    ("validation_into_response_returns_400_with_message", None, "html_escape_in_body asserts the same 400 and the (escaped) message in the body"),
    ("test_server_config_clone", None, "re-tests the derived Clone of a two-field struct"),
    ("test_server_config_debug", None, "re-tests the derived Debug of a two-field struct"),
    ("test_server_config_custom_port", None, "sets a struct field and reads it back; no engine code runs"),
    ("test_server_config_max_port", None, "sets a struct field and reads it back; no engine code runs"),
    ("test_server_config_min_port", None, "sets a struct field and reads it back; no engine code runs"),
    ("test_server_config_default_is_consistent", None, "compares two calls of the same Default; test_server_config_default pins the actual values"),
    ("test_markdown_to_html_blockquote", None, "view_models_tests.rs::test_markdown_to_html_blockquotes renders the same input and asserts more"),
    ("test_markdown_to_html_bold", None, "test_markdown_to_html_mixed_markdown asserts the same <strong> wrap"),
    ("test_markdown_to_html_italic", None, "test_markdown_to_html_mixed_markdown asserts the same <em> wrap"),
    ("test_markdown_to_html_basic_quote", None, "test_markdown_to_html_mixed_content asserts the same <q> wrap with text around it"),
    ("test_markdown_to_html_renders_mixed_elements", None, "test_markdown_to_html_headers and test_markdown_to_html_lists assert the same <h1> and <ul>"),
    ("test_story_log_template_swipe_controls_on_last_input", None, "exact copy of test_story_log_template_swipe_controls_on_last_input_with_one_swipe; only the row text differs"),
    # application and bootstrap
    ("test_ensure_presets_creates_quantifier_preset", None, "test_ensure_presets_both_types seeds a quantifier preset file the same way and checks its id"),
    ("trait_dispatch_between_impls", None, "exercises only Rust trait-object dispatch over three test stubs; no engine code runs"),
    # domain
    ("test_parse_mixed_case_commands", None, "text without a leading slash takes the same first branch of Action::parse as test_parse_free_action; case plays no part there"),
    ("test_parse_north_as_free_action", None, "text without a leading slash takes the same first branch of Action::parse as test_parse_free_action"),
    ("test_parse_quoted_dialogue_free_action", None, "text without a leading slash takes the same first branch of Action::parse as test_parse_free_action; quotes play no part there"),
    ("test_generate_game_name_increments", None, "test_generate_game_name_max_plus_one runs the same rule on a list that also has a gap (1, 3 -> 4)"),
    ("test_a_history_that_fits_drops_nothing", None, "test_a_history_equal_to_the_space_drops_nothing makes the same assertions at the boundary, the stronger case"),
    ("test_prompt_preset_serialization_roundtrip", None, "test_prompt_preset_impersonate_serialization_roundtrip does the same serde round trip and also checks the type"),
    ("test_agent_config_serde_roundtrip", None, "round trip of a derived serde impl; test_agent_config_stored_with_a_backend_key_still_loads reads the stored form"),
    ("test_encounter_default", None, "re-tests the derived Default of Encounter"),
    ("test_encounters_default", None, "re-tests the derived Default of Encounters"),
    ("test_character_encounter_state_update", None, "inserts into a HashMap field and reads it back; no engine code runs"),
    ("test_encounters_character_tracking", None, "inserts into a HashMap field and reads it back; no engine code runs"),
    ("test_starting_scenario_serde_roundtrip", None, "round trip of a derived serde impl; scenario_tests.rs pins the read form and the written key"),
    ("game_rules_times_met_before_encounters", None, "test_state_mutation_order runs the same first-encounter step and asserts the same fired Trigger and times_met == 1"),
    ("test_llm_failure_into_engine_error", None, "a one-line From impl; every LLM-failure test that goes through `?` exercises it"),
    ("test_narrative_failure_into_engine_error", None, "a one-line From impl; every narration-failure test that goes through `?` exercises it"),
    ("test_scan_worlds_missing_dir", None, "despite its name it creates the folder first, so it repeats test_list_available_worlds_empty"),
    # tests/http (requires_migration) and tests/storage
    ("test_list_games_fragment_returns_html", None, "test_list_games_fragment_shows_active_game fetches the same part and asserts a game item inside it"),
    ("test_get_preset_quantifier_type", None, "test_save_preset_insert_quantifier is the same save, get and type check"),
    ("test_preset_with_long_content", None, "SQLite TEXT has no length limit to guard; the other content tests do the same round trip"),
    ("test_save_preset_update_preserves_id", None, "it reads the preset back by that same id, so the id assertion repeats the lookup; test_save_preset_update_existing does the same upsert"),
    ("test_save_preset_refuses_duplicate_name_in_same_category", "tests/storage/preset_storage.rs", SAME_STORE.format(twin="test_sqlite_")),
    ("test_create_world_after_delete_does_not_reuse_id", None, SAME_STORE.format(twin="test_sqlite_")),
    ("test_create_world_duplicate_key_refused", None, SAME_STORE.format(twin="test_sqlite_")),
    ("test_delete_world_drops_its_characters", None, SAME_STORE.format(twin="test_sqlite_")),
    ("test_seed_world_keeps_id_and_dependents", None, SAME_STORE.format(twin="test_sqlite_")),
]

SERDE_WORDS = ("serde", "json", "deserializ", "serializ", "roundtrip", "round_trip", "urlencoded", "grammar")
TEMPLATE_WORDS = ("template", "badge", "html", "render", "dock", "sidebar", "header")


def short(test_id: str) -> str:
    return test_id.split("::")[-1]


def keep_reason(r: dict, pair: dict | None, recs: dict) -> tuple[str, str]:
    """The keep group and its one-line reason, first matching rule wins."""
    name, path, cls = short(r["test"]), r["file"], r["class"]
    if r["tags"]:
        return "scenario", f"spec-scenario tag {', '.join(r['tags'])}, checked by validate_feature_spec.py"
    if r["proptest"]:
        return "property", "property test over many inputs"
    if r["binary"] == "chronicler_engine::http":
        return "http", "HTTP contract at the router (tier 1): status, fragment or header text that a local mutant does not model"
    if r["binary"] == "chronicler_engine::storage":
        return "storage", "storage adapter contract on real SQLite; tests/storage is the documented home of these tests"
    if r["binary"] == "chronicler_engine::bootstrap":
        return "boot", "boot wiring against the real data folder"
    if cls == "zero":
        if path.endswith("providers/mock_tests.rs"):
            return "zero-mock", "pins the mock provider, which is excluded from mutation; the browser tier and offline play rely on it"
        if (path.endswith(("error_tests.rs", "transport/utils/response_tests.rs"))
                or "display" in name or "error" in name):
            return "zero-error-text", "pins an error text or error mapping; format strings and From impls give no viable mutant"
        if "/http/" in path and ("templates" in path or any(w in name for w in TEMPLATE_WORDS)):
            return "zero-template", "pins template markup or escaping; mutants do not change Askama templates"
        if "/mappers/" not in path and any(w in name for w in SERDE_WORDS):
            return "zero-serde", "guards a serde attribute of a stored or data-file format; mutants do not touch attributes"
        return "zero-other", "pins a rule whose code got only unviable mutants or none; zero catches says nothing of its value"
    if cls == "outside":
        return "split", "no single test catches all it catches; its mutants are split over several tests of the smallest set"
    # dominated
    if pair and pair.get("best_same_file_dominator"):
        dom = short(pair["best_same_file_dominator"])
        if pair["ratio"] >= 0.9 or (pair["equal_set"] and pair["ratio"] >= 0.7):
            return "read-distinct", f"read beside {dom}: it pins another input or assertion that the dominator does not"
        return "distinct-case", f"its body differs from the closest same-file dominator ({dom}, similarity {pair['ratio']}): it pins its own case"
    dom = r.get("dominator")
    where = recs[dom]["file"] if dom in recs else "another file"
    return "cross-file", f"its only dominators are in other files (one: {short(dom) if dom else '?'} in {where}); the narrow test names the broken unit"


def main() -> int:
    d = json.loads((HERE / "cover.json").read_text())
    pairs = json.loads((HERE / "pairs.json").read_text())
    recs = {r["test"]: r for r in d["records"]}
    deletes: dict[str, str] = {}
    for name, file, why in DELETES:
        hits = [t for t, r in recs.items() if short(t) == name and (file is None or r["file"] == file)]
        if len(hits) != 1:
            print(f"error: {name} matches {len(hits)} tests", file=sys.stderr)
            return 1
        r = recs[hits[0]]
        if r["in_cover"] or r["tags"] or r["proptest"]:
            print(f"error: {name} is in the smallest set, tagged or a property test", file=sys.stderr)
            return 1
        deletes[hits[0]] = why
    rows = []
    for t, r in sorted(recs.items(), key=lambda kv: (kv[1]["file"], short(kv[0]))):
        if r["in_cover"]:
            continue
        if t in deletes:
            rows.append((t, r["class"], "delete", "delete", deletes[t], r["time_s"] or 0.0))
        else:
            group, why = keep_reason(r, pairs.get(t), recs)
            rows.append((t, r["class"], "keep", group, why, r["time_s"] or 0.0))
    with (HERE / "verdicts.tsv").open("w") as f:
        f.write("test\tclass\tverdict\tgroup\treason\ttime_s\n")
        for row in rows:
            f.write("\t".join(str(x) for x in row) + "\n")
    write_tables(rows, recs)
    from collections import Counter
    groups = Counter(row[3] for row in rows)
    saved = sum(row[5] for row in rows if row[2] == "delete")
    print(f"{len(rows)} tests outside the smallest set: {groups['delete']} delete, {len(rows) - groups['delete']} keep")
    print(f"summed time of the delete verdicts: {saved:.2f}s")
    for g, n in groups.most_common():
        print(f"  {g:16} {n}")
    return 0


GROUP_TITLES = [
    ("scenario", "Spec-scenario tag", "The test carries a `// [file] SCENARIO: n.m` tag. `scripts/validate_feature_spec.py` needs a tag on each declared scenario, so the test stays while its scenario stays."),
    ("property", "Property test", "A property test checks a rule over many generated inputs; a mutant samples one break."),
    ("http", "HTTP contract, untagged (tier 1)", "An untagged `tests/http/` test reads the answer of the real router: status, fragment text, headers. Ticket 21 decides the fate of `requires_migration/`; this list does not pre-empt it."),
    ("storage", "Storage adapter contract", "A `tests/storage/` test runs the real SQLite adapter; tests/STRATEGY.md names this folder as the home of these tests."),
    ("boot", "Boot wiring", "A `tests/bootstrap/` test boots against the real data folder."),
    ("zero-mock", "Zero catches: the mock provider", "`mock.rs` is excluded from mutation in `.config/mutation.toml`, so no mutant can be caught here. The mock serves offline play and the browser tier."),
    ("zero-template", "Zero catches: template markup", "cargo-mutants does not mutate Askama templates. These tests are the only unit check of that markup."),
    ("zero-serde", "Zero catches: a serde attribute of a stored or data-file format", "A `#[serde(default)]`, `rename` or `skip_serializing_if` has no mutant. A wrong attribute breaks old databases or data files."),
    ("zero-error-text", "Zero catches: an error text or error mapping", "Format strings and `From` impls give only unviable mutants. Some of these texts reach the player."),
    ("zero-other", "Zero catches: the code under test got only unviable mutants", "A function that returns a struct, an enum or a `Default` gets only unviable mutants (they do not compile). Zero catches says nothing about the value of the test."),
    ("split", "Not dominated: its catches are split over several tests", "No single other test catches every mutant it catches. Deleting it loses no mutant only because two or more cover tests share its set."),
    ("read-distinct", "Dominated, read beside a near copy, kept", "The body was read beside its closest same-file dominator. It pins another input or another assertion."),
    ("distinct-case", "Dominated, body differs from every same-file dominator", "Not read one by one (inferred keep): the closest same-file dominator has a body similarity under 0.7 (or under 0.9 with a different caught set), so the test pins its own case."),
    ("cross-file", "Dominated only by tests in other files", "Not read one by one (inferred keep): every dominator lives in another file, usually a wider test. The narrow test names the broken unit when it fails."),
]


def write_tables(rows, recs) -> None:
    from collections import defaultdict
    cover = defaultdict(list)
    for t, r in recs.items():
        if r["in_cover"]:
            cover[r["file"]].append(short(t) + ("" if r["class"] == "forced" else " (chosen)"))
    size = sum(len(v) for v in cover.values())
    out = [f"## The smallest set ({size} tests)\n",
           "All are forced (the only catcher of some mutant) except the ones marked (chosen), which the exact search picked.\n",
           f"<details><summary>The {size} tests, by test file</summary>\n"]
    for f in sorted(cover):
        out.append(f"- `{f}`: " + ", ".join(f"`{x}`" for x in sorted(cover[f])))
    out += ["\n</details>\n", "## Delete verdicts\n",
           "Every row was read beside the test that re-checks it. Time is the nextest time of one full run.\n",
           "| # | Test | Class | Reason | Time (s) |", "|---|---|---|---|---|"]
    n = 0
    for t, cls, verdict, group, why, ts in rows:
        if verdict != "delete":
            continue
        n += 1
        out.append(f"| {n} | `{recs[t]['file']}` `{short(t)}` | {cls} | {why.replace('|', '/')} | {ts:.3f} |")
    out.append("\n## Keep verdicts, by reason\n")
    out.append("Each group gives its reason once, then names its tests by test file. `verdicts.tsv` holds the same verdicts one row per test.\n")
    by_group = defaultdict(lambda: defaultdict(list))
    for t, cls, verdict, group, why, ts in rows:
        if verdict == "keep":
            by_group[group][recs[t]["file"]].append(short(t))
    for group, title, text in GROUP_TITLES:
        files = by_group.get(group, {})
        count = sum(len(v) for v in files.values())
        out.append(f"### {title} ({count})\n\n{text}\n\n<details><summary>The {count} tests</summary>\n")
        for f in sorted(files):
            out.append(f"- `{f}`: " + ", ".join(f"`{x}`" for x in sorted(files[f])))
        out.append("\n</details>\n")
    missing = set(by_group) - {g for g, _, _ in GROUP_TITLES}
    if missing:
        raise SystemExit(f"groups without a title: {missing}")
    (HERE / "verdict_tables.md").write_text("\n".join(out) + "\n")


if __name__ == "__main__":
    sys.exit(main())
