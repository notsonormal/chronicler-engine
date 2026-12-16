# Research: how the family handles several starting scenarios and objectives

Status: research pack for ticket 03. All web sources were read on 2026-12-15.
Chronicler facts come from this repository at `git rev-parse HEAD` = `bea1830c045b82aeab43407700067e96ba7c26ae`. A recovery pass re-read some of them at `39782a3d56addf2088ed74b4bf2bbf1f5f29b683`. The schemas and `src/domain/model` did not change between the two commits.

Epistemic marks: `known` means a cited source says it or a cited code path shows it. `inferred` means this pack draws the conclusion from cited facts. `guessed` means no source supports it.

## Corrections after the recovery pass

The researcher's context was compacted 21 times, so some findings were lost or smoothed over. A recovery pass checked the pack against the sources. The full list of recovered items is in [research-scenarios-and-objectives-recovered.md](research-scenarios-and-objectives-recovered.md). Each change to this pack:

- Marinara Engine does have per-Character goals: Game mode `partyArcs`, and the Narrative Director's Character arc. Smart-Memory's State Ledger has `active_goal` per Character. The Summary, the Marinara and Smart-Memory sections and the table no longer say otherwise.
- Chronicler does have fired-Trigger state. The Swipe state holds it. What it lacks is a way for a Scenario to set that state at the start of a Game. The Summary, the table and the open questions say this now.
- Smart-Memory defaults are 700 tokens, `IN_CHAT`, depth 2, System role and at most 10 arcs. The 400 tokens and `IN_PROMPT` are fallbacks for a missing setting. The source paths in S10 are fixed.
- SillyTavern knows only `@@activate` and `@@dont_activate`. It does nothing with `@@is_greeting`. It also has no `group_only_greetings`.
- Issues #1304, #3749 and #3263 now carry their status and the maintainers' replies. #5857 and #3851 are added.
- The chub.ai card data came through the `r.jina.ai` proxy. A direct call to `api.chub.ai` returned a "Blocked" page.
- Group-chat greetings: the docs, the code (a random greeting for each member, with an event) and issue #1867 are reconciled.
- Added from the recovered list: per-chat scenario override, Alternate Fields, route cards, the guide on greetings, Marinara's Secret Plot, hidden arcs and story scripts, and the different ways that completion is decided.

## Summary

- `known`: The family gives one card several openings by putting extra first-message texts in `alternate_greetings`; they are swipes of the first message, not separate card definitions [S1][S3][S4].
- `known`: Character Card V3 adds `group_only_greetings` for group chats and a lorebook decorator, `@@is_greeting`, that matches only when a given greeting is active [S2]. SillyTavern uses neither: its world-info code knows only `@@activate` and `@@dont_activate`, and its core has no `group_only_greetings` [S4].
- `known`: SillyTavern keeps one scenario field and one Character definition for all greetings. Users have asked for per-greeting scenario, Author's Note or lorebook state, and authors work around this with inline instructions and variables [S6][S13]. The variable workaround is fragile: issue #5857 (open) reports that every greeting's `{{setvar}}` runs on every generation [S6].
- `known`: The Objective extensions keep a task tree in chat metadata, inject only the current task into the prompt, and use a separate model call to ask whether that task is complete [S7][S8].
- `known`: Story Arc plans arcs with beats, milestones, secrets and clues. A background reply watcher decides when a beat is fulfilled, and only the current milestone or pressure is injected during play [S9].
- `known`: Smart-Memory extracts open narrative threads as story arcs, stores them in chat metadata, and injects them as a prompt section. Pinned arcs can be stored at Character or group level [S10]. Its State Ledger, off by default, also keeps an `active_goal` for each Character and an `objective` for each faction [S10].
- `known`: Marinara Engine's Quest Tracker is a post-processing Roleplay agent. It gets JSON quest changes from the model, merges them into the player's active quests and journal, and injects an Active Quests section when enabled [S11][S12]. Its Narrative Director keeps a hidden Secret Plot, with an arc for the protagonist and one for a chosen Character [S11].
- `known`: Marinara Engine's Game mode gives each party member a personal arc with a goal and a completed flag (`partyArcs`). The game master writes them at setup and at session end. The party agent reads them each turn. The game master's own turn prompt does not hold them [S11].
- `known`: Most other mechanisms have one objective tree, arc list or quest list for the whole chat [S7][S8][S9][S10][S12]. Per-Character goals exist only in Marinara's party arcs and Character arc and in Smart-Memory's State Ledger, and all of these are written by a model.
- `inferred`: Chronicler already has several Scenarios per World, and its Swipe state already holds fired Triggers and meeting counts. But a Scenario sets only the starting Room, the opening text and the Characters present, with one meeting each. It cannot set other state at the start of a Game. Chronicler has no semantic task check, arc plan, mutable quest list or per-Character goal [Chronicler: `data/schemas/world.schema.json`, `src/domain/model/trigger.rs`, `src/domain/model/state/swipe_state.rs`].

## Several starting scenarios

### Card format

`known`: Character Card V2 defines `alternate_greetings` as `Array<string>`. Its normative text says:

> Frontends **MUST** offer "swipes" on character first messages, each string inside this array being an additional "swipe". [S1]

`known`: The V2 `scenario` field is a single string on the card, and `first_mes` is a single string. They are not repeated per greeting [S1].

`known`: Character Card V3 keeps `alternate_greetings: Array<string>` and makes `group_only_greetings: Array<string>` a required field. The spec says:

> This value *SHOULD* be considered as the additional greetings that the character card would use, only for group chats. [S2]

`known`: V3 also defines a lorebook decorator named `@@is_greeting`. It says an entry *MUST NOT* be considered a match if the active greeting index is not equal to the decorator value. Index 0 is the default greeting, 1 is the first `alternate_greetings` entry, and so on [S2].

`inferred`: In the V3 card object, greetings are still plain strings. There is no per-greeting object holding a separate scenario, cast, Author's Note or variable set. The lorebook `@@is_greeting` decorator is the only greeting-conditioned card field defined by V3 [S2].

`known`: SillyTavern does not implement that decorator. Its world-info code has `const KNOWN_DECORATORS = ['@@activate', '@@dont_activate'];`, and a search of the clone at `82b64a45` for `is_greeting` finds nothing [S4: `public/scripts/world-info.js` line 100]. So the spec's one greeting-conditioned field has no effect in SillyTavern. A search for `group_only` finds nothing in SillyTavern either, so its core ignores `group_only_greetings`. Marinara Engine only passes that field through its importer [S15].

### Apps: SillyTavern

`known`: SillyTavern docs say:

> Messages added here are displayed as additional 'swipes' for the character's first message when starting a new chat. If the character is part of a group chat, the system randomly selects one of these greetings to initiate the conversation. [S3]

`known`: In SillyTavern code at commit `82b64a45c34facbc98ff4b9f33c067d3ccab6a17`, `getFirstMessage()` builds the first message and puts the default greeting plus all `alternate_greetings` into `message.swipes` [S4: `public/script.js`].

`known`: The same code emits `MESSAGE_RECEIVED` and `CHARACTER_MESSAGE_RENDERED` with the `first_message` reason when a fresh chat has one message. Greetings become ordinary chat messages, not state objects [S4: `public/script.js`].

`known`: For group chats, the code picks a greeting for each member of a fresh group chat. `getFirstCharacterMessage` takes the first message plus the alternate greetings, picks one at random, and emits `CHARACTER_FIRST_MESSAGE_SELECTED` so an extension can replace it. Each member's greeting becomes a separate first message, not a swipe [S4: `public/scripts/group-chats.js` lines 285–297 and 578–600]. The docs agree. Issue #1867 (closed 2024-05-19) says "you're only able to use the first/default greeting for each character" and asks for alternate greetings in group chats [S6]. The clone has no history, so this pack does not know when the code changed. The issue most likely describes an older state (`inferred`).

`known`: The separate Extension-GroupGreetings adds a group-only greeting editor. It stores `group_only_greetings` (and a legacy extension field) on the card. The player can choose random selection or a user pick popup [S5].

`known`: SillyTavern has chat-local variables through `/setvar` and `{{setvar::name::value}}`, with `{{getvar::name}}` to read them [S14].

`known`: Users asked for a scenario or Author's Note for each greeting. The requests were not built:

- #1304, "Separate Scenarios for Alternate Greetings": closed, labelled Stale and Inactive. A maintainer first asked "Have you tried the \"Chat Override Scenario\" feature?" and then wrote: "New card fields should be aligned with other frontends and character-sharing platforms, so I try to avoid adding them if there are alternatives. But anyway I don't see the practicality in Scenario field use at all. The LLMs are smart enough to infer the scenario from the context of the first message." [S6]
- #3749, "A way to set author's note or scenario per greeting": closed by a bot on 2025-04-09 under the label "Alternative Exists". The reporter used `{{setvar::CustomNote::value}}` in each greeting and said that swiping "1 -> 2 -> 1" leaves the value of 2. A maintainer suggested a variable for each greeting plus an auto-run Quick Reply that reads the swipe id and sets the real variable [S6].
- #3263, a first-message `{{setvar}}` that runs before the user writes: closed as "Not A Bug". A maintainer wrote that macros render a message, "there is no such thing as a 'temporary state'" in chats, and "Macros usually shouldn't have side effects" [S6].
- #5857, "Eager greeting resolution ... fires {{setvar}} from all greetings": open, created 2026-07-15. The report says `getCharacterCardFields()` resolves the first message and every alternate greeting on each generation, so unselected greetings overwrite the chosen greeting's variables [S6]. The code at `82b64a45` does resolve all of them in that function (`public/script.js` lines 3451–3494). That the effect is as reported is `inferred`; nobody reproduced it here.

`known`: SillyTavern has two hand-operated ways to change a scenario, and neither follows the greeting. A chat can hold its own scenario override (`chat_metadata.scenario`, which replaces the card's scenario for that chat) [S4: `public/script.js` lines 3442–3446 and 9002–9051]. The Alternate Fields extension keeps several versions of a field, including Scenario, and switches them with `/altfield field=<field_name> name=<alternate_name>` [S16]. The macro `{{charFirstMessage::N}}` (alias `{{greeting::N}}`) reads the text of greeting N, but not which greeting is active [S4: `public/scripts/macros/definitions/env-macros.js`]. The Greeting Tools extension adds greeting names and an in-chat switch, and needs the staging branch [S16].

`inferred`: In SillyTavern, a greeting can change prompt content beyond its own text only through shared mechanisms: a `setvar` run by greeting text (unreliable, see #5857), a hand-set scenario override or alternate field, or text the author places in the greeting itself. The spec's greeting-gated lorebook decorator has no effect there. The card's `scenario`, Character definition and lorebook remain shared [S2][S4][S6][S14].

### Apps: Marinara Engine

`known`: Marinara's docs say of alternate greetings: "When you start a Roleplay chat you can pick which one to use." The picker splits a greeting into its leading `[tag]` groups, a title and its text, and shows a list when a card has eight or more greetings [S15: `docs/characters/creating-and-editing-characters.md` line 104, `packages/client/src/lib/character-greetings.ts` lines 17 and 36].

`known`: A Marinara greeting can use the player's answers. Character questions are asked when a card joins a chat, and "The answers are stored as chat variables, so the card reads a different value in every chat and never needs editing". "A greeting can use a character question's `{{name}}` and shows the player's answer." Preset variables also resolve in greetings [S15: `docs/characters/interactive-onboarding.md` lines 65–73, `docs/prompts/preset-variables.md` lines 64–66].

`known`: Marinara documents the same side-effect trap: "A `{{setvar}}` inside a random option runs for every option before the choice is made", and a prompt section or lorebook entry that runs `{{setvar}}` overwrites a chat variable of the same name [S15: `docs/prompts/macros.md` lines 267 and 323]. Its macro that references another card adds that card's lorebooks, not its greetings [S15: `docs/prompts/macros.md` line 81].

### Author practice: sample of chub.ai cards

`known`: Four cards were read from chub.ai's gateway API on 2026-12-15 [S13]. The data came through the third-party proxy `r.jina.ai`, not directly. A direct call to `api.chub.ai` returned a "Blocked" page, and the researcher's notes say the other direct fetches of `api.chub.ai` also failed (the notes name Cloudflare as the cause). The proxy returns the gateway's JSON text, so the counts are the gateway's counts, but the pack did not check the proxy for changes. The table gives what the proxy returned.

| Card | Stars | First message chars | Alternate greetings | Greeting chars | Other card fields |
|---|---:|---:|---:|---:|---|
| Wizarding World (updated with 8 new greetings!) | 922 | 3,691 | 8 | 2,065 to 10,043 | Shared `scenario`, `system_prompt`, `post_history_instructions` |
| Demon Slayer | 86 | 4,235 | 8 | 1,523 to 3,516 | Embedded lorebook with 23 entries |
| Settlers of Drakonia | 1,520 | 5,188 | 8 | 4,237 to 5,240 | Long HTML briefing in each greeting |
| Welcome to Hogwarts | 114 | 1,101 | 0 | — | Single opening; not a multi-greeting card |

All counts are `known` from the proxied responses [S13]. The recovery pass re-counted Demon Slayer (8 alternate greetings, 23 lorebook entries) and Wizarding World (8 alternate greetings) from the saved cards, and they match.

`known`: The Wizarding World description lists nine named scenarios and calls the greetings starting scenarios. Its first greeting contains an inline tagged instruction, `<!#NARRATOR SYSTEM INSTRUCTIONS: ...>` that tells the model what must happen in the next reply. Its shared `scenario` field describes the common setting and plot situation [S13].

`known`: Every Demon Slayer greeting begins with a variable assignment, for example `{{setvar::arc::Kidnapper's Bog}}`. The card's post-history text ends with "World note: The current arc is the {{getvar::arc}} Arc. Nudge the plot toward relevant Demon Slayer Manga details." So the selected greeting sets a chat variable that other prompt text reads [S13]. The nine greetings each open one manga arc with a different lead Character. The 23 lorebook entries are Character profiles with name keys (for example `Tanjiro`, `Kamado`) and no greeting gate [S13]. Issue #5857 says this variable pattern can fail.

`known`: Each Settlers of Drakonia greeting starts with a long formatted status and situation report, including date, location, population and named Characters present. The shared `personality` field states the setting's mission: keep everyone alive, build the settlement and understand the creatures [S13].

`known`: The Wizarding World description tells the player how to make a scenario: edit the card's "Scenario" section in the chat's "Character Settings", then generate a new greeting. It also says: "Your girlfriend is not predefined so make sure to say who your girlfriend is in your messages for the bot to catch on." The greetings differ by relationship and event, and the shared definition stays the same [S13].

`known`: The Redmist Estate World in this repository already has two Scenarios that differ only in point of view (`bodyguard_intro` and `bodyguard_intro_second`) [Chronicler: `data/worlds/redmist_estate/world.json`].

`known`: More multi-greeting cards, from the cardex.zip mirror of chub.ai and from search results (not the gateway) [S17]:

- Rio, Rina, Akina: three relationship routes (Bro, Bully, FWB) and 12 greetings. The creator note says: "The AI is commanded to output the **[Route: X]** tag in every message header. This permanently anchors Rio's personality state to your chosen greeting without mixing them up!" A lorebook reads the tag. That is the author's claim, and nobody tested it. The route state lives in the chat text.
- Hermione: 80 greetings. The creator's scenario text says the player is a Gryffindor "unless the opening message refers to {{user}} otherwise". The notes number the openings by school year and event and add mood variants (Angry, Scared). The base text gives the default and the greeting overrides it.
- Kit: 16 greetings and one shared scenario. Toda Estate: 10 greetings and one shared scenario. Hanuel: "Three starting scenarios".

`known`: Authors give rules for this. The guide "Advanced Card Writing Tricks" says that main definitions and example messages must still fit every greeting, that the first greeting should hold all the information the user needs about the Character, and that later greetings can "focus on providing categorically different setups". It also warns that text inside a greeting "will eventually be lost to context" and suggests a card instruction that repeats it [S18]. Szain's guide says greetings "can present the plot in order, different POVs, or even different endings" (read as a search snippet only) [S18].

`inferred`: These authors solve the shared-definition problem by putting the whole past, situation and any local goal into the greeting text, and sometimes by using variables, inline instructions or route tags. The card still has one Character definition and one shared scenario field. The sample supports the limitation reported in the SillyTavern issues [S6][S13][S17][S18].

## Objectives

### SillyTavern Objective

`known`: The documentation says the extension lets the user set an Objective, breaks it into tasks, supports branched child tasks, and states:

> The completion status of each task in the list will be checked at certain intervals. [S7]

`known`: The Objective state is stored in `chat_metadata['objective']`. The saved state holds the task tree, prompts, chat depth, check frequency and generate frequency. Default chat depth is 2 and default check frequency is 3 [S7: `index.js`].

`known`: Only the current task is injected into the prompt. `setCurrentTask()` selects the first incomplete leaf task and calls `setExtensionPrompt(..., extension_prompt_types.IN_CHAT, chatDepth)` with text such as:

> Your current task is [{{task}}]. Balance existing roleplay with completing this task. [S7: `index.js`]

`known`: The task tree is walked depth-first. Completed parent tasks skip their children; a parent completes when its child tasks complete [S7 docs].

`known`: A `MESSAGE_RECEIVED` handler counts down the check interval. At zero it calls `checkTaskCompleted()`, which makes a separate `generateQuietPrompt` request asking whether the current task is complete and accepts a response containing `true` as completion. The user can also tick tasks by hand [S7: `index.js`].

`known`: There is one objective task tree per chat, not one per Character. The generated task prompt says tasks should consider the character traits of `{{char}}`, but the state is not attached to any Character record [S7: `index.js`].

`inferred`: The Objective extension gives pacing through a separate check request and prompt injection. It does not change Character state, Character presence or World state; it only changes the task list and the injected current-task text [S7].

### ST-SuperObjective

`known`: ST-SuperObjective is a fork-like extension with the same objective and task-tree model. It adds task hierarchy, configurable injection role, recently completed tasks, upcoming tasks, stats, history and a task duration setting [S8].

`known`: Its README describes:

> Automatic task completion checking at configurable intervals
> Manual task completion via checkboxes
> Manual task check via the Extras menu
> Parent tasks auto-complete when all children are done [S8]

`known`: The code keeps `chat_metadata['objective']`, default check frequency 3 and default injection frequency 1. It injects the current task in-chat with a configurable role (default System). The duration feature blocks automatic completion until a minimum number of messages has elapsed, even when the model would answer that the task is complete [S8: `index.js`].

`known`: The code tracks a single `currentTask` and a `taskTree`. The optional recently-completed and upcoming lists are parts of that one tree. It has no per-Character task collection [S8: `index.js`].

`inferred`: SuperObjective still reaches the prompt as a chat-level task directive and decides completion by a separate model question plus manual toggles and elapsed message count. It has no semantic world-state check and no Character-specific objective state [S8].

### Story Arc

`known`: The Story Arc extension describes itself as planning the next arc of a long-running roleplay and quietly steering the chat model toward it. Its README says arcs and knowledge live in the chat file, while settings and prompt edits live in SillyTavern settings [S9].

`known`: An arc has a tier (Episode, Act or Saga), ordered beats or milestones, a current focus, secrets, clues and triggers. Only the active milestone's pressure or the arc premise is injected; secrets, triggers and foreshadowing are gated by phase and focus [S9].

`known`: The code registers three prompt slots. The arc plan is injected at `IN_PROMPT` depth 0 as System. The knowledge block is injected at `IN_CHAT` depth 1. Pacing and signal directives are injected at `IN_CHAT` depth 0. Injection is rebuilt before each generation [S9: `lib/injection/narrator-prompts.js`, `index.js`].

`known`: Beat completion is by recognition:

> A beat completes when the story is recognised to have fulfilled it by the per-reply watcher ... through `completeBeats`. Each completion records the message it happened in (`beat.completion`). [S9: `lib/planning/beat-completion.js`]

`known`: The reply watcher runs after an AI reply, parses and strips `ARC_SIGNAL` markers for planted clues and fired triggers, and the beat completion record allows rollback when a swipe, deletion or branch ends before that message [S9: `lib/planning/beat-completion.js`, `index.js`].

`known`: Recognition needs proof. The watcher reports "two verbatim quotes, the event and a reaction to it in a later message, checked in code (findUptake)". A beat closes on uptake, not on the event alone [S9: `lib/knowledge/reply-watcher.js` lines 7–12]. Recognition is on by default (`autoTrack: true`); with it off, the player marks beats by hand [S9: `lib/core/settings.js` lines 117–120].

`known`: The arc itself closes by tier. "Episodes auto-complete; acts and sagas never close silently — they stay active with `readyToClose` so the player can re-plan (keeping undisclosed secrets) or close explicitly" [S9: `lib/planning/beat-completion.js` lines 118–135]. An arc can be Paused (its clock stops) or, for Acts and Sagas, Background (the model sees only its title, but its milestones are still recognised if the player plays the thread) [S9: README]. The injection budget is 3000 per chat (`injectionBudget`) [S9: `lib/core/constants.js` line 111].

`known`: Secrets can name their holders, and the injection can mark who knows a secret. The extension does not define a goal field on each Character or a per-Character beat list [S9: `lib/injection/builder.js`, `lib/planning/beat-completion.js`].

`inferred`: Story Arc separates the hidden plan, the current pressure sent to the narrator, and the model-side judge that recognises completion after a reply. A code check of the quotes limits what the judge can claim. Its unit is a chat arc list. Per-Character knowledge exists for secrets, but per-Character objectives do not [S9].

### Smart-Memory story arcs

`known`: Smart-Memory treats story arcs as open narrative threads. Its README says:

> Story arcs normally start fresh with each new chat. If you are running a continuing story across multiple chats ... you can **pin an arc** ... Pinned arcs are stored at the character level and appear automatically in every new chat with that character. Group chats support pinned arcs too. Pinned arcs in a group are stored against the group itself rather than any individual character, and appear automatically whenever that group starts a new chat. [S10]

`known`: Arcs are stored in `chatMetadata` as `storyArcs`. The model extracts new arcs and resolves closed arcs from the conversation, using `[arc]` lines in its answer. The extension also allows adding, resolving, re-opening and removing arcs by hand [S10].

`known`: Arc extraction runs in the batched extraction pass. The default pass interval is the smaller of `session_extract_every` and `longterm_extract_every`, both defaulting to 3 messages. Arc extraction reads the last 100 chat messages [S10: `index.js` line 834, `settings.js` lines 201 and 222].

`known`: The settings defaults for arcs are `arcs_max: 10`, `arcs_inject_budget: 700`, `arcs_position: IN_CHAT`, `arcs_depth: 2` and `arcs_role: SYSTEM` [S10: `settings.js` lines 243–249]. A saved budget of 200 or 400 is raised to 700 (`settings.js` lines 648–651). The README table agrees: "Injection token budget | 700" and "Arcs | In-chat @ depth 2" [S10]. The values 400 and `IN_PROMPT` are only fallbacks in `arcs.js` (`settings.arcs_inject_budget ?? 400`, line 878; `settings.arcs_position ?? extension_prompt_types.IN_PROMPT`, line 907), used when a setting is missing. Active unresolved arcs go in with `setExtensionPrompt`, with a content that starts `Active story threads:`. When the content passes the budget, the oldest arcs drop first. With the unified injection option on, per-tier depth and position are off [S10]. An earlier version of this pack gave 400 tokens and `IN_PROMPT` as the defaults. Both were wrong.

`known`: The model writes `[arc]` and `[resolved]` lines. Its instructions say: "Only mark [resolved] if the conversation directly closes the arc - a promise kept, a mystery answered, a conflict ended. A related revelation is NOT a resolution." Code then closes the existing arc whose words overlap the `[resolved]` line by at least 25 percent (Jaccard). Two arcs count as duplicates at cosine 0.82, or word overlap 0.4 without embeddings [S10: `prompts.js` line 317, `parsers.js` line 286, `arcs.js` lines 110–135].

`known`: The State Ledger is a separate tier, off by default. It keeps state cards for named entities. A Character card has `location`, `injuries`, `outfit_disguise`, `mood`, `active_goal` and `carried_items`. A faction card has `leadership`, `objective`, `alliances` and `hostility_level`. A model fills the cards from the chat, once per pass. The cards are chat-scoped and inject at depth 1 [S10: `prompts.js` lines 945–948, README].

`known`: Smart-Memory also has other memory tiers, including per-Character knowledge and perspectives blocks, but story arcs themselves are a chat-scoped list of open threads, optionally pinned to a Character or group across chats [S10].

`inferred`: Smart-Memory's arcs are extracted status text, not a task tree with completion checks. The model identifies open and closed threads, code matches closings by word overlap, and the user can resolve them manually. The arc list has no per-Character objective list and no current task. The State Ledger does give each Character a model-extracted `active_goal`, as a state field and not as a task [S10].

### Marinara Engine Quest Tracker

`known`: Marinara Engine has a built-in Quest Tracker package. The manifest sets `phase: post_processing`, `enabledByDefault: false`, `defaultInjectAsSection: true`, `modeAllowlist: ["roleplay"]`, and describes it as keeping "track of your quests, their goals, and their rewards" [S11][S12: `packages/quest/manifest.json`, `agents.json`].

`known`: The documentation says tracker agents keep a running record, and **Add as Prompt Section** adds the agent's latest output to the prompt. It is on by default for tracker agents except Expression Engine and Background [S11].

`known`: The default prompt tells the model to track meaningful quest changes after the latest assistant message and respond only with JSON containing `updates` with `action` values `create|update|complete|fail`, `questName`, `objectives` with `{text, completed}`, rewards and notes. The default template caps the player at three active non-completed quests; other built-in templates remove the cap or cover other styles [S12].

`known`: In engine code, the post-processing result is normalised and merged into `playerStats.activeQuests`. Each update is also written to the journal with `upsertQuest`. The quest model itself chooses `complete` or `fail`; there is no separate completion-check request [S11: `packages/server/src/services/generation/agent-result-effects/trackers.ts`, `packages/shared/src/utils/quest-state.ts`].

`known`: The prompt context builder emits an `Active Quests` block from `stats.activeQuests` when the quest agent is active and section injection is on. It formats each quest name and objective lines with `[ ]` or `[x]` [S11: `packages/server/src/services/generation/committed-tracker-context.ts`].

`known`: The game state type `QuestProgress` has `questEntryId`, `name`, `currentStage`, `objectives` and `completed`. It is part of the player's stats; it is not attached to a Character record [S11: `packages/shared/src/types/game-state.ts`].

`known`: Game Mode also keeps a journal with quests, and a structured session recap lists active and completed quest names. The Roleplay Quest Tracker agent is separate from this Game Mode journal path [S11: `packages/server/src/services/game/journal.service.ts`, `official-agent-knowledge.ts`].

`known`: Marinara stores the Game mode tracker state per Swipe: a `game_state_snapshots` row holds a `messageId` and a `swipeIndex`. The quest merge sets `autoRemoveFullyCompleted: true`, so a quest whose objectives are all done is removed [S11: `packages/server/src/db/schema/game-state.ts`, `trackers.ts` line 201]. Other Quest Tracker templates exist: "Epic Campaign" has no cap on active quests, and "Real-Life Goals" tracks goals that the user states [S12]. The docs say: "Characters and quests belong to the story, so you cannot add their cards here." [S15: `docs/roleplay/hud-and-trackers.md` line 171]

`inferred`: The Quest Tracker is a model-maintained state list with a prompt section. It pushes the story by keeping active goals and objectives visible. It does not plan tasks structurally with a separate judge, and it has no per-Character objectives. Other Marinara features do (see below) [S11][S12].

### Marinara Engine: Narrative Director and Secret Plot

`known`: The Narrative Director is an agent for Roleplay chats. "**Push Story** nudges one reply" and then turns itself off. The player picks "Naturally" or "Randomly" each time. "**Secret Plot** keeps a hidden long-term arc that shapes many replies." It is off by default. "The plan is added to the prompt but stays hidden from you unless you reveal it." It updates every Run Interval messages (default 8, range 1 to 100). The arc has a description, a "Protagonist arc", a "**Character arc**: where one chosen character is heading" and a "**Completed**" box that the player ticks [S15: `docs/roleplay/narrative-director.md`].

`known`: The default prompt tells the model to "evaluate whether the previous arc has been resolved by the actual story so far" and to return `completed=true`; a follow-up pass then writes the next arc. It says not to write "instructions for exact character actions" and not to "decide for the user" [S15: `packages/shared/src/constants/agent-prompts.ts`, `NARRATIVE_DIRECTOR_SECRET_PLOT_PROMPT`].

`inferred`: This is a hidden plan, kept by a model, that pushes the story without saying so. Its completion is a model judgement on a schedule, with a manual override. It has one Character arc, not one for each Character.

### Marinara Engine: Game mode arcs and story scripts

`known`: Game mode keeps a hidden `storyArc` and `plotTwists` for the game master. Both go into the game master's prompt as `<story_arc_secret>` and `<plot_twists_secret>`. The party agent does not get them: "They do NOT know the GM's secret story arc or plot twists" [S15: `packages/server/src/services/game/gm-prompts.ts` lines 771–781, `party-prompts.ts` line 108]. The setup prompt writes the arc as "SECRET. Compact campaign arc in 2-4 sentences: premise, central tension/antagonist if any, escalation style, and possible end state". The session-end prompt refreshes it "only if this session materially advanced or changed it" (`gm-prompts.ts` lines 3018 and 3176). The player can read it under "Show Spoilers" and can ask for a rewrite with "Update Plot Arcs" [S15: `docs/game/sessions-and-saves.md` lines 90 and 112–116].

`known`: Each party member has a personal arc. `PartyArc` has `name`, `arc`, `goal` ("Their personal goal that drives this arc"), `completed` and `resolution` [S15: `packages/shared/src/types/game.ts` lines 152–162]. The game master's setup prompt must return `partyArcs`. The party agent reads them every turn: "Each party member has a personal arc — a side-quest or character story centered on them. Use these to inform their motivations, dialogue, and behavior." Each arc prints `Arc:`, `Goal:` and `Status: completed|active` [S15: `party-prompts.ts` lines 38–46]. At session end the game master gets the current arcs and must "return the FULL array of party arcs ... If an arc completed, mark \"completed\": true and include a short \"resolution\" note" [S15: `gm-prompts.ts` lines 3178 and 3255, `game.routes.ts` lines 9300–9301]. The game master's turn prompt has no `partyArcs` field: its context type `GmPromptContext` (from line 63) and its system prompt builder (lines 750–833) hold the story arc, the plot twists, the campaign plan, the session summaries and the party cards, but not the arcs. The arcs sit in chat metadata (`gamePartyArcs`), not in the per-Swipe snapshots.

`inferred`: These are per-Character goals that live next to the Character's card and reach a prompt only through one agent (the party agent). A model writes them and decides completion once per session. They are not checked after each reply.

`known`: Marinara's story scripts hold authored objectives with rule-based completion. "A flag becomes a **quest objective** in the journal with `quest`". "A yes-or-no objective is done when its flag is true; a number objective when it reaches its `goal`". An objective can be `"hidden": true` until an event shows it. The doc says: "Story scripts belong to Overworld games, which are not released yet" [S15: `docs/development/writing-story-scripts.md` lines 3, 64, 81]. This is the only objective mechanism in the family that this pack found with completion decided by a rule and not by a model.

## Comparison with Chronicler today

`known`: Chronicler's `World` schema has a `scenarios` array. Each Scenario has `id`, `name`, `description`, `starting_room_id`, `text` and `characters` (the ids present at the start). `additionalProperties` is false, so there are no other Scenario fields [Chronicler: `data/schemas/world.schema.json`].

`known`: A Character has `description`, `personality`, `scenario`, `example_dialogue`, `summary`, `inventory`, `relationships` and `triggers`. A Trigger has a requirement, narration, repeat flag and optional room. The requirement compares the Character's `times_met` count against a threshold with `Eq`, `Lt` or `Gte` [Chronicler: `data/schemas/character.schema.json`, `src/domain/model/trigger.rs`].

`known`: A present Character's card `scenario` field is rendered under the label `Scenario:` in the prompt. This is the card field, not the World's Scenario object [Chronicler: `src/application/prompting/assembler.rs`].

`known`: The Author's Note is a Game setting. The prompt system places it in narrator calls, and an Options call can see it. It is free text, not parsed or checked [Chronicler: `docs/diataxis/reference/narrative/prompt_system.md`].

`inferred`: Chronicler's Scenario is already a separate object per starting situation, unlike a card's shared scenario field. The gap is what a Scenario can set and what can then change during play.

| Mechanism | What Chronicler has today | What Chronicler lacks |
|---|---|---|
| Several openings on one character | `known`: many Scenarios per World, each with opening text, starting Room and starting Characters present [world schema]. | `inferred`: a Scenario cannot change Character fields or set variables; no mid-Game switch from one Scenario start to another. |
| Greeting-specific lorebook or state | `known`: Triggers are attached to Characters and can test `times_met` and optional room; Character `scenario` is static text [character schema, `trigger.rs`]. | `known`: the Swipe state holds fired Triggers, meeting counts and an event record [`swipe_state.rs`, CONTEXT.md "Swipe state"]. A Scenario sets only one meeting for each Character present (`init_scenario_characters`). `inferred`: no way for a Scenario to set `times_met` or mark a Trigger as fired at the start of a Game, no Scenario condition on a Trigger, no variables, inventory changes or Character overrides per Scenario. |
| Group-only greeting or group selection | `known`: Scenarios are selected when a Game starts; a World has `default_scenario_id` [world schema]. | `inferred`: no group-chat equivalent, no random greeting pool, no per-member greeting selection. |
| Task tree with periodic completion check (Objective, SuperObjective) | `known`: Author's Note gives lasting free-text direction; Triggers give one-shot event Narrations on a count threshold [prompt docs, `trigger.rs`]. | `inferred`: no objective or task record, no injected current task, no separate completion question, no manual task ticks, no task history, no per-Character task list. |
| Planned arc with beats and recognition (Story Arc) | `known`: World has `global_rules`, description and Scenarios; Characters have Triggers with narration prompts [world and character schemas]. | `inferred`: no hidden arc plan, no ordered beats or milestones, no phase-gated secrets/triggers, no per-reply watcher that recognises semantic completion, no rollback of recognition on swipe. |
| Extracted open threads (Smart-Memory) | `known`: Story memory summarises history; Trigger event Narration adds an event [CONTEXT.md]. | `inferred`: no extracted list of open threads, no prompt slot for active arcs, no pinning across Games or to a Character/group. |
| Mutable quest log (Marinara Quest Tracker) | `known`: Character `inventory` is static schema data; Scenarios and Character descriptions can mention goals [character schema]. | `inferred`: no game-state quest list, no objective checkboxes, no post-processing agent that updates quests, no Active Quests prompt section or journal. |
| Objectives per Character | `known`: each Character has static `description`, `personality`, `scenario`, `relationships`, and a `times_met` count in the Swipe state [character schema, `trigger.rs`, `swipe_state.rs`]. | `inferred`: no per-Character mutable goal, progress stage, completion flag or prompt section for that Character's goal. Marinara's party arcs (goal, completed, resolution), its Secret Plot Character arc and Smart-Memory's State Ledger `active_goal` do this, all written by a model [S10][S11]. |
| Completion decided by model or watcher | `known`: Trigger firing uses deterministic count/room rules in game rules; Narrator writes text [CONTEXT.md, `trigger.rs`]. | `inferred`: no model-facing check that asks whether a goal is met, and no background recognition pass over the narration. Rule-based completion is the family's rare case (Marinara story scripts, unreleased) and fits how Triggers already work. |

## Open questions for the owner

- Should a Scenario be allowed to set a different initial state for Characters (meeting count, inventory, relationships, Triggers already fired), or should a Scenario remain only a start Room, opening and present cast?
- Should one World have any state that persists across Games, or should every Game start clean from its Scenario?
- Are objectives a World or Scenario concern, a Game setting, or both?
- Should objectives be stored in the engine and enforced by rules, or written in the prompt as guidance and left to the narrator?
- Who decides completion: a deterministic condition, a separate model check, or the narrator's own output?
- Does the owner want objectives for Characters, or only story-level pressure? If per Character, should they be visible to the narrator only when that Character is present?
- Should an objective be hidden from the player, and should secrets or plan details be held back by phase?
- Is a structured quest list needed, or is an Extracted open-thread list closer to what the owner wants?
- Should a Scenario be able to pick a different set of Triggers, or condition an existing Trigger on the Scenario?
- What should happen when the player changes a Scenario after the Game has started, if anything?

## Sources

All URLs were read on 2026-12-15. Repository code was read at the commit named.

- **[S1]** Character Card V2 specification, `alternate_greetings` and V2 type definitions. https://raw.githubusercontent.com/malfoyslastname/character-card-spec-v2/main/spec_v2.md (read 2026-12-15).
- **[S2]** Character Card V3 specification, `group_only_greetings` and `@@is_greeting`. https://raw.githubusercontent.com/kwaroran/character-card-spec-v3/main/SPEC_V3.md (read 2026-12-15).
- **[S3]** SillyTavern docs, Character Design, Alternate Greetings. https://docs.sillytavern.app/usage/core-concepts/characterdesign/ (read 2026-12-15).
- **[S4]** SillyTavern repository at commit `82b64a45c34facbc98ff4b9f33c067d3ccab6a17`, `public/script.js`, `public/scripts/world-info.js`, `public/scripts/group-chats.js`, `public/scripts/macros/definitions/env-macros.js`. https://github.com/SillyTavern/SillyTavern/blob/82b64a45c34facbc98ff4b9f33c067d3ccab6a17/public/script.js (read 2026-12-15).
- **[S5]** SillyTavern Extension-GroupGreetings, README and code at commit `52e74dd35dd6f1cfe7dbd9ce3b8b6c4a2ac1fba1`. https://github.com/SillyTavern/Extension-GroupGreetings (read 2026-12-15).
- **[S6]** SillyTavern GitHub issues: #1304, Separate Scenarios for Alternate Greetings, https://github.com/SillyTavern/SillyTavern/issues/1304; #3749, A way to set author's note or scenario per greeting, https://github.com/SillyTavern/SillyTavern/issues/3749 (read 2026-12-15). Added by the recovery pass, from the saved transcript: #3263 (closed, Not A Bug), #3851 (closed), #5857 (open), #1867 (closed), #527 (closed). Status as in the transcript at the time of reading.
- **[S7]** SillyTavern Extension-Objective docs and code at commit `c04a263e2007231f13b8f17d4adcb1aa2a5b75f8`: https://docs.sillytavern.app/extensions/objective/ and https://github.com/SillyTavern/Extension-Objective/blob/c04a263e2007231f13b8f17d4adcb1aa2a5b75f8/index.js (read 2026-12-15).
- **[S8]** ST-SuperObjective README and `index.js` at commit `0510988bcce7ba4fdd1aed89c5b95fec3297e5ce`. https://github.com/ForgottenGlory/ST-SuperObjective (read 2026-12-15).
- **[S9]** Story Arc README, `index.js`, `lib/injection/narrator-prompts.js`, `lib/injection/builder.js`, `lib/planning/beat-completion.js` at commit `707b6d9f9775f7f9638b1d0c09900460c9700c9f`. https://github.com/coragon77/StoryArc (read 2026-12-15).
- **[S10]** Smart-Memory README, `index.js`, `settings.js`, `arcs.js`, `parsers.js`, `prompts.js` and prompt files at commit `a7f6c8e67efb0442921d060e048b40fab00caa07`. https://github.com/senjinthedragon/Smart-Memory (read 2026-12-15).
- **[S11]** Marinara Engine repository at commit `743be3a04298f1286cf2120dda72fd12ec5badc5`: `docs/agents/built-in-agents.md`, `packages/shared/src/types/game-state.ts`, `packages/shared/src/types/game.ts`, `packages/shared/src/utils/quest-state.ts`, `packages/server/src/services/generation/agent-result-effects/trackers.ts`, `packages/server/src/services/generation/committed-tracker-context.ts`, `packages/server/src/services/game/journal.service.ts`. https://github.com/Pasta-Devs/Marinara-Engine (read 2026-12-15).
- **[S12]** Marinara Agents repository at commit `ed8a62e0f85cfe0e1590e1615a50dfb1c7ba8634`, Quest Tracker package: `packages/quest/manifest.json`, `packages/quest/agents.json`, `packages/quest/locales/en.json`. https://github.com/Pasta-Devs/Marinara-Agents (read 2026-12-15).
- **[S13]** chub.ai gateway API responses, fetched through the `r.jina.ai` proxy on 2026-12-15 (not directly; see Author practice):
  - https://gateway.chub.ai/api/characters/Anonymous/wizarding-world-3a4374295000?full=true
  - https://gateway.chub.ai/api/characters/Anonymous/demon-slayer-debb17cf7bd5?full=true
  - https://gateway.chub.ai/api/characters/miyo_rin/settlers-of-drakonia-a4476f3635c5?full=true
  - https://gateway.chub.ai/api/characters/NG/welcome-to-hogwarts-36c0129385e9?full=true
- **[S15]** More Marinara Engine files at commit `743be3a04298f1286cf2120dda72fd12ec5badc5`, read by the recovery pass: `docs/characters/creating-and-editing-characters.md`, `docs/characters/interactive-onboarding.md`, `docs/prompts/macros.md`, `docs/prompts/preset-variables.md`, `docs/roleplay/narrative-director.md`, `docs/roleplay/hud-and-trackers.md`, `docs/game/sessions-and-saves.md`, `docs/development/writing-story-scripts.md`, `packages/client/src/lib/character-greetings.ts`, `packages/server/src/services/game/gm-prompts.ts`, `packages/server/src/services/game/party-prompts.ts`, `packages/server/src/routes/game.routes.ts`, `packages/server/src/services/import/st-character.importer.ts`, `packages/shared/src/constants/agent-prompts.ts`. Clone at `/tmp/research/Marinara-Engine`.
- **[S16]** SillyTavern Alternate Fields and Greeting Tools extension pages, from the saved transcript: `~/.local/share/chronicler-evidence/new-worlds/a2-session/full-transcript.txt` lines 40998–41022 and 8134–8150. The Greeting Tools code was not read.
- **[S17]** cardex.zip mirror pages of chub.ai cards (Rio Rina Akina, Hermione, Kit, Toda Estate) and a chub search snippet (Hanuel), in the same transcript, lines 131054 and 132583–133555.
- **[S18]** Card-writing guides in the same transcript: https://rentry.org/AdvancedCardWritingTricks (lines 4470–4686), the pixiguide (lines 7674–7855) and a snippet of Szain's guide (line 82707).
- **[S14]** SillyTavern STscript Language Reference, variables. https://docs.sillytavern.app/usage/st-script/ (read 2026-12-15).
- **[Chronicler]** Chronicler Engine repository at commit `bea1830c045b82aeab43407700067e96ba7c26ae`: `CONTEXT.md`, `data/schemas/world.schema.json`, `data/schemas/character.schema.json`, `src/domain/model/trigger.rs`, `src/application/prompting/assembler.rs`, `src/domain/model/state/swipe_state.rs`, `docs/diataxis/reference/narrative/prompt_system.md`. Recovery-pass checks at `39782a3d56addf2088ed74b4bf2bbf1f5f29b683`.
