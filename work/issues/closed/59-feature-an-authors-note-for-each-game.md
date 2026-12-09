# An Author's Note for each Game

Type: feature
Source: the owner, 2026-12-06 (chat). Plan review at `d74d8d9e`, 2026-12-06. Checked again at `a4b4dc5c`, after [Game management](../../wayfinder-maps/game-management/map.md) merged and closed.

The Author's Note is a Game setting, so it joins the Game settings dialog and its one Save, which Game management built.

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
2. **A Reset keeps the note.** A Reset already keeps the Game settings (`GameCatalogue::reset` passes `GameSettings::of_game`). The note is part of `GameSettings`, so this needs only the copy in `of_game`.
3. **The field is in the Game settings dialog**, for New Game and for the Game settings of a Game.

## The design

### Prompt

- The narrator calls: `LayerRenderer::fixed_after_layers` in `src/application/prompting/assembler.rs` gets the note layer after `render_characters_present_layer` and before `post_history_prompt`. A blank note renders nothing, through the existing `render_non_blank_layer`.
- So every call through `Narrator` shows it: Narration, event Narration, Impersonate, and the Retry of an Input (`Generation::InputRetry`). The first draft of this issue left out the Retry of an Input.
- The layer is in `fixed_after_layers`, so `fixed_tokens` counts it in the history space. That is right, because every call shows it. A change of the note's length changes the history space, so the history start can move once. The provider cache then misses once, which is acceptable because edits are rare.
- The Options call: `OptionsPromptBuilder::build_user_prompt` puts the note after the `CharactersPresent` block and before the closing line.

### Data path

- `Game` (`src/domain/model/game.rs`) gets `authors_note: String`, empty by default. `GameSettings::of_game` copies it.
- Narrator: `Job::load_narration` (`src/application/pipeline/job.rs`) already takes the posture from the Game row. It also takes the note into `NarrationLoad` → `NarrationValues` → `PromptContext`. Both callers of `load_narration` pass it: the narration step and `write_ahead_of_the_next_cut`. The write ahead then plans the cut with the same fixed tokens as the call. Without that, the plan would be wrong and the memory entries would wait.
- Options: `Job::hook_settings` reads the Game row and builds `AgentSettings`. `AgentSettings` (`src/domain/model/agent.rs`) gets the note, and `generate_options` passes it into `OptionsPromptContext`. The Quantifier and the story memory writer ignore it. The note stays out of `WorldView`, because `WorldView` holds World data and the note is Game data.

### Write and storage

- `GameSettings` (`src/domain/model/game.rs`) gets `authors_note: String`. `GameSettingsDefaults::of_world` gives an empty note: a World has no note. `create_game` with no settings (`src/bootstrap/init_game.rs`) then gets an empty note too.
- The one Save writes the note with the other Game settings: `GameCatalogue::save_game_settings` → `GenerationGate::save_game_settings` → `set_game_settings` in `src/adapters/driven/storage/transaction.rs`. Its `UPDATE` gets the column. `TxWrite::SetGameSettings` already moves the revision, so the screen refreshes. `create_game` takes the note in its `GameSettings`, and the Game `INSERT` in `transaction.rs` gets the column.
- `check_presets` needs no change: it reads only the presets.
- A new migration step in `src/adapters/driven/storage/utils/plumbing.rs` adds `games.authors_note TEXT NOT NULL DEFAULT ''`. The three `SELECT` lists of `src/adapters/driven/storage/games.rs` and `DbGame::from_row` (it reads by column index) get the column.

### HTTP and dashboard

- No new route. The dialog template (`src/adapters/driving/http/games/templates/game_settings.rs`) gets a multi-line "Author's Note" field after "Generate options after each narration" and before the closed "Advanced: prompt presets" section, at create and in edit. `GameSettingsFieldsView` carries the text.
- `GameSettingsFields` (`src/adapters/driving/http/games/forms.rs`) gets `authors_note: Option<String>` with `#[serde(default)]`. Both `CreateGameForm` and `SaveGameSettingsForm` flatten it, so both routes take the note with no handler change. `GameSettingsFields::read` reads a missing note as empty, not as incomplete settings.
- **A change of World in the create form keeps the note**, as it keeps the Display name: both are the player's own text. Found at `a4b4dc5c`, and the plan handles it: each World option carries `data-settings`, the JSON of `GameSettingsFields::from(&GameSettings)` (`settings_json`). `fillWorldDefaults` in `assets/dashboard-game-settings.js` writes every key of that JSON into the form. If the JSON held the World's empty note, a World change would wipe the typed note. So `authors_note` gets `#[serde(skip_serializing_if = "Option::is_none")]`, and the World options' JSON leaves it out. The script then has no key to write, and needs no change.
- Save is disabled during an Autoplay run, by the rule that the dialog already has (`data-run-held`).

## What already exists

- `render_non_blank_layer`: the rule that a blank layer renders no tags.
- From Game management: `GameSettings` and `GameSettingsDefaults`, the Game settings dialog and its script, `GameSettingsFields` shared by the create and the Save forms, the gate's settings write with its Autoplay refusal and revision change, and the Reset that keeps the Game settings.
- `Job::hook_settings` and `AgentSettings`: per-Game data for the Agents.
- `ScriptedModel::calls()`: a tier-1 test reads the prompt that a call sent.

## Domain changes

- The `CONTEXT.md` entry **Game settings** adds the Author's Note to its list.
- `CONTEXT.md` gets an "Author's Note" entry under "Shown in the product". Draft: "A text that the player writes for one Game, which every narrator call shows near the end of the prompt until the player changes it." It must set it apart from Guided Generation, which steers one generation.
- The Deprecated Terms entry for Narrator Action says "Player direction is transient (Guided Generation)". That sentence changes: lasting player direction now exists as the Author's Note, outside the story.

## Tests (`tests/STRATEGY.md`)

- Tier 1, `docs/specs/games.md`: extend Scenario 17.6 (a create with Game settings), 20.62 and 20.68 (the Save writes, and stores exactly what the form sends), 20.37 (the form of a Game shows its Game settings), and 20.69 (the form carries the World defaults: their JSON has no note). Add no new route scenarios.
- Tier 1, `docs/specs/reset.md`: extend Scenario 7.6 (a Reset keeps the Display name and the Game settings) with the note. Scenario 7.8's confirm text already says that the Game settings are kept, so it needs no change once the note is a Game setting.
- Browser, `docs/specs/browser_games.md`: extend 27.12 (the dialog shows the note, and a Save writes it) and 27.14 (a World change sets the defaults and keeps the typed note). Place each test by the UI placement rule.
- Tier 1, narration: with a note, the narrator call's last user part holds `<AuthorsNote>` after `<CharactersPresent>` and before `<writing_style>`. Also check one Impersonate call and one Options call. A blank note leaves no `<AuthorsNote>`. Read the calls through `ScriptedModel::calls()`.
- Unit tests in `assembler_tests.rs` only for a mutant that no spec test catches.
- A storage test only for a fact that no spec test asserts, such as the default of an old row after the migration.

## Failure modes

- A storage error on the Save, a Game that does not exist, or a Save during an Autoplay run: the Game settings Save already handles these. The dialog keeps the values and shows the reason.
- A note that is too long: it shrinks the history space. If the prompt still passes the input limit, `TokenBudget::response_tokens` fails, and the Job fails with the existing failure line. No length limit is planned.
- A write while a Job runs: it lands, and the next Job uses it. Within one Job, the narrator step and the Options hook each read the Game row (`load_narration`'s caller and `hook_settings`). So a Save between them can give the Narration the old note and the Options the new one. Accepted: the next Job agrees again.
- A World change in the create form: the note stays (see HTTP and dashboard).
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

## Answer

Built as planned, on branch `authors-note` from `a4b4dc5c`. Migration v36 adds `games.authors_note`. The note is a Game setting: the Game settings dialog sets it at create and in edit, a Reset keeps it, and a World change keeps a typed note. It renders as `<AuthorsNote>` after `<CharactersPresent>` in every narrator call, and before the closing line of the Options call. Scenarios 20.74 and 20.75 check the place and the blank case; browser Scenario 27.14 checks the World change.

- **Added after the document review:** the Options call now gets the Game's Perspective and Tense, so `{{narrative_tense}}` and `{{narrative_perspective}}` in a note render the same in the narrator call and the Options call. Before, the Options call always used past and third. The Quantifier still always uses third person and past tense; this is older than this issue and not changed.
- **Trial (2026-12-09):** three stored narrator requests of the owner's Redmist play (`deepseek-v4-flash`, the traits in a copied preset), each sent again 8 times in three versions. Two judge models (GLM 5.3, Grok 4.7) rated each answer 0 to 3 for how strongly the altered world shows, without knowing its version. Answers rated 2 or more: traits in the preset 8 of 24, traits as Author's Note 16 of 24, no traits 4 of 24. In the scene "Lisette comes in", the averages were 0.8, 1.9 and 0.8. A refusal by the player still won in every version. One model, one World, 8 answers per scene; Impersonate and the Options were not tried. The trial scripts were throwaway (see retro ticket 157).
