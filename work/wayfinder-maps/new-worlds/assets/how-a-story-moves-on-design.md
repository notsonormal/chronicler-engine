# How a story moves on: the whole design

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
  - an optional mark that its outcome may happen early (d15)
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
   - **The Objective call** answers whether the outcome of each current Objective has happened. It also asks about each waiting Objective that is marked as able to happen early. It reads the narrator's text (d29, d34). A "yes" quotes the sentence that shows the outcome. The debug view shows the quote, and the quote never cancels the "yes" (d33).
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

1. **How a wrong "yes" is caught.** After each Narration, the Objective call answers "yes" or "no": has the outcome of this Objective happened? A wrong "yes" says that it happened when it did not. In the Killer run of ticket 19, the call said "Cassie is free" at Message 62. The sentence it quoted was about two other captive women, and Cassie was free only at Message 100. The rescue Objective ended, and the cellar event, which needs that Objective, never fired. To catch a wrong "yes" is to notice it before the engine ends the Objective, and to refuse it. The quote rule was such a catch, and decision 33 removed it because it refused more right answers than wrong ones.
   - A: Nothing new. The playtest counts the wrong ends. The debug view shows the quote, and a Retry undoes the "yes". A player who does not look at the debug view does not see a wrong "yes".
   - B: A second call checks each "yes" before the engine accepts it. This adds one call for each Objective that ends. It can also refuse a right "yes", as the quote rule did.

   ➡️ A, and B only if the playtest shows harm. The Killer run's call read only the last 4 entries. With the narrator's text, ticket 24 found the outcome "Cassie is free" 70 times of 70, with no wrong "yes". Its early ends of the other Objectives were mostly one Narration early.

2. **Which waiting Objectives the Objective call asks about.** The call asks about every current Objective. The story can also reach a later outcome first. In the Explorer run of ticket 19, Cassie was freed upstairs while "find the way down to where Cassie is held" was current. Today each "done when" covers this with "or Cassie is already free". Decision 32 removes these "or" parts. So the engine must ask "Is Cassie free?" while the rescue Objective is still waiting. The author controls this in the World data: a waiting Objective with the mark `early` is asked about too (d15). An early "yes" ends it, and the skip rule skips the Objectives before it.
   - A: Only the waiting Objectives with the mark (d15, as decided). The PK Girl marks one, `the_rescue`.
   - B: Every waiting Objective, with no mark. The author does less, but the call asks up to 18 questions in each Cycle. A wrong "yes" on a far Objective, such as "Ethan has cracked the password" on the first evening, skips most of the story.

   ➡️ A.

3. **The material of an Objective.** Ticket 19 called these entries "material". They are the lore entries that an author writes for one part of the story. Examples are `ride_to_langston_bridge`, which says how the ride to the bridge goes, and `monikas_house_layout`. They have no key words. Today a load-only Trigger for each Objective, such as `the_chase_material`, loads them while the Objective is current. The PK Girl has 15 such Triggers. A Trigger fires only while its Objective is current when the Triggers are checked. So an Objective that ends on the Narration where it starts never loads its material. This happened to the ride to Langston Bridge in 3 runs.
   - A: An Objective lists its material, and the material loads when the Objective becomes current (step 4.2). After a history cut, the material of each current Objective comes back. Today a repeating Trigger does the same for the entries it loaded (`LorePlacer::post_cut_keys`), so this keeps the present rule. The 15 Triggers go.
   - B: Keep the Triggers, and change the order of the update so that they fire first.

   ➡️ A. It removes 15 Triggers and an ordering rule. It changes the answer of [ticket 16](../issues/16-grilling-what-changes-when-the-story-moves-on.md) only in where the author writes the list.

4. **What ends a day.** *Decided (owner, 2026-12-20, d35): A.* No clock in the engine now. The PK Girl ends the night with data: a nudge at Monika's house after some Narrations (Laurie and Cassie ask to go to bed), and an event as the backstop (the second morning). Objective 7, `monikas_house`, already ends when "the night has passed". A clock comes later with the Time Skip of the [rooms and transitions map](../../rooms-and-transitions/map.md).

5. **Which calls get the story frame and the writing style.** *The rule (owner, 2026-12-20, d38): every call that reads the story gets what the narrator gets, unless there is a reason to remove a part.* The engine already follows this for the direction of an Objective: `docs/diataxis/explanation/prompt_system_design.md` gives the reason for each call that does not get it. By that rule:

   | Call | Story frame | Writing style | Reason to remove |
   |---|---|---|---|
   | Narration, event Narration, Rewrite of a Narration | yes | yes | — |
   | Objective call | yes | yes | — It reads the narrator's text (d34) |
   | Options | yes | yes | — |
   | Story memory writer | yes | yes | — |
   | Impersonate, Draft of typed input | no | yes | The frame names the story's hidden conflict, for example R.O.S.A. The model that plays the player must not learn the plot (ticket 16, decision 4). These calls get no direction either |
   | Quantifier | no | no | It reads only the last 4 entries, because the narrator's text made its answer on who is present worse (d34) |

   ➡️ As in the table. An empty field adds nothing (d4).

   **The rule also reaches Options' story.** Options read the cards and the last 4 entries today, with no story memory. Decision 34 kept this until [ticket 25](../issues/25-task-check-options-with-the-narrators-text.md) measures the narrator's text for them. No reason to remove is known. Options and the Quantifier share the code of that view (issue 75), and I know of no measurement behind it for Options. The cost is small, because most of the narrator's text is cached (inferred).
   - A: Options read the narrator's text. Ticket 25 closes. A reason to remove would come from play.
   - B: Keep today's view until ticket 25 measures it.

   ➡️ A.

6. **Put off what The PK Girl does not need.**
   - Several endings of one Objective, an Objective that fails or expires, "needs enough of", a Character who leaves for good, and state other than Objectives (allies, money, who knows what). These probably come with the named facts of the [game rules map](../../game-rules/map.md).
   - **A Trigger condition on a done Objective.** Today a Trigger can say "only while Objective X is current". Some stories need "once Objective X is done". In the Dragon Age sketch, the town of Lothering falls once any of four goals is done. In The PK Girl each Objective needs the one before it, so "the next Objective is current" already says "the last one is done".
   - **A Trigger condition on the Persona's action** (in A Game of Thrones, Ned orders the Watch to seize Cersei), **or on several Characters** present at once.
   - **An Objective's Region** (d5). A Region is a group of Rooms, such as the grey building. An Objective that names a Region sends its full direction to the narrator only while the Persona is in that Region. Elsewhere the narrator gets only its name. This is for Worlds with several goals open at once in different places, such as the treaties of Dragon Age. The PK Girl has one goal at a time.
   - **Author notes on a Trigger** ([ticket 18](../issues/18-grilling-author-notes-on-a-trigger.md)). When a Trigger fires, it adds a sentence to a Character's card for the rest of the Game. The ticket's example: Laurie is taken while Cassie is away, so the story never shows that Cassie misses her sister. A note on the Trigger adds that to Cassie's card.
   - An entry kept for the whole Game ([ticket 20](../issues/20-grilling-keep-a-loaded-entry-for-the-rest-of-the-game.md)).

   ➡️ Put them all off. Decision 11 already leaves room for endings.

7. **[Ticket 09](../issues/09-grilling-a-narration-that-names-an-entry-not-in-its-prompt.md): a Narration that names an entry not in its prompt.** *Decided (owner, 2026-12-20, d39): ticket 09 stays open, outside this design.* The 4 blind runs of ticket 19 logged 6 such entries in 196 Narrations (`unprompted_entries` in their `calls.jsonl`).

8. **How hard a story pulls.** *Decided (owner, 2026-12-20, d36): no setting of its own.* The author has the controls: the directions, the nudges with their N, and the events. A World with no Objectives gets no direction and no Objective call, as today.

9. **The checks before the build.** *Decided (owner, 2026-12-20, d37): A.* The rule check and the two narrator replays of decision 6 are dropped. The tests of the build prove the rules. The playtest round shows the nudges and the directions in a whole story.

## 5. The build

1. **Objectives with needs.** `needs`, the four states, the skip rule, several current Objectives, the Scenario list, the material list and its return after a cut (d2, d11 to d14, point 3). The Quantifier loses its "done" question.
2. **The Objective call** (d15, d17, d29, d32 to d34, points 1 and 2). It needs build 1.
3. **The nudge** (d8, d9).
4. **The story frame and the writing style**, and the split of the narrator preset (d3, d4, point 5).
5. **The PK Girl's data.** The `needs` and the material lists. Directions written as a situation and its pressure. One plain "done when" for each Objective: where an "and" joins two outcomes that can happen far apart, the Objective becomes two. `the_rescue` is marked as able to happen early. The first night (point 4). The story frame and the writing style.
6. **The docs.** Each build changes its spec in `docs/specs/` and the words in `CONTEXT.md`.
7. **One playtest round.** The four blind styles and one Autoplay run from the mall, 50 Cycles each, with a story review of each run. It costs about $0.50 (inferred from ticket 19).

Builds 3 and 4 do not depend on builds 1 and 2. Build 5 needs builds 1 to 4, and the playtest needs all of them.

## 6. What does not change

- The Quantifier's view (the last 4 entries) and its answers on movement and on who is present.
- Lore by key word, loads by a Trigger, Regions, events, the list of fired Triggers, and the Triggers that a Scenario lists as already fired.
