# Brief: how a story moves on

The brief for [ticket 21](../issues/21-grilling-how-a-story-moves-on.md). It collects what the engine does today, what 12 stored runs show, what three other candidate Worlds need, and the order of the design rounds. The engine facts are read at `new-worlds/integration@9258ea56`.

## 1. What moves a story today (known)

- **Objectives.** A World has one ordered list. One Objective is current. The narrator, event Narrations and Options see its direction. It ends when the Quantifier answers "yes" to its "done when" sentence, or when its `done_by` Trigger fires. Then the next one becomes current (`docs/specs/objectives.md` on `new-worlds/integration`).
- **Triggers.** The condition can count meetings with one Character, and name a Room or a Region, the current Objective, and a count of Narrations of that Objective. The effect is an event Narration, or lore and Characters that it loads. The engine keeps a list of the one-time Triggers that fired.
- **The order of one apply** (`src/domain/model/utils/game_rules.rs`). The Quantifier's answer ends the current Objective first. Then the Triggers are checked against the Objective that is now current. Then a `done_by` Trigger ends its Objective. So a Trigger that names an Objective cannot fire on the Narration that ends it.
- **Rooms that the Quantifier adds** take the Region of the Room that the Persona came from. So a Region condition misses a way in that the narrator invented.
- **A failed call.** The engine does not try a failed call again. A failed event Narration leaves its event in the state, and the Objective that it ends still ends.
- **Scenarios** give a starting Room, the Characters present, a starting Objective and the Triggers already fired.

## 2. What the runs show

The runs are the five of [ticket 15](pk-girl-objectives-trial-report.md), the five of [ticket 19](pk-girl-material-trial-report.md), and two Autoplay runs of 2026-12-17. All start at the mall in The PK Girl.

**Progress.** With material for each part of the story, every run of ticket 19 finished 5 or 6 Objectives, against 0 to 4 in ticket 15. No run reached the second day. The average World fidelity score rose from about 2.2 to 3.0.

**The faults have one cause.** The engine records no point of the story, such as "Cassie is free". It records only the current Objective and the fired Triggers. So an author builds each point from a place, a meeting count, the list order or a count of Narrations.

| Fault in the runs | The point of the story | What the World data used instead |
|---|---|---|
| The alarm fired in 1 run of 5 | They are inside the grey building | Objective 3 and the foyer Room. The Objective ends before the Triggers are checked |
| The rescue played twice (Explorer) | Cassie is free | "Objective 4 is done". The cellar Trigger cannot check that Cassie is free |
| The ride material never loaded (3 runs) | The chase has started | Objective 2 must hold at least one Narration |
| Monika welcomed them twice, or the house was empty | They reached Monika's house | A "done when" sentence that waits for the next Objective's event |
| The first night never ends | The night has passed | Nothing. The engine has no time of day |

**Invented plot.** Every run of ticket 15 replaced the story with villains and places of its own. In ticket 19, at least three of five runs still did. The Killer run invented the villains Pike and Varner. The Explorer run invented a ledger of organ trading. The Achiever run added a string of new names from Message 49. The two Autoplay runs had the whole outline always on. They invented no villain, but they rushed and told secrets early.

## 3. The narrator preset today

Every World shares one narrator preset for each Narrator Mode. A World cannot name its own. Two of its lines choose a kind of story (decision 3 of the ticket moves them):

- "Proactively introduce new challenges, dangers, conflicts, twists, or events that fit the narrative's causality." It came in on 2026-05-04 to match Marinara Engine's preset, with no recorded failure behind it ([issue 73's inventory](../../../issues/assets/73-prompt-rule-inventory/inventory.md), N24).
- "Write plain prose that prefers the specific and understated over the dramatic and general, with subverted turns of phrase and a pinch of dry humor." The preset rewrite of 2026-12-13 kept it, because no other version scored better on AI prose. No trial checked whether it fits a World.

Two more lines are vague rules about difficulty ("No plot armor. Abandon positive bias." and "Resist steering toward comfort"). Every review still called the narrator frictionless. They stay for now.

## 4. The shapes of story the design must hold

The owner's candidates from [ticket 04](research-a-long-list-of-source-stories.md), sorted by shape:

| Shape | Candidates | What the engine must express | Sketch |
|---|---|---|---|
| A chain of chapters | The PK Girl, The Wheel of Time, Dragonlance | Each part needs the one before | The PK Girl World |
| Goals in any order, then a joining point | Dragon Age: Origins, Baldur's Gate | Several goals open at once, each at its place. One goal needs all of several | [Dragon Age: Origins](sketch-dragon-age-origins.md) |
| A mystery in a closed place | Disco Elysium, CONSORTIUM, Varicella | Clues in any order. The solution needs enough of them | [Disco Elysium](sketch-disco-elysium.md) |
| Court intrigue on a clock | A Game of Thrones, Shōgun, Dune | Events at their time whatever the player does, with outcomes that the player can change | [A Game of Thrones](sketch-a-game-of-thrones.md) |
| Everyday life with a thread | Going Postal, Guards! Guards!, The Name of the Wind | Days of free play, a main thread, small local goals | None |

Each sketch ends with what its source needs that the engine cannot express.

## 5. What the sketches found

Each sketch uses decisions 2, 4 and 5 of the ticket. In all three, needs and Regions fit well. Several goals are current at once, and the narrator gets the full direction only of the goals at the Persona's place. One Objective that needs four others joins the treaties of Dragon Age with no new rule. Each story frame bans what would break its story. A Game of Thrones bans magic and a rescue, and Disco Elysium bans naming the killer early.

The gaps, with the sketches that show them and the round that takes them:

| Gap | Dragon Age | Disco Elysium | A Game of Thrones | Round |
|---|---|---|---|---|
| One Objective ends in different ways, and later parts differ | Every treaty, the Landsmeet | The hanging, the standoff | Robert's death, the throne room | 1 |
| A skip marks a needed Objective as done. This is wrong for an ally who never came, or a clue never learned | The skipped dwarven crown | — | The secret | 1 |
| A Scenario that starts with several Objectives done | — | — | A start at the hunt | 1 |
| A fact learned before its Objective is current is lost | — | Klaasje's secret | — | 2 |
| A Trigger that tests the end or the outcome of another Objective | Lothering falls | Cuno replaces Kim | — | 3 |
| A Trigger on the Persona's action | — | — | Seizing Cersei | 3 |
| A scene with several Characters | The Landsmeet | — | — | 3 |
| A clock in days | Little | The water lock, rent, the tribunal | The tourney, the hunt. The core of this source | 4 |
| "Needs enough of", or one of several routes | Connor's three cures | The solution | The secret | 5 |
| An Objective that fails or expires | Lothering, Denerim | The Persona dies | A dead witness | 5 |
| State other than Objectives: allies, money, who knows what | The final battle | Money, Kim's wound | What Ned told Cersei | 5 |
| A Character who leaves or dies for the rest of the Game | — | Kim | Robert | 5 |

**The biggest gap is how an Objective ends (inferred).** All three sources need more than "done": an outcome, a skip that the story can tell from a real end, or a failure. Each sketch says this matters in almost every play. So round 1 decides the record of an Objective's end, not only its needs.

## 6. What similar apps do

From [ticket 03's research](research-scenarios-and-objectives-in-the-family.md) and [ticket 16's research](research-what-changes-when-the-story-moves-on.md):

- Most tools keep one objective list or tree, and a model judges when each one is done. Marinara's unreleased story scripts end an objective on a flag or a number instead (known).
- Story Arc, a SillyTavern extension, gives the narrator only the current milestone's pressure. When the story fulfils a later milestone, the earlier open ones become "skipped", not failed (known).
- ink's "incremental knowledge" sets every earlier fact of a chain when a later fact is reached (known).
- A story stage needs a recorded state, not a count of Messages. The condition of an event and its effect belong together, as in a storylet. A model that judges whether an event happened is the weak point of every system that has one (inferred in ticket 16's research).

## 7. Planned work on the same part of the engine

- **The [game rules map](../../game-rules/map.md)** (paused during the Go port): named facts in the Swipe state, typed questions to the Quantifier, and one "when / then" shape for Triggers, endings and meters. Romance meters stay there.
- **[Rooms and transitions](../../rooms-and-transitions/map.md), tickets 02 and 03** (paused): a Scene Transition or Time Skip that the player starts.
- **New-worlds tickets** [18](../issues/18-grilling-a-card-change-from-a-trigger.md) (a card change from a Trigger), [20](../issues/20-grilling-keep-a-loaded-entry-for-the-rest-of-the-game.md) (keep a loaded entry) and [09](../issues/09-grilling-a-narration-that-names-an-entry-not-in-its-prompt.md) (a Narration that names an entry not in its prompt).
- **The Go port.** This map is the only work that continues in Rust. Its changes reach the Go repo through `docs/specs/`.

## 8. The order of the rounds

Each round is an `/lplan` round. The build covers what The PK Girl needs. A choice passes if the three sketched Worlds could be added later without undoing it.

1. **Objectives with needs.** The data shape, which Objectives are current, and what the narrator sees in and out of an Objective's Region. How an Objective ends: done, skipped or with one of several outcomes. Which Objectives a Scenario starts with done.
2. **The Quantifier's questions.** Which Objectives it judges, and how a wrong "yes" is caught and taken back.
3. **Triggers.** A condition on a done Objective, the order of one apply, where an Objective's material loads, and whether the list of fired Triggers stays. The nudge, and how often it shows.
4. **Time.** Days, events at their time, and the end of a day.
5. **Beyond done.** "Needs enough of", an Objective that fails or expires, a Character who leaves for good, and state other than Objectives. The game rules map's named facts may carry this state.
6. **The story frame and the writing style.** Which calls get them, and what an empty field gives.
7. **How the rest fits.** Tickets 18, 20 and 09, the game rules map's facts, and how hard a story pulls.
8. **The checks and the build.** The checks on the stored runs, one paid round, and whether to build in Rust now or in the Go port.
