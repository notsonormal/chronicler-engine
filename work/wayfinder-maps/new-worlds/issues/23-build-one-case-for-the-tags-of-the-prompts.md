# Build: one case for the tags of the prompts

Type: build (AFK)
Status: claimed
Blocked by: [22](22-task-check-the-quantifier-done-answers-on-stored-runs.md)

## Question

Make every tag that the engine writes into a prompt use PascalCase, and give the newest history entry one name. Only the tag names in the prompts change. The JSON fields of presets, Worlds and Objectives keep their names, for example `writing_style`, `global_rules` and `done_when`.

## Context

- **Decisions.** Ticket 21, decisions 24 to 26 ([ticket 21](21-grilling-how-a-story-moves-on.md)). The owner saw `<done_when>` and `<LatestMessage>` in one Quantifier sentence, and asked for one case everywhere (2026-12-19).
- **The owner's go-ahead (2026-12-19).** Ticket 22 put the new names one wrong "done" answer over the stop line of this ticket. The owner chose to go ahead. He also chose two cuts. No upgrade step rewrites the stored presets: a database made before this change is deleted. No guardrail test checks the case of the tags. It is built in Rust now, not held for the Go port (owner, 2026-12-19).
- **The renames.**

  | Today | New | Where the engine writes it |
  |---|---|---|
  | `<role>` | `<Role>` | `src/domain/model/prompt_preset.rs:163` |
  | `<instructions>` | `<Instructions>` | `prompt_preset.rs:168` |
  | `<writing_style>` | `<WritingStyle>` | `prompt_preset.rs:174` |
  | `<output_format>` | `<OutputFormat>` | `prompt_preset.rs:183` |
  | `<global_rules>` | `<GlobalRules>` | `src/domain/model/utils/xml.rs:35` |
  | `<available_character_ids>` | `<AvailableCharacterIds>` | `src/application/agents/quantifier/prompt.rs:37-44` |
  | `<available_rooms>` | `<AvailableRooms>` | `quantifier/prompt.rs:44` |
  | `<objective>` | `<Objective>` | `quantifier/prompt.rs:66` |
  | `<done_when>` | `<DoneWhen>` | `quantifier/prompt.rs:66-68` |
  | `<suggestion>` | `<Suggestion>` | the two Options presets in `data/prompt_presets/options/`, and `FALLBACK_SYSTEM_PROMPT` in `src/application/agents/options/prompt.rs` |
  | `<LastMessage>` | `<LatestMessage>` | `src/application/prompting/assembler.rs:295-296` |

## What already exists (known, `new-worlds/integration` at `193be8a4`)

- `wrap_xml(content, tag)` in `src/domain/model/utils/xml.rs` writes a tag block. The preset sections pass their tag as a literal.
- The Options reader matches `<suggestion>` with no regard to case (`src/application/agents/options/utils/parser.rs:21`), and so does the eval loop's Options checker (`scripts/eval/checkers/_options_parser.py`). Both already read `<Suggestion>`.
- The built-in presets name some of these tags in their text. The Quantifier default names `<available_rooms>` and `<available_character_ids>`, and the two Options presets name `<suggestion>`.
- A database copies the built-in presets when it is created, and a later boot never rewrites them. So a database made before this change keeps the old names in its preset text.
- The eval loop reads these tags in stored requests. The Quantifier grammar of `scripts/eval/quantifier.py` already reads each tag of its data block under both names (ticket 22). These readers read one name only: `scripts/eval/versions.py` (`PRESET_SECTIONS`, the preset sections), `scripts/eval/full_story.py` and `scripts/eval/objective_request.py` (`<global_rules>`, and `<LastMessage>` in `full_story.py`), and `scripts/trial.py:1326-1331` (`<LastMessage>`).
- The test doubles match tags too, for example `src/adapters/driven/utils/mock.rs` matches `<LastMessage>`.

## The build

1. Rename each tag of the table where the engine writes it, in the text of the built-in presets, and in the test doubles.
2. Make every reader of a stored request in `scripts/` read each renamed tag under either name. The frozen case sets under `scripts/eval/cases/` keep the old names and do not change.
3. Update the docs that name the old tags, for example `docs/diataxis/reference/narrative/prompt_system.md` and `docs/diataxis/explanation/prompt_system_design.md`.

## Checks

- Each reader of step 2 has a test that reads a request with the old names and one with the new names.
- `rg -n '<(role|instructions|writing_style|output_format|global_rules|available_character_ids|available_rooms|objective|done_when|suggestion|LastMessage)>' src data docs scripts` finds no tag that the engine writes. Each match left is a JSON field, a reader of an old name, a test of an old name, or a history document, and the report lists it.
- **The outside check, on prompts that the renamed engine really sent.** Start a probe server on its own port and a new database, never the dashboard's. Play 2 Cycles of `scripts/trial_setups/pk_girl_objectives.json` with `scripts/trial.py run --cycles 2`. It makes about 10 engine calls, which cost under $0.02 (inferred from the call prices of ticket 22). Then show three things on that pack. Its stored calls hold the new names and none of the old ones. `scripts/trial.py` reads the history of its narrator calls. `full_story.story_at` and the request builder of `objective_request.py` read its Narrations. Also replay 2 cases of the frozen set `objective-pk-girl-and` with `loop.py run --limit 2` (about $0.01), to show that the old names still read.
- `python build.py --no-browser` passes.

## Not in scope

- Any change of the wording of a prompt, apart from the tag names.
- The JSON field names of presets, Worlds and Objectives.
- The stored calls in `llm_messages` and the frozen case sets. They are a record of what was sent.
- An upgrade step for the stored presets, and a guardrail test of the case of the tags (owner, 2026-12-19).

## Failure modes

- **A database made before the change.** Its copies of the built-in presets keep the old names, and nothing warns. The report says this in its first lines, so that the owner deletes his databases after the merge.
- **A test of a prompt compares a whole prompt with a stored text.** Update the stored text in the same commit, and say in the report which files changed for this reason.
