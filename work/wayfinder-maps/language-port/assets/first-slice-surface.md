# First slice surface: Chronicler to Go

Date: 2026-12-18. Commit: `ca95bdb3` (`git rev-parse --short HEAD`; working tree had unrelated `work/` edits).
Scope, line 1: start a Game in World **Death Flag**, in **Novel** Narrator Mode with Options off; send an Action; the model writes the **Narration** with streaming; it is saved; then the **Quantifier** runs and updates the Game state (Room, Characters present).
Scope, line 2: the Game stays busy until both steps finish. Swipes, Retry, story memory, Rewrite, Options and Triggers are out. The screen is today's **Game tab** only (story log, input box, status line), with today's dashboard JS and CSS reused unchanged; prompts use the real default presets in `data/prompt_presets/`.

## 1. Spec scenarios

Known: `docs/specs/` files start with a `# Feature Spec:` header, list their endpoints, then Gherkin scenarios headed `#### Scenario N: title` with `Given/When/Then` blocks; some files add `## Properties` and `## Scenarios of the properties`. Known: I list the scenarios that touch the slice's routes, screen, pipeline, or shared Game-tab controls. Scenarios confined to other tabs or wholly out-of-scope features (Worlds, Characters, Personas, Prompt Presets panel, Settings, Triggers, Rewrite, Options, Swipes, Autoplay, story memory, LLM Messages panel) are not enumerated scenario by scenario; they are out of scope.

Counts: **a = 127**, **b = 67**, **c = 197** (listed rows; total 391).

### (a) Fully in scope

| File | Scenario | Title |
|---|---|---|
| `docs/specs/actions.md:12` | 1 | Successful action produces exactly one narration and returns to Idle |
| `docs/specs/actions.md:26` | 2 | User input is persisted in history before the narration message |
| `docs/specs/actions.md:54` | 4 | Empty input produces a continuation narration without adding a player-input message |
| `docs/specs/actions.md:79` | 6 | A World without triggers produces narration with no event header |
| `docs/specs/actions.md:159` | 12 | A Narration that moves the player shows the room it arrives in |
| `docs/specs/actions.md:176` | 13 | A Narration that names the room the player is in shows no room |
| `docs/specs/actions.md:189` | 14 | A move between two map rooms with the same name shows no room |
| `docs/specs/actions.md:202` | 15 | A destination that no Room has adds a Room with its own description |
| `docs/specs/actions.md:215` | 16 | A destination that spells the name of an added Room moves the player into it |
| `docs/specs/actions.md:229` | 17 | The Narrator's next request shows the added Room the player stands in |
| `docs/specs/actions.md:243` | 18 | A free-text Action replaces `{{user}}` with the Persona's name on entry and leaves other template variables unexpanded |
| `docs/specs/actions.md:258` | 19 | Action in a non-existent room reports an error |
| `docs/specs/actions.md:269` | 20 | LLM transport failure reports an error |
| `docs/specs/actions.md:293` | 22 | A failed, cut, or unparseable quantifier answer still completes the action with the prior Character set |
| `docs/specs/actions.md:306` | 23 | An Action whose needed data is missing answers 500 with the missing-data line |
| `docs/specs/actions.md:319` | 24 | An Action with no Quantifier Agent completes with the prior Character set |
| `docs/specs/actions.md:333` | 25 | A delayed LLM response does not leave the Game busy |
| `docs/specs/actions.md:343` | 26 | Two clients POST the same Action at the same moment and one Action is accepted |
| `docs/specs/actions.md:355` | 27 | Three actions in sequence produce three player-input and three Narration messages |
| `docs/specs/actions.md:554` | 41 | With text check mode Disabled, `POST /action/check` sends the Action at once and shows no check result |
| `docs/specs/actions.md:565` | 42 | When the settings read fails, `POST /action/check` sends the Action without a check |
| `docs/specs/games.md:16` | 1 | Creating a game with valid world and persona answers nothing and makes the new Game active |
| `docs/specs/games.md:28` | 2 | Creating a game with an unknown world key returns 400 |
| `docs/specs/games.md:37` | 3 | Creating a game with an unknown persona key returns 400 |
| `docs/specs/games.md:62` | 5 | A create with an empty Display name gets the name generated from its stable name |
| `docs/specs/games.md:84` | 7 | A create with incomplete Game settings or a value the engine rejects answers 400 and makes no Game |
| `docs/specs/games.md:107` | 8 | An empty create form answers 400 and makes no Game |
| `docs/specs/games.md:132` | 10 | A new Game opens on the first Scenario when the World names no default |
| `docs/specs/games.md:461` | 36 | The New Game form lists the Worlds and the Personas and starts from the Game settings of the first World |
| `docs/specs/games.md:519` | 40 | The New Game form lists the World of the active Game first and the other Worlds by name |
| `docs/specs/games.md:529` | 41 | The New Game form lists the Worlds by name when no Game is active |
| `docs/specs/games.md:537` | 42 | The New Game form lists the Personas by name |
| `docs/specs/games.md:545` | 43 | A World option of the New Game form shows the World's name alone |
| `docs/specs/games.md:621` | 50 | A create with another World's World Persona answers 400 and makes no Game, while a free Persona plays in any World |
| `docs/specs/games.md:635` | 51 | The New Game form lists the chosen World's Personas first, hides other Worlds' Personas, and lists free Personas second |
| `docs/specs/games.md:649` | 52 | The New Game form shows the empty state and disables Start New Game when the chosen World offers no Persona |
| `docs/specs/games.md:659` | 53 | The New Game form does not open when the Personas cannot be read |
| `docs/specs/screen.md:123` | 8 | A screen load answers one template for each named part, in the order asked |
| `docs/specs/screen.md:134` | 9 | A missing, unknown or repeated part name answers 400 and renders nothing |
| `docs/specs/screen.md:144` | 10 | One part that fails to render fails the whole screen |
| `docs/specs/screen.md:172` | 12 | With no active Game the Game parts render empty and the other parts render |
| `docs/specs/dashboard.md:47` | 2 | The shell defines each referenced icon exactly once |
| `docs/specs/dashboard.md:150` | 9 | A status display that cannot read the Game answers with a failure line |
| `docs/specs/dashboard.md:160` | 10 | With no active Game, the status display answers Ready |
| `docs/specs/dashboard.md:276` | 19 | While a Job has not saved its typed Action, the story log ends with a pending Input row |
| `docs/specs/dashboard.md:301` | 20 | A failed narrator call of an Action stores nothing of the Action |
| `docs/specs/dashboard.md:315` | 21 | The narrator prompt of an Action is the prompt of the same Action already saved |
| `docs/specs/dashboard.md:361` | 24 | A status display read across the Failed-to-Busy transition never answers Idle |
| `docs/specs/dashboard.md:384` | 26 | The shell exposes a main landmark and a labelled command input |
| `docs/specs/dashboard.md:393` | 27 | Each static file of the shell asks the browser to revalidate, and an unchanged file answers 304 |
| `docs/specs/story_log.md:67` | 5 | Story-log fragment declares no log container |
| `docs/specs/story_log.md:89` | 7 | The story log shows the text while the analysis holds the Job |
| `docs/specs/story_log.md:116` | 10 | The story log of a long story ends at the last Message |
| `docs/specs/story_log.md:140` | 12 | In a long story the oldest entry of the story log shows its room |
| `docs/specs/story_log.md:199` | 17 | A new Game shows the World description above the opening Narration, and the prompt does not change |
| `docs/specs/story_log.md:213` | 18 | A World with an empty description shows no description block |
| `docs/specs/story_log.md:232` | 20 | The opening Narration and the World description show every image, local or remote |
| `docs/specs/story_log.md:256` | 22 | No image line of the opening Narration or the World description reaches a prompt |
| `docs/specs/story_log.md:270` | 23 | A Narration shows a link only to a web address |
| `docs/specs/story_log.md:292` | 26 | A Narration paragraph that starts with spaces shows as plain story text, not as a code block |
| `docs/specs/failure_display.md:18` | 1 | A degraded role raises the failure banner and clears on recovery |
| `docs/specs/failure_display.md:45` | 3 | The failure banner marks only a failed role as degraded |
| `docs/specs/failure_display.md:76` | 5 | A generation error clamps to one line with the raw text in the disclosure |
| `docs/specs/failure_display.md:85` | 6 | A failure kind picks its own clamped line |
| `docs/specs/failure_display.md:94` | 7 | A spent token budget clamps to its own line with the counts in the disclosure |
| `docs/specs/failure_display.md:104` | 8 | An empty answer keeps its own line and saves no text |
| `docs/specs/failure_display.md:119` | 9 | A contradiction after the text keeps the text and names its own line |
| `docs/specs/failure_display.md:132` | 10 | A failed save keeps its own line and saves nothing of the Action |
| `docs/specs/failure_display.md:144` | 11 | A prompt too long for the connection keeps its own line |
| `docs/specs/failure_display.md:156` | 12 | A Narration Connection with no API key shows the missing-key line |
| `docs/specs/failure_display.md:174` | 13 | An unreadable Game while the Job chooses a hook preset ends the Job with a failure line |
| `docs/specs/failure_display.md:187` | 14 | A read that fails in a Job shows the missing-data line with the name of its record |
| `docs/specs/failure_display.md:208` | 15 | A start state that cannot be read fails the request with the missing-data line |
| `docs/specs/failure_display.md:222` | 16 | A missing preset of the Narrator or of a hook shows the missing-data line that names the preset |
| `docs/specs/failure_display.md:240` | 17 | A failed state update shows the contradiction line and keeps the text |
| `docs/specs/failure_display.md:253` | 18 | A failure line that cannot be saved leaves the Game idle with no failure line |
| `docs/specs/failure_display.md:265` | 19 | A Job panic saves the internal-error failure line, frees the Game, and stores nothing of the Job |
| `docs/specs/failure_display.md:288` | 20 | HTTP 401, 402, 403, and 429 answers from the provider show cause-specific failure lines |
| `docs/specs/failure_display.md:308` | 21 | Unusable or cut Quantifier answers mark the Quantifier Degraded until a usable reading succeeds |
| `docs/specs/failure_display.md:348` | 24 | A failed call record write logs a warning and preserves the Job's original failure line |
| `docs/specs/failure_display.md:358` | 25 | A call that runs past the call timeout clamps to its own line with the times in the disclosure |
| `docs/specs/browser_dashboard.md:16` | 1 | Status display updates during generation |
| `docs/specs/browser_dashboard.md:93` | 8 | A failed screen load leaves the parts unchanged and shows the screen error |
| `docs/specs/browser_dashboard.md:105` | 9 | A generation error clamps to one line with a popover |
| `docs/specs/browser_dashboard.md:121` | 10 | A degraded role raises a status banner with its Details disclosure |
| `docs/specs/browser_dashboard.md:132` | 11 | Status-display changes are announced to assistive technology |
| `docs/specs/browser_dashboard.md:155` | 13 | The status display's open Details disclosure survives a load |
| `docs/specs/browser_dashboard.md:250` | 21 | A refused concurrent send keeps the typed command and reports in the notice |
| `docs/specs/browser_dashboard.md:263` | 22 | The action area shows its own state until the status display shows the send |
| `docs/specs/browser_dashboard.md:475` | 40 | A pending state ends when the screen shows the answer of its request |
| `docs/specs/browser_dashboard.md:519` | 44 | A notice stays until the next request, until a failing screen load works again, or until Close |
| `docs/specs/browser_dashboard.md:613` | 51 | The Action input keeps focus through a send |
| `docs/specs/browser_dashboard.md:643` | 54 | A failed Job gives the Action back to the Action input |
| `docs/specs/browser_dashboard.md:655` | 55 | Text typed during the Job stays after a failed Job |
| `docs/specs/browser_dashboard.md:664` | 56 | The pending Input row shows the Action, and the saved Messages replace it |
| `docs/specs/browser_dashboard.md:698` | 59 | Send switches icon, title and aria-label between Continue and Send |
| `docs/specs/browser_dashboard.md:790` | 66 | The unreachable banner stays visible without a dismiss control when Role failures are dismissed |
| `docs/specs/browser_screen.md:33` | 1 | A change loads the visible screen with one request |
| `docs/specs/browser_screen.md:43` | 2 | An unchanged answer loads nothing |
| `docs/specs/browser_screen.md:51` | 3 | A new server id loads the screen |
| `docs/specs/browser_screen.md:69` | 5 | A network error shows the Unreachable banner, and any answer clears it |
| `docs/specs/browser_screen.md:79` | 6 | A non-2xx answer of the ask shows in the screen error, and a good ask clears it |
| `docs/specs/browser_screen.md:90` | 7 | A hidden page does not ask |
| `docs/specs/browser_screen.md:100` | 8 | A page that becomes visible asks at once |
| `docs/specs/browser_screen.md:132` | 11 | Focus moves to a surviving row when a load removes the focused node |
| `docs/specs/browser_screen.md:153` | 13 | At page start the screen of the Game tab loads exactly once |
| `docs/specs/browser_screen.md:263` | 22 | No part of any tab holds a draft control |
| `docs/specs/browser_screen.md:272` | 23 | A load that skipped a control in flight records the stamp, and the end of the request loads again |
| `docs/specs/browser_screen.md:315` | 27 | A direct morph applies the keep rules |
| `docs/specs/browser_screen.md:345` | 30 | The action input clears when the screen shows the send, and only if it still holds the sent text |
| `docs/specs/browser_screen.md:388` | 34 | Each move of the revision loads the screen once while a request of a part runs |
| `docs/specs/browser_screen.md:401` | 35 | A wait for a stamp of another server ends only at a load that started after the wait |
| `docs/specs/browser_screen.md:412` | 36 | An answer that the page cannot read or show gives the screen error |
| `docs/specs/browser_screen.md:458` | 40 | An ask that gets no answer shows the Unreachable banner, and the next answer clears it |
| `docs/specs/browser_screen.md:469` | 41 | A load that gets no answer shows the Unreachable banner, and the next answer loads the screen |
| `docs/specs/browser_screen.md:481` | 42 | A load that keeps arriving loads the screen with no banner |
| `docs/specs/browser_screen.md:491` | 43 | A load that stops part way shows the Unreachable banner |
| `docs/specs/browser_story_log.md:95` | 9 | A text selection in the log survives a load |
| `docs/specs/browser_story_log.md:106` | 10 | Focus inside a log entry survives a load |
| `docs/specs/browser_story_log.md:117` | 11 | The story log is keyboard-scrollable |
| `docs/specs/browser_story_log.md:126` | 12 | A load that drops the oldest entry keeps the rest |
| `docs/specs/browser_story_log.md:158` | 15 | A load that appends an entry follows the log's bottom |
| `docs/specs/browser_story_log.md:168` | 16 | A load that appends an entry leaves a scrolled-up log alone |
| `docs/specs/browser_story_log.md:188` | 18 | The first load swap leaves the log at its bottom |
| `docs/specs/browser_story_log.md:224` | 21 | A picture that arrives after the swap keeps a bottom-pinned log at its bottom |
| `docs/specs/browser_story_log.md:234` | 22 | A picture that arrives after the swap leaves an unpinned log alone |
| `docs/specs/browser_story_log.md:244` | 23 | A load that adds the pending Input row follows the log's bottom |

### (b) In scope, with steps that touch out-of-scope parts

| File | Scenario | Title | Out-of-scope steps |
|---|---|---|---|
| `docs/specs/actions.md:40` | 3 | Action whose quantifier detects a Character fires the trigger | Trigger fire after Quantifier |
| `docs/specs/actions.md:66` | 5 | Action trigger continuation re-runs the quantifier and detects newly-present Characters | Trigger continuation and second Quantifier |
| `docs/specs/actions.md:93` | 7 | Repeat action against a one-shot trigger does not refire | Trigger repeats (one-shot check) |
| `docs/specs/actions.md:108` | 8 | A Region-scoped Trigger fires in any authored or added Room of its Region and not outside it | Region-scoped Trigger fire |
| `docs/specs/actions.md:121` | 9 | A load-only Trigger fires without an event Narration and only the first matching event Trigger writes one | Trigger loads and event Narration |
| `docs/specs/actions.md:134` | 10 | Keyed Lorebook entries anchor at real SQLite Message ids, load into Impersonate, and roll back across Swipes | Keyed lorebook load, /impersonate, Swipes |
| `docs/specs/actions.md:148` | 11 | Trigger loads enter the event Narration prompt and hold across Retrigger | Trigger-loaded lore and /retrigger |
| `docs/specs/actions.md:279` | 21 | Trigger narration failure preserves the main narration and reports an error | Trigger event Narration failure |
| `docs/specs/games.md:46` | 4 | A create with a Display name and Game settings makes a Game with those values | Interactive Fiction mode, Options on, non-default presets |
| `docs/specs/games.md:72` | 6 | A create with a preset that the chosen Narrator Mode does not allow is refused with the preset's name | Preset allowed-Modes validation |
| `docs/specs/games.md:120` | 9 | A new Game in a World with several Scenarios opens on one Swipe for each | Multiple Scenarios and opening Swipes |
| `docs/specs/games.md:143` | 11 | A new Game from a Scenario with fired Triggers starts with those Triggers marked fired | Scenario fired Triggers |
| `docs/specs/narrator_mode.md:12` | 1 | Creating a game in an Interactive Fiction world inherits its Narrator Mode, Perspective, Tense and prompt bundle | Interactive Fiction mode and prompt bundle |
| `docs/specs/screen.md:17` | 1 | Every POST route answers with the revision stamp | Every POST route, including out-of-scope routes |
| `docs/specs/screen.md:31` | 2 | The stamp of an answer is the stamp after its write | POST /games/:id/settings and /games/:id/switch |
| `docs/specs/screen.md:47` | 3 | A busy refusal answers 409 with the wait line and writes nothing | Busy refusal checks on swipe, retry, retrigger, rewrite, autoplay routes |
| `docs/specs/screen.md:71` | 4 | A stale Game header is refused on each Game-bound route | Stale-header checks on every Game-bound route |
| `docs/specs/screen.md:95` | 6 | A request without the header, or with the active Game, acts on the active Game | POST /history/:id (edit) |
| `docs/specs/screen.md:107` | 7 | A header that names no Game is refused, and a read ignores the header | POST /history/:id and /history/delete |
| `docs/specs/screen.md:160` | 11 | A screen carries the revision of the changes route, and a write moves it | POST /games/:id/settings |
| `docs/specs/screen.md:233` | 15 | A part whose read fails answers the failure of that read, not a configuration error | Other tabs: settings and llm-messages parts |
| `docs/specs/screen.md:244` | 16 | Each kind of failed request answers its status and one body | Errors of worlds, presets, connections, delete, reset |
| `docs/specs/screen.md:272` | 17 | A refusal names what was not done | Game-bound routes of all features |
| `docs/specs/screen.md:294` | 18 | The first line of a failed answer says what was not done | Errors of settings, history, worlds, connections, presets |
| `docs/specs/screen.md:336` | 20 | Each row of the words table words its route | Words table for every route |
| `docs/specs/screen.md:345` | 21 | The second line of a failed answer holds only the engine's text | Errors of text-check, LLM record, preset, world, connection, settings |
| `docs/specs/screen.md:367` | 23 | A form POST with no Content-Type answers 415 with the words of its route | POST /history/delete and /games/:id/settings |
| `docs/specs/screen.md:388` | 25 | A form test from another site is refused and calls no provider | Connection test and provider calls |
| `docs/specs/screen.md:414` | 27 | With no active Game, every Game-bound route answers 400 naming No active game | Every Game-bound route |
| `docs/specs/dashboard.md:16` | 1 | The status display answers with the label of a running Job, else the failure line, else Ready | Impersonate and story-memory labels share the status answer |
| `docs/specs/dashboard.md:168` | 11 | The action controls render More actions, Send and Autoplay enabled while the Game is idle | More actions and Autoplay controls |
| `docs/specs/dashboard.md:185` | 12 | While a Job runs, Stop replaces Send, More actions and Autoplay render disabled | Stop, More actions and Autoplay while busy |
| `docs/specs/dashboard.md:204` | 13 | A Game with a failure line is not busy, so its action controls render enabled | More actions and Autoplay controls |
| `docs/specs/dashboard.md:213` | 14 | With no active Game, the action controls render as for an idle Game | More actions and Autoplay controls with no active Game |
| `docs/specs/dashboard.md:223` | 15 | A status that cannot be read does not fail the action controls | Action controls of out-of-scope features |
| `docs/specs/dashboard.md:242` | 17 | While the writer before the narrator call runs, Stop replaces Send and More actions renders disabled | Story memory writer before narrator; Stop |
| `docs/specs/dashboard.md:342` | 23 | Send and More actions enable beside Stop after Quantifier and any Trigger finish, while Options or write ahead run | Options and write-ahead tail; Stop |
| `docs/specs/story_log.md:77` | 6 | Every icon-only control in the story log has an accessible name | Renders Edit, Delete, Retrigger and Swipe controls |
| `docs/specs/story_log.md:243` | 21 | A Narration, an Input and a Retry of the opening show no image | Includes Retry of the opening Narration |
| `docs/specs/failure_display.md:56` | 4 | The header carries the game name only, and the Settings panel renders its own role health | Settings panel role health |
| `docs/specs/room.md:82` | 6 | Quick walks to unknown places keep every added Room under distinct ids | GET /fragment/message/:id/room and GET /debug/state |
| `docs/specs/room.md:123` | 10 | Stored legacy added-Room ids survive a new added Room and remain walkable | GET /debug/state and /fragment/message/:id/room |
| `docs/specs/browser_dashboard.md:81` | 7 | The tab bar exposes a tablist and its panels | Activates the Settings tab |
| `docs/specs/browser_dashboard.md:145` | 12 | A new narration and a changed option set are announced once | Options dock change |
| `docs/specs/browser_dashboard.md:167` | 14 | A screen load that leaves generating restores Send | Stop control |
| `docs/specs/browser_dashboard.md:349` | 29 | Each request carries the Game that the page shows | Delete-last control |
| `docs/specs/browser_dashboard.md:360` | 30 | The page names a Game only when the screen shows it | Active Game switch happens in the engine |
| `docs/specs/browser_dashboard.md:397` | 33 | A check request shows Send as busy and leaves the Action input enabled until it ends | Check request and Send/busy controls |
| `docs/specs/browser_dashboard.md:410` | 34 | A Send while a check request runs is not sent twice | Check request dedupe |
| `docs/specs/browser_dashboard.md:421` | 35 | A load that lands during a check request renders the action controls as the server does | Busy screen parts include Stop and More actions |
| `docs/specs/browser_dashboard.md:432` | 36 | A check request writes no `disabled` on the action controls | Stop and More actions markup |
| `docs/specs/browser_dashboard.md:485` | 41 | A pending state ends at once when the engine does not take its request | Retry, retrigger and options requests |
| `docs/specs/browser_dashboard.md:504` | 43 | Request answers route by status and context and format line one and Details | Notice routing across forms and panels |
| `docs/specs/browser_dashboard.md:545` | 46 | No answer raises the Unreachable banner and nothing else | Row buttons, save-on-change controls, edit |
| `docs/specs/browser_dashboard.md:582` | 49 | A command names the Game that it was typed for | Engine switches active Game |
| `docs/specs/browser_dashboard.md:736` | 62 | A refused second send keeps the pending state of the accepted first send | Retry request |
| `docs/specs/browser_dashboard.md:748` | 63 | A preview send keeps its draft Game when the Action input was emptied | Text-check preview |
| `docs/specs/browser_dashboard.md:844` | 69 | While a Job runs before Send frees, Stop replaces Send and More actions is disabled | Stop and More actions while busy |
| `docs/specs/browser_screen.md:60` | 4 | A new active Game loads the screen and the page names it | Active Game changes via switch |
| `docs/specs/browser_screen.md:163` | 14 | A request asks at once when it ends | Requests named include Stop, Delete and Retrigger |
| `docs/specs/browser_screen.md:180` | 15 | A tab change empties the closing tab and loads the opening tab once | Tab change to Games tab |
| `docs/specs/browser_screen.md:216` | 18 | A load keeps the notice of a request | Settings part is open |
| `docs/specs/browser_screen.md:287` | 24 | A tab change during a load drops the old answer | Tab change to another tab |
| `docs/specs/browser_screen.md:306` | 26 | A load makes a new row's post work and a changed post use its new value | Story-log row control (edit/delete) |
| `docs/specs/browser_screen.md:324` | 28 | A direct morph skips a control in flight | Morph skips a control in flight (generic) |
| `docs/specs/browser_screen.md:357` | 31 | A reload restores the active tab and the Settings sub-tab | Settings sub-tab restore |
| `docs/specs/browser_games.md:104` | 8 | Start New Game makes the active Game with the typed name and the chosen Game settings | Games tab UI and New Game dialog; start Game is in scope |

### (c) Closely related but out of scope

| File | Scenario | Title | Why out of scope |
|---|---|---|---|
| `docs/specs/actions.md:371` | 28 | Execute → retry → execute produces two inputs and at least two narrations | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/actions.md:386` | 29 | Async action sequence then retry completes with two inputs persisted | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/actions.md:400` | 30 | A Save of the Game settings is refused before Send frees, and accepted once Send is released | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/actions.md:418` | 31 | `/impersonate` dispatches as impersonate and produces a player-input message | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/actions.md:430` | 32 | A bare `/impersonate` writes an Impersonate Input | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/actions.md:442` | 33 | `/guide` dispatches as guided generation and does not persist a player-input message | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/actions.md:454` | 34 | A blank `/guide` answers 400 and starts no generation | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/actions.md:463` | 35 | `/guide` and `/impersonate` replace `{{user}}` with the Persona's name, and `/impersonate` filters other template variables | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/actions.md:477` | 36 | Recognized engine commands bypass the player-input text check | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/actions.md:500` | 37 | The text-check preview lists each issue with its kind | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/actions.md:510` | 38 | The text check ignores the names of the active Game's World, Persona, Characters and Rooms | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/actions.md:528` | 39 | The text check replaces `{{user}}` with the Persona's name before checking | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/actions.md:541` | 40 | A checked Action is sent as typed, so a Persona name cannot turn it into an engine command | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/actions.md:581` | 43 | Confirming a preview dispatches the command and answers nothing | Out-of-scope feature (Retry/Swipe, settings Save, Impersonate/Guide, text-check preview, engine commands) |
| `docs/specs/games.md:156` | 12 | Switching to an existing game answers nothing and makes that Game active | Out-of-scope feature (switch/delete, settings Save, Author's Note, settings form, mode defaults, concurrent preset validation) |
| `docs/specs/games.md:175` | 14 | A Job goes on for its own Game while another Game is active | Out-of-scope feature (switch/delete, settings Save, Author's Note, settings form, mode defaults, concurrent preset validation) |
| `docs/specs/games.md:257` | 21 | A Save of the Game settings writes the Display name and every Game setting and answers nothing | Out-of-scope feature (switch/delete, settings Save, Author's Note, settings form, mode defaults, concurrent preset validation) |
| `docs/specs/games.md:274` | 22 | A Save of the Game settings with an empty Display name is refused and writes nothing | Out-of-scope feature (switch/delete, settings Save, Author's Note, settings form, mode defaults, concurrent preset validation) |
| `docs/specs/games.md:284` | 23 | A Save with a preset that the new Narrator Mode does not allow is refused with the preset's name | Out-of-scope feature (switch/delete, settings Save, Author's Note, settings form, mode defaults, concurrent preset validation) |
| `docs/specs/games.md:363` | 28 | The Author's Note shows near the end of every narrator call and of the Options call | Out-of-scope feature (switch/delete, settings Save, Author's Note, settings form, mode defaults, concurrent preset validation) |
| `docs/specs/games.md:377` | 29 | A blank Author's Note shows no block | Out-of-scope feature (switch/delete, settings Save, Author's Note, settings form, mode defaults, concurrent preset validation) |
| `docs/specs/games.md:441` | 35 | The Game settings form of a Game shows its Display name, its World and Persona as text, and its Game settings | Out-of-scope feature (switch/delete, settings Save, Author's Note, settings form, mode defaults, concurrent preset validation) |
| `docs/specs/games.md:489` | 38 | The preset selects tag each preset with its Narrator Modes and hide the presets that the Game's mode does not allow | Out-of-scope feature (switch/delete, settings Save, Author's Note, settings form, mode defaults, concurrent preset validation) |
| `docs/specs/games.md:505` | 39 | The Game settings form carries the defaults that a World change and a Narrator Mode change set | Out-of-scope feature (switch/delete, settings Save, Author's Note, settings form, mode defaults, concurrent preset validation) |
| `docs/specs/games.md:613` | 49 | A Save of the Game settings validates presets inside the write hold across a concurrent mode switch | Out-of-scope feature (switch/delete, settings Save, Author's Note, settings form, mode defaults, concurrent preset validation) |
| `docs/specs/narrator_mode.md:26` | 2 | A Save that switches a Novel game to Interactive Fiction narrates with the saved System preset and Perspective | Out-of-scope feature (mode switch, Impersonate) |
| `docs/specs/narrator_mode.md:42` | 3 | Impersonate steering is available in an Interactive Fiction game | Out-of-scope feature (mode switch, Impersonate) |
| `docs/specs/screen.md:84` | 5 | A stale Stop does not stop the Job of the active Game | Out-of-scope route, part, pager, history or dialog |
| `docs/specs/screen.md:185` | 13 | The Worlds part fails when the Games that it counts cannot be read | Out-of-scope route, part, pager, history or dialog |
| `docs/specs/screen.md:223` | 14 | A games_page that is not a whole number of at least 1 answers 400 and renders nothing | Out-of-scope route, part, pager, history or dialog |
| `docs/specs/screen.md:326` | 19 | A request that names no last Message is invalid on each route that needs one | Out-of-scope route, part, pager, history or dialog |
| `docs/specs/screen.md:356` | 22 | A message that is not a number answers 422 with the words of its route | Out-of-scope route, part, pager, history or dialog |
| `docs/specs/screen.md:378` | 24 | The second line holds the whole text of a long rejection | Out-of-scope route, part, pager, history or dialog |
| `docs/specs/screen.md:403` | 26 | A request that names an older or deleted Message is refused on each last-Message route | Out-of-scope route, part, pager, history or dialog |
| `docs/specs/screen.md:423` | 28 | Each form with its own slot or report-slot panel renders one slot, and no other element holds a slot | Out-of-scope route, part, pager, history or dialog |
| `docs/specs/screen.md:435` | 29 | Each control that opens the dialog renders a unique id | Out-of-scope route, part, pager, history or dialog |
| `docs/specs/dashboard.md:56` | 3 | The dock and the debug endpoint answer from the busy state | Out-of-scope feature (dock/debug, Stop, story memory, Draft, failed tail) |
| `docs/specs/dashboard.md:70` | 4 | A stop at each model call leaves the records of the step it reached | Out-of-scope feature (dock/debug, Stop, story memory, Draft, failed tail) |
| `docs/specs/dashboard.md:101` | 5 | A stopped Job's late answer changes nothing, and the next Job saves its own text | Out-of-scope feature (dock/debug, Stop, story memory, Draft, failed tail) |
| `docs/specs/dashboard.md:113` | 6 | The debug state names a Step only while a Job runs | Out-of-scope feature (dock/debug, Stop, story memory, Draft, failed tail) |
| `docs/specs/dashboard.md:129` | 7 | A storage failure during the debug state read answers a 500 | Out-of-scope feature (dock/debug, Stop, story memory, Draft, failed tail) |
| `docs/specs/dashboard.md:137` | 8 | A stop that cannot read the dock leaves the Job running | Out-of-scope feature (dock/debug, Stop, story memory, Draft, failed tail) |
| `docs/specs/dashboard.md:232` | 16 | A stop of an idle Game clears its failure line | Out-of-scope feature (dock/debug, Stop, story memory, Draft, failed tail) |
| `docs/specs/dashboard.md:257` | 18 | While a story memory writer call runs, the story log ends with the story memory line | Out-of-scope feature (dock/debug, Stop, story memory, Draft, failed tail) |
| `docs/specs/dashboard.md:326` | 22 | While a Draft Job runs, Stop replaces Send and More actions renders disabled | Out-of-scope feature (dock/debug, Stop, story memory, Draft, failed tail) |
| `docs/specs/dashboard.md:372` | 25 | A failed second Job during a first Job's tail surfaces its failure line immediately | Out-of-scope feature (dock/debug, Stop, story memory, Draft, failed tail) |
| `docs/specs/story_log.md:10` | 1 | Delete-last between actions — deleted narration stays absent | Out-of-scope feature (delete, edit, retrigger, Rewrite) |
| `docs/specs/story_log.md:25` | 2 | Delete mid-sequence removes the targeted narration | Out-of-scope feature (delete, edit, retrigger, Rewrite) |
| `docs/specs/story_log.md:41` | 3 | Deleting the Narration leaves a typed Input that refuses a Retry | Out-of-scope feature (delete, edit, retrigger, Rewrite) |
| `docs/specs/story_log.md:54` | 4 | Delete-last removes the rendered log entry | Out-of-scope feature (delete, edit, retrigger, Rewrite) |
| `docs/specs/story_log.md:98` | 8 | An edit of a Message that does not exist answers 400 | Out-of-scope feature (delete, edit, retrigger, Rewrite) |
| `docs/specs/story_log.md:107` | 9 | A delete on the opening alone answers 400 | Out-of-scope feature (delete, edit, retrigger, Rewrite) |
| `docs/specs/story_log.md:127` | 11 | Delete-last in a long story removes the entry the player sees | Out-of-scope feature (delete, edit, retrigger, Rewrite) |
| `docs/specs/story_log.md:151` | 13 | The story log offers Retrigger on an Impersonate Input | Out-of-scope feature (delete, edit, retrigger, Rewrite) |
| `docs/specs/story_log.md:161` | 14 | An edit answers nothing and the story log shows the new text | Out-of-scope feature (delete, edit, retrigger, Rewrite) |
| `docs/specs/story_log.md:170` | 15 | The story log sends its requests through htmx and renders the controls of an edit | Out-of-scope feature (delete, edit, retrigger, Rewrite) |
| `docs/specs/story_log.md:185` | 16 | Editing a Message replaces `{{user}}` with the Persona's name | Out-of-scope feature (delete, edit, retrigger, Rewrite) |
| `docs/specs/story_log.md:223` | 19 | The World description leaves the story log with the opening Narration | Out-of-scope feature (delete, edit, retrigger, Rewrite) |
| `docs/specs/story_log.md:281` | 24 | The Rewrite control shows on the last Message only | Out-of-scope feature (delete, edit, retrigger, Rewrite) |
| `docs/specs/failure_display.md:34` | 2 | A degraded Trigger role raises the banner and leaves the Connections marker empty | Out-of-scope feature (Trigger role, Stop late answer, LLM message pruning) |
| `docs/specs/failure_display.md:327` | 22 | A stopped Job's late answer does not move Role health, while a live tail Job's call does | Out-of-scope feature (Trigger role, Stop late answer, LLM message pruning) |
| `docs/specs/failure_display.md:339` | 23 | Pruning keeps each Role's newest call row so a rare Role stays visible | Out-of-scope feature (Trigger role, Stop late answer, LLM message pruning) |
| `docs/specs/room.md:13` | 1 | Selecting a World map Room updates the last Message without firing Triggers or clearing Characters or the dock | Out-of-scope feature (manual Room dialog, Retry/Swipe/delete) |
| `docs/specs/room.md:30` | 2 | Creating a new added Room with a description stores both and selects it in the Room dialog | Out-of-scope feature (manual Room dialog, Retry/Swipe/delete) |
| `docs/specs/room.md:42` | 3 | A player-chosen Room on the opening Narration carries into Retries and Rewrites | Out-of-scope feature (manual Room dialog, Retry/Swipe/delete) |
| `docs/specs/room.md:55` | 4 | Switching Swipes restores the earlier Swipe's Room | Out-of-scope feature (manual Room dialog, Retry/Swipe/delete) |
| `docs/specs/room.md:65` | 5 | Invalid Room choices and stale Message ids are refused with the route's words | Out-of-scope feature (manual Room dialog, Retry/Swipe/delete) |
| `docs/specs/room.md:92` | 7 | Creating a new added Room with a blank description previews No description and omits filler text | Out-of-scope feature (manual Room dialog, Retry/Swipe/delete) |
| `docs/specs/room.md:103` | 8 | A player-chosen Room on a later Message carries into Retry without double-counting encounters | Out-of-scope feature (manual Room dialog, Retry/Swipe/delete) |
| `docs/specs/room.md:114` | 9 | Deleting the last Message restores the previous Message's Room | Out-of-scope feature (manual Room dialog, Retry/Swipe/delete) |
| `docs/specs/browser_dashboard.md:26` | 2 | Stop replaces Send during generation and Send returns after confirming a preview | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:39` | 3 | A status error after confirming a preview shows in the status display | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:51` | 4 | Confirming a preview leaves the command form usable and Ready | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:62` | 5 | The send preview opens beside the status display | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:71` | 6 | Focus moves into the preview and back to the command input | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:179` | 15 | A failed panel load reports in the screen error | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:190` | 16 | An invalid or failed row button keeps its row untouched and reports in the notice | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:209` | 17 | A confirmed preview consumes the command text | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:223` | 18 | The engine's recovery clears the banner | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:232` | 19 | The active tab survives a reload | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:241` | 20 | A confirm that gets no answer, fails, or is refused keeps the preview open | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:278` | 23 | A swap into the dialog body opens the modal dialog | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:288` | 24 | Cancel and Escape close the dialog and return focus to the opener | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:306` | 25 | A save that the engine accepts closes the dialog | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:316` | 26 | An answer that comes from outside never replaces the form of the open dialog | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:327` | 27 | Escape closes an open error detail before it closes the dialog | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:339` | 28 | Closing the dialog focuses the opener by its id | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:371` | 31 | A send after a switch that this page sent gets the refusal of a changed Game and keeps its text | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:388` | 32 | A preview send clears the Action input only if it still holds the text that the preview sent | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:441` | 37 | #action-area carries the state "preview" while the text-check preview is open | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:452` | 38 | Tab follows the visual order of the action controls | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:463` | 39 | A check answer whose swap throws leaves the command form dead and the screen loading | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:493` | 42 | The Close control of the notice hides it | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:537` | 45 | A report in the slot of a form clears when that form sends again | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:560` | 47 | A load error of the new-Options form does not end a check that is in flight | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:570` | 48 | An opener keeps its id through a load, and an opener that is gone takes no focus | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:599` | 50 | A Message edit names the Game that it was opened for | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:623` | 52 | An Option clicked after a Game change names the new Game | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:633` | 53 | An Option edited after a Game change names the new Game | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:675` | 57 | A single Job's Stop leaves Ready and gives the Action back | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:689` | 58 | A failed /impersonate gives its Action back | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:711` | 60 | A switch to another Game keeps the unsaved Action of its own Game | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:724` | 61 | A screen load before the Stop answers keeps the Action | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:762` | 64 | A Game switch resets the announcement memories, and a cleared failure line announces "Ready" | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:776` | 65 | Dismissing a Role's failure line hides it across reloads, tab switches, and Game deletes until a newer failed call arrives | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:802` | 67 | More actions menu lists its actions and prefixes slash commands into the Action input | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_dashboard.md:827` | 68 | More actions menu supports keyboard navigation, safe Autoplay entry, and dismiss | Out-of-scope control, dialog, preview, Options, Stop, More actions, Autoplay or Game switch |
| `docs/specs/browser_screen.md:109` | 9 | A load skips the entry in edit and shows the rest of the log | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:122` | 10 | A load that was in flight when an edit began skips the entry in edit | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:140` | 12 | A load keeps the engaged state of each part | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:194` | 16 | An error or refusal keeps the dialog open with its draft | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:207` | 17 | A control that saves on change goes back to its rendered value when the save fails | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:228` | 19 | A preset form in the dialog survives a Prompt Presets load, and Cancel sends no request | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:240` | 20 | A load skips a select whose request is in flight | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:252` | 21 | After the save, the next load sets the select to the server value | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:296` | 25 | Leaving the Game tab discards the story-log edit and its lock | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:334` | 29 | The dialog says Saving until the screen shows the save | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:367` | 32 | A save that the screen shows late does not close another dialog | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:377` | 33 | A second Save while the dialog says Saving sends no request | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:426` | 37 | A restart of the engine before the load of a save closes the dialog | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:436` | 38 | A save followed by a failed screen load keeps the dialog at Saving until the next good load | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:447` | 39 | A screen failure that lasts keeps its open Details and its node | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_screen.md:501` | 44 | A dialog Save that fails after Escape releases its hold and reports in the notice | Out-of-scope feature (edit, dialog, other tabs) |
| `docs/specs/browser_games.md:7` | 1 | Rename selects the Display name, and a Save shows the new name in the Games panel | Games tab feature out of scope |
| `docs/specs/browser_games.md:20` | 2 | Cancelling the New Game dialog discards the choice | Games tab feature out of scope |
| `docs/specs/browser_games.md:33` | 3 | Next and Previous move between the pages of saved Games | Games tab feature out of scope |
| `docs/specs/browser_games.md:49` | 4 | The page of saved Games survives a tab change and a reload | Games tab feature out of scope |
| `docs/specs/browser_games.md:61` | 5 | A click on Next during a load drops the old answer | Games tab feature out of scope |
| `docs/specs/browser_games.md:72` | 6 | Next on the last page keeps keyboard focus and does nothing | Games tab feature out of scope |
| `docs/specs/browser_games.md:86` | 7 | The Game settings dialog of the active Game shows its Game settings, and a Save writes each changed value | Games tab feature out of scope |
| `docs/specs/browser_games.md:120` | 9 | A World change in the New Game dialog sets the defaults of the new World and keeps the typed Author's Note | Games tab feature out of scope |
| `docs/specs/browser_games.md:136` | 10 | A Narrator Mode change in the Game settings dialog switches the Mode presets, limits their lists and sets the default Perspective | Games tab feature out of scope |
| `docs/specs/browser_games.md:154` | 11 | The Game settings dialog sends no Save with an empty Display name | Games tab feature out of scope |
| `docs/specs/browser_games.md:163` | 12 | Switch, Reset, and Start New Game show the Game tab after the engine answers 200 | Games tab feature out of scope |
| `docs/specs/browser_games.md:173` | 13 | A refused switch or an invalid New Game from the Games tab keeps the open tab | Games tab feature out of scope |
| `docs/specs/browser_games.md:184` | 14 | A Save of the Game settings says "Saved" on the row of that Game, and a refused Save does not | Games tab feature out of scope |
| `docs/specs/browser_games.md:197` | 15 | The Narrator Mode select says what the narrator does in the chosen Mode | Games tab feature out of scope |
| `docs/specs/browser_games.md:208` | 16 | The description under the World and the Persona selects follows each select | Games tab feature out of scope |
| `docs/specs/browser_games.md:220` | 17 | A World change in the New Game dialog filters the Personas for that World and keeps a free Persona | Games tab feature out of scope |
| `docs/specs/browser_games.md:231` | 18 | Switching to a World with no Persona shows the empty state and disables Start New Game | Games tab feature out of scope |
| `docs/specs/browser_story_log.md:7` | 1 | Clicking the edit button activates edit mode | Out-of-scope feature (edit, delete, memory line) |
| `docs/specs/browser_story_log.md:15` | 2 | Cancelling edit restores the original text | Out-of-scope feature (edit, delete, memory line) |
| `docs/specs/browser_story_log.md:25` | 3 | An entry in edit survives loads of the story log, and the rest of the log loads | Out-of-scope feature (edit, delete, memory line) |
| `docs/specs/browser_story_log.md:36` | 4 | A failed save restores the entry and unlocks the log | Out-of-scope feature (edit, delete, memory line) |
| `docs/specs/browser_story_log.md:49` | 5 | The edit textarea fits the entry and takes focus | Out-of-scope feature (edit, delete, memory line) |
| `docs/specs/browser_story_log.md:58` | 6 | Escape cancels edit mode | Out-of-scope feature (edit, delete, memory line) |
| `docs/specs/browser_story_log.md:72` | 7 | Ctrl+Enter saves the edit | Out-of-scope feature (edit, delete, memory line) |
| `docs/specs/browser_story_log.md:84` | 8 | Editing locks the entry's swipe controls | Out-of-scope feature (edit, delete, memory line) |
| `docs/specs/browser_story_log.md:135` | 13 | Editing locks the other entries' edit controls | Out-of-scope feature (edit, delete, memory line) |
| `docs/specs/browser_story_log.md:147` | 14 | A successful save holds the edit lock until the load re-renders | Out-of-scope feature (edit, delete, memory line) |
| `docs/specs/browser_story_log.md:178` | 17 | A successful delete keeps keyboard focus in the log | Out-of-scope feature (edit, delete, memory line) |
| `docs/specs/browser_story_log.md:197` | 19 | An invalid answer to a Save reports in the slot of the entry and keeps the draft | Out-of-scope feature (edit, delete, memory line) |
| `docs/specs/browser_story_log.md:211` | 20 | A load that adds the story memory line follows the log's bottom | Out-of-scope feature (edit, delete, memory line) |
| `docs/specs/browser_slash_menu.md:7` | 1 | Typing slash opens the command suggestion menu | Slash menu exists in unchanged JS; /guide, /impersonate, /options are out of scope |
| `docs/specs/browser_slash_menu.md:21` | 2 | Typing a prefix filters the suggestions | Slash menu exists in unchanged JS; /guide, /impersonate, /options are out of scope |
| `docs/specs/browser_slash_menu.md:30` | 3 | Arrow keys move the active suggestion | Slash menu exists in unchanged JS; /guide, /impersonate, /options are out of scope |
| `docs/specs/browser_slash_menu.md:45` | 4 | Enter populates the input with the highlighted command | Slash menu exists in unchanged JS; /guide, /impersonate, /options are out of scope |
| `docs/specs/browser_slash_menu.md:55` | 5 | Escape closes the suggestion menu | Slash menu exists in unchanged JS; /guide, /impersonate, /options are out of scope |
| `docs/specs/browser_slash_menu.md:64` | 6 | Clicking a suggestion populates the input | Slash menu exists in unchanged JS; /guide, /impersonate, /options are out of scope |
| `docs/specs/browser_slash_menu.md:73` | 7 | The slash menu and More actions menu never stay open together | Slash menu exists in unchanged JS; /guide, /impersonate, /options are out of scope |
| `docs/specs/browser_room.md:11` | 1 | The Room dialog previews each Room's description and toggles the new-Room fields | Room dialog out of scope |
| `docs/specs/browser_room.md:25` | 2 | Creating a new added Room from the last Message works while the Rewrite panel is open and persists across reload | Room dialog out of scope |
| `docs/specs/browser_options.md:7` | 1 | Clicking Edit fills the input without submitting | Options dock out of scope |
| `docs/specs/browser_options.md:16` | 2 | Clicking Use saves the option as an Input, and a narration follows | Options dock out of scope |
| `docs/specs/browser_options.md:26` | 3 | An option click during a generation does not submit | Options dock out of scope |
| `docs/specs/browser_options.md:35` | 4 | Clicking Use sends the raw option text and not the text of the button | Options dock out of scope |
| `docs/specs/browser_options.md:43` | 5 | Clicking Options in the More actions menu prefixes /options into the input and submitting populates the dock | Options dock out of scope |
| `docs/specs/browser_swipes.md:7` | 1 | Switching to another swipe leaves the dashboard ready | Swipes out of scope |
| `docs/specs/browser_rewrite.md:15` | 1 | The Rewrite control opens the panel in the place of the visual sidebar | Rewrite panel out of scope |
| `docs/specs/browser_rewrite.md:26` | 2 | The close control brings the visual sidebar back | Rewrite panel out of scope |
| `docs/specs/browser_rewrite.md:39` | 3 | The panel locks its controls while writing and keeps the new request and Draft in view | Rewrite panel out of scope |
| `docs/specs/browser_rewrite.md:62` | 4 | A blank request cannot be sent | Rewrite panel out of scope |
| `docs/specs/browser_rewrite.md:71` | 5 | Only the last Draft has the Draft arrows, and the right arrow of the newest Draft writes another | Rewrite panel out of scope |
| `docs/specs/browser_rewrite.md:83` | 6 | A Stop during a Draft Job ends it, and the panel says that no Draft was written | Rewrite panel out of scope |
| `docs/specs/browser_rewrite.md:93` | 7 | A failed Draft Job shows its failure line, and Try again writes a Draft for the same request | Rewrite panel out of scope |
| `docs/specs/browser_rewrite.md:105` | 8 | Each control of the panel shows its refusal in the panel, and the chat stays | Rewrite panel out of scope |
| `docs/specs/browser_rewrite.md:125` | 9 | Each Draft shows plain text by default, and Show changes highlights what changed | Rewrite panel out of scope |
| `docs/specs/browser_rewrite.md:141` | 10 | Use this makes the Draft the active Swipe, and the panel stays open and marks it | Rewrite panel out of scope |
| `docs/specs/browser_rewrite.md:156` | 11 | A Retry, a Swipe switch or an edit keeps the panel, and the next Draft starts from the new text | Rewrite panel out of scope |
| `docs/specs/browser_rewrite.md:168` | 12 | An Action leaves the panel open on the old Message, and its next request is refused | Rewrite panel out of scope |
| `docs/specs/browser_rewrite.md:180` | 13 | After a delete of the Message, the panel says the Message is gone and stays open | Rewrite panel out of scope |
| `docs/specs/browser_rewrite.md:192` | 14 | A reload closes the panel, and the Rewrite control shows the stored chat | Rewrite panel out of scope |
| `docs/specs/browser_settings.md:7` | 1 | The Settings sub-tabs switch and keep their place across a top-level tab change | Settings tab out of scope |
| `docs/specs/browser_settings.md:19` | 2 | Add and Edit open the connection form in the dialog | Settings tab out of scope |
| `docs/specs/browser_settings.md:34` | 3 | A text check change shows "Saved" when it is saved, and the line clears when the next save starts | Settings tab out of scope |
| `docs/specs/browser_settings.md:49` | 4 | A degraded Settings role row shows the failed call time, backend, and model without story wording or a Clear control | Settings tab out of scope |
| `docs/specs/browser_settings.md:59` | 5 | A Role change that is saved shows the visible "Saved" sign on its row | Settings tab out of scope |
| `docs/specs/browser_autoplay.md:17` | 1 | An Autoplay run starts with the default budget, locks story and Game controls, marks the Games list, and ends on Stop | Autoplay out of scope |
| `docs/specs/browser_autoplay.md:39` | 2 | The status display shows the progress of the run and the action area offers only Stop | Autoplay out of scope |
| `docs/specs/browser_autoplay.md:58` | 3 | A save that the busy Game refuses keeps the editor open with the client's text and shows the busy message | Autoplay out of scope |
| `docs/specs/browser_autoplay.md:70` | 4 | A start that the busy Game refuses reports in the notice | Autoplay out of scope |
| `docs/specs/browser_autoplay.md:81` | 5 | An open Game settings dialog enables its Save when the run ends | Autoplay out of scope |
| `docs/specs/browser_autoplay.md:94` | 6 | An open Game settings dialog disables its Save when a run starts | Autoplay out of scope |
| `docs/specs/browser_autoplay.md:112` | 7 | Autoplay takes clicks while the action area is Checking | Autoplay out of scope |
| `docs/specs/browser_autoplay.md:122` | 8 | Autoplay takes clicks while the action area shows a preview | Autoplay out of scope |
| `docs/specs/browser_llm_messages.md:11` | 1 | A new LLM message appears after any number of opens and closes | LLM Messages tab out of scope |
| `docs/specs/browser_llm_messages.md:20` | 2 | The Game filter switches between Games and "All Games", and rows show their call kind | LLM Messages tab out of scope |

## 2. The HTTP contract of the Game tab

Known: `assets/index.html` is the shell. It loads htmx 1.9.10 and Idiomorph (`assets/index.html:7-11`, `assets/index.html:390-402`), has `data-poll-ms="1000"` (`assets/index.html:2`), and contains every tab and `[data-part]` element (`assets/index.html:124-379`). All route bindings are in `src/adapters/driving/http/builders/router.rs:43-381` (`game_bound_routes` at `:43`, assets at `:92`, full router at `:126`). Handlers: `index_handler` at `src/adapters/driving/http/chat_window/handlers/chat_window.rs:18`, screen at `src/adapters/driving/http/screen/handlers/screen.rs:84`, changes and status at `src/adapters/driving/http/layout/handlers/endpoints.rs:32-103`, games at `src/adapters/driving/http/games/handlers/games.rs:191-271`, action at `src/adapters/driving/http/action/handlers/actions.rs:24-43`.

| Method and path | Request fields | Response | What the JS/DOM depends on | Handler and template |
|---|---|---|---|---|
| `GET /` | none | `200 text/html`, the whole `assets/index.html` | Shell ids, `[data-part]` elements, script/link URLs, `#command-form`, `#edit-dialog`, `#notice`, icon sprite, `data-poll-ms` | `chat_window/handlers/chat_window.rs:18`; `assets/index.html` |
| `GET /assets/<file>` | none | Static file from `assets/` with `Cache-Control: no-cache`; `304` when unchanged | `htmx.min.js`, `idiomorph-ext.min.js`, `styles.css`, `worlds.css`, `games.css`, `dashboard-*.js` | `router.rs:92-97` (`ServeDir::new("assets")`) |
| `GET /changes` | none | `200 application/json` exactly `{"server":"<uuid>","revision":<u32>}`; no HTML | `dashboard-screen.js` parses `server` and `revision`, compares to `html[data-revision]` | `layout/handlers/endpoints.rs:32`; `domain/model/change.rs` (`RevisionSnapshot`) |
| `GET /screen?parts=<names>[&games_page=<n>][&llm_game=<id\|all>][&worlds_selection=<sel>]` | `parts` comma-separated; Game tab asks `header,failure-banner,story-log,visual-sidebar,options-dock,more-actions-control,autoplay-start-control,send-control,autoplay-controls,status-display` | `200 text/html`, one `<template data-part="name">...</template>` per named part, in asked order; headers `X-Revision: <server>:<revision>` and `X-Game: <id|empty>`; 400 error fragment (no templates) for missing/unknown/repeated part; 500 error fragment for any part render failure | `dashboard-screen.js:307-377` builds query from visible `[data-part]` elements, parses `template[data-part]`, morphs each part with Idiomorph `innerHTML`, reads `X-Revision` and `X-Game`; `htmx.process(part)` after morph | `screen/handlers/screen.rs:84`; `screen/handlers/parts.rs:33-167`; AppState renderers `app_state.rs:93-178`; `templates.rs` |
| `GET /screen?parts=status-display` | part name | `200`, status element: idle `<span class="status ready" data-status="idle">Ready</span>`; busy `<span class="status thinking" data-status="thinking">…</span>`; failed `<div data-status="failed">…error disclosure…</div>` | `.status`, `data-status` values `idle`, `thinking`, `autoplay`, `failed`; `#status-display` text is the Job step label | `layout/handlers/endpoints.rs:36-90`; labels at `:56-66` |
| `GET /screen?parts=story-log` | part name | `200`, entries markup or empty; wrapped by `/screen` template | `#story-log` holds `.log-entry` rows with `data-id`, class `narration`/`input`/`system`, `data-raw-text`, `.text`, controls; pending row has `data-pending="input"` | `templates.rs` `NarrationLogTemplate`; `app_state.rs:98`; `games/view_query.rs` `story_window` |
| `GET /fragment/games/new` | none; optional `X-Chronicler-Game` for active-World ordering? route is not Game-bound | `200` dialog fragment `data-dialog-form` titled "New Game"; or a no-World fragment; 500 on preset/persona read failure | Form posts to `/games`; fields `display_name`, `world_key`, `persona_key`, `narrator_mode`, `narrative_perspective`, `narrative_tense`, `options_always_on`, `authors_note`, `system_preset_id`, `quantifier_preset_id`, `impersonate_preset_id`, `options_preset_id`; JS reads `data-mode-defaults`, `data-settings`, `data-modes`, optgroup labels | `games/handlers/games.rs:191`; `games/templates/game_settings.rs:239-372`; `games/templates/game_settings.rs:411` (no World) |
| `POST /games` | `application/x-www-form-urlencoded`: `world_key`, `persona_key`, optional `display_name`; `narrator_mode`, `narrative_perspective`, `narrative_tense`, `system_preset_id`, `quantifier_preset_id`, `impersonate_preset_id`, `options_preset_id`; optional `options_always_on=true`; optional `authors_note` | `200` empty body, no `HX-Refresh`; new Game is active; opening Message written; `X-Revision`; `400` body line 1 "The Game was not started: <reason>." (e.g. "World not found", "Persona not found", "The Game settings are incomplete", preset name); no Game made | `dashboard-panels.js` opens Game tab after 200 on `[data-shows-game-tab]`; then next `/changes`+`/screen` shows new Game | `games/handlers/games.rs:218`; `games/catalogue.rs:42`; `generation/gate/game_writer.rs:135`; `games/forms.rs`; `domain/model/utils/opening.rs:18` |
| `POST /action/check` | `command` (trimmed) | With text check Disabled (the seeded `data/settings.json` value), starts the Job and answers `200` empty; with an issue, `200` preview fragment and starts no Job; `400` if no active Game; `409` if busy; `X-Revision` | `#command-form` posts here (`assets/index.html:299-307`); JS reads `event.detail.xhr.status`, line 1/2 error text; empty body means send accepted | `action/handlers/actions.rs:33`; `application/action_check.rs:41`; `handler_helpers.rs:33` (`start_job`) |
| `POST /action` | `command` | Same send path without text-check preview: `200` empty on accepted Job; `400`/`409`/`500` error body; `X-Revision` | Direct route for clients/tests; the shell uses `/action/check` | `action/handlers/actions.rs:24`; `Action::parse` `domain/model/action.rs:21` |
| `GET /debug/is_busy` | none (Game-bound) | Plain text `true` or `false`; `400` "No active game" if none; `409` stale header; `X-Revision` on POST only | Not called by dashboard JS; spec/debug route | `debug/handlers/debug.rs:25` |
| `POST /status/reset-busy` | none (Game-bound) | `200` body `reset`; `409` stale Game; `500` if dock read fails; `X-Revision` | `#stop-btn` posts here; `dashboard-action-area.js:120-151` handles `onStopBeforeRequest/onStopAfterRequest` | `layout/handlers/endpoints.rs:92`; `game_writer.rs:123` |

Game tab DOM and fragment contract (known):
- The shell has `#story-log[data-part="story-log"]`, `[data-part="visual-sidebar"]`, `#options-dock`, `#more-actions-control`, `#autoplay-start-control`, `#send-control`, `#autoplay-controls`, `#status-display` (`assets/index.html:150-336`); `#header` and `#failure-banner` parts are always included by `visibleParts()` (`dashboard-screen.js:111-116`) even outside tabs.
- `#command-form` is `hx-post="/action/check"`, `hx-target="#action-preview"`, `hx-swap="innerHTML"`, `hx-sync="this:drop"` (`assets/index.html:299-307`); input id `command-input`, name `command`.
- `#send-control` must render `#submit-btn` (`form="command-form"`, title/aria "Continue — ..." or "Send ...") or `#stop-btn` with `hx-post="/status/reset-busy"` (`action_controls.rs:15-40`). `#more-actions-control` must render `#more-actions-btn`; `#autoplay-start-control` renders `#autoplay-btn` inside `#autoplay-form`; `#autoplay-controls` is empty unless Autoplay (`action_controls.rs:43-75`).
- Story-log rows: `section get_window` returns up to 50 entries; template emits `div.log-entry.narration|input` with `id="entry-<id>"`, `data-id`, `data-raw-text`; `.text` holds rendered markdown; `NarrationLogTemplate` also emits delete/retrigger/edit/swipe/Rewrite/room buttons for controls even though most are out of scope (`templates.rs`, `NarrationLogTemplate`). Pending row is `div.log-entry.input[data-pending="input"]`; story-memory line is `.story-memory-line` (`templates.rs`).
- Status labels: `Narrating` = "Generating narration…", `Quantifying` = "Quantifying…", `WritingStoryMemory|WritingAhead` = "Writing the story memory…", `GeneratingEvent`, `Options`, `WritingDraft`, `WritingImpersonateInput` (`endpoints.rs:56-66`). Failed status uses `.error-disclosure` with `.error-disclosure-message`/`.error-details-toggle`/`.error-detail-popover` (`endpoints.rs:83-90`; `utils/error.rs:18-36`).
- JS sends `X-Chronicler-Game: <html data-game>` on every non-GET request (`dashboard-screen.js:520-527`; `dashboard-errors.js:186-199`); it expects `X-Revision` on every answer (`dashboard-errors.js:193-200`). `/screen` must set `X-Game` on every 200 (`screen.rs:117-122`). The stale-game middleware refuses non-active `X-Chronicler-Game` on Game-bound routes (`request_layers.rs`; `router.rs:99-110`), and `describe_answers` turns error statuses into the two-line body (`answer_words.rs:407-462`).
- Out-of-scope routes that the Game-tab DOM references but does not call on load: `/rewrite`, `/rewrite/new-draft`, `/rewrite/show`, `/rewrite/use`, `/history/:id`, `/history/delete`, `/swipe/new`, `/message/:id/swipe/:index`, `/message/:id/room`, `/retrigger`, `/autoplay`, `/reset`, `/fragment/message/:id/room`. On load the Game tab calls only `/changes` and `/screen` (plus `/assets/...`), but `/screen` is asked for `options-dock`, `visual-sidebar`, `more-actions-control`, `autoplay-start-control`, `autoplay-controls`, `send-control`, `header`, `failure-banner` alongside the slice parts. Minimal answers that keep unchanged JS working: return `<template data-part="...">` with empty content for `options-dock` (when no Options), `autoplay-controls`, and `autoplay-start-control` (or exact `#autoplay-btn`), render `#more-actions-btn` in `more-actions-control` (idle/disabled by busy), render `#submit-btn`/`#stop-btn` in `send-control`, render header span with Game display name, and render an empty 200 `failure-banner` when no Role is degraded. Do not return 500 for an out-of-scope part: `screen_handler` fails the whole screen if one part fails (`screen.rs:104-112`). If `sessionStorage` holds another tab as active, `dashboard-panels.js` restores it and `/screen` will ask for that tab's parts; answering empty templates for unknown/other parts avoids a 500, while implementing them later matches the rest of the shell.

## 3. Streaming and busy state

Known: **today there is no streaming and no SSE**. `LlmConnection` documents "Chronicler does not stream, so a reply arrives only when the model has finished" (`src/domain/model/settings.rs:462-464`); `build_request_payload` sends `"stream": false` (`src/adapters/driven/llm/transport/utils/request.rs:76-77`); the transport uses blocking `reqwest` `http_request.send()` and `response.text()` (`client.rs:50-70`; `response.rs:155-215`); `LlmCallRecorder` records the complete request/response (`src/application/llm_recorder.rs:104-191`). No dashboard JS uses `EventSource`, WebSocket or a streaming narration endpoint; `dashboard-screen.js` uses `ReadableStream` only to read the complete `/screen` answer under a silence timer (`dashboard-screen.js:31-61`, `:307-345`).

Known: a Narration reaches the browser by polling and fragment morph:
1. `POST /action/check` (or `/action`) calls `Job::start` (`handler_helpers.rs:33-38`; `Job::start` `job.rs:219-246`). `Job::start` accepts the plan under the busy hold, spawns a blocking task, and answers `200` empty immediately. The pending row is in memory only (`Busy::Job(JobProgress { pending: Some })`); `start_generation` sets it before work (`job_writer.rs:337-350`).
2. While the page is visible, `dashboard-screen.js` polls `GET /changes` every `data-poll-ms` (1000 ms) (`dashboard-screen.js:379-410`, `:469-482`). Revision changes on every committed transaction (`storage/transaction.rs:620-640`, `storage/core.rs` writes) and on every busy-state change (`gate/registry.rs:34-68`).
3. When `server:revision` differs from `html[data-revision]`, `loadScreen()` calls `GET /screen?parts=<visible parts>` (`dashboard-screen.js:307-345`); the server reads the revision before the snapshot and the active Game, renders each part, and returns `<template data-part="...">` plus `X-Revision` and `X-Game` (`screen.rs:84-122`).
4. `morphParts()` parses those templates and calls `Idiomorph.morph(part, template.innerHTML, { morphStyle: "innerHTML" })`, then `htmx.process(part)` (`dashboard-screen.js:347-377`). `screen:loaded` drives announcements, focus, clearing the Action input only when it still holds the sent text, and story-log bottom follow (`dashboard-action-area.js:405-530`; `dashboard-story-log.js`).
Thus the model's complete answer is saved, the revision bumps when the text transaction commits and again when the Job ends/busy changes, and the browser shows the saved Narration on a later poll. **Streaming from the provider to the Go server is compatible with this only if the server saves the final text and waits for the poll; unchanged dashboard JS cannot display partial tokens.**

Known: busy state lives in memory only in `BusyRegistry` (`src/application/generation/gate/registry.rs`), keyed by `GameId`, with `Holder { run: Option<RunHold>, active: Option<JobEntry>, tail: Vec<TailEntry> }` (`holder.rs:97-110`). `Busy` is `Job(JobProgress { step, pending, send_free })`, `Draft(Step)`, or `Autoplay { progress, job }` (`busy.rs:33-63`). A new Job's `send_free` is false; `JobWriter::release_send` sets it true after the Narration is saved if Options or write-ahead will run (`job.rs:320-334`; `holder.rs:215-225`). Accept rules (`accept.rs:27-49`): `StillThinking` 409 when any holder exists except a send-free holder and a request of Action/Guide/Impersonate/Options; Game settings lock while `!send_free`. `start_generation` puts the pending Input row (`data-pending="input"`) in `story-log`; `step` sets the status label (`job_writer.rs:337-343`; `endpoints.rs:56-66`). On Job end, `JobWriter::drop` calls `Holder::end_job` (`job_writer.rs:489-495`; `holder.rs:142-157`), removing the holder when free; `BusyRegistry::hold` compares busy maps before/after and bumps revision (`registry.rs:44-67`). A Job failure calls `save_failure` writing `games.failure` (`job.rs:1056-1088`; `job_writer.rs:287-291`), and a stopped/removed Job's late writes return `EntryMoved` (`job_writer.rs:58-108`); `LlmCallRecorder` checks `is_job_live` before recording or retrying (`llm_recorder.rs:195-214`).

Known: Stop (`POST /status/reset-busy`, `endpoints.rs:92-103`; `game_writer.rs:123-134`) reads `game_docks.offered`, removes the holder from `BusyRegistry` (frees Game), then opens a transaction that clears `games.failure` and writes `game_docks` with `offered` kept and `notice = null`. Its late model answer changes nothing because the Job's writes and LLM record check the holder. The JS Stop button is rendered by `send-control` while a single Job runs (`action_controls.rs:15-40`) and calls `onStopBeforeRequest`/`onStopAfterRequest` (`dashboard-action-area.js:120-151`). Stop is out of the slice scope but touches `game_docks`, `games.failure`, the holder map, and revision.

## 4. The Job path: Action -> Narration -> Quantifier

Known main path and functions (all lines in `src/application/pipeline/job.rs` unless noted):

| Step | Code | Reads | Writes / effects |
|---|---|---|---|
| Request -> Job accept | `action.rs:24-43`; `handler_helpers.rs:33-38`; `Job::start` `job.rs:219`; `GameWriter::accept` `accept.rs:41-57`; `GameWriter::plan_and_start` `accept.rs:127-146` | active Game via `CurrentGame`; `games`, `personas`, `worlds`/`maps`/`characters`, `messages`/`message_swipes` tail (`stories.rs:51-110`), rewrite chat (`rewrite_rows`), start `message_swipes.state` (`stories.rs:100-110`) | `game_writer.accept` checks busy; `JobRequest::with_user_placeholder_replaced` replaces `{{user}}` in the Action; `JobPlan::for_request` creates `StoryPlan { input: Some(PendingRow) if non-empty, first: Narration order, options: AfterNarration }`; clears `games.failure` (`tx.set_game_failure(None)`); stores holder in memory; spawns blocking Job. No story rows yet. |
| Narration step setup | `Job::start` -> `Job::run` `:274-299`; `run_story` `:301-347`; `generate` `:373-424`; `start_generation` `job_writer.rs:337`; `room_check` `job.rs:435-442` | `games`, `settings`, `worlds`/`maps`/`characters`/`personas`, `prompt_presets` (`preset_and_plan` `:1137`; `call_plan` `:1151`), story window, `memory_entries`, `card_changes` (`load_narration` `:679-716`) | Holder active Job progress: `Step::Narrating`, pending row = typed Action; status label `Generating narration…`, `story-log` pending row. `room_check` validates start Room in map. `write_story_memory` (`:473-481`, `:613-650`) reserves cut and may write memory entries before narration; with the short opening story this makes no writer call. |
| Prompt assembly + model call | `Narrator::narrate` `narration/narrator.rs:227-268`; `PromptAssembler::assemble` `prompting/assembler.rs:86-98`; `LlmCallRecorder::complete_judged_with` `llm_recorder.rs:104-191` | Rules/preset: `prompt_presets`, `settings.connections` Narration slot; world/persona/characters/room, `messages`/`message_swipes` history, `settings.authors_note`, state loaded entries | Builds `PromptPart`s (system + user layers + history), computes `max_tokens` from TokenBudget (`token_budget.rs:66-80`, `:105-120`); POST `{base_url}/chat/completions`; records one `llm_messages` row (success or failure, gate-checked live). Returns narration text. |
| Save typed Input + Narration | `Job::save_text` `:888-910`; `JobWriter::save_text` `job_writer.rs:150-181`; `write_new_message` `:345-398` | scanned lore entries; input `PendingRow`; start `SwipeState`; narration text | One transaction (`tx` in `transaction.rs:161-227`, `:320-360`): if input exists inserts `messages` (Input typed, maker Player) + `message_swipes` (state with start state + loaded entries), then inserts `messages` (Narration, maker Narrator) + `message_swipes` (state starting from input state, `player_chosen_room=false`, event_record cleared) and memory/card changes when present; empties `game_docks` (`put_dock(default)`); sets pending row cleared. Returns `SwipeAt(new narration message, 0)`. If any write fails, transaction rolls back and Job fails saving failure line. |
| Quantifier step | `Job::analyse` `:912-931`; `hook_settings` `:1174-1187`; `AgentRunner::after_narration` `agents/runner.rs:69-78`; `QuantifierAgent::run` `agents/quantifier/agent.rs`; `determine_characters_present` `agents/quantifier/utils/orchestration.rs:22-62`; `quantify_room_with_llm_call` `:65-120`; parser `utils/parser.rs:55-186` | Game, `settings` Quantifier slot connection, `prompt_presets` Quantifier preset, world map/rooms/added rooms, all characters, current room, previous Characters present and last 4 messages (`window_before(Some(saved.message), AGENT_HISTORY_WINDOW=4)`, `:1043-1054`), saved narration text | Holder step `Step::Quantifying` (`Quantifying…`); builds system prompt = rendered Quantifier preset + `<available_character_ids>` + `<available_rooms>`, user prompt = `<CurrentRoom>`/`<PreviousCharactersPresent>`/`<RecentHistory>` + `<LatestMessage>` + instruction; `LlmCallRecorder.complete_and_read` (up to 2 tries, Role Quantifier, CallKind Quantifier) writes `llm_messages`; parser returns `QuantifierResult { present, destination, new_room_description }`; failed/unparseable answer returns default keeping prior present/no movement and leaves failed `llm_messages` row (role health degraded). |
| Game rules + state update | `Job::update_state` `:933-960`; `game_rules::apply` `domain/model/utils/game_rules.rs:41-83`; `JobWriter::save_state_update` `job_writer.rs:281-285`; `Tx::set_swipe_state` `transaction.rs:475-489` | saved `message_swipes.state`; world map/characters/triggers/lorebook/persona; quantifier result; cut floor | Movement: if `destination` non-empty, resolve map Room or added Room by normalized name, else add an added Room with description/fallback (`game_rules.rs:85-113`, `:205-220`); sets `current_room_id`. Sets `scene.characters_present = result.present` filtered to known characters; updates `encounters` (entered increments `times_met`, sets `currently_meeting=true`; left clears `currently_meeting`); evaluates Triggers (`evaluate_triggers` `:240`; no triggers in Death Flag) and writes `event_record`; writes updated state JSON into `message_swipes.state` in a transaction. `fired` event starts an event Narration order (out of scope). On contradiction/failed save, Job failure line is `The text was saved, but the game state could not be updated.` |
| Tail / end | `run_tail_steps` `:348-371`; `options_step` `:962-998`; `write_ahead` `:796-873`; `end` `:1056-1088`; `JobWriter::drop` `:489-495` | `options_always_on` (false in slice), history/memory/cut state, dock | Options runs only when `options_always_on` is on (skipped when off); write ahead computes next cut and writes memory only if Messages leave history (none for short story); `release_send` runs before tail; final `JobEnd::Done` or failure line in `games.failure`; holder removed, busy cleared, revision bumped. |

SQLite tables and columns on this path (known; schema `src/adapters/driven/storage/utils/schema.sql:1-205`, later tables in `utils/plumbing.rs:169-350`; WAL and foreign keys in `db.rs:19-35`):
- `games`: `id`, `world_name`, `world_key`, `name`, `display_name`, `created_at`, `updated_at`, `persona_key`, `narrator_mode`, `narrative_perspective`, `narrative_tense`, `active_system_prompt_preset_id`, `active_quantifier_prompt_preset_id`, `active_impersonate_prompt_preset_id`, `active_options_prompt_preset_id`, `options_always_on`, `authors_note`, `failure`.
- `messages`: `id`, `game_id`, `message_type` (JSON), `kind` (JSON), `timestamp`, `active_swipe_index`.
- `message_swipes`: `id`, `message_id`, `swipe_index`, `text`, `event_header`, `impersonated`, `guide_text`, `impersonate_direction`, `state` (JSON `SwipeState`), `maker` (JSON). `SwipeState` fields: `movement.current_room_id`, `movement.dynamic_rooms` (HashMap of added Rooms), `movement.player_chosen_room`, `scene.characters_present`, `encounters.characters` (`times_met`, `currently_meeting`), `fired_triggers`, `event_record`, `loaded_entries`, `held_by_repeating_triggers` (`state/swipe_state.rs:27-36`; `movement.rs:17-26`).
- `llm_messages`: `id`, `agent_name`, `backend_name`, `model_name`, `raw_request_json`, `raw_response_json`, `parsed_response`, `error_message`, `created_at`, `game_id`, `call_kind`, `unprompted_entries`.
- `game_docks`: `game_id`, `offered`, `notice`; opened with default on create; emptied by Narration save (`job_writer.rs:467-473`); read/written by Stop.
- `memory_entries`: `swipe_id`, `position`, `from_message`, `to_message`, `story_time`, `place`, `took_part`, `others`, `what_happened` (not used for a short first Action; table exists).
- `card_changes`: `game_id`, `swipe_id`, `position`, `origin`, `source_message`, `card_kind`, `card_character_id`, `field`, `with_kind`, `with_character_id`, `replaces_text`, `new_text` (not used unless memory/Quantifier path writes it).
- Seed/read tables: `worlds`, `maps`, `characters`, `personas`, `settings`, `prompt_presets` (columns listed in `schema.sql:41-128`, `:137-152`).
- Generation gate / busy rules: accept runs under `BusyRegistry::hold`; Story-changing requests and `/autoplay` refuse while any Job/run holds Game (`accept.rs:27-49`); `/action` and `/action/check` also refuse while a Job before `send_free` or an Autoplay/Draft run holds it; after narration save `release_send` allows another Action while tail runs; `settings` save refused until `send_free` (`game_writer.rs:104-121`); every accepted Job holds the Game from accept until drop; a failed accept writes `games.failure` only when the failure is a Job failure/start read error (`game_writer.rs:207-222`); `GameWriter::stop` is the only way a running Job stops; Job task panic is caught and converted to `Other` failure line (`job.rs:274-299`); context overflow is checked before calls (`token_budget.rs:88-121`; `GenerationFailure::from_engine_error` `generation_status.rs:176-240`).

## 5. Prompt assembly

Known: Death Flag's `world.json` omits `narrator_mode`/perspective/tense/options, so `WorldManifest` defaults to `novel`, `third`, `past`, Options off (`world_defaults.rs:5-20`; `world.rs:56-63`). `data/settings.json` sets `mode_preset_registry` to Novel bundle `system_default`/`quantifier_default`/`impersonate_default`/`options_default` and Interactive Fiction bundle `system_if_default`/`quantifier_default`/`impersonate_if_default`/`options_if_default`; `create_game` uses `GameSettingsDefaults::of_world` (`game.rs:135-155`; `catalogue.rs:83-95`).

### Novel Narration call (default preset)

- Preset: `data/prompt_presets/system/default.json` (id `system_default`, `preset_type: System`, allowed both modes, `role`/`instructions`/`writing_style`/`output_format`; read into `prompt_presets` at startup by `ensure_presets`, `bootstrap/run.rs:199-305`). `Job::preset_and_plan` loads `active_system_prompt_preset_id` from `games` and `settings.connection_for(PresetType::System)` (`job.rs:1137-1168`; `settings.rs:633-725`).
- Blocks in `src/application/prompting/`:
  - `PromptAssembler::assemble`/`PromptContext` (`assembler.rs:36-98`, `:213-322`) renders `PromptPreset` parts (`prompt_preset.rs:138-187`): `<role>`, `<instructions>`, `<global_rules>` into the System prompt (`build_system_prompt` in `builders/sections.rs`); `<writing_style>`, `<output_format>` into the post-history part (`build_post_history_prompt`). Template vars (`{{user}}`, `{{persona_description}}`, `{{persona_personality}}`, `{{persona_background}}`, `{{narrative_perspective}}`, `{{narrative_tense}}`, `{{response_length}}`) resolved by `TemplateVars` (`domain/model/template.rs:13-80`).
  - Context layers (`assembler.rs:646-775`; `sections.rs`): `<CharacterCards>` for all non-keyed Characters (`always_on_character_ids`/`render_character_cards_block`), `<Persona>` (`render_persona_block`), `<WorldLore>` (World description + always-on Lorebook entries; Death Flag lorebook is empty), `<LoadedLore>` blocks when keyed entries load (`lore_placement.rs`), `<GameState>` current Room name/description (`render_named_description_layer`), `<CharactersPresent>` names (`render_characters_present_names`), `<AuthorsNote>` when non-empty (`render_authors_note`), `<StoryMemory><Opening>...`/`<MemoryEntries>` only when a cut leaves messages (`builders/story_memory.rs:63-143`), history wrapped `<ConversationHistory>` with the last entry wrapped `<LastMessage>`, `<PlayerInput>` for the Action, `<Guide>` if given, and the dramatic-irony closing line (`sections.rs:112`, `:151`). For the first Action, history is the opening Narration (Assistant) and the new Action is `user_message`/`<PlayerInput>`.
  - `sanitize_prompt` removes Markdown image lines from every part before the call (`prompting/sanitize.rs:7-32`); token budget (`prompting/token_budget.rs`) uses Connection `max_context_tokens`, `max_history_tokens`, `max_output_tokens`; `PromptAssembler::reserve_cut` / `render_and_fit` compute the history cut and response max tokens (`assembler.rs:86-98`, `:325-440`).
- Model call: `Narrator::narrate` (`narration/narrator.rs:227-268`) -> `LlmCallRecorder::complete_judged_with` (`llm_recorder.rs:104-191`) -> `ProviderWithWorkarounds` -> `ChatCompletionsBackend::complete` (`providers/chat_completions.rs:105-137`) -> `call_chat_completions` (`transport/utils/client.rs:10-83`). Request: POST `{base_url}/chat/completions`, JSON body `model`, `messages` (system/user/assistant; empty system parts omitted), `stream:false`, `max_tokens`, optional `temperature`/`top_p`/custom parameters, `session_id` (Game id UUID only for OpenRouter), `reasoning_effort` (flat), `provider:{order,allow_fallbacks}` only for OpenRouter routing (`transport/utils/request.rs:56-105`). Headers `Content-Type: application/json`, `Accept-Encoding: gzip, deflate`, `User-Agent`, optional `Authorization: Bearer <key>`, `X-Title`/`HTTP-Referer` for OpenRouter, and provider session header (`x-opencode-session` for OpenCode Go) (`request.rs:107-125`; `providers/chat_completions.rs:59-98`). Response parser expects `choices[0].message.content`; empty/length/API errors map to `EngineError::Llm` (`transport/utils/response.rs:55-154`).
- Connection settings actually needed: `data/settings.json` names `opencode-go-deepseek-v4.1-flash` for both Narration and Quantifier: provider `OpenCodeGo` (base URL `https://opencode.ai/zen/go/v1`), model `deepseek-v4.1-flash`, `max_context_tokens: 1000000`, `reasoning_effort: low`; API key from `OPENCODE_GO_API_KEY` or connection field (`domain/model/llm_backend.rs:60-88`; `settings.rs:433-585`). Defaults when omitted: `max_context_tokens` provider default (32768 for OpenRouter/OpenCodeGo, 8192 Ollama), `max_history_tokens` 24,576, `max_output_tokens` 32,768, `call_timeout_secs` 180 (`settings.rs:477-484`, `:561-584`). Providers supported: OpenRouter, OpenCode Go, Ollama, Mock (test only) (`llm_backend.rs:20-106`; `bootstrap/wiring.rs:39-51`). `x-opencode-session` is required by OpenCode Go (`llm_backend.rs:99-106`).

### Quantifier call

- Preset: `data/prompt_presets/quantifier/default.json` (`quantifier_default`, allowed both modes). `Job::analyse` calls `hook_settings(PresetType::Quantifier)` (`job.rs:1174-1187`) -> `AgentSettings` with rendered preset text, call settings for Quantifier connection (`settings.connection_for(PresetType::Quantifier)`), `agents` config has quantifier enabled in `data/settings.json`.
- Prompt (`src/application/agents/quantifier/prompt.rs:17-75`; `room_context.rs`): system prompt = rendered Quantifier preset override (`role` + `instructions` + `output_format` etc through `assemble_text`) followed by `<available_character_ids>` for all World Characters in id order and `<available_rooms>` for map Rooms plus added Rooms; user prompt = `<CurrentRoom>` (name/description/navigation), `<PreviousCharactersPresent>` (present Character cards with id/name/description), `<RecentHistory>` (last 4 story entries, sender labels), `<LatestMessage>` (the saved Narration text), then "Base your decision on what happens in `<LatestMessage>`, not on what the player attempted in `<RecentHistory>`." No `<AuthorsNote>` in Quantifier prompt (spec games.md Scenario 28).
- Call path: `determine_characters_present` -> `quantify_room_with_llm_call` (`orchestration.rs:65-120`) uses `call_for_prompt` to clamp `max_tokens` to room left in the context (`token_budget.rs:123-141`), `LlmCallRecorder::complete_and_read(Role::Quantifier, CallKind::Quantifier, ..., 2 tries)` (`llm_recorder.rs:83-103`). Parser `read_room_report`/`read_answer` reads JSON `{"characters_present":[...],"movement":{"type":"entering|in|leaving","destination":"...","new_room_description":"..."}}` or falls back to scanning known Character ids in text (`quantifier/utils/parser.rs:55-186`). Unusable/cut answers return `QuantifierReading::default()` (keep previous present, no movement) and the failed `llm_messages` row marks Role Quantifier degraded (`runner.rs`, `orchestration.rs:104-120`, `llm_recorder.rs`).

## 6. Death Flag data and opening Narration

Known: seeding happens at server startup, before any Game, in `prepare_data` (`src/bootstrap/run.rs:43-101`) using `seed_game_data` (`src/bootstrap/load.rs:35-76`). It reads:
- `data/worlds/death_flag/world.json`: World `death_flag` ("Death Flag: Your Family's Full of Villains"), description, empty `global_rules`, `map_file: "map.json"`, `characters_dir: "death_flag"`, `default_room_image: "data/images/death_flag/estate.png"`, one Scenario id `dungeon` (no `default_scenario_id`), `starting_room_id: "dungeon"`, `characters: ["alec"]`, scenario text 5,788 characters with 12 Markdown image lines; defaults Novel/third/past/options false because fields are absent (`load.rs:94-154`; `world.rs:56-66`; `world_defaults.rs:5-20`).
- `data/worlds/death_flag/map.json`: one Region `reg_royal_capital` with 3 Rooms: `dungeon` (Estate Dungeon, image `data/images/death_flag/dungeon.png`, exit up `estate`), `estate` (Blackwood Estate, image `estate.png`, exits down/north `dungeon`/`academy`), `academy` (Royal Academy, image `academy.png`, exit south `estate`). No `triggers.json` or `lorebook.json` files for Death Flag.
- `data/characters/death_flag/*.json`: 8 files: `alec`, `elizabeth`, `fiona`, `leopold`, `lorelei`, `lucian`, `lyra`, `lysander` (`load.rs:156-186`). Only `alec` is present in the opening Scenario.
- `data/personas/death_flag/*.json`: 2 World Personas: `lenore_blackwood` and `leon_blackwood` (`load.rs:188-226`). At boot `--world` defaults to `redmist_estate` and `--persona` to `julian` (`utils/cli.rs:22-30`); if started with `--world death_flag`, `resolve_boot_persona` falls back to a Death Flag World Persona (`bootstrap/run.rs:103-141`). A UI `POST /games` takes `persona_key` from the form. `data/personas/death_flag` personas are World Personas (`world_id` set).
- `data/images/death_flag/`: 21 PNG files; served by the data file route `/data/images/...` (`src/adapters/driving/http/utils/data_files.rs:155-186`) and also seed-dir services if configured. The scenario's 12 image lines point into `data/images/death_flag/`; `shown_world_description` and opening `Maker::WorldOpening` show images, while `sanitize_prompt` strips image lines from model prompts (`state/message_types.rs:66-71`; `prompting/sanitize.rs:7-32`).

Game start (`GameCatalogue::create_game` / `resolve_game_id`; `games/catalogue.rs:42-115`; `bootstrap/init_game.rs:6-19`) reads seeded `worlds`, `maps`, `characters`, `personas`, `prompt_presets`, `settings` from SQLite; it builds the opening Message in `domain/model/utils/opening.rs:18-84`: one Swipe for Scenario `dungeon`, text = `TemplateVars` rendered scenario text (no `{{user}}` appears in it; `{{user}}` in Character cards is resolved later in prompts), `Maker::WorldOpening`, starting `SwipeState` at Room `dungeon`, `characters_present: ["alec"]`, `encounters.alec { times_met: 1, currently_meeting: true }`, no fired Triggers, empty lorebook/loaded entries. `GameWriter::create` inserts `games`, `game_docks`, the opening `messages` row (message_type Narration, kind Narration, active_swipe_index 0, timestamp now) and its `message_swipes` row with state JSON in one transaction (`game_writer.rs:135-168`, `:246-256`; `transaction.rs:86-125`, `:227-240`). The story log shows the World description above the opening Narration, then the opening text with its 12 images rendered by `markdown_to_html` (`templates.rs`; `http/view_models.rs`). The `visual-sidebar` for that state shows current Room image `dungeon.png` and Alec's headshot `data/images/death_flag/alec_headshot.png` (`character.rs:29-32`; `view_query.rs:105-125`).

## 7. Size

Known: production `.rs` lines counted with `wc`-equivalent Python line count, excluding `*_tests.rs` and `src/test_support/`. `HTTP + templates` includes all production files under `src/adapters/driving/http`; the "slice path" column counts only the files on this slice's routes/templates/helpers (including `view_models.rs`, `templates.rs`, `answer_words.rs`, `data_files.rs`, `router.rs`). `Application` excludes `src/application/prompting` (shown separately) and includes the Job, gate, narrator, Quantifier, catalogues, settings services and `llm_recorder.rs`; `Storage` includes `utils/schema.sql`; `Domain` includes model/utils/state files on the path; `LLM` includes `src/adapters/driven/llm` plus `application/ports/llm_provider.rs`.

| Area | Counted files (slice path) | Production lines (known for counted files) | Whole production subtree (known) |
|---|---:|---:|---:|
| HTTP + templates | 26 | 4,284 | 10,805 (100 files) |
| Application | 27 | 5,979 | 10,182 (76 files, includes prompting and llm_recorder) |
| Domain | 35 | 5,890 | 6,682 (50 files) |
| Storage | 29 | 4,304 (includes `schema.sql`) | 5,581 (43 `.rs` files) |
| LLM | 11 | 1,033 | 864 (10 files in `adapters/driven/llm`) + port 169 in counted column |
| Prompting | 9 | 1,896 | 1,896 (9 files) |
| **Total counted slice path** | **137** | **23,386 (known)** | **34,114 (whole-area production; inferred if every shared file is ported)** |

Inferred: the Go first slice needs roughly the counted surface plus shared model/settings/gate code, not the entire 34k production area; the exact Go line total cannot be known before implementation. The in-repo totals include all Rust inline Askama templates inside `.rs` files (the map notes 33 templates in 16 `.rs` files), which the Go port replaces with templates or byte-stable HTML builders.

## 8. What makes reusing the dashboard JS unchanged hard

1. **No streaming UI exists.** Today's JS polls `/changes` every 1 s and morphs whole `/screen` parts; there is no SSE/WebSocket or partial-text DOM target. Provider-side streaming must be buffered on the Go server until the Narration is saved; unchanged JS shows it only after the next revision poll. Known: `settings.rs:462-464`; `request.rs:76-77`; `dashboard-screen.js:379-410`.
2. **The shell is all-tabs, and `/screen` renders many parts at once.** `visibleParts()` includes `header`, `failure-banner` always and every unhidden `[data-part]` in the active tab; on the Game tab that is 10 parts, including out-of-scope `visual-sidebar`, `options-dock`, `more-actions-control`, `autoplay-start-control`, `autoplay-controls`, `send-control`. One failed part fails the whole `/screen` (`screen.rs:104-112`), so partial implementations must still answer 200 with minimal/empty templates for those parts. `sessionStorage` can restore another tab and ask for `settings`, `prompt-presets`, `worlds`, `games`, or `llm-messages` parts; unknown parts answer 400/500 and leave the screen unloaded.
3. **The screen protocol is strict.** JS requires `GET /changes` JSON `{server, revision}`, `/screen` response headers `X-Revision: <server>:<revision>` and `X-Game`, and body children `<template data-part="...">...</template>`. It compares stamps, drops stale answers, and expects revision to advance on every commit **and** every busy-state change; if Go misses one, status/narration never refresh. `dashboard-screen.js:347-402`, `:469-544`; `changes.md`.
4. **DOM hooks and IDs are fixed by JS/CSS.** `#command-form` posts `/action/check` not `/action`; `#submit-btn` must have `form="command-form"` and exact tooltip/aria labels for Continue/Send (`dashboard-action-area.js:190-205`, `:455-466`); status needs `data-status` and step labels; story log needs `.log-entry[data-id]`, `.text`, `.narration`/`.input`, `data-raw-text`, `data-pending="input"`, `.edit-btn`/`.save-btn` etc; options dock uses `.option-btn[data-raw-text]`; `dashboard-errors.js` parses error body as first line summary/second line raw detail for 4xx/409/5xx, and treats status 0/network/silence as Unreachable banner. Any template change breaks selectors or announcements.
5. **Out-of-scope controls are rendered into the same templates.** `NarrationLogTemplate` emits Delete, Retrigger, Swipe, Rewrite, Edit and Room controls and each row's `onclick`/`hx-*` attributes; `dashboard-more-actions.js`, `dashboard-action-area.js`, `dashboard-story-log.js` bind listeners for those controls. If Go renders the exact old markup, clicking them hits absent routes; if Go omits or changes markup, the shared JS still works on in-scope controls but no longer matches today's DOM specs (`story_log.md` Scenario 6, `browser_*` specs). `dashboard-slash-menu.js` also always offers `/impersonate`, `/guide`, `/options` in the input, even though those features are out of scope.
6. **New Game UI lives on the Games tab, not the Game tab.** The Game tab has no New Game control. `#game-new-open` is rendered by the `games` panel (`games/templates/games.rs:71`) and opens `/fragment/games/new`; `POST /games` is the only Game-start route. A browser test that starts on the Game tab must either already have a Game (boot `resolve_boot_game` creates one if none exists for the boot World, `bootstrap/run.rs:143-180`), call `POST /games` directly, or implement the Games panel/new-game dialog.
7. **Busy/error semantics are coupled to JS flows.** `dashboard-action-area.js` clears the Action input only after the screen shows the accepted send's `X-Revision`, shows the pending row while `story-log` has `[data-pending]`, gives the Action back after a failed Job, and disables controls from server attributes (`disabled` rendered by templates; no script writes disabled). `dashboard-errors.js` routes 409 to "refused" (notice/slot) versus 400 "invalid" and 5xx "failed"; if Go returns wrong status codes or a 200 with an error fragment where JS expects a status, the notice/pending state differs from spec.
8. **Opening data has local image paths and generated HTML.** Death Flag's opening text carries 12 Markdown images served at `/data/images/death_flag/...`; `markdown_to_html` converts only `Maker::WorldOpening` text with images, and `sanitize_prompt` strips image lines before LLM calls. The Go server must reproduce the same image URL serving route and markdown/escaping behavior, plus the World description block above the opening, or the reused CSS/JS shows broken images/layout.

## Risks for the slice

1. **Streaming expectation vs unchanged JS:** the owner's slice says "streaming", but today's dashboard has no token stream; unchanged JS will only show the final Narration after polling `/changes`+`/screen`. If token-by-token display is required, JS must change (out of the stated constraint) or the Go server needs a new endpoint the old JS does not read.
2. **Full `/screen` part coupling and session/tab state:** the Game tab load asks for 10 parts (including out-of-scope autoplay/options/more-actions/visual-sidebar) and header/failure-banner; one missing/500 part fails the entire screen, and restored session tabs ask for other tab parts. The Go server must answer every part in the exact `<template data-part>` format with `X-Revision`/`X-Game` and minimal empty templates for out-of-scope pieces.
3. **Game start and prompt/infrastructure breadth:** starting a Game in the browser lives on the out-of-scope Games tab (`/fragment/games/new`, Games panel) while boot auto-creates one only for the boot World; and matching today's semantics requires the default prompt preset pipeline (including story-memory/Options branches that must be skipped correctly), Quantifier+state rules, busy/409/X-Revision rules, and the exact error/status DOM contract.
