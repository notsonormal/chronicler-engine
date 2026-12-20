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

1. **How a wrong "yes" is caught.**
   - A: Nothing new. The debug view shows the quote, a Retry undoes the "yes", and the playtest counts the wrong ends.
   - B: A second call checks each "yes" before the engine accepts it. This adds one call for each Objective that ends.

   ➡️ A. In ticket 24, with the narrator's text, 5 of 19 Objectives ended early, and one of those matched what the author meant. The end that did real harm in ticket 19, the rescue 38 Messages early, came from a call that read only the last 4 entries.

2. **Which waiting Objectives the Objective call asks about.**
   - A: Only the ones that the author marks as able to happen early (d15, as decided).
   - B: Every waiting Objective.

   ➡️ A. For The PK Girl, B asks up to 18 questions in each Cycle, and each question is one more chance for a wrong "yes". With the mark, "Cassie is free." found 70 of 70 outcomes in ticket 24.

3. **Material belongs to the Objective.** Today, a load-only Trigger for each Objective loads its material. The PK Girl has 15 of them. Such a Trigger fires only while its Objective is current when the Triggers are checked. So an Objective that ends on the Narration where it starts never loads its material: the ride to Langston Bridge, in 3 runs.
   - A: An Objective lists its material, and the material loads when the Objective becomes current (step 4.2). After a history cut, the material of each current Objective comes back. Today a repeating Trigger does the same for the entries it loaded (`LorePlacer::post_cut_keys`), so this keeps the present rule. The 15 Triggers go.
   - B: Keep the Triggers, and change the order of the update so that they fire first.

   ➡️ A. It removes 15 Triggers and an ordering rule. It changes the answer of [ticket 16](../issues/16-grilling-what-changes-when-the-story-moves-on.md) only in where the author writes the list.

4. **What ends a day.** The PK Girl needs its first night to end. A Game of Thrones needs a clock.
   - A: No time in the engine now. The PK Girl ends the night with data: a nudge at Monika's house after some Narrations (Laurie and Cassie ask to go to bed), and an event as the backstop (the second morning). Objective 7, `monikas_house`, already ends when "the night has passed".
   - B: A clock in the engine: the day and the time of day, moved by Narrations or by the Time Skip of the [rooms and transitions map](../../rooms-and-transitions/map.md).

   ➡️ A now, and B later with the Time Skip. A does not block B.

5. **Which calls get the story frame and the writing style.**
   - A Narration, an event Narration and a Rewrite of a Narration get both.
   - Options get the story frame only, so that a suggestion fits the story.
   - Impersonate and a Draft get neither, because they write the player's words.
   - The Quantifier, the Objective call and the story memory writer get neither.

   ➡️ As listed. An empty field adds nothing (d4).

6. **Put off what The PK Girl does not need.**
   - Several endings of one Objective, an Objective that fails or expires, "needs enough of", a Character who leaves for good, and state other than Objectives (allies, money, who knows what). These probably come with the named facts of the [game rules map](../../game-rules/map.md).
   - Trigger conditions on a done Objective, on the Persona's action, or on several Characters.
   - An Objective's Region and its one-line name (d5).
   - Author notes on a Trigger ([ticket 18](../issues/18-grilling-author-notes-on-a-trigger.md)).
   - An entry kept for the whole Game ([ticket 20](../issues/20-grilling-keep-a-loaded-entry-for-the-rest-of-the-game.md)).

   ➡️ Put them all off. Decision 11 already leaves room for endings.

7. **Close [ticket 09](../issues/09-grilling-a-narration-that-names-an-entry-not-in-its-prompt.md).** It waits for counts of Narrations that name an entry that was not in their prompt. The 4 blind runs of ticket 19 logged 6 such entries in 196 Narrations (`unprompted_entries` in their `calls.jsonl`).

   ➡️ Close it with no engine change. The log stays.

8. **How hard a story pulls.** `VISION.md` makes this the World's choice. The author already has the controls: the directions, the nudges with their N, and the events.

   ➡️ No setting of its own. A World with no Objectives gets no direction and no Objective call, as today.

9. **The checks before the build.** Decision 6 planned a rule check on the stored runs and two narrator replays: a nudge once against a nudge on every call, and the direction on every call, every third call, or never.
    - A: Drop them. The tests of the build prove the rules. The playtest round shows the nudges and the directions in a whole story, which a replay of single Narrations cannot show.
    - B: Run them after the build and before the playtest, for about 20 to 30 narrator calls.

    ➡️ A.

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
- Options read what they read today, until [ticket 25](../issues/25-task-check-options-with-the-narrators-text.md) measures the narrator's text for them.
