# Build: one case for the tags of the prompts

Type: build (AFK)
Status: open
Blocked by: [22](22-task-check-the-quantifier-done-answers-on-stored-runs.md)

## Question

Make every tag that the engine writes into a prompt use PascalCase, and give the newest history entry one name. Only the tag names in the prompts change. The JSON fields of presets, Worlds and Objectives keep their names, for example `writing_style`, `global_rules` and `done_when`.

## Context

- **Decisions.** Ticket 21, decisions 24 to 26 ([ticket 21](21-grilling-how-a-story-moves-on.md)). The owner saw `<done_when>` and `<LatestMessage>` in one Quantifier sentence, and asked for one case everywhere (2026-12-19).
- **The renames.**

  | Today | New | Where the engine writes it |
  |---|---|---|
  | `<role>` | `<Role>` | `prompt_preset.rs` |
  | `<instructions>` | `<Instructions>` | `prompt_preset.rs` |
  | `<writing_style>` | `<WritingStyle>` | `prompt_preset.rs` |
  | `<output_format>` | `<OutputFormat>` | `prompt_preset.rs` |
  | `<global_rules>` | `<GlobalRules>` | `src/domain/model/utils/xml.rs` |
  | `<available_character_ids>` | `<AvailableCharacterIds>` | `src/application/agents/quantifier/prompt.rs` |
  | `<available_rooms>` | `<AvailableRooms>` | `quantifier/prompt.rs` |
  | `<objective>` | `<Objective>` | `quantifier/prompt.rs` |
  | `<done_when>` | `<DoneWhen>` | `quantifier/prompt.rs` |
  | `<suggestion>` | `<Suggestion>` | the Options presets in `data/prompt_presets/options/` |
  | `<LastMessage>` | `<LatestMessage>` | `src/application/prompting/assembler.rs` |

  `prompt_preset.rs` is `src/domain/model/prompt_preset.rs`.
- **What the check of ticket 22 measures first.** The Quantifier names, in a version with today's question, and the 84 labelled cases of `quantifier-jev-second` with the old and the new names. The narrator names are not measured (decision 26).

## What already exists (known, `new-worlds/integration` at `9258ea56`)

- `wrap_xml(content, tag)` in `src/domain/model/utils/xml.rs` writes a tag block. The preset sections pass their tag as a literal (`prompt_preset.rs:163-183`).
- The Options reader matches `<suggestion>` with no regard to case (`src/application/agents/options/utils/parser.rs:21`). So it already reads `<Suggestion>`.
- The built-in presets name these tags in their text: the Quantifier default names `<available_rooms>` 3 times and `<available_character_ids>` once, and the two Options presets name `<suggestion>`.
- An upgrade step that rewrites the text of a stored preset already exists twice: migration 37 (`10b094a3`) and migration 44 (`4e2625a6`). The steps are listed in `src/adapters/driven/storage/utils/plumbing.rs` (`MIGRATION_STEPS`).
- The eval loop reads these tags in stored requests: `scripts/eval/quantifier.py`, `scripts/eval/versions.py` and `scripts/trial.py`. After ticket 22, the Quantifier grammar reads each tag of its data block under both names.
- The test doubles match tags too, for example `src/adapters/driven/utils/mock.rs` matches `<LastMessage>`.

## The build

1. Rename each tag of the table where the engine writes it, and in the text of the built-in presets.
2. Write an upgrade step on the model of migration 44. It writes the new names in place of the old ones in the text fields of each stored preset, the copies too.
3. Make every reader of a stored request in `scripts/` read each renamed tag under either name. The frozen case sets under `scripts/eval/cases/` keep the old names and do not change.
4. Add a guardrail test that builds a prompt of each kind and refuses a tag that is not PascalCase. The kinds are Narration, event Narration, Impersonate, Options, Rewrite, the Quantifier and the story memory writer. A tag inside story text that the player or the model wrote is not the engine's tag. The test must not read it.
5. Update the docs that name the old tags, for example `docs/diataxis/reference/narrative/prompt_system.md` and `docs/diataxis/explanation/prompt_system_design.md`.

## Checks

- The guardrail test fails on a prompt that holds a lowercase tag. Show this once by a test with a planted tag.
- The storage test of the new upgrade step: a database at the version before the step holds a copied Quantifier preset and a copied Options preset with the old names. After the step, each holds the new names, and its other text is unchanged.
- `rg -n '<(role|instructions|writing_style|output_format|global_rules|available_character_ids|available_rooms|objective|done_when|suggestion|LastMessage)>' src data docs` finds no tag that the engine writes. Each match left is a JSON field, a test of an old name, or a history document, and the report lists it.
- `python build.py --no-browser` passes.

## Not in scope

- Any change of the wording of a prompt, apart from the tag names.
- The JSON field names of presets, Worlds and Objectives.
- The stored calls in `llm_messages` and the frozen case sets. They are a record of what was sent.

## Failure modes

- **Ticket 22 shows that the new Quantifier names give worse answers than the old ones,** by more than the difference between the stored answers and the replay of `base`. Stop before step 1 and report to the owner.
- **A copied preset names an old tag in a way that the step does not match,** for example with a space inside the brackets. The step changes only the exact old tags. The storage test shows what it matches.
- **A test of a prompt compares a whole prompt with a stored text.** Update the stored text in the same commit, and say in the report which files changed for this reason.
