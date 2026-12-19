# Sketch: Disco Elysium, the Martinaise case

Marks: (known) is on a page I cite. (inferred) is my deduction. (guessed) is unchecked.

## 1. The part and the Persona

The part is the whole murder case in Martinaise, from the morning in the hostel to the arrest at the fortress. In the game it spans Day 1 to Day 5 (known).

The Persona is Harry Du Bois, the amnesiac detective (known). This is my pick. A Persona with no memory lets the narrator reveal the case at the pace of the Objectives. Kim Kitsuragi, the partner, stays at his side.

## 2. Regions

1. **The Whirling-in-Rags**: the hostel, its cafeteria and rooms, with manager Garte and guest Klaasje (known).
2. **The yard behind the hostel**: the empty lot with the hanged man (known).
3. **Plaza and Rue de Saint-Ghislaine**: the main road, the plaza and the shops (known).
4. **Terminal B**: the strike gate, the scabs and Evrart Claire's office (known). Joyce's place is a guess.
5. **The water lock and canal**: the broken crossing to the west. It closes on Day 3 (known).
6. **Saint-Brune**: the west road, fishing village, church and ruins. It opens after Day 3 (known). Ruby's hiding place is here (inferred).
7. **The islet and the Sea Fortress**: the ruin where the shooter lives (known).

## 3. Objectives

"Side" means that nothing needs the Objective.

| key | needs | region | direction | done when / done_by |
|---|---|---|---|---|
| `wake_in_the_wreck` | none | Whirling-in-Rags | The room is wrecked and the Persona's head pounds. He remembers nothing. Kim waits to start a case. | {{user}} has left the room and met Kim, who has told him about the hanged man. |
| `the_hanged_man` | wake_in_the_wreck | yard | The body hangs behind the hostel. Kim wants a careful look at the rope and the wounds. | {{user}} and Kim have examined the body and know the man was killed before he was hanged. |
| `the_negotiator` | the_hanged_man | Terminal B | Joyce Messier of Wild Pines wants the strike over. She knows the dead man and fears his squad. | Joyce has told {{user}} that the dead man was Lely, a mercenary commander, and that his squad wants revenge. |
| `the_union_boss` (side) | the_hanged_man | Terminal B | Evrart Claire runs the dockworkers and the district. He is charming and wants the strike to end on his terms. | Evrart has told {{user}} his view of the strike and the dead man. |
| `the_water_lock` | the_hanged_man | Plaza and road | The drawbridge is up and the lorries are stuck. The broken water lock cuts off the west. | The water lock has been closed and the way west is open. |
| `the_hardie_confession` | the_hanged_man | Whirling-in-Rags | The Hardie Boys keep order for the union. They come to claim the killing. | done_by `hardies_confess` |
| `klaasjes_secret` | the_hardie_confession | Whirling-in-Rags | Klaasje fears the militia. She hides what happened on the night of the death. | Klaasje has told {{user}} that Lely was shot in the mouth during sex she wanted. |
| `the_staged_hanging` | klaasjes_secret, the_water_lock | Saint-Brune | Someone helped Klaasje hang the body. That person hides in a ruin and will not come quietly. | The confrontation with Ruby is over, and {{user}} knows the hanging was staged and Ruby did not fire the shot. |
| `the_tribunal` | the_staged_hanging, the_negotiator | Plaza and road | Rogue mercenaries hold the Hardie Boys at gunpoint outside the hostel. | done_by `tribunal_standoff` |
| `the_sea_fortress` | the_tribunal | islet | Every lead points to the old fortress offshore. Someone has lived there for years. | {{user}} and Kim have reached the fortress and found Iosef Dros. |
| `the_arrest` | the_sea_fortress | islet | Dros is bitter, proud and alone. He will say what he did and why. | Dros has confessed to shooting Lely and is in custody. |
| `pay_garte` (side) | wake_in_the_wreck | Whirling-in-Rags | Garte wants payment for the wrecked room and for each night. | {{user}} has paid Garte for the damage. |
| `the_armour_number` (side) | the_hanged_man | none | The dead man's armour carries a number. Kim can trace it. | {{user}} has traced the armour and learned the dead man's name and past. |

The plot order and the facts are known from the game's wiki. The needs between clues are my design (inferred).

## 4. The needs as a diagram

```mermaid
graph TD
  wake --> hanged_man
  wake --> pay_garte
  hanged_man --> negotiator
  hanged_man --> union_boss
  hanged_man --> water_lock
  hanged_man --> hardie_confession
  hanged_man --> armour_number
  hardie_confession --> klaasjes_secret
  klaasjes_secret --> staged_hanging
  water_lock --> staged_hanging
  staged_hanging --> tribunal
  negotiator --> tribunal
  tribunal --> sea_fortress
  sea_fortress --> arrest
```

After `hanged_man`, five Objectives are current at once.

## 5. Triggers

1. **`hardies_confess`** (a joining point, done_by of `the_hardie_confession`). The Hardie Boys claim the killing. In the game they come on Day 2 (known). Condition: Titus Hardie meetings Eq 0, Region Whirling-in-Rags, Objective current, after 3 Narrations, one-time. *Today's vocabulary approximates it.* "After 3 Narrations" stands in for "Day 2".
2. **`tribunal_standoff`** (a scene that must not replay, done_by of `the_tribunal`). The mercenaries face the Hardie Boys outside the hostel. Condition: Room plaza, Objective `the_tribunal` current, one-time. *Expressible.* The outcomes differ, and the Trigger cannot hold them.
3. **`day_one_debrief`** (a timed event). Kim holds a debrief at 21:00 on Day 1 only (known). Condition wanted: Day 1, 21:00. *Not expressible.* No clock exists.
4. **`joyce_material`** (loads lore). Joyce's lore loads in Terminal B while `the_negotiator` is current. Repeat. *Expressible.*
5. **`cuno_replaces_kim`** (a change of cast). If Kim ends in hospital, Cuno takes his place (known). Condition wanted: the Tribunal outcome. *Not expressible.*

## 6. Story frame and writing style

**Story frame.** This is a detective story in one poor, war-worn district. A man hangs dead behind a hostel, and the Persona must find who killed him. The conflict comes from the case, a four-month dockworkers' strike, the dead man's rogue squad and the Persona's own collapse. The narrator may add residents, rumours, errands, weather and small crimes. It may not name the killer early, add a second murder or bring in magic. The strange things stay rumours. Heroics and a cheerful ending do not fit.

**Writing style.** The prose is dry, sad and wry. It notices damp walls, cold light and shabby signs. Sentences run long with a sudden short one. Characters speak in full, elaborate lines and argue about politics. The narrator describes the hangover, the cold and the shame.

## 7. What this source needs that the engine cannot express

- **A clock and days.** Shown by `hardies_confess`, `day_one_debrief`, `the_water_lock` (it closes on Wednesday, known), `pay_garte` (rent each night) and the Tribunal (not before Day 3, known). Often. In the game, sleep moves the day on (known). Today's Triggers can only count Narrations.
- **"Needs any N of M".** Shown by `the_sea_fortress`. In the game the solution does not seem to need every clue (guessed). I made `the_tribunal` need two clues and skipped the rest. The "end skips earlier parts" rule helps, but it cannot say "enough". Every mystery.
- **A clue learned before its Objective is current.** Shown by `klaasjes_secret`. The Quantifier judges only current Objectives. A free Persona meets Klaasje on Day 1. The fact is lost, and `the_hardie_confession` still blocks her. Very often in play. It also leaves open how many done questions the Quantifier asks when five Objectives are current.
- **Different outcomes of one Objective.** Shown by `the_staged_hanging` (Ruby dies or escapes) and `tribunal_standoff` (4 to 8 deaths, known). Later scenes differ. Three or four points.
- **State other than Objectives.** Shown by `pay_garte`: money, rent and a soft-lock if the Persona cannot pay (known). Also Kim's wound as a flag. Often.
- **A Character who leaves, falls or is replaced.** Shown by `cuno_replaces_kim`. A Character cannot stay absent or dead for the rest of a Game.
- **An Objective failing.** Shown by `the_tribunal`: the Persona may die (known), and the rent may lock the Persona out. Rare.
- **A Trigger on an outcome or on two Objectives.** Shown by `cuno_replaces_kim` and the join at `the_tribunal`. A Trigger names one Objective and no outcome. Occasional.

**Where decisions 1 to 3 work well.**

- **Decision 1 (needs).** It gives five open leads after `the_hanged_man`, the side goals and the joins in the diagram.
- **Decision 2 (region).** Joyce's Objective speaks only at Terminal B, and the fortress is quiet until the Persona is there. The narrator does not mix five leads.
- **Decision 3 (two texts).** The frame forbids naming the killer early, and the style carries the tone. The preset needs no dry humour of its own.

## 8. Sources

- https://discoelysium.wiki.gg/wiki/Disco_Elysium (plot, read in full)
- https://discoelysium.wiki.gg/wiki/Time (days, read in full)
- https://discoelysium.wiki.gg/wiki/Martinaise (places, read in part)
- https://discoelysium.wiki.gg/wiki/The_Tribunal (standoff, read in part)
- https://en.wikipedia.org/wiki/Disco_Elysium (search snippet only)
- Repo: `research-a-long-list-of-source-stories.md`, section C1.
