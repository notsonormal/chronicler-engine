# Grilling: how a story moves on

Type: grilling
Status: claimed
Blocked by:

## Question

How does a World's story move to its next part, and what does the narrator get for each part? The answer must hold for the kinds of World that the owner wants, not only for The PK Girl.

## Context

- **Origin (owner, 2026-12-19).** After the trials of [ticket 19](19-build-the-pk-girl-material-and-trial-again.md), the coordinator proposed more fixes to the World data and another trial. The owner stopped this. Each round of fixes and trials takes about two hours, and each one found a new way for the same causes to break. Planned features touch the same part of the engine, so a fix now could be undone by them. The owner wants a design from the top down first.
- **[The brief](../assets/how-a-story-moves-on-brief.md)** collects what the engine does today, what the 12 stored runs show, the narrator preset's lines that choose a kind of story, the shapes of story of the candidate Worlds, what similar apps do, the planned work on the same part, and the order of the rounds.
- **The sketches.** [Dragon Age: Origins](../assets/sketch-dragon-age-origins.md), [Disco Elysium](../assets/sketch-disco-elysium.md) and [A Game of Thrones](../assets/sketch-a-game-of-thrones.md) are written as Objectives. Each ends with what its source needs that the engine cannot express. Section 5 of the brief compares them. All three need more than "done" at the end of an Objective.
- **This ticket reopens part of [ticket 12](12-grilling-objectives-that-steer-a-story.md).** Ticket 12 decided on one ordered list, one current Objective, and no side quests. Decision 2 below replaces these three points.
- **[The whole design](../assets/how-a-story-moves-on-design.md)** (draft, 2026-12-20) puts the decisions below in one picture, and lists every open point with a recommendation, for the owner to decide in one pass.
- Use `/lplan`. Words are from `CONTEXT.md`.

## Decisions so far (owner, 2026-12-19)

1. **Scope.** In scope:
   - Objectives and Triggers, and the order in which the engine checks them
   - the Quantifier's questions about the story, and how a wrong "yes" is taken back
   - time, and the end of a day
   - how a part of the story that already happened is skipped
   - what kind of story a World tells, and how its prose sounds
   - how hard a story pulls the player
   - where tickets [18](18-grilling-a-card-change-from-a-trigger.md) and [20](20-grilling-keep-a-loaded-entry-for-the-rest-of-the-game.md) and the [game rules map](../../game-rules/map.md)'s named facts fit.

   Out of scope: romance routes and meters (the game rules map keeps them), story memory, Characters' voices, and the Quantifier's wrong guesses of who is present. The result is a set of changes to `docs/specs/` and a list of the tickets that it replaces or opens.
2. **Objectives keep their name, and each one names the Objectives that must be done before it.** This replaces the place in one list. Every Objective whose needed Objectives are done is current, so several can be current at once. An Objective that no other Objective needs is a side goal. One Objective can need all of several others. Ending a later Objective also ends the ones that it needs, so a part of the story that already happened is skipped, and its event does not play again. The PK Girl plays as today, because each of its Objectives needs the one before it. The coordinator's earlier name "story point" is dropped: it was the same thing as an Objective.
3. **The narrator preset is split.** Rules on how to narrate well stay in the preset, the same for every World. The lines that choose a kind of story move to the World: the prose voice ("understated, subverted turns of phrase, a pinch of dry humor") and the order to add twists and enemies. The preset keeps no voice of its own.
4. **A World gets two new fields, "Story frame" and "Writing style".** They sit in the Edit World form beside Global Rules. The story frame says what kind of story it is, where its conflict comes from, what the narrator may add, and what does not fit. The writing style says how the prose sounds. The narrator preset places them with two placeholders, as it places the perspective and the tense today. The story frame takes the place of the order to add twists, and the writing style takes the place of the voice line. An empty field adds nothing. The World description is not used for this, because the player sees it as "About this World".
5. **An Objective may name a Region.** Its direction reaches the narrator only while the Persona is in that Region. Elsewhere it stays current, and the narrator gets only its one-line name.
6. **Check a design on the stored runs before any paid trial.** A script asks the design's questions on the 12 stored runs and shows where each Objective would end and each event would fire (about $0.15, inferred). For prompt text, `scripts/eval/loop.py run` writes again the Narrations where the inventions started, with today's preset and with the new one. Two replays are planned for prompt text. The first writes again some Narrations of Monika's kitchen (Socialiser run of ticket 19, Messages 72 to 105) with a nudge once and with a nudge on every call. The second writes again some calls of the Achiever run of ticket 19 (Messages 37 to 97) with the direction on every call, on every third call, and with none. A reader compares them. One paid round then follows for the whole design, not one for each fix. Both checks can start from `scripts/eval/loop.py`, whose `cases from-pack` and `cases from-quantifier-packs` build cases from stored packs (known). Whether those cases fit the new questions is not checked yet. *Changed by decision 37: the rule check and the two narrator replays are dropped.*
7. **Three sketches test the design on paper.** Dragon Age: Origins after Ostagar, Disco Elysium in Martinaise and A Game of Thrones in King's Landing each cover a shape that The PK Girl lacks. They inform the design, and nothing is built for them now. The build covers what The PK Girl needs. A choice passes if the other three Worlds could be added later without undoing it (owner).
8. **A Trigger gets a third effect, a nudge.** A nudge is a short note to the narrator that says where the story may go now. The Characters or the world bring it up, and the player may decline it. The author then has three strengths of push: the direction of an Objective for a whole part, a nudge for one beat, and an event for a scene that must happen. The example is the first night at Monika's. After a while the women grow tired and Laurie asks to go to bed, but the player may keep talking. Decision 9 says how often it shows.
9. **A nudge shows on one Narration, then again every N Narrations of its Objective while its condition still holds.** The author sets N. Without N, the nudge shows once. The engine reads the count of Narrations that it already keeps for the Objective, so it needs no new record, and a Retry shows the nudge again. A forced event stays the backstop for a player who declines every nudge.
10. **The direction of an Objective still goes with every call that gets it today.** It states the situation and the pressure, for example "Cassie is gone. Laurie will not rest until they find her." A beat that should come once, or come back now and then, goes into a nudge. In 10 story reviews, no reviewer saw the narrator push a direction in every reply. They saw directions ignored, or stale after the story moved past them. The notes for writing a World get this rule when the nudge is built. The PK Girl's directions are rewritten when its data next changes.

### Round 1: how Objectives depend on each other and how they end (owner, 2026-12-19)

11. **In a Game, each Objective is waiting, current, done or skipped.** "Skipped" is what the skip rule of decision 2 writes when the story has passed an Objective by. A later Objective counts its needed Objectives as met when they are done or skipped. The Swipe state holds these values, so a Retry undoes them. Different endings of one Objective are not built now. A later round can add an ending to "done" without changing the rest.
12. **Each Objective lists its `needs`. An Objective without `needs` is current from the start of the Game.** The order of the list only sets the order of the directions in the prompt. The PK Girl adds `needs` to 17 of its 18 Objectives. `scripts/validate_data.py` refuses a key that no Objective has, and a loop.
13. **A Scenario names the Objectives that are current at its start.** Every Objective that they need, directly or through others, starts done. Today's single `objective` field becomes a list.
14. **The build covers** `needs`, the four values of decision 11, a count of Narrations for each current Objective, the Scenario list, and the direction of every current Objective in the `<Objective>` block. An Objective's Region and its one-line name (decision 5) and different endings are designed but not built, because The PK Girl does not use them.

### Round 2: the Quantifier's questions (owner, 2026-12-19)

15. **The Quantifier is asked about each current Objective, and about each waiting Objective that its author marks as able to happen early.** *Replaced by decision 43.* An early "yes" ends that Objective, and the skip rule skips the Objectives that it needs and that have not ended. The PK Girl would mark `the_rescue` ("Cassie is free"), and `the_small_window` drops "or Cassie is already free".
16. **A "yes" quotes the sentence that shows the outcome.** The engine drops a "yes" whose quote is not in the text that the Quantifier read. The question says that something planned, promised or still under way is not done. The engine keeps the quote with the ending, and the debug state shows it. *Changed by decision 33: the engine no longer drops a "yes" for its quote.*
17. **An Objective ends only in the state of a saved Narration.** A Trigger that ends an Objective ends it in the state of its event Narration, where the engine already marks a one-time Trigger as fired. A failed event call ends nothing.
18. **The Quantifier check runs now, before round 3.** It uses the eval loop that exists (`scripts/eval/loop.py`, which already replays stored Quantifier calls in several versions and scores them against labels), not a new script. The owner asked that any check in this area run in advance of the build.

### How the Quantifier check runs (owner, 2026-12-19)

19. **The case set holds every stored Quantifier call that asks a "done when" question: 416 calls of 9 runs.** The ticket 15 Autoplay run asks none, because its first Objective never ended. Each call is replayed with today's question and with the question of decision 16. A small third set asks the early question about `the_rescue` on the calls between the kidnapping and the Message where `the_rescue` became current.
20. **The labels come from one mark for each "done when" sentence: the Message where it first became true.** A reader sub-agent reads the story of one run, not the Quantifier's answers. The calls before the mark are "not done", the calls from it on are "done", and an unclear span is left out of the scores. Each mark is compared with the story review of its run, and the coordinator reads the Messages where they disagree.
21. **The budget cap is $1.** The stored calls cost $0.00036 each, so the check costs about $0.35 to $0.55 (inferred).
22. **Task ticket 22 builds the check on `new-worlds/integration`.** It adds the criteria for the "done" answer and a reader for the answer with a quote to the eval loop, with tests. The result goes into this ticket. Nothing in the engine or the World changes.
23. **The narrator replays of decisions 9 and 10 run together after round 3**, because the nudge replay needs the nudge text that round 3 decides. *Withdrawn by decision 37.*

### One case for the tags of the prompts (owner, 2026-12-19)

24. **Every tag in every prompt uses PascalCase.** 33 of the 43 tags already do. The 10 others change: the preset sections `<role>`, `<instructions>`, `<writing_style>`, `<output_format>` and `<global_rules>`, the Quantifier blocks `<available_rooms>`, `<available_character_ids>`, `<objective>` and `<done_when>`, and the Options answer tag `<suggestion>`. A guardrail test checks every tag that the engine writes. *Changed by the owner on 2026-12-19, after ticket 22: no guardrail test.*
25. **The newest history entry gets one name, `<LatestMessage>`.** The narrator prompt calls it `<LastMessage>` today.
26. **Task ticket 23 makes the change on `new-worlds/integration`, after the check of ticket 22.** Ticket 22 replays the Quantifier calls in a third version with the new names and today's question. The 84 labelled cases of `quantifier-jev-second` replay with the old and the new names. The narrator tags are not measured. The eval loop reads a tag under either name, and the upgrade step writes the new names into the text of copied presets. *Changed by the owner on 2026-12-19, after ticket 22: ticket 23 goes ahead with no upgrade step, and a database made before it is deleted. Ticket 23 is built.*

### The Quantifier check (ticket 22, 2026-12-19)

[Ticket 22](22-task-check-the-quantifier-done-answers-on-stored-runs.md) replayed the stored Quantifier calls of 9 runs in three versions. The versions are today's question, today's question with the new tag names, and the new question of decisions 15 and 16. The numbers are in its Answer. What they show (known for these runs, one repeat):

- **Today's question is right on 97.8 % of the clear calls, and the new question on 97.5 %.** The new question has 4 wrong "yes" answers and today's has 5. A difference of one or two cases is noise.
- **The line "something planned, promised or still under way has not happened" did not stop the main wrong "yes".** At Message 15 of two ticket 19 runs, Laurie names where the helicopter goes, and the Quantifier answers that they "have lost the helicopter and found where to search for it".
- **Three of the four early ends of the new question come from the two sentences that join two steps with "and".** The fourth is "Cassie is free.", answered about two other captive women.
- **The quote rule of decision 16 removed no wrong "yes".** Every wrong "yes" quoted a sentence that is in the text. The quote still shows why an Objective ended.
- **The early question of decision 15 works on the Narrations right after the outcome, and only there.** `<RecentHistory>` holds 4 entries. In both runs where Cassie became free while an earlier Objective was current, the early question said "yes" on the Narration of the rescue or before the end of its unclear span. Ten Messages later it seldom says "yes" (12 times of 58).
- **The new tag names may cost one or two "done" answers, or none.** With today's question, the old names give 8 wrong answers of 365 and the new names 11. The stored answers of the runs give 10, so two answers of the same request differ by about 2. By the stop rule of ticket 23, the new names are one answer over that line. So ticket 23 waits for the owner. The new question, which also uses the new names, gives 9. On `quantifier-jev-second`, the new names give 2 more right movement answers and 1 fewer exact Characters answer.

### What the Objective check reads (owner, 2026-12-19)

The owner asked how much an early "done" harms a story, and what each call reads.

The Killer run of ticket 19 answers the first question (known, its story review). The narrator followed the story, not the wrong Objective. The cost was the events. The rescue Objective ended at Message 62, and Jake reached the cellar at Message 88. The cellar event needs the rescue Objective to be current, so it did not fire. With the skip rule of decision 2, a wrong early "yes" can skip several Objectives and all their events.

27. **A "done when" is a list of parts, and each part is one outcome.** The question asks about each part alone, and the engine combines the answers with code. An Objective ends when all its parts are "yes". Writing only the last outcome of a sentence does not fix the "and" failures of ticket 22, because in both the half that the model took as true was the last one. An "or" that says "or a later step already happened" goes, because the early question of decision 15 and the skip rule replace it. An Objective with several possible endings, each with its own parts, stays a question for round 3. *Changed by decision 32: a "done when" is one sentence, not a list of parts. The "or" alternatives still go.*
28. **A part that gets "yes" stays "yes".** The Swipe state keeps it, so a Retry undoes it. The parts of one Objective can come true far apart, and the question then needs to see each part only once. *Withdrawn by decision 32, which drops the parts.*
29. **The Objective question becomes its own call.** The Quantifier keeps the movement and the Characters present, which the newest Narration answers. The Objective call asks whether an outcome happened in the story. It needs other text and other instructions, and it can get its own preset, case sets and model. A refused answer then loses only one of the two readings. The two calls run at the same time after each Narration. The name of the new call comes with the build.
30. **Every call that reads the story gets the same story as the narrator:** the Character cards, the Persona, the lore, the story memory and the history. Today the Quantifier gets the names of the Characters and the last 4 entries, and Options get the cards and the last 4 entries with no story memory. The narrator's prompt builder already makes this text for Impersonate. Each call puts its own instructions first and its own question after the history. The parts that change every Cycle (the Room list, the Characters present, the question) also go after the history, so the provider cache keeps the rest. A mostly cached prompt of the narrator's size costs about $0.0004, about what a Quantifier call costs today (inferred from the bills of ticket 22). This covers the Quantifier, the Objective call and Options. *Changed by decision 34: only the Objective call reads this text.*
31. **Task ticket 24 checks decisions 27 to 30 on the stored runs before the build** ([ticket 24](24-task-check-split-parts-and-the-full-story-on-stored-runs.md)). It replays the five "and" sentences of the ticket 15 and 19 runs in their own call with the full story, as the whole sentence, as lists and as parts, on every Narration from where their Objective became current to 5 Narrations past the readers' mark. A table gives the Message where each version would end each Objective. It asks the early "Cassie is free." with the full story on the 257 calls of ticket 22, and replays the 93 labelled movement cases of `quantifier-fresh-main` with 4 entries and with the full story. Options are not measured, because no stored PK Girl run asked for Options, so the next paid round shows them. The expected cost is about $0.95 (inferred, from the bills of ticket 22). The owner approved a cap of $1.50.

### The full-story check (ticket 24, 2026-12-19)

[Ticket 24](24-task-check-split-parts-and-the-full-story-on-stored-runs.md) replayed the stored runs with the Objective call of decisions 27 to 30. The numbers are in its Answer. What they show (known for these runs, one repeat):

- **With the full story, the whole sentence does about as well as the parts.** Of 19 Objectives, today's runs ended 4 early. The whole sentence with the full story ended 5 early, the parts and the lists 2 each. The lists and the parts gave the same ends. The whole sentence and the parts differ on 5 Objectives. The whole sentence ended two of them one Narration early, and the parts ended two others one Narration late. The fifth is the ticket 15 Socialiser's "Cassie is free and the three kidnappers are down". The kidnappers ran away and were never knocked down, so the readers marked it never done. The whole sentence said "yes" when the last kidnapper ran off at Message 89, which is what its author meant (owner, 2026-12-19). The coordinator first read this table as "parts fix most failures". That reading was wrong.
- **The full story makes the early question work.** "Cassie is free." found 70 of 70 outcomes and gave no wrong "yes", against 17 of 70 with the last 4 entries.
- **The full story makes the Quantifier worse at the Characters present.** It kept a bodyguard present after the story put her elsewhere, in 4 clear cases of 75. Movement did not change.

### After the full-story check (owner, 2026-12-19)

The owner asked why a model as able as this one gets caught on the words of a sentence. The answer is that the sentence was too literal, and the model followed what the author meant. So the engine asks a plain question and does not add structure around it.

32. **A "done when" is one plain sentence that states the outcome as its author means it.** The parts of decision 27 and the kept "yes" of decision 28 go. An example is "Cassie is free, and they have beaten or escaped the kidnappers." When two outcomes can happen far apart, they become two Objectives, and the next Objective needs both. The `needs` of decision 12 already do this. The five "and" sentences of The PK Girl are rewritten this way when its data next changes. The rest of decision 27 stays: the "or a later step already happened" alternatives go, and several endings stay a question for round 3.
33. **The call still quotes the sentence that shows the outcome, but the engine never drops a "yes" because of the quote.** The quote stays for the debug state, so that a person can see why an Objective ended. The drop of decision 16 goes. In ticket 22 it dropped no wrong "yes". In ticket 24 it dropped 1 wrong "yes" and 16 right ones, mostly because a quote was not word for word.
34. **Only the Objective call reads the narrator's text.** The Quantifier keeps what it reads today, because the narrator's text made its Characters present worse and did not help its movement. Options keep what they read today until [ticket 25](25-task-check-options-with-the-narrators-text.md) measures them. The code that builds the narrator's text is built for the Objective call, and its order of decision 30 applies there: the call's own instructions first, the question after the history.

### The whole design (owner, 2026-12-20)

[The whole design](../assets/how-a-story-moves-on-design.md) put decisions 1 to 34 in one picture and listed the open points.

35. **The engine gets no clock now.** The PK Girl ends its first night with data: a nudge at Monika's house, and an event as the backstop. A clock comes later, with the Time Skip of [rooms and transitions](../../rooms-and-transitions/map.md).
36. **How hard a story pulls has no setting of its own.** The author sets it with the directions, the nudges and the events.
37. **The checks of decision 6 before the build are dropped.** The tests of the build prove the rules. One playtest round after the build shows the whole story, which a replay of single Narrations cannot show.
38. **Every call that reads the story gets what the narrator gets, unless there is a reason to remove a part.** The reason is written down. An example is the Quantifier, which reads only the last 4 entries because the narrator's text made its answer on who is present worse (decision 34).
39. **[Ticket 09](09-grilling-a-narration-that-names-an-entry-not-in-its-prompt.md) stays open.** The owner expects that a fix is needed. It is not part of this design.
40. **An Objective that ends stays ended.** Only a Retry of its Narration undoes the end. The engine adds no check that catches a wrong "yes", because a check that changes its answer back and forth does more harm. The debug view shows the quote, and each playtest counts the wrong ends.
41. **The story frame and the writing style go to every call that reads the story, except the Quantifier.** Impersonate and the Draft of typed input get them too. The coordinator's reason to leave the frame out of them was wrong: these calls already get the always-on lore, and The PK Girl's always-on lore holds the plot outline and R.O.S.A. The owner's view: give a call the information, and make it clear what the call may say, instead of hiding the information.
42. **The PK Girl does not need these, so they wait:** several endings of one Objective, an Objective that fails or expires, "needs enough of", a Character who leaves for good, state other than Objectives, Trigger conditions on a done Objective, on the Persona's action or on several Characters, an Objective's Region, a card change from a Trigger ([ticket 18](18-grilling-a-card-change-from-a-trigger.md), renamed from "author notes"), and an entry kept for the whole Game (ticket 20).
43. **The Objective call asks about every Objective that has not ended.** When a later Objective is done, the skip rule of decision 2 ends the Objectives that it needs as skipped. The author marks nothing, so the mark of decision 15 goes: the owner found it made for one case. Each playtest counts the wrong ends (decision 40). If a far Objective ends wrongly, the next step is to ask about the current Objectives and then walk along the `needs`, one step at a time.
44. **An Objective lists its material, and the material loads when the Objective becomes current.** Material is the lore entries that an author writes for one part of the story, with no key words. The 15 load-only Triggers of The PK Girl go. This fixes the ride to Langston Bridge, which never loaded in 3 runs, because its Objective ended on the Narration where it started.

45. **Options read the narrator's story.** The owner played The PK Girl with Options on, and two sets of Options ran ahead of the story (design point 10). By decision 38, Options get what the narrator gets, and no reason to remove a part is known. [Ticket 25](25-task-check-options-with-the-narrators-text.md) closes without a check. [Ticket 27](27-build-options-read-the-narrators-story.md) builds it.
46. **A plan that reads as the story is fixed in the shared part of the prompt, not in one call.** The owner's view: the narrator, Impersonate or any other call can read a plan as the story in the same way as Options did. So the fix of design point 10 that changed only the Options prompt is withdrawn. [Ticket 28](28-build-the-objective-block-says-that-it-is-a-plan.md) builds the first step for the demo: the `<Objective>` block says that it is a plan. Where an Objective's material sits is question A below.

### Questions A to D answered (owner, 2026-12-20)

47. **Question A: an append-only Objective lifecycle stream in history, plus the active `<Objective>` block at the tail.** The owner chose to keep history append-only so prompt caching stays intact, and to avoid treating an Objective as static background lore. When an Objective becomes current at a Message, append `<ObjectiveStarted>` (naming the Objective and its material) at that Message. When an Objective ends (`done` or `skipped`) at a Message, append `<ObjectiveEnded>` (naming the Objective and its end status) at that Message. Keep the active `<Objective>` direction block after the history for recency. On a history cut, re-include an active Objective's material if its `<ObjectiveStarted>` left the history. Once ended, a cut drops it. Trial this design first. If trials show models ignore `<ObjectiveEnded>` or read old material as active, fall back to splitting timeless World facts into `<LoadedLore>` and temporary Objective plans into the dynamic `<Objective>` block.
48. **Question B: B1 — the World's writing style feeds the preset's Writing Style field through a placeholder.** The World field keeps the name "Writing style" (`writing_style`) and expands inside the preset's `<WritingStyle>` block after perspective and tense, adding nothing when empty.
49. **Question C: C2 — the story memory writer gets the story frame and the writing style.** Follows decision 38 and decision 41: do not strip prompt sections without evidence of harm, and rely on clear role framing for the story memory writer's job as a factual recorder.
50. **Question D: D1 — no database upgrade step.** Start a new database after the design build. Refuse an old Swipe state shape with a clear error telling the player to start a new database, and leave untouched preset copies in old databases alone.
51. **Character knowledge boundary and strangers (Options and Impersonate; [issue 108](../../../issues/pending/108-bug-a-game-does-not-say-whom-the-persona-knows-at-its-start.md)).** Do not strip minor NPC names or details out of Room descriptions or lore to hide them from Options or Impersonate, because the narrator needs them. Do not record "does not know X" in static World settings or static cards, because it creates competing facts once characters meet. State whom `{{user}}` already knows in the Scenario opening, and state one shared default rule in the Options and Impersonate presets. Under that rule, `<WorldLore>`, `<LoadedLore>`, `<GameState>`, Character cards and `<Objective>` are narrator reference material. `{{user}}` knows only what the story prose, Persona card, relationship lines with `{{user}}`, or Scenario opening establish, and treats everyone else as a stranger without using their card or Room-description name until introduced in prose.
52. **Design Point 10B: material entries keep flavor and signature lines, not scripted scenes.** Rewrite The PK Girl's material entries in [ticket 36](36-build-the-pk-girl-data-for-the-new-design.md) to keep concrete setting details, character mannerisms and signature dialogue lines (especially for minor NPCs without Character cards), framed as what is there and how people tend to talk if met. Remove play-by-play narration of `{{user}}`'s actions and scripted event sequences that read as if they have already played out.

### The build tickets (2026-12-20)

The owner approved two tracks on 2026-12-20. The demo track comes first: tickets [27](27-build-options-read-the-narrators-story.md), [28](28-build-the-objective-block-says-that-it-is-a-plan.md), [29](29-task-jake-knows-no-one-at-the-mall.md), [30](30-build-blind-playtests-with-options-on.md) and [31](31-task-the-demo-check.md). The design track builds this ticket's decisions after the demo: tickets [32](32-build-objectives-with-needs.md), [33](33-build-the-objective-call.md), [34](34-build-the-nudge.md), [35](35-build-the-story-frame-and-the-writing-style.md), [36](36-build-the-pk-girl-data-for-the-new-design.md) and [37](37-task-the-playtest-round-of-the-new-design.md).

**No more loops of quick fixes.** The data fixes of [the ticket 19 report](../assets/pk-girl-material-trial-report.md) do not go ahead as quick fixes, and neither does their rerun. A data change or a trial runs when a decided design or a build needs it (owner, 2026-12-19, reworded 2026-12-20). The coordinator's proposal to move the alarm Trigger is withdrawn, because it only moves a workaround. The question whether the engine may skip an Objective that already happened is part of decision 2.

## Questions before the design build (asked 2026-12-20)

The facts behind these questions are from the code at `30231fd3`. Each question gives a recommendation (➡️).

A. **Where does an Objective's material sit in the prompt?** Decision 44 moves the material onto its Objective. Design point 10 shows that material written as a scene can read as the story. Ticket 28 adds a plan sentence to the `<Objective>` block, but loaded material still sits in `<LoadedLore>` where it loaded.
   - A1: The material of each current Objective goes inside the `<Objective>` block, after its direction, under the same plan sentence. It leaves the prompt when the Objective ends. The return after a history cut is then not needed for material. The block sits after the history, so its text is not cached: about 500 more uncached tokens for each current Objective and each call (inferred).
   - A2: The material loads into the story where its Objective became current, as lore does today, and it comes back after a cut while its Objective is current. Its heading says that it is background for this part of the story. It stays cached, but it stays in the prompt after its Objective ends, until a history cut.
   - ➡️ A1. A plan and its material are one thing, and the model gets both under one sentence that says they have not happened. The cost is small next to a narrator prompt of about 14,000 tokens.

B. **What is the World's writing style called, next to the preset field "Writing Style"?** A narrator preset already has a field `writing_style`. It holds the perspective and the tense ("second-person limited perspective", "present tense narrative prose"). Decision 4 names the new World field "Writing style" too.
   - B1: The World's writing style goes into the preset's Writing Style field through its placeholder, next to the perspective and the tense. The two are one idea: the preset's field says how the prose is written, and the World fills in its part. `CONTEXT.md` says so.
   - B2: Rename one of the two, for example the World field to "Prose voice".
   - ➡️ B1. It adds no word, and the placeholder goes where decision 4 says it goes.

C. **Does the story memory writer get the story frame and the writing style?** Decision 41 says every call that reads the story gets both, except the Quantifier. The story memory writer reads the story, but it writes a record of it, not prose. `docs/diataxis/explanation/prompt_system_design.md` already gives it no direction, for this reason.
   - C1: It gets neither. The reason is written down by decision 38: it writes a record, and a voice or a list of what the narrator may add has no use there.
   - C2: It gets both, as decision 41 reads.
   - ➡️ C1.

D. **What happens to an old database when the Swipe state changes shape?** Ticket 32 changes the record of Objectives in each Swipe state, from one current Objective to a value for each Objective. A Game made before the build has the old record. For the tag names of ticket 23, the owner chose a new database over an upgrade step (decision 26 as changed). A World's data also reaches only a new database, because the seed skips a World that the database already has.
   - D1: No upgrade step. The owner deletes or replaces his database after the build. The engine refuses an old Swipe state with a clear error, and does not guess.
   - D2: An upgrade step that turns each old record into the new one, as migration step 49 did for an earlier change of the Swipe state.
   - ➡️ D1. The PK Girl's new data needs a new database anyway, and the Go port replaces the database code later.

## Open questions for the later rounds

The brief's section 8 gives the order.

- How an Objective ends: done, skipped or with one of several outcomes. Decision 2's skip marks a needed Objective as done, which is wrong for an ally who never came or a clue never learned (Dragon Age and A Game of Thrones sketches).
- Which Objectives a Scenario starts with done.
- Which waiting Objectives the Objective call judges. With the narrator's text, the early question of decision 15 found 70 of 70 outcomes in ticket 24, so asking about more waiting Objectives may work. How a wrong "yes" is caught, now that the quote does not drop one (decision 33).
- A Trigger condition on a done Objective or its outcome, on the Persona's action, or on several Characters. The order of one apply, and where an Objective's material loads.
- Whether the list of fired Triggers stays beside the done Objectives.
- Time: days, events at their time, and the end of a day. How this meets the Time Skip of [rooms and transitions](../../rooms-and-transitions/map.md).
- "Needs enough of", an Objective that fails or expires, a Character who leaves for good, and state other than Objectives.
- Which calls get the story frame and the writing style.
- A failed event call still ends its Objective (known engine fault, the ticket 19 report).
- How hard a story pulls, and what a free World with no Objectives gets.
- ~~Whether to build in Rust now or in the Go port.~~ In Rust now. The new-worlds map goes on while the Go port runs (owner, 2026-12-19).

## Output

The decisions under `## Answer`, the changes to `docs/specs/` and `CONTEXT.md` that they ask for, the results of the checks of decision 6, and the build tickets.
