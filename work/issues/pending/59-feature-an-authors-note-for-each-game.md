# An Author's Note for each Game

Type: feature
Source: the owner, 2026-12-06 (chat). Plan review at `d74d8d9e`, 2026-12-06.
Blocked by: the merge of the branch `game-management` ([Game management](../../wayfinder-maps/game-management/map.md)). The Author's Note is a Game setting, so it joins the Game settings dialog and its one Save, which that map builds (its tickets 07 and 08). Check the design below against `main` after the merge: the names `ConfigChange` and `save_config` change there.

## What the owner wants

In SillyTavern, the owner writes a lasting change to the world into the Author's Note of one chat, without editing the cards. Examples: "cyberpunk Lord of the Rings", "Harry Potter with guns", "nobody in this world can lie". The point is to change the common sense of the world for one play, and to see how the model rewrites the Characters under it. The exact text has no fixed format.

In Chronicler the owner put such text into a copy of the system preset. The model applies it, but weakly and not every time.

## Why the effect is weak today

- Known: the preset fields `role` and `instructions`, and the World `global_rules`, all go into the system message at the top of the prompt (`build_system_prompt` in `src/application/prompting/builders/sections.rs`). The history and then `<CharactersPresent>` come after it, near the point where the model writes.
- Inferred, not measured: the full Character cards describe each Character as in the original world. Because they sit closer to the end, they win over an alteration at the top.
- Known: Impersonate uses its own preset and does not see a change made in the system preset. The Options call (`src/application/agents/options/prompt.rs`) sees neither the system preset nor `global_rules`.

## Decisions (owner, 2026-12-06)

- **One text field on each Game**, as in SillyTavern's Author's Note of a chat. The next call uses the new text. This was chosen over a new preset type that the Game would pick: the owner wants a quick change for each Game, not a library.
- **The name is "Author's Note"**, the family word (`VISION.md`). It is not limited to world alterations: style, pacing or reminders fit as well.
- **A fixed place in the prompt.** No position, depth or frequency settings as in SillyTavern. The layout stays an engine rule, as the prompt-flexibility map chose (`work/wayfinder-maps/prompt-flexibility/issues/06-the-layout-model.md`).
- **The Quantifier does not see it.** It reads only movement and the Characters present.

## Decisions (plan review, 2026-12-06)

- **Tag `<AuthorsNote>`, with no lead sentence.** The text is free, so the family name is the best label for its content. The player's own text frames itself.
- **The note renders template variables** (`{{user}}` and the rest), as other author text does (`TemplateVars::render`). It is not passed through `sanitize_for_prompt`, because the player writes it as configuration, like a preset.
- **The note is stored on the Game, not in the Swipe state.** A Retry after the note changed uses the new note, as in SillyTavern, where the note is chat data.

## Decisions (owner, plan review answers, 2026-12-06)

1. **An edit while an Autoplay run holds the Game is refused**, as for every Game setting. The Game settings dialog already disables Save during a run (Game management ticket 03). No change to the generation gate.
2. **A Reset keeps the note.** The `game-management` branch already makes a Reset keep the Game settings (`GameSettings`, Game management ticket 02). The note is part of `GameSettings`, so this comes with no extra code.
3. **The field is in the Game settings dialog** that the `game-management` branch builds, not in the Games panel strip, which that branch removes.

## The design

### Prompt

- The narrator calls: `LayerRenderer::fixed_after_layers` in `src/application/prompting/assembler.rs` gets the note layer after `render_characters_present_layer` and before `post_history_prompt`. A blank note renders nothing, through the existing `render_non_blank_layer`.
- So every call through `Narrator` shows it: Narration, event Narration, Impersonate, and the Retry of an Input (`Generation::InputRetry`). The first draft of this issue left out the Retry of an Input.
- The layer is in `fixed_after_layers`, so `fixed_tokens` counts it in the history space. That is right, because every call shows it. A change of the note's length changes the history space, so the history start can move once. The provider cache then misses once, which is acceptable because edits are rare.
- The Options call: `OptionsPromptBuilder::build_user_prompt` puts the note after the `CharactersPresent` block and before the closing line.

### Data path

- `Game` (`src/domain/model/game.rs`) gets `authors_note: String`, empty by default.
- Narrator: `Job::load_narration` (`src/application/pipeline/job.rs`) already takes the posture from the Game row. It also takes the note into `NarrationLoad` → `NarrationValues` → `PromptContext`. Both callers of `load_narration` pass it: the narration step and `write_ahead_of_the_next_cut`. The write ahead then plans the cut with the same fixed tokens as the call. Without that, the plan would be wrong and the memory entries would wait.
- Options: `Job::hook_settings` reads the Game row and builds `AgentSettings`. `AgentSettings` (`src/domain/model/agent.rs`) gets the note, and `generate_options` passes it into `OptionsPromptContext`. The Quantifier and the story memory writer ignore it. The note stays out of `WorldView`, because `WorldView` holds World data and the note is Game data.

### Write and storage

- `GameSettings` (`src/domain/model/game.rs` on the `game-management` branch) gets `authors_note: String`. `GameSettings::from_world` gives an empty note: a World has no note.
- The one Game settings Save writes the note with the other Game settings, through the gate's settings write. That write already moves the revision, so the screen refreshes. The create takes the note from the form. A Reset keeps it with the other Game settings.
- A new migration step in `src/adapters/driven/storage/utils/plumbing.rs` adds `games.authors_note TEXT NOT NULL DEFAULT ''`. The `SELECT` lists of `src/adapters/driven/storage/games.rs`, `DbGame::from_row` (it reads by column index) and the Game `INSERT` get the column.

### HTTP and dashboard

- No new route. The Game settings dialog gets a multi-line "Author's Note" field after "Generate options after each narration" and before the closed "Advanced" section, at create and in edit. The Save form struct gets the field with `#[serde(default)]`.
- A change of World in the create form keeps the note, as it keeps the Display name: both are the player's own text (Game management ticket 03 answer, point 6, sets every other Game setting to the new World's defaults).
- Save is disabled during an Autoplay run, by the rule that the dialog already has.

## What already exists

- `render_non_blank_layer`: the rule that a blank layer renders no tags.
- From the `game-management` branch: `GameSettings`, the Game settings dialog, its one Save route and the gate's settings write with its Autoplay refusal and revision change, and the Reset that keeps the Game settings.
- `Job::hook_settings` and `AgentSettings`: per-Game data for the Agents.
- `ScriptedModel::calls()`: a tier-1 test reads the prompt that a call sent.

## Domain changes

- The `CONTEXT.md` entry **Game settings** (from the `game-management` branch) adds the Author's Note to its list.
- `CONTEXT.md` gets an "Author's Note" entry under "Shown in the product". Draft: "A text that the player writes for one Game, which every narrator call shows near the end of the prompt until the player changes it." It must set it apart from Guided Generation, which steers one generation.
- The Deprecated Terms entry for Narrator Action says "Player direction is transient (Guided Generation)". That sentence changes: lasting player direction now exists as the Author's Note, outside the story.

## Tests (`tests/STRATEGY.md`)

- Tier 1, `docs/specs/games.md`: the Game settings Save writes the note, a create with a note stores it, and a Reset keeps it. Extend the scenarios that the `game-management` branch writes for the Save, the create and the Reset; add no new route scenarios.
- Browser, `docs/specs/browser_games.md`: the dialog shows the note field, and a change of World at create keeps the note. Place each test by the UI placement rule.
- Tier 1, narration: with a note, the narrator call's last user part holds `<AuthorsNote>` after `<CharactersPresent>` and before `<writing_style>`. Also check one Impersonate call and one Options call. A blank note leaves no `<AuthorsNote>`. Read the calls through `ScriptedModel::calls()`.
- Unit tests in `assembler_tests.rs` only for a mutant that no spec test catches.
- A storage test only for a fact that no spec test asserts, such as the default of an old row after the migration.

## Failure modes

- A storage error on the Save, a Game that does not exist, or a Save during an Autoplay run: the Game settings Save already handles these. The dialog keeps the values and shows the reason.
- A note that is too long: it shrinks the history space. If the prompt still passes the input limit, `TokenBudget::response_tokens` fails, and the Job fails with the existing failure line. No length limit is planned.
- A write while a Job runs: it lands, and the next Job uses it. The running Job keeps the Game row that it read.
- Template variables that do not exist stay as literal text, as in preset text.

## Not in scope

- Saved notes to reuse across Games, or a default note for new Games (SillyTavern has one).
- The story memory writer and the Quantifier seeing the note.
- Position, depth or frequency settings.
- The Scenario's opening text, which stays as the World wrote it.
- The authoring of the owner's notes. One finding for that: the default system preset says "People can lie, even by omission, and deceive", which conflicts with a "nobody can lie" note. The player edits a copy of the preset for such a Game.

## Done when (draft)

- A Game has an Author's Note that the player sets at create and edits in the Game settings dialog. Storage keeps it, and a Reset keeps it.
- A non-blank note renders after `<CharactersPresent>` and before `<writing_style>` in every narrator call, and before the closing line of the Options call. A blank note renders nothing.
- `prompt_system.md`, `prompt_system_design.md` (the reason for the place), `agent_system.md` (the Options prompt), `dashboard.md`, `CONTEXT.md`, the specs and the tests agree with the change.
