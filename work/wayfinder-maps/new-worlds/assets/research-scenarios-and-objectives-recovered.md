# Recovered findings for ticket 03

This file lists what the research pack lost. It supports [the research pack](research-scenarios-and-objectives-in-the-family.md) for ticket 03 of the map [Find and build Worlds worth playing](../map.md).

## How this list was made

The researcher worked in one long session. Its context was compacted 21 times, so findings were lost or smoothed over. Seven recovery agents read the session in parts and wrote lists of what the pack lost (`~/.local/share/chronicler-evidence/new-worlds/a2-session/recovery/part-1.md`, `part-2.md`, `part-3.md`, `part-3-a.md`, `part-3-b.md`, `part-4.md`, `part-5.md`). Their lists overlap and sometimes disagree.

This pass merged the seven lists into one deduplicated list. For each item it checked the source on disk and kept only what a source supports. It did not fetch new web pages.

Sources on disk:

- `~/.local/share/chronicler-evidence/new-worlds/a2-session/full-transcript.txt` (every tool result; cited as "transcript line N").
- `~/.local/share/chronicler-evidence/new-worlds/a2-session/chub-cards/` and `.../sources/` (card data and saved source files).
- Clones: `/tmp/research/Marinara-Engine` (commit `743be3a04298f1286cf2120dda72fd12ec5badc5`), `/tmp/research/SillyTavern` (`82b64a45c34facbc98ff4b9f33c067d3ccab6a17`), `/tmp/research/StoryArc` (`707b6d9f9775f7f9638b1d0c09900460c9700c9f`), and the Smart-Memory clone `/tmp/pi-github-repos/runtime-Rznk6Q/a5b4b45f07f0851f1f1407430f5cf99bbcf4a05e2ec7ada409bbc2c681e92b54` (`a7f6c8e67efb0442921d060e048b40fab00caa07`).
- Chronicler at `39782a3d56addf2088ed74b4bf2bbf1f5f29b683`. The pack was written at `bea1830c`. `git diff bea1830c HEAD -- data/schemas src/domain/model` is empty, so the schemas and the model code did not change between them.

Marks: `known` (a source says it and this pass saw the source), `inferred` (drawn from known facts), `guessed` (no source). The marks apply to the claim, not to whether the app works well.

Item IDs are stable: A = starting scenarios and greetings, B = state set up by a greeting, C = real card examples, D = objectives, quests and arcs, E = goals per Character, F = how completion is decided, G = other map questions, H = Chronicler side.

## How contradictions were settled

- **Smart-Memory defaults (400 or 700, IN_PROMPT or IN_CHAT).** The settings default is 700 tokens, IN_CHAT, depth 2, System role, at most 10 arcs. The 400 and IN_PROMPT values are fallbacks in `arcs.js` for a missing setting. Both recovery sides were partly right. See D1.
- **Group greetings (docs, issue #1867, code).** At release 1.19.1 the code picks one greeting at random for each member of a fresh group chat. The docs agree. Issue #1867 asked for a choice and described an older state. See A3 and A4.
- **Does Marinara's game master see the party arcs?** Not in its turn prompt. It writes them at setup and gets them back at session end. The party agent reads them each turn. See E1.
- **Is the fired-Trigger state missing?** No. The Swipe state holds it. See H1.

## A. Several starting scenarios and greetings

**A1. SillyTavern ignores the V3 lorebook decorator `@@is_greeting`.** `known`.
Source: `/tmp/research/SillyTavern/public/scripts/world-info.js` line 100: `const KNOWN_DECORATORS = ['@@activate', '@@dont_activate'];`. A search of the whole clone for `is_greeting` finds nothing. `parseDecorators` (lines 4652–4690) drops other `@@` lines from the entry text. That it then does nothing with them is `inferred`.
Also in the transcript: `~/.local/share/chronicler-evidence/new-worlds/a2-session/full-transcript.txt` lines 31019 and 47378.
Matters: the one greeting-conditioned field in the V3 spec has no effect in SillyTavern.

**A2. SillyTavern has no `group_only_greetings`. Marinara only passes the field through.** `known`.
Source: a search of `/tmp/research/SillyTavern` for `group_only` finds nothing. In Marinara, the field appears only in the importer (`/tmp/research/Marinara-Engine/packages/server/src/services/import/st-character.importer.ts` line 1235). `readCharacterGreetings` in `/tmp/research/Marinara-Engine/packages/client/src/lib/character-greetings.ts` (lines 108–133) reads only `first_mes` and `alternate_greetings`.
Matters: group-only greetings work in SillyTavern only through the Extension-GroupGreetings (pack source S5).

**A3. SillyTavern picks a greeting at random for each member of a fresh group chat.** `known`.
Source: `/tmp/research/SillyTavern/public/scripts/group-chats.js` lines 285–297 and 578–600. For each member, `getFirstCharacterMessage` takes `[first_mes, ...alternate_greetings]`, picks one with `Math.random()`, then emits `CHARACTER_FIRST_MESSAGE_SELECTED` so an extension can replace it. The result is a separate first message per member, not swipes. The docs say the same (transcript line 1950: "the system randomly selects one of these greetings").
Matters: which Characters speak first in a group, and how an extension can change that.

**A4. Issue #1867 (closed 2024-05-19) describes an older state.** `known` for the text, `inferred` for the reading.
Source: transcript line 77034: "you're only able to use the first/default greeting for each character. I would like to be able to use an alternate greeting for each character in the group chat". The clone is shallow (one commit), so the date of the code change in A3 is unknown. See "Unverified".

**A5. SillyTavern has a per-chat scenario override.** `known`.
Source: `/tmp/research/SillyTavern/public/script.js` lines 3442–3446 (`chat_metadata.scenario || character.scenario`), 9002–9051 (an editor with a remove button), and `public/scripts/group-chats.js` line 561. The user sets it by hand. Nothing ties it to a greeting.

**A6. The Alternate Fields extension keeps several versions of a field, switched by hand.** `known`.
Source: transcript lines 40998 and 41022: "Switch alternates via `/altfield` command", `/altfield field=<field_name> name=<alternate_name>`. Scenario is one of the fields. No link to greetings.

**A7. The Greeting Tools extension names greetings and switches them in chat.** `known`.
Source: transcript lines 8134–8150: "Give every greeting a name, find the one you want instantly, generate new ones with your LLM, and switch between them directly in the chat." It needs the staging branch and the Experimental Macro Engine. Its code was not read.

**A8. The macro `{{charFirstMessage::N}}` (alias `{{greeting::N}}`) reads a greeting by index.** `known`.
Source: `/tmp/research/SillyTavern/public/scripts/macros/definitions/env-macros.js` lines 143–163. It returns greeting N. It does not tell which greeting is active. Whether another macro gives the active index was not checked.

**A9. Marinara lets the player pick a greeting, and the picker has tags, titles and a list view.** `known`.
Source: `/tmp/research/Marinara-Engine/docs/characters/creating-and-editing-characters.md` line 104: "When you start a Roleplay chat you can pick which one to use." `character-greetings.ts` line 17: "Splits a greeting into its leading `[tag]` groups, a title and the text after it." Line 36: `GREETING_LIST_MIN = 8`; `SwipePicker.tsx` line 119 shows a list when `swipeCount >= GREETING_LIST_MIN`.

**A10. Marinara's card-reference macro adds the other card's lorebooks, not its greetings.** `known`.
Source: `/tmp/research/Marinara-Engine/docs/prompts/macros.md` line 81: "The referenced card's initial greetings are not added. Enabled lorebooks attached to that card are added with it ... One prompt adds at most eight referenced character cards."
Matters: a cast member can enter the prompt without a greeting.

**A11. The guide "Advanced Card Writing Tricks" gives four rules for greetings.** `known`.
Source: https://rentry.org/AdvancedCardWritingTricks, in the transcript.
- Transcript line 4470: "When using alternate greetings, **ensure that your main defs and example messages are still applicable to every greeting**".
- Line 4472: "the first greeting should contain all information which you want the user to have about your character". Later greetings "can skip the introductory information and can focus on providing categorically different setups".
- Lines 4642 and 4686: a greeting can hold instructions for its own situation, but "**the invisible text will eventually be lost to context**". The guide's fix is a card instruction that repeats the information every message.
- Line 4538: a distance marker in every message "gives the story a clear focus and ending condition. This paces the story".
Matters: the shared definition is the author's own stated constraint, and greeting text decays as a chat grows.

**A12. The guide by Szain says greetings can carry the plot in order, other points of view, or other endings.** `known` as a search snippet only.
Source: transcript line 82707: "Alternative greetings can present the plot in order, different POVs, or even different endings. But if we make it actually linear, showing the developing plot, that's what actually makes people remember bots". The researcher did not read the full page.

**A13. The pixiguide names three jobs for a greeting.** `known`.
Source: transcript lines 7674–7676: "Describe the circumstances. Time, place, situation." / "Introduce the character to the user." / "Set a direction for the chat."

**A14. Issue #1304 is closed, labelled Stale and Inactive. The maintainer questioned the scenario field.** `known`.
Source: transcript line 17192 (labels), lines 30526–30533. A maintainer first asked: "Have you tried the \"Chat Override Scenario\" feature?" Then: "New card fields should be aligned with other frontends and character-sharing platforms, so I try to avoid adding them if there are alternatives. But anyway I don't see the practicality in Scenario field use at all. The LLMs are smart enough to infer the scenario from the context of the first message."

**A15. Issue #3749 is closed by a bot, with the label "Alternative Exists". The alternative is a variable plus a Quick Reply.** `known`.
Source: transcript lines 17198 and 20740–20790. A maintainer wrote: save a variable per greeting, "then, on the first generation have an auto-run QR that checks the current swipe id and sets your actual variable". The bot closed the issue on 2025-04-09 "due to no confirmation on the alternative solution". The reporter's own workaround broke on the order 1 → 2 → 1: "the CustomNote would be set to the value of 2 instead of 1".

**A16. Issue #527 (closed 2024-06-19): a card author says players dislike scenario-driven narratives.** `known` as a quote.
Source: transcript line 30340: "most of the cards I've made set up specific narratives, using the scenario field to establish a reason and/or direction for the RP ... people ain't fond of as they just wanna smash, not engage in a AI dri[ven story]". This is one author's view. It counters any claim that players want story direction.

## B. State set up by a greeting

**B1. Issue #5857 is open: every greeting's `{{setvar}}` runs on every generation.** `known` (the report and the code), `inferred` (the effect).
Source: transcript lines 30346 and 46970–46990 (created 2026-07-15, version 1.17.0 staging): "Macros with side effects ... placed in greetings are executed for **every** greeting on every generation, not just the selected one." The report's own example: first message sets `route` to A, the alternate greeting sets it to B, and after a generation `route` is A. In the clone, `getCharacterCardFields` (`/tmp/research/SillyTavern/public/script.js` lines 3451–3494) resolves `firstMessage` and `alternateGreetings` with `baseChatReplace` on every call. That matches the report. Nobody reproduced the bug in this research.

**B2. Issue #3263 is closed as "Not A Bug". The maintainer says macros are not meant to have side effects.** `known`.
Source: transcript lines 30695–30780 and 77027 (labels include "✖️ Not A Bug"). A maintainer wrote: "This is not really a bug ... Macros mostly exist for rendering content of a message/prompt ... In chats, there is no such thing as a 'temporary state' ... Macros usually shouldn't have side effects". The fix for a card with 273 alternate greetings: add `{{setvar::CustomNote::nil}}` to each greeting that does not set it.

**B3. Issue #3851 (closed 2025-11-11): a first-message `{{setvar}}` resets the variable on chat load.** `known` as a snippet.
Source: transcript line 77030: "it'll get set to whatever that setvar is. This is a bug because it occurs even in established chats". The page was not read in full.

**B4. Marinara has the same class of problem and documents it.** `known`.
Source: `/tmp/research/Marinara-Engine/docs/prompts/macros.md` lines 267, 323, 325: "Do not write variables inside a `{{random::...}}` block. A `{{setvar}}` inside a random option runs for every option before the choice is made"; "A prompt section or lorebook entry that runs `{{setvar}}` overwrites a chat variable of the same name, because both use one storage per chat". The player can also set chat variables by hand in Chat Settings.

**B5. Marinara's interactive onboarding stores the player's answers as chat variables, and a greeting can show them.** `known`.
Source: `/tmp/research/Marinara-Engine/docs/characters/interactive-onboarding.md` lines 65, 71, 73: "the answers are saved on the chat, not in a persona"; "A greeting can use a character question's `{{name}}` and shows the player's answer"; "The answers are stored as chat variables, so the card reads a different value in every chat and never needs editing". A character question is asked whenever the card is in the chat. Persona questions fill in only when the persona is made in the new-chat wizard. Whether onboarding uses `{{setvar}}` inside was not checked.

**B6. Marinara resolves preset variables in greetings.** `known`.
Source: `/tmp/research/Marinara-Engine/docs/prompts/preset-variables.md` lines 64–66: "Preset variables also resolve in character greetings, including choices confirmed after a greeting was created."

**B7. The Demon Slayer card uses a greeting variable to steer the plot.** `known`.
Source: `~/.local/share/chronicler-evidence/new-worlds/a2-session/chub-cards/full_Anonymous_demon-slayer-debb17cf7bd5.txt`. The first message and all 8 alternate greetings start with `{{setvar::arc::...}}`. The `post_history_instructions` end with: "World note: The current arc is the {{getvar::arc}} Arc. Nudge the plot toward relevant Demon Slayer Manga details."
Matters: this is the sample's one working example of greeting-set state. It relies on the setvar behaviour that #5857 reports as unreliable.

**B8. The Rio card keeps its route in the message text.** `known` as the author's claim, not tested.
Source: transcript lines 132973–132999 (page https://cardex.zip/c/rio-rina-akina-2c7fd28d): "The AI is commanded to output the **[Route: X]** tag in every message header. This permanently anchors Rio's personality state to your chosen greeting without mixing them up!" A lorebook reads the tag.
Matters: the route is state held in the chat text, and the engine does not know it.

**B9. Marinara stores quest and tracker state per Swipe.** `known`.
Source: `/tmp/research/Marinara-Engine/packages/server/src/db/schema/game-state.ts` lines 5–12: a `game_state_snapshots` row has `messageId` and `swipeIndex`. `packages/server/src/services/generation/agent-result-effects/trackers.ts` line 201 sets `autoRemoveFullyCompleted: true`. Marinara's party arcs are not in this table: they sit in chat metadata (`gamePartyArcs`, `game.routes.ts` lines 6781–6789 and 9248–9250).

## C. Real card examples

**C1. Wizarding World: nine named scenarios, one shared scenario field, a custom-scenario recipe.** `known`.
Source: `.../chub-cards/full_Anonymous_wizarding-world-3a4374295000.txt`. The description lists nine starting scenarios (greetings), "loosely to moderately based on the book" *Order of the Phoenix*, among them Dawn of Tyranny, Search Warrant, Cockblocked, Mischief Managed, Double-agent, Caught Red-Handed, A Desperate Gambit, The Locket and The Battle of Hogwarts. Scenarios differ by relationship and event (a girlfriend, Dumbledore's Army, a double-agent offer, open battle). The card says: "Your girlfriend is not predefined so make sure to say who your girlfriend is in your messages for the bot to catch on." Its recipe for a custom scenario: open a new chat, edit the "Scenario" section in "Character Settings", then "generate a new greeting". The author states the weak point and the manual fix. The shared `scenario` field sets the book's plot and Voldemort's return. The post-history text asks for "3 to 6 different characters speaking".

**C2. Demon Slayer: nine greetings by story arc, each opening with a different Character; a lorebook of 23 name-keyed entries.** `known`.
Source: `.../chub-cards/full_Anonymous_demon-slayer-debb17cf7bd5.txt`. The description lists "9 Greetings" (Tanjiro passes the final selection; Nezuko resists Sanemi's blood; Rengoku's last stand; Muzan watches the Infinity Castle; and so on), each tied to a manga arc. The embedded lorebook holds 23 character entries with name keys, for example `['Tanjiro', 'Kamado']` and `['Zenitsu', 'Agatsuma', 'Thunder', 'Blonde']`. The description calls them "mini character cards". They are not gated by greeting.
Matters: this is the closest sample to "different Characters in each scenario" and to "a Character joins only when named".

**C3. The Rio, Rina, Akina card has three relationship routes.** `known` (page text), mechanism not tested.
Source: transcript lines 132960–132999 (page https://cardex.zip/c/rio-rina-akina-2c7fd28d). Routes named Bro, Bully and FWB; each is "DYNAMIC" and says how Rio treats the player. The changelog says "Rio Published! (3 Routes, 9 Greetings)" (line 132999) and the page header says "Greetings 12" (line 133056). The page is later than the changelog entry. That is `inferred`.

**C4. Four more multi-greeting cards from the cardex.zip mirror.** `known` for the counts.
- Hermione: "Greetings 80" (transcript line 132653). The creator's scenario text: "{{user}} is a Gryffindor student, unless the opening message refers to {{user}} otherwise." (line 132651). The notes number the openings ("Scenario 01: Before 1st Year. 1st meeting between {{user}} and {{char}}." line 132583) and add mood variants named Angry and Scared. This is an author's fix for the shared scenario: the base text says the default, and the greeting overrides it.
- Kit: "Greetings 16" (line 133555). One scenario: the player is the lead in a dating-sim game, and Kit works against the player.
- Toda Estate: "Greetings 10" (line 133302). One shared scenario about a farm family and a newly hired live-in worker.
- Hanuel: "Three starting scenarios" with a blind date, a retired client and a third (transcript line 131054, a search snippet; the full card was not fetched).
All four came from search results or the mirror, not from the chub gateway.

**C5. Redmist Estate already has two Scenarios that differ only in point of view.** `known`.
Source: `/workspace/chronicler-engine/data/worlds/redmist_estate/world.json` lines 16–34: `bodyguard_intro` ("Carla approaches {{user}}") and `bodyguard_intro_second` ("Carla approaches you"). Same Room, same Characters present, same events. Only the text differs.

**C6. The fan cards in the sample adapt known fiction.** `known`.
Wizarding World, Demon Slayer and Hermione adapt a book or a manga. This supports the map's note that the community adapts existing fiction.

## D. Objectives, quests and arcs

**D1. Smart-Memory arc defaults: 700 tokens, IN_CHAT, depth 2, System role, 10 arcs.** `known`.
Source: `/tmp/pi-github-repos/runtime-Rznk6Q/a5b4b45f07f0851f1f1407430f5cf99bbcf4a05e2ec7ada409bbc2c681e92b54/settings.js` lines 243–249: `arcs_max: 10`, `arcs_response_length: 400`, `arcs_inject_budget: 700`, `arcs_position: extension_prompt_types.IN_CHAT`, `arcs_depth: 2`, `arcs_role: extension_prompt_roles.SYSTEM`. Lines 648–651 raise a saved 200 or 400 budget to 700. The same clone's `arcs.js` line 878 has `settings.arcs_inject_budget ?? 400` and line 907 has `settings.arcs_position ?? extension_prompt_types.IN_PROMPT`. Those are fallbacks for a missing setting. The README table (`~/.local/share/chronicler-evidence/new-worlds/a2-session/sources/senjinthedragon_Smart-Memory-readme.md` lines 509–510, 662) says "Injection token budget | 700" and "Arcs | In-chat @ depth 2". "Oldest arcs trimmed first when exceeded" (README line 509, `arcs.js` lines 875–890). The 400 in the pack is the `arcs_response_length` default or the fallback; neither is the injection budget. A "unified injection" option merges all memory tiers and disables per-tier depth (README line 713).
Other numbers: the arc window is the last 100 messages (`index.js` line 834); the extraction interval default is 3 messages (`settings.js` lines 201, 222).

**D2. Smart-Memory merges and closes arcs by word and vector overlap.** `known`.
Source: `~/.local/share/chronicler-evidence/new-worlds/a2-session/sources/smart-arcs.js` lines 110–135: two arcs are duplicates at cosine 0.82, or word overlap (Jaccard) 0.4 when there are no embeddings. Transcript lines 140025–140037: an arc closes when its words overlap a `[resolved]` line by Jaccard 0.25 ("intentionally permissive").

**D3. Story Arc: per-chat injection budget 3000, and recognition on by default.** `known`.
Source: `/tmp/research/StoryArc/lib/core/constants.js` lines 111–112 (`injectionBudget: 3000`, `autoTrack: true`), `lib/injection/builder.js` line 31, `lib/core/settings.js` lines 117–120 (`beatRecognitionPath` returns `'extraction'`, or `'off'` when `autoTrack` is off).

**D4. Story Arc: an Act or Saga never closes silently; focus states exist.** `known`.
Source: `/tmp/research/StoryArc/lib/planning/beat-completion.js` lines 118–135: "Episodes auto-complete; acts and sagas never close silently — they stay active with `readyToClose` so the player can re-plan (keeping undisclosed secrets) or close explicitly." `/tmp/research/StoryArc/README.md` lines 87–88: Paused ("its clock stops") and Background ("keep the thread off-screen unless your character goes to it"). A Background arc can still complete when the player plays the thread (transcript line 17765).

**D5. Story Arc counts a beat as done only on uptake.** `known`.
Source: `/tmp/research/StoryArc/lib/knowledge/reply-watcher.js` lines 7–12: "open beats/milestones whose change has taken hold (uptake): two verbatim quotes, the event and a reaction to it in a later message, checked in code (findUptake)". The docs say "A beat closes on uptake, not on occurrence" (transcript line 17852).

**D6. Marinara's Narrative Director keeps a Secret Plot.** `known`.
Source: `/tmp/research/Marinara-Engine/docs/roleplay/narrative-director.md`. Roleplay mode only; off by default. "**Secret Plot** is a hidden long-term arc. ... The plan is added to the prompt but stays hidden from you unless you reveal it." It updates every "Run Interval" messages (default 8, range 1–100). Fields: arc description, protagonist arc, "**Character arc**: where one chosen character is heading", and "**Completed**: tick it when the arc is finished." The built-in prompt treats each arc as a mystery. The arc is stored with the agent. "Push Story" is a one-time nudge, either "Naturally" or "Randomly", then it turns itself off.
The prompt text (`/tmp/research/Marinara-Engine/packages/shared/src/constants/agent-prompts.ts`, `NARRATIVE_DIRECTOR_SECRET_PLOT_PROMPT`) asks the model to "evaluate whether the previous arc has been resolved by the actual story so far" and to return `completed=true`; a later pass then writes the next arc. It also forbids "instructions for exact character actions".

**D7. Marinara's Game mode keeps a hidden story arc and plot twists for the game master.** `known`.
Source: `/tmp/research/Marinara-Engine/packages/server/src/services/game/gm-prompts.ts` lines 771–790: `<story_arc_secret>`, `<plot_twists_secret>` and `<campaign_plan_secret>` go into the game master's prompt; line 3018: "SECRET. Compact campaign arc in 2-4 sentences: premise, central tension/antagonist if any, escalation style, and possible end state." Line 3176: "Refresh the overarching campaign arc only if this session materially advanced or changed it." `game.routes.ts` line 6669 sets `gameStoryArc` at setup. The user can run "Update Plot Arcs" and can read the arcs under "Show Spoilers" (`/tmp/research/Marinara-Engine/docs/game/sessions-and-saves.md` lines 90 and 112–116). Party prompts do not get the game master's arc (`party-prompts.ts` line 108).

**D8. Marinara story scripts hold authored objectives. This part is not released.** `known`.
Source: `/tmp/research/Marinara-Engine/docs/development/writing-story-scripts.md`. Line 3: "Story scripts belong to Overworld games, which are not released yet." Line 64: "Flags are hidden from the player. A flag becomes a **quest objective** in the journal with `quest`". Line 81: "A yes-or-no objective is done when its flag is true; a number objective when it reaches its `goal`". An objective can be `"hidden": true` until an event shows it. Line 368: each turn the game master is told the story's values and the directions in force.

**D9. Marinara's Quest Tracker has other templates.** `known`.
Source: transcript lines 8097–8105 (`packages/quest/manifest.json` in Marinara Agents). "Epic Campaign": "No active-quest cap; supports many concurrent, multi-stage questlines for long campaigns." "Real-Life Goals": "Tracks real-world goals the user has said they want to do." Marinara's docs also say: "Characters and quests belong to the story, so you cannot add their cards here." (`/tmp/research/Marinara-Engine/docs/roleplay/hud-and-trackers.md` line 171).

## E. Goals per Character

**E1. Marinara Game mode gives each party member a personal arc with a goal.** `known`.
Source: `/tmp/research/Marinara-Engine/packages/shared/src/types/game.ts` lines 152–162 (`PartyArc`: `name`, `arc`, "Their personal goal that drives this arc", `completed`, `resolution`).
- Setup: the game master's setup prompt must return `partyArcs` (`gm-prompts.ts` lines 2888–2889, 3047, 3105). `game.routes.ts` lines 6781–6789 keep `name`, `arc` and `goal` as `gamePartyArcs` in the chat metadata.
- Each turn: the party agent reads them. `party-prompts.ts` lines 38–46 print, for each member, `Arc:`, `Goal:`, `Status: completed|active` and an optional `Resolution:`, under "Each party member has a personal arc — a side-quest or character story centered on them. Use these to inform their motivations, dialogue, and behavior." `game.routes.ts` line 13612 passes `gamePartyArcs`.
- Session end: the game master's progression prompt receives the current arcs (`game.routes.ts` lines 9300–9301) and must return the full array: "If an arc completed, mark \"completed\": true and include a short \"resolution\" note." (`gm-prompts.ts` lines 3178 and 3255).
- Game master's turn prompt: the context type `GmPromptContext` (`gm-prompts.ts` line 63 onward) has no `partyArcs` field, and the system prompt builder (lines 750–833; the arc blocks are at 771–790) adds `<story_arc_secret>`, `<plot_twists_secret>`, `<campaign_plan_secret>`, session summaries and `<party>` cards, with no arcs. So the game master does not see the party arcs in a turn. It sees the story arc and the plot twists.
- The docs call party arcs part of "the GM's hidden story plans" that the player can read under "Show Spoilers".
This is a per-Character goal. It is one list per chat, and the model writes it. The earlier pack said no such mechanism exists.

**E2. Marinara's Secret Plot has one "Character arc".** `known`. See D6.

**E3. Smart-Memory's State Ledger has an `active_goal` per Character and an `objective` per faction.** `known`.
Source: `~/.local/share/chronicler-evidence/new-worlds/a2-session/sources/smart-prompts.js` lines 945–948: "character: location, injuries, outfit_disguise, mood, active_goal, carried_items" and "faction: leadership, objective, alliances, hostility_level". A model fills the fields from the chat. The tier is off by default ("Enable State Ledger | Off", README line 579), the cards are chat-scoped (README line 193), and it injects at depth 1 (README line 660). It reaches the prompt as an entity state snapshot, not as a task.

**E4. No other mechanism in the sample gives a Character an objective.** `known` for ST Objective, SuperObjective, Story Arc, Quest Tracker (see the pack). Story Arc has secrets with named holders, not goals per Character.

## F. How completion is decided

| Mechanism | Who decides | When | Source |
|---|---|---|---|
| ST Objective, SuperObjective | A separate model question; manual ticks | Every N messages | pack, S7, S8 |
| Story Arc | A reply watcher with two verbatim quotes checked in code; the player for Acts and Sagas | After each reply | D4, D5 |
| Smart-Memory arcs | The model writes `[resolved]`; code matches it by word overlap 0.25 | Each extraction pass | D2 |
| Marinara Quest Tracker | The model returns `complete` or `fail` | After each reply | pack, S11 |
| Marinara Secret Plot | The model on a schedule; the user can tick "Completed" | Every 8 messages by default | D6 |
| Marinara party arcs | The game master, at session end | Once per session | E1 |
| Marinara story scripts | A rule: flag true, or number reaches `goal` | Each turn, in code | D8 |

**F1. Only one mechanism in the sample decides by rule: Marinara story scripts, and they are unreleased.** `known`. Chronicler's Triggers also decide by rule (a count and an optional Room). That makes rule-based completion the family's rare case and Chronicler's native one. This is `inferred`.

## G. Other map questions

**G1. Cast size.** A guide's author says the model has "mild difficulty ... track[ing] more than one companion" (transcript lines 452, 13563). `guessed`: the quote appears only in the researcher's notes, not in the fetched page text. Two sample cards ask for several speakers: Wizarding World asks for "3 to 6 different characters speaking" in every reply (see C1). Both are sources for the map's cast-size question, not answers.

**G2. Secrets.** The pixiguide tells a card to keep secrets with a tag: "Information inside <spoiler></spoiler> tags is unknown to {{user}} or other characters, and shouldn't be revealed in the story. Use it to inform the story events, but keep it secret until it's discovered naturally via interactions with the world." `known` (transcript line 7855). Story Arc gates secrets by phase and holder (pack, S9). Marinara hides the Secret Plot and the party arcs until the player asks (D6, D7).

**G3. Lorebooks bring in Characters by name.** The pixiguide: "Lorebooks were invented primarily to be a token-saving measure, allowing parts of the definition to be hidden if they're not relevant right now." `known` (transcript line 7731). Demon Slayer's name-keyed entries (C2) are the sample's example.

**G4. Fun.** Two views from the sample, both from authors, neither tested: players want open play (A16), and a linear plot "is what actually makes people remember bots" (A12). `known` as quotes.

**G5. Adapting fiction.** See C6.

**G6. Places.** The recovery lists hold nothing on places or Rooms. No item.

**G7. Triggers.** See H1. No other family tool has fired-event state of this kind. That is `inferred` from the sample only.

## H. Chronicler side

**H1. The Swipe state holds fired Triggers and encounters. A Scenario sets only the first visit.** `known`.
Source: `/workspace/chronicler-engine/src/domain/model/trigger.rs` lines 36–47 and 55–64: `Encounter { times_met, trigger_fired: HashMap<usize, bool>, currently_meeting }`, and `Encounters::mark_trigger_fired`. `/workspace/chronicler-engine/src/domain/model/state/swipe_state.rs` lines 15–27: `SwipeState` has `movement`, `scene`, `encounters` and `event_record`. Lines 106–130: `init_scenario_characters` sets, for each Character present in the Scenario, `times_met = 1` and `currently_meeting = true`, and adds the Character to the Characters present. `/workspace/chronicler-engine/CONTEXT.md` line 216: Swipe state "has the Room, the added Rooms, the Characters present, the encounters with Characters and the fired Triggers. It can also have an event record."
What is missing: a way for a Scenario to set `times_met` to another value, or to mark a Trigger as fired, at the start of a Game. `inferred` from `init_scenario_characters` and the Scenario schema.

**H2. The HEAD moved.** `known`. The pack's Chronicler claims were read at `bea1830c`; HEAD is `39782a3d`. The schemas and `src/domain/model` did not change between them.

## Unverified

- **When the group-greeting code changed (A3, A4).** The SillyTavern clone has one commit. Whether #1867 described the behaviour of its day, or a different path, is not known.
- **Fix `f63399a` "don't overwrite group_only_greetings" (2026-01-28).** The researcher saw the commit (transcript lines 72399–72400) and wrote that release 1.19.1 does not keep `group_only_greetings` on save. Whether the release holds the fix was not checked. The clone has no `group_only` text at all.
- **The LLMAdventurers guide quotes (G1).** They appear in the researcher's notes, not in the fetched text (transcript line 82745 onward holds only the table of contents there).
- **Sukino guide quote** ("start a new paragraph with that character's name and hit Continue"). Only in the researcher's notes.
- **The quote "multiply the chances of inspiration striking the user".** Not in the fetched guide. The guide says writing greetings and a summary of each "makes people more likely to feel inspired" (transcript line 4466). Treat the first form as a misquote.
- **The quotes "railroading is a necessary evil" and "Play as the mongirls that visit the clinic."** Only in the researcher's notes.
- **Kit "5 heroines × Side A/B, secret routes, epilogue".** Not found in any tool result. Kit's greeting count (16) is verified.
- **Toda Estate "openings introduce different subsets of characters".** Not checked against the ten greetings.
- **"PR 2512 implemented basic decorators".** No PR text found.
- **Chub docs claim that greetings are swipes with a `<START>` separator.** Not found in the transcript.
- **Whether the Demon Slayer card relies on bug #5857.** Not tested.
- **Whether `{{swipe_id}}` or another macro gives the active greeting index.** Not checked.
- **Marinara Quest Tracker rewards are parsed then dropped.** The researcher said so; the merge code was not read here.
- **Settlers of Drakonia "1,520 stars" against "502 favorites, 20,435 messages".** The counts come from different views and were not reconciled.
- **Objective "branching" creates child objectives under one root.** Only the pack's description supports it.

## Lost leads

Leads that stayed open after this pass:

1. **Adelaide Inn (NTRMAN) | Netori POV** (chub, user `kain_lka`): "has routes" (transcript line 131109). A route-card candidate, never fetched.
2. **Cards the gateway would not return:** Hanuel, Toda Estate, Amasia.exe (7 greetings, user `MasterGiogio`), "Runa" (75 greetings, user `Sancay`), Kit. The direct `api.chub.ai` fetch returned a "Blocked" page (transcript line 6473). The researcher fell back to search snippets and the cardex.zip mirror.
3. **Szain's guide on its original site.** Only a snippet was seen (A12).
4. **GreetingTools code:** whether its switch writes any variable.
5. **Marinara onboarding:** whether answers are written with `{{setvar}}` (B5).
6. **Marinara story scripts:** the "clocks" and "conditions" features (`/tmp/research/Marinara-Engine/docs/development/writing-story-scripts.md`) were noted, not read. Overworld games are unreleased.
7. **Does the Marinara game master get the story script flags or journal quests in a turn?** Line 368 of the story-script doc says it gets the story's values and `gm` flags. The journal path was not traced.
8. **Smart-Memory in group chats:** each Character's own memory store. Not checked.
9. **Search chub for `tags=Scenario`.** The page needs JavaScript and returned nothing.
10. **The Hermione notes** hold 80 numbered openings and mood variants. Only the first lines were read.
11. **SillyTavern first-greeting macro timing:** a full trace of when `baseChatReplace` runs for greetings, beyond `getCharacterCardFields` (B1).

## Counts

| Topic | Items |
|---|---:|
| A. Several starting scenarios and greetings | 16 |
| B. State set up by a greeting | 9 |
| C. Real card examples | 6 |
| D. Objectives, quests and arcs | 9 |
| E. Goals per Character | 4 |
| F. How completion is decided | 1 (plus the table) |
| G. Other map questions | 7 |
| H. Chronicler side | 2 |
| **Total** | **54** |

The "Unverified" section holds 15 claims that this pass could not confirm. Eleven open leads are in "Lost leads".
