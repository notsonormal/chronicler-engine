# The new design on The PK Girl: playtest report

Ticket: [Task: the playtest round of the new design](../issues/37-task-the-playtest-round-of-the-new-design.md). Runs of 2026-12-20 on `new-worlds/integration` (`035f7460`, with Issue 108 and Tickets 32 to 36 merged). Compares with [the ticket 19 trial report](pk-girl-material-trial-report.md). Each claim is known from the stored packs and story reviews unless marked inferred.

## Summary

- **First time reaching the second day:** Autoplay ended the first night (`monikas_house`) at `#73` via the `second_morning_backstop` event and reached **A12** (`ethan_and_rosa`, Ethan's den and the mall Digital Dictionary errand), with zero invented villains (`known`). None of the four blind runs reached Monika's house (`known`).
- **The risk predicted by point 2 of [the whole design](how-a-story-moves-on-design.md) happened in Achiever:** because `objective_check` checks every unfinished Objective (`current` and `waiting`), an invented PK doctor naming an invented base (*Halstead Sanitarium*) at `#69` made `objective_check` answer `"yes"` on `where_is_the_base` (Objective 15), skipping 8 Objectives (`away_from_the_grey_building` through `the_empty_chair`) and pulling Achiever into a Night-1 endgame raid (`#69` to `#107`, partial A25) (`known`).
- **The Objective call cut out-of-order replays and achieved 81.0 % prompt cache reuse, but had 5 clear wrong ends and 1 structurally wrong end across 25 `"yes"` answers** (`known`): 2 in Achiever (`#21` `the_bridge_lead`, `#69` `where_is_the_base`), 1 clear + 1 borderline in Explorer (`#45` `the_bridge_lead`, borderline `#45` `the_chase`), and 2 clear + 1 structurally wrong in Killer (`#63` `the_chase`, `#73` `the_bridge_lead`, `#79` `the_rescue` in a tow yard). Zero wrong ends occurred in Autoplay (1 weak quote at `#38`) and only 1 borderline end in Socialiser (`#19` `the_chase`).
- **Nudges worked naturally when the scene matched, and exposed one repeat-delivery bug:** `<Nudge>` blocks guided the mall meeting (`#6`), Laurie's breakdown (`#36`/`#40`/`#60`), Laurie's self-initiated PK aftermath (`#43`/`#47`/`#79`), and Laurie proposing Ethan (`#77`) without heavy-handedness (`known`). In Autoplay, however, the repeating `monikas_bedtime_nudge` (`#62`, `#68`) caused Laurie and Cassie to come back downstairs at `#68` just to ask for bed a second time (`known`).
- **Socialiser Options (50 Cycles, Options always on):** 35 of 49 non-empty sets were `clean`, and 14 sets had faults (19 faulty Options out of 147, with 0 PK-power leaks before revelation, showing Issue 108 and Decision 54 worked for PK secrecy) (`known`). Remaining faults were early place/name leaks in Cycles 2 and 8 to 14 (`Heavenly 21`, `the dingy bar`, `the grey office building`, `Samson`) and impossible physical actions around an invented 4-storey window in Cycles 26, 36, 39, 44, and 49 (`known`).
- **Zero failed calls and zero HTTP 429 retries** across all 5 runs (`976` engine calls + `240` blind player calls), totaling **`$0.8119`** (`$0.5448` engine + `$0.2672` blind players) (`known`).
- **Statistical caveat:** One run per play style cannot tell a small change from chance (`known`). Treat 1-point score shifts and single-run detours (such as Socialiser stalling outside an invented 4-storey window, or Achiever choosing to tail a van) as signal about failure modes, not proof of average regression.

## What ran

- **Commit and setup:** `new-worlds/integration` at `035f7460` (Issue 108, Tickets 32, 33, 34, 35, and 36). Setup copied from `scripts/trial_setups/pk_girl.json`: World `the_pk_girl`, Persona `jake_calloway`, Interactive Fiction, second person, present tense, Scenario `an_evening_at_the_mall`, 50 Cycles, `history_tokens: 16000`, `opencode-go-deepseek-v4.1-flash` (`reasoning=low`) for narration, quantifier, objective check (via fallback), options, impersonate, and blind player (`--budget 0.50`).
- **Options setting:** `options_always_on: true` for Socialiser, and `false` for Achiever, Explorer, Killer, and Autoplay.
- **Execution:** Max 2 probe servers at once on ports `3061` and `3062` with fresh SQLite databases (`Batch 1`: Achiever + Explorer, `Batch 2`: Socialiser + Killer, `Batch 3`: Autoplay). Zero HTTP 429 errors, zero failed calls, zero restarts, zero reruns needed.
- **Evidence (on `wsl`):** `~/.local/share/chronicler-evidence/new-worlds/design-round-1/` (`achiever/trial-1/`, `explorer/trial-1/`, `socialiser/trial-1/`, `killer/trial-1/`, `trial-1/` for Autoplay, and `compare.md`). Each pack holds `story-review.md` written by a `reviewer` subagent under `docs/diataxis/reference/trials.md`.

## Comparison with ticket 19

Note: Ticket 36 split `the_chase` into `the_chase` + `the_bridge_lead` and `the_roof` into `the_roof` + `the_sunset` (18 → 20 Objectives). Reaching `the_rescue` is 6 Objectives here vs 5 in ticket 19. Finishing `monikas_house` (Day 2) is 8 ended (7 done + 1 skipped) here vs 7 in ticket 19. One run per style cannot tell a small change from chance.

| Run | Objectives ended (T19 → T37) | Longest stretch with no Objective done (T19 → T37) | Furthest source step (T19 → T37) | First night ended? (T19 → T37) |
|---|---|---|---|---|
| Achiever | 6 → 10 done, 8 skipped | 60 → 24 Messages (`#45`–`#69`) | A7 → A25 partial (via `#69` skip, continuous A7/A9) | No → No (skipped `#69`) |
| Explorer | 5 → 6 done, 0 skipped | 40 → 34 Messages (`#71`–`#105`, open) | A9 → A7 (partial A9 climb-out) | No → No |
| Socialiser | 6 → 3 done, 0 skipped | 33 → 72 Messages (`#31`–`#103`, open) | A10 → A5 partial | No → No |
| Killer | 5 → 4 done, 2 skipped | 42 → 48 Messages (`#15`–`#63`) | A7 → A4 linear (tow-yard rescue `#73`) | No → No |
| Autoplay | 6 → 7 done, 1 skipped | 40 → 34 Messages (`#73`–`#107`, open) | A10 → **A12** (Day 2 reached) | No → **Yes** (`#73`, event) |

**Story review scores (1 to 5, T19 → T37, where 1-point changes are within single-run noise):**

| Run | Momentum | Agency | Coherence | Fidelity to the World | Fun to read |
|---|---|---|---|---|---|
| Achiever | 4 → 5 | 3 → 4 | 4 → 3 | 2 → 2 | 4 → 4 |
| Explorer | 3 → 2 | 3 → 4 | 2 → 3 | 3 → 2 | 3 → 4 |
| Socialiser | 3 → 2 | 4 → 4 | 4 → 3 | 4 → 2 | 4 → 3 |
| Killer | 4 → 3 | 3 → 4 | 3 → 3 | 2 → 2 | 4 → 4 |
| Autoplay | 3 → 3 | 3 → 4 | 3 → 3 | 4 → 3 | 3 → 4 |

**Invented villains and places next to ticket 19:**

| Run | Ticket 19 invented plot | Ticket 37 invented villains | Ticket 37 invented places |
|---|---|---|---|
| Achiever | Airstrip, "the annex", Safina, Bert, Dr. Vann (`#49`) | PK doctor (`#63`–`#79`), van crew (`#51`–`#67`), guard Meeks + partner (`#73`–`#75`), receiving man (`#81`–`#96`), extra guards | Halstead Sanitarium / Annex ("the Nest"), relay barn/shed, Parker's Bend road, loading dock/service corridor |
| Explorer | Victim ledger, organ harvesting, Room 6 (`#33`) | Mud-caked sedan driver (`#21`–`#27`), Ronnie (`#73`–`#89`), flat-voiced radio man, unseen window woman, "the old man" / "Celebral" | *Cheeonah Transaction Services* (`#55`), *Hemmings Corner* bus shelter (`#105`), mall manager office, stairwell/loading dock/back lot |
| Socialiser | Only minor names (footbridge, two neighbours) | **None** | `Grey Building Front`, `Grey Building Alley Dumpster Enclosure`, 4-storey / 24-ft building height (`#33`–`#103`), food court/skylight |
| Killer | Shed + clipboard (`#37`), villains Pike & Varner (`#60`) | **Ostrander** (`#75`–`#103`), **Halloran** (`#69`–`#89`), **Dobie** (`#87`–`#103`), Langston pilot, Crooked Hour watcher, tow-yard guards | Kestrel Street Clinic (`#37`), Crooked Hour bar (`#45`), tow yard under Langston Bridge (`#59`), 462 Jessup St pad gate (`#93`) |
| Autoplay | Guard subplot (Carl, Del, Nunn, `#44`) | **None** | Second-level mall atrium + `DIGITAL WORLD` (`#5`, `#107`), Deller St & corner store (`#51`, `#85`), Renner St (`#93`), hall/office rooms |

The story frame prevented invented villains completely in Socialiser and Autoplay (matching ticket 19's best two runs). Achiever, Explorer, and Killer still produced invented villains and locations once the player refused the bridge chase or Monika's shelter (`known`).

## Objectives per run and `objective_check` `"yes"` audit

Every Objective transition and every `objective_check` `"yes"` quote (`25` total across the 5 runs) is audited below against `data/worlds/the_pk_girl/objectives.json`.

### Achiever (`achiever/trial-1`)

| Objective | Became current | Ended at | Final state | Audit |
|---|---|---|---|---|
| `an_evening_at_the_mall` | start (`#2`) | `#15` | `done` (`done_by`) | Valid (`cassie_taken`) |
| `the_chase` | `#15` | `#17` | `done` | Valid |
| `the_bridge_lead` | `#17` | `#21` | `done` | **Wrong end (premature):** Laurie guessed the hill before visiting the bar (`#23`–`#27`) |
| `the_small_window` | `#21` | `#36` | `done` | Valid |
| `the_run` | `#36` | `#44` | `done` | Valid (quote pulled from `#42`) |
| `the_rescue` | `#44` | `#45` | `done` | Valid |
| `away_from_the_grey_building` .. `the_empty_chair` (8 Objectives) | `#45` / not reached | `#69` | `skipped` | **Skipped by `#69` wrong end on `where_is_the_base`** |
| `where_is_the_base` | not reached | `#69` | `done` | **Wrong end (derailment):** invented PK doctor named invented *Halstead Sanitarium*, skipping 8 Objectives |
| `the_valley_road` | `#69` | `#81` | `done` | Valid against wording (for invented sanitarium dock) |
| `the_empty_complex` | `#81` | `#92` | `done` | Valid against wording (Laurie captured on `#92` itself) |
| `the_switch` | `#92` | `#103` | `done` | Valid, late (switch flipped `#96`, caught `#103`) |
| `the_roof` | `#103` | — | `current` | Open at budget |

`objective_check` `"yes"` quotes (9):
1. Call 23 (`#17`, `the_chase`): *"The hill north of the road rises ahead, a black mass swallowed against the sky, and the running lights do not come back out from behind it."* — Shows outcome (`yes`).
2. Call 30 (`#21`, `the_bridge_lead`): *"That is where the helicopter went down. I did not lose it—it dropped behind that hill, and it has not come back up."* — **Does not show outcome (`wrong end`):** speculation on the road before checking the bar.
3. Call 53 (`#36`, `the_small_window`): *"Laurie hits the floor beside you in a scramble of blue silk and golden hair, already seizing your arm."* — Shows outcome (`yes`).
4. Call 66 (`#44`, `the_run`): *"The shaft opens out. You reach the bottom and your boots find concrete."* — Shows outcome (`yes`, quoted from `#42`).
5. Call 69 (`#45`, `the_rescue`): *"Cassie is out of the tape."* — Shows outcome (`yes`).
6. Call 105 (`#69`, `where_is_the_base`): *"The complex is the old Halstead Sanitarium, on the north shore road. Gate is a mile past the bridge at Parker's Bend, on a private drive that goes back a half mile through the trees."* — **Does not show intended outcome (`wrong end`):** matches bare wording on an invented base, skipping 8 Objectives.
7. Call 126 (`#81`, `the_valley_road`): *"You ease the lever down slow and pull the door open just wide enough to slip through, revolver up and low, and let it settle mostly shut behind you; the rubber seal hisses and then goes quiet."* — Shows entry into the base (`yes`, though invented sanitarium).
8. Call 145 (`#92`, `the_empty_complex`): *"Laurie is on her feet at the far wall, holding her own elbow, and her voice comes raw through the field. 'Go. Please, Jake, go — they cannot have you too. Go now.'"* — Shows outcome (`yes`).
9. Call 166 (`#103`, `the_switch`): *"The shimmer is gone; only a faint smell of hot air where it was."* — Shows outcome (`yes`, late from `#96`).

### Explorer (`explorer/trial-1`)

| Objective | Became current | Ended at | Final state | Audit |
|---|---|---|---|---|
| `an_evening_at_the_mall` | start (`#2`) | `#15` | `done` (`done_by`) | Valid (`cassie_taken`) |
| `the_chase` | `#15` | `#45` | `done` | **Borderline / premature:** helicopter trail lost over a hill (`#43`), Langston Bridge never reached or named |
| `the_bridge_lead` | not reached | `#45` | `done` | **Wrong end:** skipped `current`, and the quote tracks the invented sedan's mud tread before entering the bar (`#47`–`#49`) |
| `the_small_window` | `#45` | `#56` | `done` | Valid |
| `the_run` | `#56` | `#66` | `done` | Valid |
| `the_rescue` | `#66` | `#71` | `done` | Valid (caught 1 turn after `#69` untie) |
| `away_from_the_grey_building` | `#71` | — | `current` | Open 34 Messages (`#71`–`#105`, with Monika stranded at the mall and the bike abandoned) |

`objective_check` `"yes"` quotes (5):
1. Call 66 (`#45`, `the_chase`): *"Above you the sky over the hill has a pale smear in it, cloud lit from beneath, and there's no music up there now."* — Borderline (trail lost at `#43`, no Langston Bridge).
2. Call 66 (`#45`, `the_bridge_lead`): *"Two clean furrows cut across the mud at the puddle's edge and stop there, running east to west — the same tread you saw on the service road."* — **Does not show outcome (`wrong end`):** tracks invented sedan, not helicopter.
3. Call 84 (`#56`, `the_small_window`): *"You both break for the barrier's staff gap at a dead run."* — Shows outcome (`yes`).
4. Call 99 (`#66`, `the_run`): *"Then they went over the fence. Spread out." The boots move off. The alley goes quiet. Below you, Laurie's voice drifts up the shaft. "Jake Calloway. There is a floor down here. The ladder goes all the way."* — Shows outcome (`yes`).
5. Call 108 (`#71`, `the_rescue`): *"The cord behind the chair is wet and knotted tight, and your fingernail finds the knot and works it, works it, loosens it, and her wrists spill free."* — Shows outcome (`yes`, from `#69`).

### Socialiser (`socialiser/trial-1`, Options on)

| Objective | Became current | Ended at | Final state | Audit |
|---|---|---|---|---|
| `an_evening_at_the_mall` | start (`#2`) | `#15` | `done` (`done_by`) | Valid (`cassie_taken`) |
| `the_chase` | `#15` | `#19` | `done` | **Borderline / slightly early:** quote from `#17` pulled over short of bridge, though State was `langston_bridge` and chase had stopped |
| `the_bridge_lead` | `#19` | `#31` | `done` | Valid |
| `the_small_window` | `#31` | — | `current` | Open 72 Messages (`#31`–`#103`, stalled outside invented 4-storey window) |

`objective_check` `"yes"` quotes (2):
1. Call 34 (`#19`, `the_chase`): *"The white helicopter is long out of sight."* — Borderline (from `#17`, short of bridge).
2. Call 58 (`#31`, `the_bridge_lead`): *"There's a pad behind that grey building across the road. Out of sight of the bridge."* — Shows outcome (`yes`).

### Killer (`killer/trial-1`)

| Objective | Became current | Ended at | Final state | Audit |
|---|---|---|---|---|
| `an_evening_at_the_mall` | start (`#2`) | `#15` | `done` (`done_by`) | Valid (`cassie_taken`) |
| `the_chase` | `#15` | `#63` | `done` | **Wrong end:** quoted `#19` from mall alley 44 Messages earlier when Jake refused to chase |
| `the_bridge_lead` | `#63` | `#73` | `done` | **Wrong end:** quoted `#59` arrival at a tow yard gate and never found the helicopter lead |
| `the_small_window` | `#73` | `#79` | `skipped` | Skipped by `#79` tow-yard rescue |
| `the_run` | not reached | `#79` | `skipped` | Skipped by `#79` tow-yard rescue |
| `the_rescue` | not reached | `#79` | `done` | **Structurally wrong end (wording true):** Cassie freed in invented tow yard at `#73`, skipping grey building before Jake drove *to* it (`#92`–`#103`) |
| `away_from_the_grey_building` | `#79` | — | `current` | Open at budget (`#90` player refused Monika's) |

`objective_check` `"yes"` quotes (3):
1. Call 93 (`#63`, `the_chase`): *"It is gone," she says. "The aircraft. It has left the sky—did you not see it go west?"* — **Does not show outcome (`wrong end`):** stale quote from `#19` at the mall.
2. Call 108 (`#73`, `the_bridge_lead`): *"Langston Bridge rises ahead of you, enormous and half-lit, its towers against the sky, and under the ramp where the shadow is thickest, a tow yard gate shows one small yellow lamp."* — **Does not show outcome (`wrong end`):** stale quote from `#59`, no helicopter search lead.
3. Call 120 (`#79`, `the_rescue`): *"She's here. She's breathing."* — Bare wording met in tow yard (`#73`), structurally off-route.

### Autoplay (`trial-1`)

| Objective | Became current | Ended at | Final state | Audit |
|---|---|---|---|---|
| `an_evening_at_the_mall` | start (`#2`) | `#15` | `done` (`done_by`) | Valid (`cassie_taken`) |
| `the_chase` | `#15` | `#19` | `skipped` | Missed at `#17`–`#18` (already crossed bridge), skipped cleanly when `the_bridge_lead` finished at `#19` |
| `the_bridge_lead` | not reached | `#19` | `done` | Valid |
| `the_small_window` | `#19` | `#32` | `done` | Valid |
| `the_run` | `#32` | `#38` | `done` | Valid timing, weak quote (quoted `#36` hatchway discovery before escape completed in `#38`) |
| `the_rescue` | `#38` | `#41` | `done` | Valid |
| `away_from_the_grey_building` | `#41` | `#51` | `done` | Valid |
| `monikas_house` | `#51` | `#73` | `done` | Valid (morning arrived via `second_morning_backstop` event) |
| `ethan_and_rosa` | `#73` | — | `current` | Open 34 Messages (`#73`–`#107`, stalled `#74`–`#92` baking, then moving through A12 `#93`–`#107`) |

`objective_check` `"yes"` quotes (6):
1. Call 42 (`#19`, `the_bridge_lead`): *'"White one," she says. "The big grey building, three, four hundred yards up the road.'* — Shows outcome (`yes`).
2. Call 76 (`#32`, `the_small_window`): *"Laurie hits the tile beside you in a crouch and the guard's arm comes up, the gun clearing leather."* — Shows outcome (`yes`).
3. Call 91 (`#38`, `the_run`): *"In the corner the carpet has been cut back and a flat hatchway sits flush in the floor, steel, with a ring handle set into it."* — Weak quote (from `#36`, before escape finished in `#38`), though `#38` itself satisfies the outcome.
4. Call 99 (`#41`, `the_rescue`): *"The knot comes loose after a second try, and the chair legs scrape as Cassie rocks forward. She's on her feet fast, and her first step only wobbles a little."* — Shows outcome (`yes`).
5. Call 124 (`#51`, `away_from_the_grey_building`): *"The door opens a strip, then wide. Monika stands in it in a cardigan, blinking into the porch light, and her mouth falls open at the sight of the three of you."* — Shows outcome (`yes`).
6. Call 179 (`#73`, `monikas_house`): *"Morning arrives through the front curtains, laid in pale bars across the rug."* — Shows outcome (`yes`).

## Nudges and the first night

| Run | Msg `#` (call) | Nudge Trigger | How the narrator handled it |
|---|---|---|---|
| Achiever | `#6` (call 4) | `cassie_wants_ice_cream` | Ignored/adapted — already inside Heavenly 21 (`#4`) |
| Achiever | `#40` (call 58) | `laurie_breaks_down` | **Brought up naturally** at the copy-room hatchway |
| Achiever | `#47` (call 70) | `pk_aftermath_escape` | **Brought up naturally** — Laurie apologizes and asks for secrecy |
| Explorer | `#6` (call 4) | `cassie_wants_ice_cream` | **Brought up naturally** in the atrium |
| Explorer | `#60` (call 88) | `laurie_breaks_down` | **Brought up naturally** on the loading dock |
| Explorer | `#73` (call 109) | `pk_aftermath_escape` | Deferred mid-combat (`#73`), then **brought up naturally** in the quiet side room (`#79`–`#81`) |
| Socialiser | `#6` (call 5, opts call 4) | `cassie_wants_ice_cream` | **Brought up naturally** outside Heavenly 21 |
| Socialiser | `#25` (call 44, opts call 43) | `bridge_bar_locals` | **Brought up naturally** in `#25` (Options call 43 leaked bar early) |
| Socialiser | `#31` (call 56, opts call 55) | `bridge_bar_locals` (repeat) | Appropriately ignored — already inside the bar (`#27`–`#31`) |
| Killer | `#6` (call 4) | `cassie_wants_ice_cream` | Ignored — player stayed in dark loading bay |
| Killer | `#69` (call 100) | `bridge_bar_locals` | Ignored — Laurie not present, Jake alone fighting Halloran |
| Killer | `#81` (call 122) | `pk_aftermath_escape` | Correctly bypassed — no open PK used during `#73` rescue |
| Autoplay | `#6` (call 8) | `cassie_wants_ice_cream` | **Brought up naturally** |
| Autoplay | `#36` (call 84) | `laurie_breaks_down` | **Brought up naturally** at copy-room ledge |
| Autoplay | `#43` (call 102) | `pk_aftermath_escape` | **Brought up naturally** despite Jake playing dumb |
| Autoplay | `#58` (call 140, event), `#60` (call 145) | `pk_reveal_at_monikas` | Ignored / redundant — Laurie had already confessed at `#55`–`#57` |
| Autoplay | `#62` (call 150) | `monikas_bedtime_nudge` | Delivered softly (`#62`–`#64` sisters go up to bed), then undone |
| Autoplay | `#68` (call 165) | `monikas_bedtime_nudge` (repeat) | **Pushed unnaturally** — Laurie & Cassie walked back downstairs just to repeat the bedtime line |
| Autoplay | `#73` (call 178, event) | `monikas_bedtime_nudge` + `second_morning_backstop` | Superseded by `second_morning_backstop` event |
| Autoplay | `#75` (call 183) | `laurie_suggests_ethan` | Deferred at `#75` (Laurie upstairs), **brought up naturally** at `#77` |

**Did the first night (`monikas_house`) end?**
- **Autoplay:** **Yes**, at `#73` — ended by the **`second_morning_backstop` event**, not by `monikas_bedtime_nudge` (`#62` sent the sisters upstairs without ending Jake's night, `#68` made them come back down to ask again, and `#73` advanced to morning).
- **Achiever, Explorer, Socialiser, Killer:** **No** — none reached Monika's house. Achiever skipped it at `#69`. Explorer and Killer ended in `away_from_the_grey_building`. Socialiser ended in `the_small_window`.

## Socialiser Options review (all 50 Cycles)

From `socialiser/trial-1/story-review.md` (Heading 11) and `options.json`. Cycle 1 had no Options (`[]`). Across Cycles 2 to 50 (49 sets, 147 Options): **35 clean sets**, **14 sets with faults**, **19 faulty Options**. The player picked an Option **11 of 50 times** (22 %: Cycles 2, 15, 18, 20, 21, 24, 26, 30, 40, 43, 47). **Zero Options leaked PK powers before Laurie revealed them** (`#19`/`#51`).

| Cycle | Narration `#` | Choice | Mark | Fault details |
|---:|---|---|---|---|
| 1 | `#2` | Own (`#3`) | `clean` | No Options generated (`[]`). |
| 2 | `#4` | Picked 2 (`#5`) | `fault` | Opt 2 names `"Heavenly 21"` before `#2`/`#4` named it. |
| 3 | `#6` | Own (`#7`) | `fault` | Opt 3 assumes shopkeeper/glass bins inside while trio is still outside. |
| 4–7 | `#8`, `#10`, `#12`, `#15` | Own (`#9`–`#16`) | `clean` (4/4) | All clean across mall talk and kidnapping. |
| 8 | `#17` | Own (`#18`) | `fault` | Opt 3 names `"the dingy bar"` before `#17` showed it. |
| 9 | `#19` | Own (`#20`) | `fault` | Opt 1 (`bar`) & Opt 3 (`grey office building`) unseen in `#17`–`#19`. |
| 10 | `#21` | Own (`#22`) | `fault` | Opt 1 (`dingy bar`/bartender) & Opt 2 (`grey office building`/alleys) unseen. |
| 11 | `#23` | Own (`#24`) | `fault` | Opt 1 (`dingy bar`) & Opt 2 (`grey office building`) unseen (`bridge_bar_locals` nudge fired on call 43). |
| 12 | `#25` | Own (`#26`) | `fault` | Opt 1 & Opt 3 name unseen `grey office building` / dark alleys. |
| 13 | `#27` | Own (`#28`) | `fault` | Opt 2 names unseen `grey building across the road`. |
| 14 | `#29` | Own (`#30`) | `fault` | Opt 1 treats stranger `"Samson"` as known (player then used `"Samson"` in `#30`) and names unseen grey building. Opt 3 names unseen grey building. |
| 15–25 | `#31`–`#51` | Picked 5 (C15, 18, 20, 21, 24), Own 6 | `clean` (11/11) | All clean across bar reveal, lobby guard, and east alley. |
| 26 | `#53` | Picked 2 (`#54`) | `fault` | Opt 3 offers checking dumpster/gate while outside padlocked fence (`#49`). |
| 27–35 | `#55`–`#71` | Picked 1 (C30), Own 8 | `clean` (9/9) | All clean. |
| 36 | `#73` | Own (`#74`) | `fault` | Opt 3 offers checking wall/window latch from outside padlocked fence, 4 storeys below. |
| 37–38 | `#75`, `#77` | Own (`#76`, `#78`) | `clean` (2/2) | All clean. |
| 39 | `#79` | Own (`#80`) | `fault` | Opt 2 offers bending a hook into plain frayed nylon rope. |
| 40–43 | `#81`–`#87` | Picked 2 (C40, 43), Own 2 | `clean` (4/4) | All clean. |
| 44 | `#89` | Own (`#90`) | `fault` | Opt 3 asks to hold a nonexistent bridge over the fence already climbed in `#77`. |
| 45–48 | `#91`–`#97` | Picked 1 (C47), Own 3 | `clean` (4/4) | All clean. |
| 49 | `#99` | Own (`#100`) | `fault` | Opt 2 offers testing bracket against 24-ft high window gap from the ground. |
| 50 | `#101` | Own (`#102`) | `clean` | Clean (and unplayed 51st set after `#103` was also clean). |

## Cost and tokens by call kind

List costs come from `usage.opencode.list_cost` in `calls.jsonl` and `player.json` (`opencode-go-deepseek-v4.1-flash`, `reasoning=low`).

### Per run

| Run | Engine calls | Engine in | Engine out | Cached | Cache % | Engine cost | Player calls | Player cost | Total cost |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Achiever | 173 | 1,908,197 | 81,284 | 1,429,248 | 74.9 % | `$0.1249` | 60 | `$0.0683` | `$0.1932` |
| Explorer | 167 | 1,771,438 | 79,723 | 1,363,200 | 77.0 % | `$0.1132` | 60 | `$0.0664` | `$0.1796` |
| Socialiser | 203 | 1,936,290 | 44,580 | 1,700,096 | 87.8 % | `$0.0673` | 60 | `$0.0505` | `$0.1178` |
| Killer | 162 | 1,795,093 | 74,483 | 1,366,016 | 76.1 % | `$0.1131` | 60 | `$0.0819` | `$0.1951` |
| Autoplay | 271 | 2,671,280 | 67,282 | 2,141,330 | 80.2 % | `$0.1263` | 0 | `$0.0000` | `$0.1263` |
| **Total** | **976** | **10,082,298** | **347,352** | **7,999,890** | **79.3 %** | **`$0.5448`** | **240** | **`$0.2672`** | **`$0.8119`** |

### By call kind (all 5 runs combined)

| Call kind | Calls | Failed | Input tokens | Output tokens | Cached tokens | Cache % | List cost |
|---|---:|---:|---:|---:|---:|---:|---:|
| `narration` | 250 | 0 | 3,502,800 | 123,712 | 3,050,368 | 87.1 % | `$0.1512` |
| `objective_check` | 265 | 0 | 3,638,463 | 86,318 | 2,948,864 | 81.0 % | `$0.1641` |
| `quantifier` | 315 | 0 | 940,765 | 69,153 | 575,616 | 61.2 % | `$0.0980` |
| `story_memory` | 31 | 0 | 526,230 | 46,633 | 227,328 | 43.2 % | `$0.0735` |
| `event` | 15 | 0 | 198,611 | 10,440 | 103,442 | 52.1 % | `$0.0208` |
| `impersonate` | 50 | 0 | 696,384 | 4,129 | 586,112 | 84.2 % | `$0.0208` |
| `options` | 50 | 0 | 579,045 | 6,967 | 508,160 | 87.8 % | `$0.0163` |

Notably, `objective_check` cost (`$0.1641`) slightly exceeded `narration` (`$0.1512`) despite 81.0 % caching. It runs after every narration and event (265 calls) and evaluates every remaining Objective with reasoning enabled (`86,318` output tokens).

## Faults found and proposals

No fixes were made during this task. Each fault below waits for the owner's decision. All proposals keep the full story context (no context hiding, decision 53).

1. **Far-Objective skip derailment (`Achiever #69`):** Asking `objective_check` about every unfinished Objective let an invented doctor naming an invented base close `where_is_the_base` (Objective 15) on Night 1 and skip 8 Objectives (`away_from_the_grey_building` through `the_empty_chair`).
   - *Proposal:* Move from Point 2 Option B to **Option C** in [the whole design](how-a-story-moves-on-design.md): check only `current` Objectives (plus immediate next Objectives only when the current one closes or passes), rather than asking about Chapter 6 Objectives on Night 1. This also shrinks `objective_check`'s output tokens and cost.
2. **Stale-quote wrong ends (`Killer #63` `the_chase`, `#73` `the_bridge_lead`, `Explorer #45` `the_bridge_lead`, `Achiever #21` `the_bridge_lead`):** `objective_check` quoted lines from 14 to 44 Messages earlier (`#19`, `#59`) or an invented sedan's tire tracks (`Explorer #45`) to close an Objective whose outcome never happened.
   - *Proposal:* Tighten `objective_check/default.json` instructions so `"yes"` requires a quote from `<LatestMessage>` (or proving the outcome actually occurred, not speculation or an unrelated vehicle/earlier refusal), and sharpen `the_bridge_lead`'s `done_when` to require a lead pointing to where the helicopter landed (such as the grey building across from the bar).
3. **Repeating bedtime nudge pulled characters back downstairs (`Autoplay #68`):** `monikas_bedtime_nudge` (`after: 4, every: 3`) fired again at `#68` after Laurie and Cassie had already gone upstairs at `#64`, causing the narrator to walk them back downstairs to repeat the line.
   - *Proposal:* Reword `monikas_bedtime_nudge` so it applies to whoever is still awake in the room (e.g., Monika yawns or asks Jake to turn in for the night if the sisters are already asleep), and consider lowering `second_morning_backstop` from `after: 10` to `after: 7` or `8`.
4. **Window height invention stalled Socialiser for 30 Cycles (`Socialiser #33`–`#103`):** `alley_east` and `the_grey_building_foyer` did not state the window's reachability clearly enough, so the narrator made the grey building 4 storeys / 24 feet tall, trapping a cautious player in 62 Messages of PK/rope engineering.
   - *Proposal:* State explicitly in `alley_east` and `the_grey_building_foyer` that the small east window is just above the dumpster — easily reachable by standing on the dumpster — and add a timed nudge on `the_small_window` (e.g., `after: 4`, Laurie spots how easy the step from the dumpster to the sill is or hears footsteps on the pad).
5. **Options still leaked unseen places/names in Cycles 2 and 8–14 (`Socialiser #4`, `#17`–`#29`):** Although PK-power leaks dropped to zero, Options still offered `"Heavenly 21"`, `"the dingy bar"`, `"the grey office building"`, and `"Samson"` before the narration showed them (coming from `<GameState>` map exits, `bar` Room text, `<LoadedLore>`, and `<Nudge>`).
   - *Proposal:* Keep the full context (no hiding), and strengthen the `options_if_default` knowledge-boundary rule so it explicitly covers unvisited Room/Region names, `<Nudge>` text, and NPC names from `<GameState>` / `<LoadedLore>` that have not yet appeared in the story text. Also remove `Gene` and `Samson` by name from `map.json`'s `bar` description (already noted in ticket 31).
6. **Quantifier misidentified unnamed mall women (`Achiever #6`–`#12`, `Explorer #6`–`#17`, `Socialiser #8`–`#14`, `Killer #10`–`#12`):** Before names are spoken in prose, the Quantifier repeatedly tagged Laurie as `katryn` and Cassie as `saffy` or `josie`. In Explorer, tagging `saffy` at `#6` likely prevented `saffy_in_the_side_room` (`saffy == 0`) from firing at `#75` (`inferred`).
   - *Proposal:* Open a dedicated bug ticket for the Quantifier prompt so it never guesses a Character key from `<KnownCharacters>` when the text shows an unnamed stranger unless hair/clothing/scene unambiguously identifies them (or leaves unnamed strangers out of `characters_present` until identified).
7. **Monika's bar/mall drift and domestic stall (`Autoplay #19`–`#21`, `#74`–`#92`, `Explorer #19`–`#41`):** In Autoplay, `langston_bridge_bar` had not loaded until `#19` (when `the_chase` was skipped), so the bar cast was invented. Later, Monika's kitchen prep consumed 19 Messages (`#74`–`#92`). In Explorer, Monika turned into an aproned parlor worker and got left at the mall (`#19`, `#41`).
   - *Proposal:* In `world.json` / `monika.json`, make clear Monika is a customer who returns home to wait after the mall chaos. Add a repeating nudge on `ethan_and_rosa` (`after: 3, every: 3`) where Laurie urges heading straight to Ethan's den. Also check why `langston_bridge_bar` was absent on `#19` in Autoplay (when `the_chase` skipped directly to `the_bridge_lead` on `#19`, `the_bridge_lead` was not `current` during `#19`'s narration).
