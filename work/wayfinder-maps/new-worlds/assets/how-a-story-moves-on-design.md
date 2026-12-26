# How a story moves on: the whole design

> Historical design snapshot (2026-12-20). Tickets 27 to 41 built this design on `new-worlds/integration`, and ticket 38 replaced Open Point 2 Option B with active-frontier lookahead. See [the work-stream wiki](../../../wiki/work-streams/new-worlds.md) and [the map](../map.md) for current state.

A draft for the owner, 2026-12-20. It puts the decisions of [ticket 21](../issues/21-grilling-how-a-story-moves-on.md) into one picture, and it lists every point that is still open, each with a recommendation. The owner decides the open points in one pass. No check runs before that. Then the build tickets follow, and one playtest round checks the build.

A tag such as (d12) names decision 12 of ticket 21. Words are from `CONTEXT.md`.

## 1. The goal

A random player who does not steer gets the World's story. In a playtest, that means:

- The story moves from part to part. A stretch of more than 30 Messages with no Objective done is a flag for the story review.
- The story stays the World's story. The narrator adds people and places that fit the World's story frame, and no others.
- A part of the story that already happened does not play again.
- In The PK Girl, the runs reach the second day. No run has reached it so far.

A person who steers the story, as in a demo, needs none of this. This design is for the player who does not steer.

## 2. What goes wrong today

The evidence is the 10 blind and Autoplay runs of tickets 15 and 19 ([report of ticket 15](pk-girl-objectives-trial-report.md), [report of ticket 19](pk-girl-material-trial-report.md)).

| What happens | Where it was seen | Cause | What fixes it |
|---|---|---|---|
| The story stalls after the rescue | All 5 runs of ticket 19. Objective 6 or 7 stayed current for 15 to 30 Narrations | Objective 6 has no material. The narrator ignored the direction. Nothing pulls between two events | Material for every part (data). A nudge that comes back every N Narrations (d8, d9) |
| The first night never ends | Every run that reached Monika's house | The engine has no time, and no event ends the night | A nudge and an event at Monika's house (point 4) |
| The narrator invents another plot | 3 of the 5 runs of ticket 19, for example the villains Pike and Varner | The shared preset orders twists. Nothing says what kind of story this is | The story frame (d3, d4) |
| An event plays after its outcome happened | The cellar event made Cassie a captive again (Explorer, ticket 19, Message 60) | The engine records only the current Objective, not what already happened | The skip rule and the four states of an Objective (d2, d11) |
| An event never fires | The alarm fired in 1 run of 5. The cellar event never fired in the Killer run | Its condition names a Room that the story went around, or an Objective that already ended | Conditions on a Region (data), and the skip rule |
| An Objective ends much too early | Killer, ticket 19: the rescue ended at Message 62, and Cassie was free only at Message 100 | The Quantifier reads only the last 4 entries | The Objective call reads the narrator's text (d29, d34) |
| Material never loads | The ride to Langston Bridge, in 3 runs | An Objective that ends on the Narration where it starts never fires its material Trigger | Material as part of the Objective (point 3) |

## 3. The design in one picture

### What the author writes

- **The story frame and the writing style.** Two new World fields (d4). The story frame says what kind of story it is, where its conflict comes from, what the narrator may add, and what does not fit. The writing style says how the prose sounds. The shared narrator preset keeps only the rules for narrating well (d3).
- **Objectives.** Each Objective has:
  - a key and a name
  - `needs`: the Objectives that must end before it (d12)
  - a direction: the standing situation and its pressure, for example "Cassie is gone. Laurie will not rest until they find her." (d10)
  - a "done when": one plain sentence that states the outcome as the author means it (d32)
  - its material: the lore entries for that part of the story (point 3)
  - a Region, designed but not built (d5).
- **Triggers.** The conditions stay as they are today: a Room or a Region, meetings with a Character, the current Objective, and a count of Narrations. A Trigger has three effects:
  - an event: a scene that must happen
  - a nudge: one beat that the Characters or the world bring up (d8, d9)
  - loads: lore entries and Characters.
- **Scenarios.** A Scenario gives the starting Room, the Characters present, the Triggers already fired, and the Objectives that are current at its start (d13).

### What happens in each Cycle

1. The player sends an Action.
2. The narrator writes the Narration. Its prompt holds:
   - the shared rules of the preset, the story frame and the writing style
   - the cards, the lore, the story memory and the history
   - after the history: the direction of every current Objective, and the nudges that are due.
3. Two calls run at the same time:
   - **The Quantifier** answers where the Persona is and who is present. It reads the last 4 entries, as it does today (d34).
   - **The Objective call** answers whether the outcome of each current Objective has happened. It also asks about every waiting Objective (d43). It reads the narrator's text (d29, d34). A "yes" quotes the sentence that shows the outcome. The debug view shows the quote, and the quote never cancels the "yes" (d33).
4. The engine updates the Game in one step:
   1. Each Objective with a "yes" ends as done. Each Objective that it needs, and that has not ended, ends as skipped (d2, d11).
   2. Each Objective whose needed Objectives are all done or skipped becomes current, and its material loads (point 3).
   3. The Triggers are checked against the new state. If an event fires, the engine writes its event Narration. An Objective that a Trigger ends, ends in the state of that event Narration (d17).
5. A Retry undoes all of this, because the Swipe state holds it (d11).

### Three strengths of push

| Push | Used for | When the narrator sees it | Example |
|---|---|---|---|
| Direction | a whole part of the story | on every Narration while its Objective is current | "Cassie is gone. Laurie will not rest until they find her." |
| Nudge | one beat | once, then again every N Narrations while its condition holds | Laurie is tired and asks if she and Cassie may go to bed |
| Event | a scene that must happen | once | The kidnapping |

The player may decline a nudge. The event is the backstop for a player who declines every nudge (d9).

## 4. Open points

Each point gives the options and a recommendation. A point that The PK Girl does not need is put off, if putting it off does not block it later (d7).

1. **How a wrong "yes" is caught.** *Decided (owner, 2026-12-20, d40): an Objective that ends stays ended.* Only a Retry of its Narration undoes the end. No check catches a wrong "yes". The debug view shows the quote, and each playtest counts the wrong ends.

2. **Which Objectives the Objective call asks about.** *Decided (owner, 2026-12-20, d43): B.* The call asks about every current Objective. The story can also reach a later outcome first. In the Explorer run of ticket 19, Cassie was freed upstairs while "find the way down to where Cassie is held" was current. Today each "done when" covers this with "or Cassie is already free". Decision 32 removes these "or" parts. So the engine must notice a later outcome by itself. The `needs` of decision 12 already link each Objective to the ones before it, and the skip rule of decision 2 ends the earlier ones when a later one is done.
   - A: The author marks the waiting Objectives that may happen early, and the call asks about those too (d15). The owner rejected this on 2026-12-20, because it is made for one case.
   - B: The call asks about every Objective that has not ended. The `needs` and the skip rule do the rest. The author marks nothing. The risk is a wrong "yes" on a far Objective, such as "Ethan has cracked the password" on the first evening, which would skip most of the story. Nobody has measured this risk. With the narrator's text, the early question "Cassie is free." gave no wrong "yes" in ticket 24: it said "no" on all 175 calls where Cassie was not yet free.
   - C: The call asks about the current Objectives, and can answer "the story went past it" as well as "yes" and "no". When an Objective ends, the call asks at once about the Objectives that it opened, on the same Narration, until it gets a "no". This walks along the `needs`, one step at a time.

   ➡️ B. It is the plainest rule, and it needs no work from the author. It also follows the rule of d38: ask everything unless there is a reason not to. Story Arc does the same: when the story reaches a later milestone, the earlier open ones become skipped. Each playtest counts the wrong ends (d40). If a far Objective ends wrongly, C is the next step.

3. **The material of an Objective.** *Decided (owner, 2026-12-20, d44): A.* Ticket 19 called these entries "material". They are the lore entries that an author writes for one part of the story. Examples are `ride_to_langston_bridge`, which says how the ride to the bridge goes, and `monikas_house_layout`. They have no key words. A Trigger can load lore entries and Characters when it fires: that is its effect `loads`. A lore entry with key words also loads when a key word comes up in the story. Material has no key words, so only a Trigger loads it. Today a load-only Trigger for each Objective, such as `the_chase_material`, loads its material while the Objective is current. The PK Girl has 15 such Triggers. A Trigger fires only while its Objective is current when the Triggers are checked. So an Objective that ends on the Narration where it starts never loads its material. This happened to the ride to Langston Bridge in 3 runs.
   - A: An Objective lists its material, and the material loads when the Objective becomes current (step 4.2). After a history cut, the material of each current Objective comes back. Today a repeating Trigger does the same for the entries it loaded (`LorePlacer::post_cut_keys`), so this keeps the present rule. The 15 Triggers go.
   - B: Keep the Triggers, and change the order of the update so that they fire first.

   ➡️ A. It removes 15 Triggers and an ordering rule. It changes the answer of [ticket 16](../issues/16-grilling-what-changes-when-the-story-moves-on.md) only in where the author writes the list.

4. **What ends a day.** *Decided (owner, 2026-12-20, d35): A.* No clock in the engine now. The PK Girl ends the night with data: a nudge at Monika's house after some Narrations (Laurie and Cassie ask to go to bed), and an event as the backstop (the second morning). Objective 7, `monikas_house`, already ends when "the night has passed". A clock comes later with the Time Skip of the [rooms and transitions map](../../rooms-and-transitions/map.md).

5. **Which calls get the story frame and the writing style.** *Decided (owner, 2026-12-20, d38 and d41).* The rule: every call that reads the story gets what the narrator gets, unless there is a reason to remove a part. The engine already follows this for the direction of an Objective: `docs/diataxis/explanation/prompt_system_design.md` gives the reason for each call that does not get it. So every call that reads the story gets both fields, Impersonate and the Draft of typed input included. Only the Quantifier gets neither, because it reads only the last 4 entries (d34). An empty field adds nothing (d4).

   **The rule also reaches Options' story.** Options read the cards and the last 4 entries today, with no story memory. Decision 34 kept this until [ticket 25](../issues/25-task-check-options-with-the-narrators-text.md) measures the narrator's text for them. No reason to remove is known. Options and the Quantifier share the code of that view (issue 75), and I know of no measurement behind it for Options. The cost is small, because most of the narrator's text is cached (inferred).
   - A: Options read the narrator's text. Ticket 25 closes. A reason to remove would come from play.
   - B: Keep today's view until ticket 25 measures it.

   ➡️ A.

6. **Put off what The PK Girl does not need.** *Decided (owner, 2026-12-20, d42): put them all off.*
   - Several endings of one Objective, an Objective that fails or expires, "needs enough of", a Character who leaves for good, and state other than Objectives (allies, money, who knows what). These probably come with the named facts of the [game rules map](../../game-rules/map.md).
   - **A Trigger condition on a done Objective.** Today a Trigger can say "only while Objective X is current". Some stories need "once Objective X is done". In the Dragon Age sketch, the town of Lothering falls once any of four goals is done. In The PK Girl each Objective needs the one before it, so "the next Objective is current" already says "the last one is done".
   - **A Trigger condition on the Persona's action** (in A Game of Thrones, Ned orders the Watch to seize Cersei), **or on several Characters** present at once.
   - **An Objective's Region** (d5). A Region is a group of Rooms, such as the grey building. An Objective that names a Region sends its full direction to the narrator only while the Persona is in that Region. Elsewhere the narrator gets only its name. This is for Worlds with several goals open at once in different places, such as the treaties of Dragon Age. The PK Girl has one goal at a time.
   - **A card change from a Trigger** ([ticket 18](../issues/18-grilling-a-card-change-from-a-trigger.md), called "author notes" until 2026-12-20). When a Trigger fires, it adds a sentence to a Character's card for the rest of the Game. The ticket's example: Laurie is taken while Cassie is away, so the story never shows that Cassie misses her sister. The Trigger adds that to Cassie's card.
   - An entry kept for the whole Game ([ticket 20](../issues/20-grilling-keep-a-loaded-entry-for-the-rest-of-the-game.md)).

7. **[Ticket 09](../issues/09-grilling-a-narration-that-names-an-entry-not-in-its-prompt.md): a Narration that names an entry not in its prompt.** *Decided (owner, 2026-12-20, d39): ticket 09 stays open, outside this design.* The 4 blind runs of ticket 19 logged 6 such entries in 196 Narrations (`unprompted_entries` in their `calls.jsonl`).

8. **How hard a story pulls.** *Decided (owner, 2026-12-20, d36): no setting of its own.* The author has the controls: the directions, the nudges with their N, and the events. A World with no Objectives gets no direction and no Objective call, as today.

9. **The checks before the build.** *Decided (owner, 2026-12-20, d37): A.* The rule check and the two narrator replays of decision 6 are dropped. The tests of the build prove the rules. The playtest round shows the nudges and the directions in a whole story.

10. **Every prompt tells the plan from the story.** The owner played The PK Girl on `main` on 2026-12-20, and Options ran ahead of the story twice (known, from his database in `~/.local/share/chronicler-evidence/new-worlds/owner-play-2026-12-20/`):
    - **During the kidnapping**, Options offered "Rev the engine and ride west with Laurie toward Langston Bridge", while the men were still dragging Cassie through the parlor. The words come from the direction of `the_chase`: "Laurie begs Jake Calloway to follow the helicopter and climbs on behind him." The engine made `the_chase` current one Narration before the kidnapping, so the kidnapping's own prompt had that direction too (the order of d17 changes this).
    - **One Narration later**, still in the parlor, Options offered the road past the grey office building, the dingy bar by the roadside, and the dark alleys. The words come from the material entry "The ride to Langston Bridge", which tells the whole ride as a scene. It had loaded on that Narration, and the narrator had not seen it yet. The Options prompt put it under the heading "Still active from earlier in the story:". That heading is the narrator's heading for entries after a history cut (`LOADED_LORE_POST_CUT_HEADER`), and it tells the model that the ride already happened.

    The narrator got the same direction and did not run ahead. Three parts let a plan read as the story:
    - A: **The headings are wrong** (code). Options list every loaded entry under a heading that says it happened earlier. Each block needs a heading that says what it is. Lore is background. A direction says where the story should go and has not happened.
    - B: **The author's text is written as a scene** (data). The direction of `the_chase` is a beat. Decision 10 already says that a direction states the standing situation. The material of ticket 19 tells each part as a scene that plays out. Material should state facts: the places, the people and what they know.
    - C: **Options are not told that a block can describe what has not happened.** Their instructions ask for actions "in the current scene". The same prompt then gives them two blocks that describe a later scene.

    ➡️ A, B and C. A and C are small changes to the prompts of Options. B is a rule in the notes for writing a World, and The PK Girl's directions and material are rewritten when its data next changes.

    **The owner's view (2026-12-20): a fix in Options alone is probably wrong.** The narrator, Impersonate or any other call can read a plan as the story in the same way. The coordinator agrees, and withdraws C. Still open: what the shared fix is. No trial has run with Options on, because a blind run keeps Options off (ticket 17), so no trial could have caught this.

## 5. The build

1. **Objectives with needs.** `needs`, the four states, the skip rule, several current Objectives, the Scenario list, the material list and its return after a cut (d2, d11 to d14, point 3). The Quantifier loses its "done" question.
2. **The Objective call** (d17, d29, d32 to d34, d40, point 2). It needs build 1.
3. **The nudge** (d8, d9).
4. **The story frame and the writing style**, and the split of the narrator preset (d3, d4, point 5).
5. **The PK Girl's data.** The `needs` and the material lists. Directions written as a situation and its pressure. One plain "done when" for each Objective: where an "and" joins two outcomes that can happen far apart, the Objective becomes two. The first night (point 4). The story frame and the writing style.
6. **The docs.** Each build changes its spec in `docs/specs/` and the words in `CONTEXT.md`.
7. **One playtest round.** The four blind styles and one Autoplay run from the mall, 50 Cycles each, with a story review of each run. It costs about $0.50 (inferred from ticket 19).

The tickets:

| Build | Ticket |
|---|---|
| 1 | [32](../issues/32-build-objectives-with-needs.md) |
| 2 | [33](../issues/33-build-the-objective-call.md) |
| 3 | [34](../issues/34-build-the-nudge.md) |
| 4 | [35](../issues/35-build-the-story-frame-and-the-writing-style.md) |
| 5 | [36](../issues/36-build-the-pk-girl-data-for-the-new-design.md) |
| 7, the playtest | [37](../issues/37-task-the-playtest-round-of-the-new-design.md) |

 Each build changes its own docs. Four questions come before them ([ticket 21](../issues/21-grilling-how-a-story-moves-on.md), questions A to D).

Build 3 does not depend on build 2, and build 4 does not depend on builds 1 to 3. Build 5 needs builds 1 to 4, and the playtest needs all of them.

## 6. What does not change

- The Quantifier's view (the last 4 entries) and its answers on movement and on who is present.
- Lore by key word, loads by a Trigger, Regions, events, the list of fired Triggers, and the Triggers that a Scenario lists as already fired.
