# Map: Game management

Labels: wayfinder:map
Status: open

## Destination

The player creates a Game with an optional name and all its Game settings, and renames it and edits its Game settings in one dialog with Save and Cancel. Reset keeps the name and the Game settings. These controls live on the Games tab. A create, a switch or a reset shows the Game tab. The New Game dialog does not choose a test World by default. Each of these behaviours has a browser scenario in `docs/specs/browser_games.md`, enforced by `tests/browser/`. A new `/impeccable critique` of the Game tab no longer finds P1-2 of [the Game tab review](assets/game-tab-review/report.md), nor that Reset discards the name and the Game settings (P2-1).

_Changed 2026-12-08 (owner, [ticket 10](issues/10-decide-where-game-management-lives.md)). It said "From the Game tab, the player creates …, switches … and resets", and the critique checked P1-3 too. Where Game management lives on the Game tab (P1-3) went to [Dashboard design's navigation ticket](../dashboard-design/issues/09-navigation.md)._

## Notes

- **Origin (owner, 2026-12-06).** The owner saw that the New Game dialog sets only the World and the Persona, and that a Game cannot be named at create. A review of the Game tab on 2026-12-06 confirmed both and found more: [the Game tab review](assets/game-tab-review/report.md), with its screenshots in `assets/game-tab-review/`. It ran at `055aeb3c`, in one context, not with the two isolated agents of the critique method, so its 21/40 score does not compare with other scores.
- **Scope (owner, charting).** The review's groups A (one Game settings form for create and edit, and Reset) and B (manage the Game from the Game tab) are in. Its groups C to F are out (see Out of scope).
- **The border with [Dashboard design](../dashboard-design/map.md) (owner, charting; changed 2026-12-08).** This map owns the Game settings dialog, Reset, and what the screen shows after a create, a switch or a reset. Where the Game management controls live went back to Dashboard design's navigation ticket on 2026-12-08 ([ticket 10](issues/10-decide-where-game-management-lives.md)). Dashboard design keeps the tab grouping, what a released player sees, and the visual style. This map uses the current look, and `DESIGN.md` restyles it later.
- **Commits on this branch (owner, 2026-12-06).** A build ticket commits on `game-management` without asking, once its `/simple-after-plan` pass (with the full gate and the retro) is done. Then the next ticket starts. Nothing is pushed.
- **Merge into `main` (owner, 2026-12-06).** The branch merges into `main` only after the owner approves the merge. Commits on the branch need no approval.
- **Build briefs: prove every carried value (retro, 2026-12-06).** A red first run proves only its first failed assert (retro bucket ticket 147). So a build brief asks for a temporary mutation per value a test says is written or kept: each value must differ from the World default, the Mode's preset set and the stored value. Ticket 07's brief named only the presets and the checkbox; the reviews then found two Perspective asserts that could not fail. A comment pass also deleted reason comments twice (tickets 02 and 07); the coordinator reads its deleted list before accepting.
- **Decided at charting (owner, 2026-12-06).**
  - The map decides, then builds. A design ticket only decides. A kept decision gets a build ticket on this map. A build ticket changes behaviour test first, and ends with `/simple-after-plan` and the full `python build.py` with the browser tier.
  - One Game settings form serves the create and the edit. It is a dialog with Save and Cancel, because `docs/diataxis/reference/frontend/dashboard.md` puts a form that waits for a Save in a dialog.
  - The name at create is optional. An empty name gives the generated name, as today.
  - Reset keeps the name and the Game settings. It replaces only the story.
  - The Game settings form includes "Generate options after each narration" (`options_always_on`), with the World's value as its default, like Narrator Mode and the posture. As of `055aeb3c`, a Game copies the World's value at create (`src/application/games/catalogue.rs:294`), and nothing can change it afterwards.
  - The Persona stays fixed after create. The owner wants it changeable in principle, but a later effort about Characters and Personas owns that.
  - The first start keeps its auto-made Game. Only the default World of the New Game dialog changes.
  - The owner picks the look of the Game menu from 2 or 3 screenshot versions (a prototype ticket).
- **One branch (owner, 2026-12-06).** All work of this map, the ticket answers and the map edits included, lands on the branch `game-management`, made from `main` at `89e9b4a5`, in the worktree `/workspace/worktrees/chronicler-engine/game-management`. Rebase on `main` often. The branch merges at the end of the map.
- **Probe server.** `/chronicler-ui-investigator`. A design session sends no Action: a turn costs money. Use a stub Connection where a turn is needed, as the review did.
- **Skills.** `/grilling`, `/domain-modeling` (a name that reaches product copy is a `CONTEXT.md` decision), `/impeccable`, `/prototype`, `/chronicler-ui-investigator`, `/simple-after-plan`. Read `docs/diataxis/reference/frontend/dashboard.md` and `docs/specs/browser_games.md` first.

## What already exists (checked at `055aeb3c`, plan review 2026-12-06)

- **One home for the Game commands.** `GameCatalogue` in `src/application/games/catalogue.rs` holds `create_game`, `switch_game`, `rename_game`, `set_posture`, `switch_mode`, `set_preset_selection` and `reset`. Every setting change goes through `GameWriter::save_config` (`src/application/generation/gate.rs`) with one `ConfigChange` (`src/domain/model/game.rs`). A Save of the whole form fits one new `ConfigChange`, so it is one write.
- **One builder for a new Game.** `GameCatalogue::new_game_request` builds `NewGame` from the World's defaults. `create_game` and `reset` both call it. A create with Game settings and a Reset that keeps them are two callers of one change: build `NewGame` from a given settings value.
- **The Display name at create.** `NewGame` has no Display name. `NewGame::display_name` derives it from the generated name, and each storage backend writes it (`src/adapters/driven/storage/transaction.rs`). A name at create adds one optional field there.
- **Switching Mode refills the presets.** `switch_mode` replaces the three mode-tagged presets with the Mode's bundle, and moves the Perspective when it was the old Mode's default. `set_preset_selection` refuses a preset that the Game's Mode does not allow. The form must apply these rules in the same order.
- **"Generate options after each narration".** A Game copies `options_always_on` from the World at create. No `ConfigChange` variant, setter or route changes it afterwards. The World editor's label is in `src/adapters/driving/http/worlds/templates/worlds.rs:106`.
- **Reset makes a new Game.** `GameWriter::replace` creates a new Game and deletes the old one, so the Game id changes. The generated name is new; only the Display name can be kept.
- **The opening comes from the first Scenario.** `GameWriter::opening_message` uses `WorldCard::default_scenario`, which is the first Scenario. A Game does not store its Scenario. No shipped World has more than one Scenario (`redmist_estate`: `bodyguard_intro`; `test`: `test_intro`).
- **The test World is shipped data.** `data/worlds/test` ("Test Realm") is also used by `src/test_support/fixtures.rs` and the browser stub server (`tests/test_utils/`), so moving it out of `data/` breaks tests.
- **Corrections (ticket 01, 2026-12-06, at `3eb07c01`).** These supersede parts of the lines above, which stay as written. A config save raises the engine-wide `games` number, which moves the revision, so no new change kind is needed. There is one storage backend, so the Display name at create is one `INSERT`. `delete_preset` refuses a preset that a Game uses, so a stale preset needs a hand-edited database. `create_game` has a second caller, `src/bootstrap/init_game.rs:18`. `save_config` refuses only an Autoplay holder, not a single Job.
- **Correction (ticket 05, 2026-12-06, at `89e9b4a5`).** This supersedes the test-World line above, which stays as written. Moving `data/worlds/test` out of `data/` breaks no test: the test suite and the browser stub build their own test World in code. Only a developer's `--world test` breaks. The New Game dialog has no default rule: `list_worlds` and `list_personas` have no `ORDER BY`, so the order follows the order the folder was read in.
- **Existing browser scenarios.** `docs/specs/browser_games.md` 27.4 to 27.7 cover the rename dialog and the New Game dialog. A change of those dialogs changes these scenarios.

## Failure modes

| Failure | Effect | Handling |
|---|---|---|
| The player saves the settings form while an Autoplay run holds the Game | `save_config` answers Still thinking | The form keeps its values and shows the reason, as the dashboard rule for a failed save says. Ticket 03 decides whether Save is disabled during a run |
| The form changes the Mode and a preset in one Save | The chosen preset may not fit the new Mode | One write applies the Mode, then checks the presets against it, and refuses the whole Save with a reason |
| A create with Game settings fails | The previous Game must stay active | `create_game` already moves the pointer only after the create lands; keep that order |
| A Reset that keeps the settings meets a preset that was deleted since | The new Game would point at a missing preset | Only through a hand-edited database. Reset keeps the id and does not refuse, as `set_preset_selection` does for an unchanged id ([ticket 01](issues/01-find-the-server-changes.md)) |
| The default World rule hides the test World | The browser stub tests pick a World by its place in the list | Ticket 05 checks `tests/test_utils/` before choosing the rule |

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

- [Find the server changes for New Game, the Options setting and Reset](issues/01-find-the-server-changes.md) — one new `ConfigChange` for the whole form, one Save route replacing the mode, posture, presets and rename routes, `NewGame` gains an optional Display name, Reset reuses `new_game_request`; no gate change; seven product questions passed to the form ticket (2026-12-06, at `3eb07c01`).
- [Reset keeps the name and the Game settings](issues/02-reset-keeps-name-and-settings.md) — built: a Reset keeps the Display name and the Game settings; the code gained a `GameSettings` value that the form build reuses; `CONTEXT.md` gained **Game settings** (2026-12-06, branch `game-management`).
- [Decide the contents of the Game settings form](issues/03-decide-the-game-settings-form.md) — fields and order, World defaults refilled on a World change, presets under "Advanced", no empty name in edit, Save disabled in an Autoplay run, Mode-limited preset lists; the dialog replaces the posture strip and the Rename dialog (owner, 2026-12-06).
- [Choose the default World of the New Game dialog](issues/05-choose-the-default-world.md) — the active Game's World first, then by name; Personas by name (owner, 2026-12-06).
- [Choose the look of the Game menu and the settings dialog](issues/04-choose-the-game-menu-look.md) — version A: the Display name in the header opens the Game menu; Rename opens the settings dialog, no edit in place (owner, 2026-12-06).
- [Build the Game settings commands](issues/07-build-the-game-settings-commands.md) — built: a create takes an optional Display name and Game settings; `POST /games/:id/settings` saves the Display name and every Game setting in one write and stores exactly what the form sends (no preset swap or Perspective move on a Mode change, so the dialog does it); one Display name rule; "config" renamed to Game settings in the code, the gate model words left for ticket 08 (2026-12-06, branch `game-management`).
- [Build the Game settings dialog](issues/08-build-the-game-settings-dialog.md) — built: one dialog for New Game and the Game settings; the posture strip, the Rename dialog and the mode, posture, presets and rename routes are gone; each Games row has Rename and Settings (ticket 09 decides whether both stay); a Mode change sets the new Mode's presets and default Perspective; the gate model says "Game settings" (2026-12-06, branch `game-management`).
- [Build the default World and the list order](issues/06-build-the-default-world-and-list-order.md) — built: storage lists Worlds and Personas by name (case of A–Z ignored, key breaks ties), so the Worlds tab and the `--world` fallback follow; `GameCatalogue::worlds_for_new_game` puts the active Game's World first in the New Game dialog (2026-12-06, branch `game-management`).
- [Build the Game menu on the Game tab](issues/09-build-the-game-menu.md) — built: the Display name in the header opens the Game menu (version A): World · Persona and Mode · Perspective · Tense, Rename, Game settings, New Game, three saved Games to switch to, All saved Games, Reset; a create, a switch or a reset shows the Game tab, a refused one keeps the tab; the Games tab rows keep Rename and Settings, because the menu reaches only the active Game (2026-12-07, branch `game-management`).
- [Decide where Game management lives in the dashboard](issues/10-decide-where-game-management-lives.md) — no Game management shortcut on the Game tab for now; the Game menu goes (ticket 11); the Games tab stays the one place; the Destination changed; the findings and five open questions went to Dashboard design's navigation ticket (owner, 2026-12-08).
- [Remove the Game menu](issues/11-remove-the-game-menu.md) — built: the header is plain text again; a create, a switch or a reset from the Games tab still shows the Game tab (2026-12-08, branch `game-management`).

- [Fix the settings dialog findings of the visual review](issues/12-fix-the-settings-dialog-findings-of-the-visual-review.md) — built: a disabled Save is dimmed, an open dialog follows the Autoplay run of its Game, and the action row stays in view (2026-12-08, branch `game-management`).
- **The final `/impeccable critique` (2026-12-08, at `70806e6c`, two isolated agents, 24/40).** It no longer finds P1-2 or P2-1, so the Destination is met. Snapshot: `.impeccable/critique/2026-12-08T21-11-39Z__assets-index-html.md`. Its two P1 findings (Reset is an unlabelled icon; the Game settings are far from the story) and the generic Games list are questions of [Dashboard design's navigation ticket](../dashboard-design/issues/09-navigation.md). The 21/40 of the first review is not comparable (one context).
- [Fix the findings of the final critique](issues/13-fix-the-findings-of-the-final-critique.md) — built: one reading measure, a hint under Narrator Mode, "Saved" on the Games row after a Save, placeholder contrast, "Game" in the Delete confirm (2026-12-08, branch `game-management`). The Games row findings went to Dashboard design's navigation ticket; the cycle field and the Narrator Mode explanation are one-off issue 70 on `main`.

## Not yet specified

- **The merge into `main`.** It waits on the owner's approval.

- **Follow-ups from the branch review (2026-12-07).** Found in the end-to-end review of the branch, and deferred:
  - `Game` holds its Game settings as loose fields beside `GameSettings`, so the two shapes are kept in step by hand (`GameSettings::of_game`, `PresetSelection::of_game`, `Game::set_active_preset_id`). The fix makes them one field of `Game`, about 57 call sites. Do it together with one list of the Game settings columns for the `INSERT` and the `UPDATE` in `src/adapters/driven/storage/transaction.rs`.
  - **Game menu** is in product copy, but `CONTEXT.md` has no entry for it. [Ticket 10](issues/10-decide-where-game-management-lives.md) decides whether the menu stays, so it owns the entry. Closed 2026-12-08: the menu goes ([ticket 11](issues/11-remove-the-game-menu.md)), so no entry is needed.
  - The owner dropped the create without Game settings over HTTP: `POST /games` always takes the full Game settings, and only the auto-made Game at first start uses the World's defaults (owner, 2026-12-07; built in the review fixes).

- **The final check.** A new `/impeccable critique` of the Game tab, once the last build ticket exists. The coordinator session runs it, starting its two isolated agents itself: a sub-agent cannot start sub-agents, so a delegated critique runs in one context and its score does not compare (retro, 2026-12-06; retro bucket ticket 99).

## Out of scope

- **Choosing the Scenario of a new Game** (owner, plan review 2026-12-06): no shipped World has more than one Scenario, and a Game does not store its Scenario, so Reset could not keep it without a new column. It returns when a World has more than one Scenario.
- **Changing the Persona of a Game** (owner, charting): a later effort about Characters and Personas.
- **Failed turns and Retry** (owner, charting): [issue 58](../../issues/pending/58-feature-a-failed-turn-gives-the-action-back.md).
- **A first-run screen without an auto-made Game** (owner, charting): the first start keeps its auto-made Game.
- **The multi-line Action input, a mark on a guided Narration and the dialog copy** (charting): Dashboard design tickets 07 and 11 and its copy pass.
- **The hidden earlier Messages of the story log** (charting): issues 19 and 23.
- **The phone layout** (charting): a later effort. No decision here may block it.
