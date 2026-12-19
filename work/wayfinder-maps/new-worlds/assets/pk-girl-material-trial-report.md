# The PK Girl with its material: trial report

Ticket: [Build: give each part of The PK Girl its material, and trial it again](../issues/19-build-the-pk-girl-material-and-trial-again.md). Runs of 2026-12-19. It compares the runs with [the ticket 15 trial report](pk-girl-objectives-trial-report.md). Each claim is known, from the stored story of each run, unless it is marked inferred.

## Summary

The material worked where it loaded. Where an entry was in the prompt, the narrator played the bar, the foyer, the alarm and the cellar fight closely, often word for word. These encounters also resisted the player.

Every run now got further: 5 or 6 Objectives done in each run, against 0 to 4 in ticket 15. The longest stretch with no Objective done fell from 48 to 100 Messages to 33 to 60. Invented plot still came, but later and smaller. The Socialiser run invented no villain, and the Autoplay run invented no rival plot.

The remaining faults are mostly in how an Objective ends, not in the material. Three of them have a known cause and a fix in the World data. One needs a decision about the engine.

One run of each style cannot tell a small change from chance. A different reviewer also read each run in each round. So read a change of one point in a score as noise. The large changes are the Objectives done, the furthest step of the source, and when invented plot starts.

## What ran

- **Setup.** `scripts/trial_setups/pk_girl_objectives.json` on `new-worlds/integration` at `72a3c7c8`, with its `out` folder changed to `pk-girl-objectives-trials-2`. The rest is as in ticket 15: the Scenario `an_evening_at_the_mall`, 50 Cycles, Interactive Fiction, Options off, and the Connection `opencode-go-deepseek-v4.1-flash` for the narrator, the Quantifier and the blind player.
- **Runs.** Four blind playtests, one for each of Bartle's styles, two at a time on ports 3003 and 3004. Then one Autoplay run. Each run had its own fresh database.
- **Two runs ran again.** The provider returned HTTP 429, a rate limit, in two runs:
  - The first Socialiser run stopped at Cycle 12, on a failed narrator call.
  - In the first Killer run, the event call of the kidnapping and three Quantifier calls failed. The Cycle had a Narration, so the blind player played on. The kidnapping was lost, and its Objective had already ended.

  Both runs were moved aside (`socialiser-stopped-rate-limit/`, `killer-lost-kidnapping-429/`) and ran again. The reruns had no failed call.
- **Cost.** The blind players spent $0.34, the two runs that were moved aside included. The engine used 0.99 to 1.09 million input tokens per blind run and 1.69 million for the Autoplay run, with 78 % to 87 % cached.
- **Evidence (on the `wsl` machine).** `~/.local/share/chronicler-evidence/new-worlds/pk-girl-objectives-trials-2/`: a folder for each style, `trial-1/` for the Autoplay run, and `compare.md`. Each pack has its `story-review.md`.

## Results

| Run | Objectives done | Longest stretch with no Objective done | Furthest step of the source | First invented plot |
|---|---|---|---|---|
| Achiever | 2 → 6 | 84 → 60 Messages | A4 → A7 | about #21 → #49 |
| Explorer | 2 → 5 | 86 → 40 | A4 → A9 | about #29 → #33 |
| Socialiser | 4 → 6 | 48 → 33 | A10 → A10 | invented villain → none |
| Killer | 2 → 5 | 72 → 42 | A3 → A7 | invented conspiracy → #37 |
| Autoplay | 0 → 6 | 100 → 40 | A2 → A10 | #14 → #44 |

Each cell gives ticket 15 first, then ticket 19. The steps are A1 to A27 of [the Objectives sketch](pk-girl-objectives-sketch.md), section 7. Ticket 15's start of invented plot is inferred from its reviews.

**The story reviews (1 to 5).**

| Run | Momentum | Player agency | Coherence | Fidelity to the World | Fun to read |
|---|---|---|---|---|---|
| Achiever | 4 → 4 | 4 → 3 | 4 → 4 | 2 → 2 | 3 → 4 |
| Explorer | 3 → 3 | 4 → 3 | 3 → 2 | 2 → 3 | 4 → 3 |
| Socialiser | 3 → 3 | 3 → 4 | 3 → 4 | 2 → 4 | 4 → 4 |
| Killer | 4 → 4 | 3 → 3 | 3 → 3 | 2 → 2 | 4 → 4 |
| Autoplay | 3 → 3 | 4 → 3 | 3 → 3 | 3 → 4 | 3 → 3 |

**What the invented plot was.**
- Achiever, from #49: a pilot's airstrip, "the annex", and Safina, Bert, Dr. Vann and others. No new main villain.
- Explorer, from #33: a ledger of named victims and organ-harvesting lore, and Cassie held in an invented Room 6. No villain on stage.
- Socialiser: only small names, such as a footbridge and two neighbours.
- Killer, from #37: a shed with a shipping clipboard. Two invented villains, Pike and Varner, from #60, and seven invented names in all.
- Autoplay, from #44: a subplot about guards (Carl, Del and Nunn) until the cellar fight.

**No run reached the second day** (Objective 8). Every run ended in Objective 6 or 7: on the way to Monika's house, or in it.

## What worked

- **The material loaded on time.** In every run, each material entry was in the state while its Objective was current, for each Objective that held a Narration. The one exception is Objective 2 (finding 1 below).
- **The narrator used the material closely.** Examples:
  - the bartender, Gene, Samson and Dustin at the bar (Achiever #21 to #23, Explorer #21 to #23).
  - the foyer, the alarm and the shots (Achiever #29 to #30).
  - the raincoats, the syringe and "Forget the drug" in the cellar (Achiever #37, Explorer #60 to #64, Autoplay #63 to #65).
- **The encounters resisted.** The bartender and Samson refused to help the Socialiser. The officer, the guards and the kidnappers pushed back. The Explorer was knocked down in the cellar.
- **Laurie keeps her formal voice** in every run, with zero to three contractions. Monika now sounds different from Laurie in the Socialiser and Killer runs.

## What went wrong

1. **Objective 2 ends on the kidnapping Narration itself** (known, Achiever, Explorer and Socialiser). The kidnapping narration ends with Laurie saying that Langston Bridge is the only way they could go. Objective 2 is done when the two have "found where to search for it". So the Quantifier said done at once. Objective 2 held no Narration, and its entry `ride_to_langston_bridge` never loaded.
2. **The alarm fires only if the entering Narration leaves Objective 3 current** (known). In `game_rules::apply`, the Quantifier's reading ends an Objective before the Triggers are checked. `alarm_and_the_shots` names Objective 3 and the Room `security_check`. When the Narration that enters the foyer also ends Objective 3, the Trigger no longer matches. It fired in the Achiever run only. The Socialiser got its alarm anyway, from the direction of Objective 4 (inferred).
3. **"Or Cassie is already free" ends an Objective, and the next Trigger plays the rescue again** (known, Explorer). Cassie was freed from an invented prison upstairs at #58. Objective 4 ended at #59 on "Cassie is already free". Objective 5 became current, and `cellar_rescue` fired at once, with the kidnappers holding Cassie again (#60). The engine moves only to the next Objective ([ticket 12](../issues/12-grilling-objectives-that-steer-a-story.md)). So no change of the World data can skip an event that already happened.
4. **Wrong "yes" answers.** In the Killer run, Objective 5 ended at #62, but Cassie was free only at #100. The Quantifier marked Katryn as a freed captive at #64 (inferred link). In the Autoplay run, Objective 3 ended at #22, four Messages before Jake got inside.
5. **Objective 6 waits for Monika** (known). It is done when the three are "safe with Monika". It has no material, and `monikas_house_layout` (Monika has been home since the mall) loads only at Objective 7. It stayed current for 60 Messages in the Achiever run. In the Explorer run, the narrator wrote an empty house, and the Objective stayed current to the end (40 Messages).
6. **The first night does not end** (known, Socialiser and Autoplay). Both runs end in Monika's house with Objective 7 current for 30 or more Messages. The Socialiser reviewer: there is no hook from outside, and the player never leaves the kitchen. The owner has said that the player decides how long a talk lasts. What ends the first night in the source is not known to me.
7. **Faults that ticket 15 found and that remain.**
   - The narrator still writes some of the player's lines: Achiever #15, #37, #41, #53 and #91, and Killer #70, #90 and #94.
   - The Quantifier still marks the wrong women as present: Monika for the bench woman who tells Laurie's story (Explorer #8 to #14), and Saffy for the invented Safina (Achiever #97). This is finding 7 of the ticket 15 report, engine work outside ticket 19.
   - Dustin is in the bar's entry. He spoke in the Achiever and Explorer runs. The Socialiser went into the bar, and Dustin did not appear. The Killer and Autoplay players never went into the bar.
8. **The harness plays on after a failed call** (known). The blind playtest stops only when a Cycle writes no Narration. A failed event call or Quantifier call leaves the run going, as in the first Killer run. Also, the Explorer's blind player wrote Narration in place of an Action three times (#46, #69, #77), and the narrator took it as fact.

## Proposals

These are not decided.

1. **Load the ride with the kidnapping.** `cassie_taken` also loads `ride_to_langston_bridge`. The World data only.
2. **Make the alarm part of Objective 4.** `alarm_and_the_shots` names `the_run` and the Region `grey_building` in place of Objective 3 and the Room `security_check`. Its narration then starts inside the building, by any way in. Add a line to the notes for writing a World: a Trigger that names an Objective cannot fire on the Narration that ends that Objective, so name the Objective that the event starts.
3. **Let Monika be home before the three arrive.** The material Trigger of Objective 6 also loads `monikas_house_layout`.
4. **A grilling ticket on skipping an Objective.** When the outcome of the next Objective has already happened, may the engine skip it and its Trigger? Finding 3 is the evidence.
5. **The harness stops on any failed engine call** in a Cycle, as it does for a failed Narration. A fix in `scripts/blind_playtest.py`, with a test.
6. **Read the source for the end of the first night** before any change to Objective 7.
7. **The longest acceptable stretch with no Objective done.** Ticket 19 asks the owner to pick it. My proposal: 30 Messages (15 Cycles), read together with the story review. A long talk that the player chose is not a stall.

After 1 to 3 and 5, the same five runs would cost about $0.50, as before. They would show whether the runs reach the second day.
