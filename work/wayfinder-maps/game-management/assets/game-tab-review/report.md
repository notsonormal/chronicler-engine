⚠️ DEGRADED: single-context (no sub-agent tool in this session, so Assessment A and Assessment B of the Impeccable critique ran one after the other in one context)

# Game tab review: what is missing, and what to add

Worktree `game-screen-review` at `055aeb3c`. Probe server on port 3071 with its own DB (`db/chronicler_3071.db`), 1280×800. Shots are in this folder. I made 3 real Narrator turns on the configured OpenCode Go Connection: two Actions and one `/options`. After that I added a Mock Connection (`review-mock`) and put it in the Narrator and Quantifier slots of the probe DB. All other turns used it: one Autoplay run of 30 Cycles, Retry, `/guide`, `/impersonate`, and a Retry of an opening Narration. One Ollama Connection gave a known failed turn. The Mock answers are not JSON, so the Quantifier and the Story memory fail on every Mock turn. The failure banner in shots 11–20 comes from that, and it is not a finding.

Labels: **known** means I saw it on screen or read it in the code. **Inferred** means I concluded it from the code or the docs and did not test it.

## 1. The two owner observations

### Observation 1: "The New Game dialog on the Game tab only lets you set the World and the Persona"

**Verdict: partly right.** What the dialog holds is correct. Where it is, is not.

- **The dialog is on the Games tab, not on the Game tab (known).** The Game tab has no New Game control. A DOM check of `#game-tab` and `#header` found only Edit, Save, Cancel, the Swipe buttons, Send and Autoplay. The New Game button is at `src/adapters/driving/http/games/templates/games.rs:77`, inside the Games panel. Shots: `01-game-tab-first-load.png`, `02-games-tab.png`.
- **The dialog sets the World and the Persona only (known).** See `03-new-game-dialog.png` and the template at `games.rs:146-185`. The form posts `world_key` and `persona_key` (`CreateGameForm`, `src/adapters/driving/http/games/handlers/games.rs:117-128`). `GameCatalogue::create_game(world_key, persona_key)` (`src/application/games/catalogue.rs:41`) copies the Narrator Mode, the Perspective, the Tense, the four presets and `options_always_on` from the World and the settings (`new_game_request`, `catalogue.rs:268-296`).
- **You can change the settings only after the create, and only on the Games tab (known).** The Mode, Perspective, Tense and preset selects are at `games.rs:195-247`.
- **Two settings of a Game cannot be changed at all, before or after the create (known).**
  - **The Scenario.** A new Game always starts on the first Scenario of its World (`WorldCard::default_scenario`, `src/domain/model/world.rs:61`). The engine stores the World's `default_scenario_id` but never reads it. Redmist Estate has only one Scenario today, so nobody notices yet.
  - **Options always on.** The Game copies `options_always_on` from its World (`catalogue.rs:294`). No route and no control changes it for one Game.

### Observation 2: "No way to set the name of a Game when creating it, and maybe no way to rename it from the Game tab"

**Verdict: confirmed, and slightly worse than you said.**

- **No name at create (known).** `CreateGameForm` has no name field. The engine makes a generated name and a Display name such as "Redmist Estate — 06 Dec 2026 (2)" (`catalogue.rs:51`, `NewGame::display_name`).
- **No rename on the Game tab (known).** The header shows the Display name as plain text (`src/adapters/driving/http/templates.rs:16`). The Rename button (`games.rs:50`, used at lines 62 and 93) and its dialog (`04-rename-dialog.png`) exist only on the Games tab. To rename the Game you are playing, you must leave the story, open Games, press Rename and come back.
- **New: Reset throws the chosen name away (known).** I renamed Game 2 to "The phone and the bodyguard", set its Tense to Present, and pressed Reset. The new Game was called "Redmist Estate — 06 Dec 2026 (2)" again, with Tense Past (`16-after-reset-name-and-tense-lost.png`). The cause: `GameCatalogue::reset` builds the replacement from the World defaults (`catalogue.rs:229-266`, through `new_game_request`).

## 2. Findings, ranked

Severity follows the Impeccable scale. **P1** makes the task hard or confusing. **P2** is an annoyance that has a workaround. **P3** is polish. I found no P0. "Server work" means a change in `src/application/` or in a route, not only in a template, the CSS or the JS.

### P1-1. After a failed turn, the visible Retry rewrites the player's Action, and the real fix is hidden

- **What the player sees (known).** The Narrator call fails. The typed Input stays as the last Message, with its Retry button. The status line says "The language model could not be reached." and offers Details (`18-narrator-failure.png`). A player who presses Retry expects "try again". But Retry on a typed Input makes the narrator write a **new Input swipe**: the model rewrites the player's own Action (`docs/specs/swipe_new.md`, Scenario 22.2). The step that actually asks again for the Narration is Send with an empty Action input. I tested this: the empty Send answered "I follow Carla to the study." Nothing on the screen says so.
- **Why it matters.** This breaks Principle 3 (ready for a stranger). It also breaks the dashboard's own rule that a failure line "names only a remedy the dashboard offers" (`docs/diataxis/reference/frontend/dashboard.md`, Failures and Health), because this line names no remedy. It is the most common failure, and every turn costs money. SillyTavern players expect Regenerate on their own last message to redo the reply, not their message.
- **Proposed change.** When the last Message is an Input that has no answer, the status line names the remedy, and one control does it ("Narrate again" or similar, the name needs a `/domain-modeling` pass). Then decide with the owner what Retry on a typed Input means. One option is to show it as a separate action, such as "Rewrite my Action", and not as the default Retry icon.
- **Server work: yes.** The failure line comes from `GenerationFailureKind::line` (`src/domain/model/state/generation_status.rs:26`). The status display needs a control rendered from the state of the last Message. Retry of an Input is a glossary entry, so its meaning is an owner decision.
- **Size:** M.

### P1-2. The New Game dialog sets only the World and the Persona

- **What the player sees (known).** Two selects (`03-new-game-dialog.png`). The World's description is only a `title` tooltip on each `<option>`. The Persona has no description. The player does not see the Mode, the Perspective or the Tense the Game will use. The player cannot name the Game or pick a Scenario. To play in Present tense or in Interactive Fiction, the player must create the Game, find the Games tab, and change the selects after the opening Narration is already written.
- **Why it matters.** Principle 1 (the story comes first): the opening Narration is written before the player can choose how the story is told. Principle 3: a stranger cannot see what they are starting. In Marinara Engine and SillyTavern, a new chat starts from a card with its greeting and its settings in view.
- **Proposed change.** One "Game settings" form that serves the create and the edit. It holds: Display name (empty = generated), World, Persona (fixed after the create, per `CONTEXT.md`), Scenario (only when the World has more than one), Narrator Mode, Perspective, Tense, Options always on, and the four presets under an "Advanced" disclosure. The World's choice fills the defaults, and the player can override them.
- **Server work: yes.** `create_game` takes a settings value, not two keys. `NewGame` takes an optional Display name and a Scenario id, and `default_scenario` honours that id. The preset/mode check of `set_preset_selection` must run at the create too. A setter and a route for `options_always_on` are needed.
- **Size:** M.

### P1-3. The Game tab cannot manage its own Game

- **What the player sees (known).** The header shows the Display name as plain text. The Game tab has no Rename, no Game settings, no New Game, no switch and no Reset. All of them are on the Games tab (`02-games-tab.png`). After "Start New Game", the dashboard **stays on the Games tab** (`15-after-create-stays-on-games-tab.png`). The only sign that something happened is the header text. The player must find the Game tab by hand to read the new opening.
- **Why it matters.** Principle 1: every Game-level change takes the player out of the story. Principle 3: a stranger does not connect "Games" (plural) with "change how this story is told".
- **Proposed change.** Make the Display name in the header a control, or add a small Game menu next to it, with Rename, Game settings (the P1-2 form in edit mode), New Game, Switch Game and Reset. After a create, a switch or a Reset, show the Game tab. Keep the Games tab as the list.
- **Server work: none.** The fragments and routes exist (`/fragment/games/new`, `/fragment/games/:id/rename`, the posture routes). The settings form for edit needs a dialog fragment. Today the posture controls are an auto-saving strip, and `docs/diataxis/reference/frontend/dashboard.md` says a form that waits for a Save goes in the edit dialog, so this is a design choice to make. This finding touches map ticket `dashboard-design/09-navigation`.
- **Size:** M.

### P1-4. The story log hides every Message older than the newest 50, and says nothing

- **What the player sees (known).** After 30 Autoplay Cycles, the story log starts at Message 15. Messages 1–14, including the opening, are gone, and no marker says that earlier Messages exist (`12-long-log-top-of-window.png`). The cause: `STORY_WINDOW_SIZE = 50` (`src/application/games/view_query.rs:21`).
- **Why it matters.** PRODUCT.md says play is a long reading session, and `CONTEXT.md` says "The story that the player reads keeps every Message". Today a player cannot reread how the story began.
- **Proposed change.** This is already tracked in `work/issues/pending/19-story-scroll-back.md` and `23-story-log-earlier-messages-investigation-plan.md`. A small step can come first: a line at the top of the log, such as "14 earlier Messages are not shown".
- **Server work:** the marker needs a count, so a small read (S). Scroll-back is M–L, with a cursor read that already exists (`StoryReads::entries(before)`).

### P2-1. Reset discards the Display name and the Game settings, without warning

- **What the player sees (known).** See observation 2 and `16-after-reset-name-and-tense-lost.png`. The confirm only says "All progress will be lost." Reset is a red icon with no text, on the Games tab only (`games.rs:63`).
- **Why it matters.** Principle 3. A player who tuned Mode, Tense and presets loses them without being told.
- **Proposed change.** Reset keeps the Display name, the Narrator Mode, the posture, the presets and Options always on. It replaces only the story. If the owner prefers a fresh start, the confirm says so. Put Reset in the Game menu of P1-3.
- **Server work: yes.** `reset` builds `NewGame` from the old Game's config, not from `new_game_request`.
- **Size:** S.

### P2-2. The first run gives a stranger no choice and no orientation

- **What the player sees (known).** A new DB with no Game still opens on an auto-made Redmist Estate Game as Julian (`14-fresh-db-opens-a-made-game.png`, `src/bootstrap/init_game.rs:18`). Nothing says who you play, what Redmist Estate is, or that `/` opens commands. When the player does open New Game, the first World is "Test Realm" and the second Persona is "Test Player". These are the UI-test fixtures from `data/worlds/test/` and `data/personas/test_player.json`, and the dialog chooses Test Realm by default (`03-new-game-dialog.png`).
- **Why it matters.** Principle 3, and the public-release goal in PRODUCT.md.
- **Proposed change.** On the first run (no Game yet), the Game tab shows the P1-2 form as its empty state, with the World description and the Persona's name and description, and not an auto-made Game. Keep the test World and Persona out of the shipped data or out of the list. This is the fog item "The first view of a new Game, and help for a stranger" in `work/wayfinder-maps/dashboard-design/map.md`.
- **Server work: yes** for boot (it must allow "no active Game") and for keeping the fixtures out of release data. **Inferred:** the Game tab with no active Game renders, but I did not see it, because boot always makes a Game.
- **Size:** M.

### P2-3. The options dock covers the end of the newest Narration

- **What the player sees (known).** After `/options`, the dock takes about 150 px from the story log. The log does not move to its bottom. The end of the newest Narration and its Swipe and Retry controls are out of view (`10-options-dock.png`; measured 149 px under the visible area). The next Autoplay run then does not follow either, because the log is no longer at its bottom (`11-autoplay-running.png`). No "jump to the newest" control exists.
- **Why it matters.** Principle 1. The player picks an Option without seeing the end of the text the Option answers.
- **Proposed change.** When the dock opens or closes, keep the bottom of the log in place if it was at the bottom before. Add a "newest ↓" control while the log is not at its bottom.
- **Server work: none** (`assets/dashboard-story-log.js`, `assets/dashboard-action-area.js`, CSS).
- **Size:** S.

### P2-4. The Action input is one line

- **What the player sees (known).** A two-sentence Novel-mode Action scrolls sideways in a single-line `<input type="text">` (`19-long-action-single-line.png`, `assets/index.html:127-140`). You cannot type a new line.
- **Why it matters.** Principle 1. In Novel mode the player writes prose. SillyTavern and Marinara players expect a textarea that grows, with Enter to send and Shift+Enter for a new line.
- **Proposed change.** An auto-growing textarea with a capped height, Enter sends, Shift+Enter adds a line. The slash palette and the draft-Game rules move with it. Also check what a multi-line text does to the text check preview. This belongs in map ticket `dashboard-design/07-the-action-area`.
- **Server work: none (inferred).** `/action` takes any text. The browser specs and the tests that name `input[name="command"]` change.
- **Size:** S–M.

### P2-5. An empty Send means "continue", but the screen does not say so

- **What the player sees (known).** Send with an empty Action input starts a paid continuation Narration (`docs/specs/actions.md`, Scenario 1.5). After `/impersonate`, the Impersonate Input is saved as a Message, and the player must press an empty Send to get the answer (`17-impersonate-input.png`). The placeholder says only "Enter an action...".
- **Why it matters.** Principle 3. It is also the hidden remedy of P1-1. SillyTavern has the same behaviour, but it shows it with a "Continue" item.
- **Proposed change.** While the Action input is empty, the Send button reads "Continue", or the placeholder says "…or press Send to let the story continue".
- **Server work: none.** The page knows when the input is empty. Two rules apply: no script may write `disabled`, and the server renders the button. So the label must come from CSS (`:placeholder-shown`) or from a second label element.
- **Size:** S.

### P2-6. The Game tab does not say which Game you are playing

- **What the player sees (known).** The Game tab shows the Display name, and nothing more: no Persona, no World, no Narrator Mode, no Room name. Map ticket `dashboard-design/08-the-visual-sidebar` already covers the Room and the Persona. What I add: put the Persona, the World and the Mode in the Game menu of P1-3, so the "who and where" answer lives next to the controls that change it.
- **Server work:** none (S), or as ticket 08 decides.

### P3-1. Saved Game rows show only a name, a World and a Persona

The rows do not show when you last played, how many Messages the Game has, or its last line (`02-games-tab.png`, `15-…png`). With 50 Games on a page, generated names such as "Redmist Estate — 06 Dec 2026 (3)" are hard to tell apart. The SillyTavern chat list shows the date, the message count and the last message. **Server work:** a small read (S).

### P3-2. A guided Narration does not show its direction

After `/guide`, the Narration has no sign that it was steered, or by what. **Inferred:** the redo already keeps the stored inputs of the Swipe (`docs/specs/swipe_new.md` 22.3–22.5), so this is a render change. It fits map ticket `dashboard-design/11-entry-to-llm-message`. Size S.

### P3-3. The dialogs use different copy

- The headings differ in case: "Rename game" against "New Game" (`04-…png`, `03-…png`).
- The rename field has an `aria-label` and no visible label.
- The World/Persona labels and their selects are not aligned (`03-…png`).
- The dock label is in lower case: "options — pick one, or type your own" (`10-…png`).
- The slash palette writes "persona" in lower case. The earlier critique also found this, and it is still open.

**Server work:** none. Size S. Do it in the copy pass of the dashboard-design map.

### Already tracked: confirmed again, no new ticket

- **A generation is visible only as a small status line at the bottom right** (`05-generating.png`). Map tickets 05 and 06. The typed Input does show at once (`07-generating-input-shown.png`).
- **No Stop for a single Job.** Map ticket 06.
- **Autoplay has the same weight as Send, starts with no confirm, and its budget has no label.** Map ticket 07.
- **No keys for Swipe or Retry**, and every Edit button comes before the Action input in the tab order (16 stops before it in a 5-Message Game). Map ticket 10.
- **The reading measure is too wide.** The detector still reports about 133 characters per line (`detect.json`, `#entry-66 > span.text > p`). Earlier critique, P1.
- **The Narration does not stream.** `work/issues/pending/30-feature-stream-the-narration-to-the-screen.md`.

## 3. Heuristic scores (single-context, so do not compare them with the 23/40 of the earlier critique)

| # | Heuristic | Score | Main issue |
|---|---|---|---|
| 1 | Visibility of system status | 2 | Small status line. Create gives no feedback (P1-3). |
| 2 | Match with the real world | 3 | `CONTEXT.md` words are used. Some engine words remain. |
| 3 | User control and freedom | 2 | Settings fixed at the create. Reset discards them (P1-2, P2-1). |
| 4 | Consistency and standards | 3 | Dialog copy (P3-3). Retry means two things (P1-1). |
| 5 | Error prevention | 2 | Retry on a failed Input rewrites the Action (P1-1). |
| 6 | Recognition over recall | 2 | Empty Send = continue is hidden (P2-5). No Game identity on the Game tab. |
| 7 | Flexibility and efficiency | 2 | Slash palette exists. No Game menu, no keys. |
| 8 | Aesthetic and minimalist design | 3 | Calm layout. The dock covers the text (P2-3). |
| 9 | Error recovery | 1 | The failure line names no remedy (P1-1). |
| 10 | Help and documentation | 1 | No first-run help (P2-2). |
| **Total** | | **21/40** | **Acceptable** |

## 4. What is good: keep it

- **Swipes on the last Message, with Retry where the next Swipe would be.** This is compact and family-familiar. Retry on the opening Narration makes a new opening Swipe, which works like SillyTavern's alternate greetings (known, tested).
- **The typed Input shows in the story at once, before the Narration** (`07-…png`). The Input stays after a failure, so the player's text is never lost.
- **Options send on one click, and the pencil puts an Option in the Action input for editing first.** This is the right pair for Interactive Fiction play.
- **The slash palette** is a real ARIA combobox with short descriptions (`09-…png`).
- **The failure line keeps its raw text behind Details**, and the Input stays. Only the remedy is missing.
- **The Room heading in the story** ("Front Gates") is engine state inside the story.
- **Dialogs keep the player's draft through a screen load** (specs 27.4 and 27.6). The P1-2 form can reuse this as it is.

## 5. Suggested tickets

**Group A: one Game settings form (shared design, build together).** A1–A3 use one form and one server value. Design it once. A4 and A5 use the same settings value, so they belong to this group too.

- A1. Game settings form, used for New Game and for editing the active Game (Display name, Scenario, Narrator Mode, Perspective, Tense, Options always on, presets)
- A2. New Game takes a Display name and the settings (server: `create_game` takes a settings value, `NewGame` takes a Display name and a Scenario)
- A3. A Game picks its Scenario (server: honour the Scenario id or `default_scenario_id`)
- A4. Options always on can be set for one Game
- A5. Reset keeps the Display name and the Game settings

**Group B: the Game from the Game tab (needs A1; touches map ticket 09).**

- B1. A Game menu on the Game tab header: Rename, Game settings, New Game, Switch Game, Reset, plus the Persona, World and Mode
- B2. Create, Switch and Reset open the Game tab
- B3. First-run Game tab: choose the World and the Persona, with no auto-made Game, and keep the test fixtures out of the list

**Group C: failed turns and the empty Send (shared copy and control design).**

- C1. A failed turn names its remedy and offers "Narrate again"
- C2. Decide what Retry on a typed Input means (grilling with the owner, glossary change)
- C3. An empty Send reads as "Continue"

**Group D: action area (fold into map ticket 07).**

- D1. A multi-line Action input with Enter to send and Shift+Enter for a new line

**Group E: story log reading.**

- E1. The story log stays at its newest Message when the options dock opens or closes, with a "newest" control
- E2. A marker for the earlier Messages that the story log does not show (a first step of issues 19 and 23)

**Group F: polish.**

- F1. Saved Game rows show the last-played time, the Message count and the last line
- F2. A guided Narration shows its direction (fold into map ticket 11)
- F3. Dialog copy and labels: heading case, the visible Rename label, alignment, the dock label (fold into the map's copy pass)

## 6. What I could not check, and why

- **The Game tab with no active Game.** Boot always makes or resumes a Game (`init_game.rs`), and Delete refuses the active Game. So the UI cannot reach this state. I read the code paths, but I did not see the screen.
- **Retrigger and event Narrations.** The Mock Quantifier does not report Characters, so no Trigger fired. I did not spend real turns to fire one.
- **Interactive Fiction mode with Options always on.** I stayed in Novel mode. The Options came only from `/options`.
- **The text check preview.** Text Check is off in this DB, and I did not turn it on.
- **Phone width.** This was out of scope. The 1024×700 shot (`20-game-1024x700.png`) showed no new break.
- **The Impeccable critique snapshot in `.impeccable/critique/`.** This is a findings task with a fixed output path, so I did not write the snapshot. Questions skipped: the brief fixes the output, and the owner decides the next step.
