# Grilling: Objectives that steer a story

Type: grilling
Status: claimed
Blocked by: none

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
  - Characters walk between rooms on timed schedules: Laurie has 12 walks, Monika 13 and Cassie 12.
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
