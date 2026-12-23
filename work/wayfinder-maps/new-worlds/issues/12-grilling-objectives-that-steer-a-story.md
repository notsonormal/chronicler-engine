# Grilling: Objectives that steer a story

Type: grilling
Status: resolved
Blocked by: none

**Mostly replaced (2026-12-20):** [ticket 21](21-grilling-how-a-story-moves-on.md) holds the design that is built. This ticket is history.

## Question

How does a World give the narrator a direction without telling it the whole story? Design Objectives: a list of tasks that the story tries to complete. The engine knows which task is done, and the narrator sees only the current one.

## Context

- Read [the map](../map.md) first: its Notes "Objectives" and "The lorebook". Words are from `CONTEXT.md`. Use `/grilling`.
- **Origin (owner, 2026-12-15).** Goals for the story and for each Character push the story along without saying it outright. SillyTavern has an extension for this (map Notes).
- **Moved to this map (owner, 2026-12-17).** The map first sent Objectives to [the optional game rules map](../../game-rules/map.md), but that map never recorded them. After the trials below, the owner said that The PK Girl World needs Objectives "for this to work at all", and that they belong on this map.
- **The balance (owner, 2026-12-17).** With no restriction and no direction, play rambles. The PK Girl is a story that drives the player hard: the player should always feel there is something else to do. But the player can also hang around, talk and wander, as the source game allows.
- **What steers a story today (known, branch `new-worlds/11-pk-girl-world` at `ae1c2b90`).**
  - Triggers fire a scene when a Room or Region and a meeting count match. They cannot test time, a deed or another fired Trigger.
  - The PK Girl World has an always-on lore entry, `plot_outline`, of about 2,800 characters. It tells every chapter to the end, with a line that says "Do not push {{user}} through it". The engine does not record which chapter the story has reached. The narrator guesses that from the recent Messages.
- **The trials (2026-12-17, Interactive Fiction, second person, present, 50 Autoplay cycles each, DeepSeek V4.1 Flash).** Packs in `~/.local/share/chronicler-evidence/new-worlds/pk-girl-trials-2/` on the `wsl` machine.
  - **From the mall (chapter 1):** the story followed chapters 1 and 2 well. Cassie was freed with no cellar scene, because the Quantifier made a new Room instead of the cellar.
  - **From the second morning (chapter 3):** Ethan's search found the valley of R.O.S.A.'s base, a fact that the narrator read in the outline. The Persona rode there on day 2 and skipped chapters 3 to 5. He left Laurie and Cassie at home, and Monika stayed in a kitchen. The rest was a careful plan of the story's own: an uncle with bees, a farmer's hayloft, and a climb along a water pipe to watch the guards. So the story did not stall, but every person in it was made up, and the women did nothing.
  - **From "Laurie gone" (chapter 6):** the strongest run. The valley, the silo, the monitor, the forcefield and the roof came in order.
  - As a stopgap, the World's always-on text no longer tells the facts from chapter 5 on (owner, 2026-12-17).
- **How the source steers (owner, 2026-12-17, and known from [the dossier](../assets/pk-girl-dossier.md)).** In the source, the player does not drive the story in most cases. When he walks around, something happens, or one of the women takes him along to do something. Some parts let him wander freely in an area, and the owner wants to keep that. The engine of the source does this in two ways:
  - Many scenes run on their own a set number of turns after an earlier step, for example the kidnapping 6 to 8 turns after the three women go into the parlor.
  - Characters walk between rooms on timed schedules: Laurie has 14 walks, Monika 13 and Cassie 15 (the decoded source and `characters.md` of the extracts, corrected on 2026-12-18 from 12, 13 and 12).
  - A Trigger can do neither, because it cannot test time or what happened earlier.
- **Autoplay hides a passive player (known).** Autoplay writes each Action with Impersonate, which always gives the Persona a plan. So a trial with Autoplay tests a player who drives the story, never a player who only looks, talks and waits.
- **What the family does (known, [ticket 03](03-research-scenarios-and-objectives-in-the-family.md)).**
  - SillyTavern's Objective extensions keep a task tree for each chat. They put only the current task into the prompt, and a separate model call asks at set intervals whether that task is done.
  - Story Arc keeps a hidden plan of beats and milestones. A background watcher decides when a beat is done, and only the current milestone or pressure goes into the prompt.
  - Marinara Engine's Quest Tracker merges quest changes from the model into a quest list, and its Narrative Director keeps a hidden secret plot.
  - Most of them keep one list for the whole chat. Per-Character goals exist only where a model writes them.
- **What the grilling must settle.**
  - Who writes the Objectives: the World's author, a Scenario, or a model. Whether a Character also has her own goals, and pushes the player toward them, as the women of the source do.
  - What happens when nobody acts: whether a scene can start on its own after some turns, as in the source.
  - The shape: a flat list, a tree, or chapters with tasks. Whether tasks can be optional or done in any order.
  - What the narrator sees: only the current task, the current chapter, or more.
  - How the engine knows that a task is done: a Trigger that fires, a question to the Quantifier, a separate decision call, or the player.
  - How Objectives relate to Triggers and keyed lore: whether a done task can load entries or allow a Trigger, which would give Triggers the order that they lack today.
  - How hard Objectives push, given the balance above, and whether the push grows when the story stalls.
  - What a Scenario sets: which tasks are already done at its start.
  - Where the state lives (the Swipe state, so a Swipe or a Retry keeps it right), and what the dashboard shows the player, if anything.
  - How a trial measures the result, for example the order of the turning points and the count of Messages with no progress. At least one trial needs a passive player who only looks, talks and waits.

## Output

The design under `## Answer`, detailed enough to write a build ticket, and a sketch of The PK Girl's Objectives as the first case.

## Answer

The owner accepted thirteen proposals in an lplan on 2026-12-18. The facts behind them are in two scout reports of that day: the engine at `chronicler-engine@c9813343` and the source, the family and the trials. Both were scratch files, and their findings are summed up here. The PK Girl's first Objectives are sketched in [the Objectives sketch](../assets/pk-girl-objectives-sketch.md).

### The design

1. **The author writes them.** Each World has one ordered list of Objectives in `data/worlds/<key>/objectives.json`, beside `triggers.json`. Exactly one Objective is current at a time. No model writes or rewrites them. There are no branches, no tasks in any order and no side quests. An Objective is a pressure on the story, not a gate, so the player can still wander.
2. **Each Objective has a key, a direction and a way to be done.** It is done when the Quantifier says that its "done when" sentence has happened, or when a Trigger that it names fires. The author picks one of the two for each Objective. The Quantifier already runs after every Narration. So the question adds one field to that call, `objective_done: true/false`, with the current Objective's sentence in its prompt. It adds no new call. The sentence is concrete and in the past tense, for example "Cassie is free and out of the grey building". A wrong "yes" is undone with a Retry.
3. **The narrator sees only the current Objective's direction.** It goes in a new `<Objective>` section after the history, next to `<AuthorsNote>`. Narration, event Narration and Options see it. Impersonate and Draft do not, so the push comes from the world and the Characters, and an Autoplay trial still tests a player who does not know the plot. The direction is written as pressure from the world and the Characters, never as a task for the player. The narrator never sees a later Objective.
4. **A Trigger can wait for an Objective.** Two new optional condition fields: `objective`, so that the Trigger fires only while that Objective is current, and `after`, so that it fires only once that Objective has been current for at least that many Narrations. This gives Triggers order and gives the source's timed scenes. A Trigger without them works as today. A load-only Trigger with an `objective` condition loads a chapter's lore when the chapter starts, so an Objective has no field of its own for loading.
5. **The women's drive goes into each direction.** The direction says what each woman wants at this point of the story. There is no separate goal field on a Character. The card keeps what is always true of her.
6. **The Swipe state holds the current Objective's key and a count of Narrations since it became current.** The count resets when the Objective is done. A Swipe and a Retry keep it right, because each Swipe stores its own state. A Scenario gets one field, `objective`, which names the Objective it starts at. Every earlier one counts as done. The build ticket decides whether event Narrations count.
7. **The player sees nothing of the Objectives in play.** The debug view shows the current Objective and its count. There is no manual control in the first build.
8. **The PK Girl gets about 18 Objectives** from the source's 27 main-plot steps. Its always-on `plot_outline` keeps only the premise. A trial set runs 3 normal trials, one from each Scenario, and 1 passive trial. The passive trial uses an Impersonate preset whose player only looks, talks and waits, set in the trial setup with no engine change. Each trial records, for each Objective, the Message at which it was done and the count of Narrations it took. The owner picks the longest acceptable stretch with no progress after the passive trial. The earlier trials had stretches of 36, 52 and 34 Messages.
9. **The player finds the way through the story, not on screen.** A direction may say who the player can ask for help, as the source's own hints do (`ask <name> about hint`, and the bartender in chapter 1). The owner's first play of The PK Girl with Objectives decides whether an on-screen hint is needed.
10. **A keyed Character or lore entry that the current direction names gets loaded,** by the same key word rule as a Guide's text. For example, "Laurie wants Ethan to search for R.O.S.A." brings Ethan's card in before he appears.
11. **The kidnapping fires on a timer anywhere in the Majesty Mall Region, the front included.** Its condition becomes: the first Objective is current, for about 6 Narrations, in the Region. It no longer names the parlor or needs Cassie met. Its direction covers each place: in the parlor he sees it, elsewhere the men drag Cassie past him, and at the front the helicopter drops beside his motorcycle. It tells the narrator not to move him. The source does the same: "As you leave the mall you can see a helicopter lifting off ahead." If he rides away before the timer, the Trigger waits. This edge is accepted.
12. **A timed Trigger assumes no place.** Its direction covers each place where the player can be, and tells the narrator not to move him. The rule goes into [notes for writing a World](../assets/notes-for-writing-a-world.md), and every timed Trigger of The PK Girl is checked against it.
13. **Jerrick and Josie go to their own grilling ticket:** [Jerrick and Josie: keep, shrink or cut their side plot](13-grilling-jerrick-and-josie.md). It blocks nothing here.

### What the family taught (known, ticket 03 and its assets)

- SillyTavern's Objective puts one task in the prompt: "Your current task is [task]. Balance existing roleplay with completing this task." Every 3 Messages, a separate call asks for `true` or `false`, and any answer that contains `true` closes the task. Nothing grows the push when the story stalls.
- Story Arc hides each beat's outcome and shows only its pressure. Its lessons: a list of pending beats turned the story into a to-do checklist, and open pressures from later beats pushed from the first Message. It closes a beat only when the story took up the change.
- Marinara's Quest Tracker lets the model write quest changes as JSON after each reply.

### Not decided here

- The exact JSON shape of `objectives.json`, the schema and `scripts/validate_data.py` checks, and whether event Narrations count. These belong to the build ticket.
- An on-screen hint (point 9) waits for the owner's play.

