# Task: clean up the real production duplicate pairs

Type: task (AFK)
Status: resolved
Blocked by: 08

## Question

Fix, or mark as accepted with a reason, each of the 10 real production pairs of [asset 02](../assets/02-duplicate-report.md): A1 (`assembler.rs` layer renderers), A2 (agent `Debug` impls), B1 `column_result`, B2 `set_*_handler`, B3 `from_config`, B4 `with_provider`, B5 `build_user_prompt`, B6 `get_world`/`get_world_by_id`, B7 `to_card`, B8 `list_games`/`list_personas`. Line numbers date from 2026-10-31. (The `parser.rs` clone that ticket 08 found was fixed on 2026-11-28.) find each pair again on HEAD first.

Blocked by the build ticket so that the accept mark exists and the new gate checks the cleanup diff.

## Done when

- Each pair is fixed or marked accepted, and the answer lists which and why.
- The `duplicates` summary on the result shows none of the fixed pairs.
- `python build.py` passes. `/code-review` run on the diff.

## Answer

Eight pairs are fixed. Two pairs are accepted. Each pair was found again on HEAD `81f7462d` first.

| Pair | Result | How, or why |
|---|---|---|
| A1 `render_game_state_layer` / `render_world_info_layer` | fixed | Both layers now call one `render_named_description_layer(tag, label, name, description)` in `src/application/prompting/assembler.rs`. The prompt text is the same byte for byte. |
| A2 agent `Debug` impls | fixed | `LlmCallRecorder` got the one hand-written `Debug` impl. `OptionsGeneratorAgent`, `QuantifierAgent` and `StoryMemoryWriter` now derive `Debug`. |
| B3 `from_config` | fixed | Both constructors ignored their config and could not fail. They are now `new(recorder)`, like `StoryMemoryWriter::new`. The name field is gone: `name()` returns `AGENT_OPTIONS` or `AGENT_QUANTIFIER`, the same text as before. |
| B4 `with_provider` | fixed | Deleted. Nothing called either copy. |
| B1 `column_result` | fixed | Both `FromSql` impls call one private `json_column` in `src/adapters/driven/storage/mappers/message.rs`. |
| B5 `build_user_prompt` | fixed | The new module `src/application/agents/room_context.rs` holds `AgentRoomContext`: the current Room, the Characters present and the recent history, with the Persona that sends an Input. `OptionsPromptContext` and `QuantifierPromptContext` each hold one `room_context` field of that type in place of four loose fields. Both prompt builders render it, each under its own Characters tag. The Options and Quantifier prompts keep their own system prompt and their own question. |
| B6 `get_world` / `get_world_by_id` | fixed | Both call one `read_world_with_map(conn, where_clause, param)` in `src/adapters/driven/storage/worlds.rs`. Each keeps its own `StorageCall`, so failure injection is unchanged. The "by id" error texts are now the same as the key read. |
| B7 `to_card` | fixed | `DbCharacterSheet` in `src/adapters/driven/storage/models/character.rs` reads the eight sheet columns that the `characters` and `personas` rows share, and turns them into a `CharacterSheet`. `DbCharacter` and `DbPersona` hold it. The rule that an empty summary or image reads as none is now in one place. |
| B2 `set_narrator_handler` / `set_quantifier_handler` | accepted | `set_role` already holds the shared write. Each handler is the axum signature and the one line that names its settings field. One handler for both would need a role in the route, which changes the HTTP routes and the page. The pair has a `jscpd:ignore` mark with this reason. |
| B8 `list_games` / `list_personas` | accepted | The likeness is the rusqlite read idiom (prepare, `query_map`, collect, map to the domain type). A shared helper would take the SQL, the parameters, the row reader and three error texts, so it would be as large as what it hides. A generic read helper would belong in `storage/utils/plumbing.rs`, where ticket 10 was splitting `migrate_up_to` at the time. jscpd does not report this pair, so it needs no mark. |

`python scripts/healthcheck.py duplicates --all` shows none of the fixed pairs. Production clones went from 91 to 85. The two `build()` methods of the prompt builders are an old 9-line clone that is not one of these pairs. The move to `room_context` edited a line inside it, so it now carries a `jscpd:ignore` mark: only the shape matches, and each Agent keeps its own system prompt and question.

`python build.py` passed on the result (`logs/build_20261128_154251_600666.log`). `/code-review` ran on the diff. Its Standards findings were applied: two restating comment sentences dropped, `DbCharacterSheet::COLUMN_COUNT` added, `render_place_layer` renamed to `render_named_description_layer`, and the tags made `&'static str`.
