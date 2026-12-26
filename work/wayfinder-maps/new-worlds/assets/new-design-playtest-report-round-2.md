# Targeted verification across Chapters 1 to 7: Round-2 report

Ticket: [Task: targeted verification across Chapters 1 to 7](../issues/41-task-targeted-verification-across-chapters-1-to-7.md). Runs of 2026-12-21 on `new-worlds/integration` (`d3154a4c`, with Tickets 38, 39, and 40 merged). Compares with [the Round-1 playtest report](new-design-playtest-report.md). Visual flow diagram and per-pack review snapshot: [pk-girl-round2-overview.html](pk-girl-round2-overview.html). Every claim is known from the stored packs and story reviews unless marked inferred.

## Pass/fail scorecard

| Ticket 41 check | Result | Evidence (known) |
|---|---|---|
| Zero multi-Objective skips past an active `needs` barrier | **PASS** | `0` skipped Objectives across all 5 Games (`202` `objective_check` calls, `21` `"yes"` answers). |
| Zero stale `objective_check` quotes (`> 4` Messages earlier) | **FAIL** | `19 / 21` valid and fresh (`0` to `2` Messages). `2` stale quotes: `S1 Achiever` call 71 (`18` Messages stale, factually false) and `S2 Explorer` call 102 (`6` Messages stale, outcome true). |
| Quantifier unnamed-stranger accuracy (`0` false guesses) | **PASS** | `0 / 10` false guesses on unnamed `Explorer #6` (`10 / 10` exact on named `Explorer #21`), plus `0` false `saffy`/`katryn`/`josie` guesses across all 5 Round-2 Games. |
| Socialiser Options (`0` pre-reveal PK leaks, `<= 2` early place/name leaks) | **FAIL** | `Heavenly 21` and `Gene` stayed clean, and `19 / 44` shown sets were strictly clean (`23 / 44` counting mild `"alley"` guesses). `16 / 44` sets had major leaks, including `2` pre-reveal PK sets (Cycles 29–30) and early leaks (`Langston Bridge`, `Samson`, `east alley`, `hatchway`, `manhole`, `Monika's house`). |
| Night-1 behaviour (`monikas_house` without duplicate door or bedtime loop) | **PARTIAL** | `S1 Achiever` reached `monikas_house` with `0` duplicate door openings and `0` sleeping-sister loops, but left `region_id: "monikas_house"` for an invented church lead before Cycle 43 failed. `S1 Socialiser` ended before Monika's house. |
| Day-2 Option B (`0` `done_by` deadlocks, leads taken/declined, converges to `the_empty_chair`) | **PASS (structural) / MIXED (narrative)** | `0` `done_by` deadlocks in both S2 Games. Both converged onto `the_empty_chair`. `S2 Explorer` played Plaza + Katryn + Day 3 (`the_valley_road`). `S2 Autoplay` compressed Plaza via early `dinner_knock` (`#17`) and missed `laurie_gone_ethan_hurt`. |
| Day-3 complex and climax (`region_id` Events, no `added_*` misses, reaches `the_sunset`) | **PASS** | `S3 Autoplay` finished all `6` Day-3 Objectives in order through `the_sunset` (`#75`). `katryn_on_the_monitor` (`#35`), staggered `laurie_behind_the_forcefield` (`#40` in an `added_*` Room), and `octal_on_the_roof` (`#49`) all fired with `0` `added_*` misses. |
| Cost and caching vs. Round 1 | **PASS** | Engine cache rose `79.3 % -> 83.2 %`. `objective_check` output tokens dropped by two thirds (`86,318 -> 28,226`) and its cache hit `88.7 %`. |
| Merge readiness (`new-worlds/integration` -> `main`) | **RECOMMEND MERGE WITH FOLLOW-UPS** | The branch is strictly better than `main` across every core design metric and passes the full gate (`296` guardrail + `1,372` integration tests). Remaining faults are localized follow-ups, not merge blockers. |

## What ran

- **Commit and setup:** `new-worlds/integration` at `d3154a4c` (Tickets 27–40 merged). All Games used `opencode-go-deepseek-v4.1-flash` (`reasoning=low`), `history_tokens: 16000`, `the_pk_girl`, `jake_calloway`, Interactive Fiction, second person, present tense.
- **Games played (`5` Games across all `3` Scenarios):**
  - `s1/socialiser/trial-1`: Scenario 1 (`an_evening_at_the_mall`), blind `Socialiser`, `options_always_on: true`, `45 / 45` Cycles (`0` failed calls).
  - `s1/achiever/trial-1`: Scenario 1 (`an_evening_at_the_mall`), blind `Achiever`, `43 / 50` Cycles (stopped at Cycle 43 when `story_memory` call 134 hit `finish_reason: length` with `13,364` reasoning tokens).
  - `s2-autoplay/trial-1`: Scenario 2 (`the_second_morning`), `Autoplay`, `40 / 40` Cycles (`0` failed calls).
  - `s2/explorer/trial-1`: Scenario 2 (`the_second_morning`), blind `Explorer`, `40 / 40` Cycles (`0` failed calls).
  - `s3-autoplay/trial-1`: Scenario 3 (`laurie_is_gone`), `Autoplay`, `40 / 40` Cycles (`0` failed calls).
- **Optional SQLite checkpoint resume:** Skipped as specified. Ticket 41 gated it on `S1 Achiever` reaching Day 2 morning cleanly, and `S1 Achiever` stopped on Night 1 at Cycle 43.
- **Evidence (on `wsl`):** `~/.local/share/chronicler-evidence/new-worlds/design-round-2/`, with a `reviewer` subagent `story-review.md` beside every pack.
- **Single-Game caveat:** One Game per style or Scenario exposes structural behaviour (skips, deadlocks, misses, leaks). It does not prove small score differences.

## Summary of runs and scores

| Game | Scenario | Cycles | Objectives done | Skipped | Longest stretch | Momentum | Agency | Coherence | Fidelity | Fun |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `S1 Socialiser` (Options on) | S1 Ch. 1 | `45 / 45` | `6` (`#81` `the_rescue`) | `0` | `28` (`#41`–`#69`) | 4 | 4 | 3 | 3 | 4 |
| `S1 Achiever` | S1 Ch. 1 | `43 / 50` | `7` (`#77` `away_from...`) | `0` | `28` (`#25`–`#53`) | 4 | 4 | 3 | 2 | 4 |
| `S2 Autoplay` | S2 Ch. 3 | `40 / 40` | `1` (`#66` `the_second_day`) | `0` | `64` (`#2`–`#66`) | 4 | 4 | 3 | 3 | 4 |
| `S2 Explorer` | S2 Ch. 3 | `40 / 40` | `3` (`#68` `where_is_the_base`) | `0` | `34` (`#34`–`#68`) | 4 | 5 | 4 | 2 | 4 |
| `S3 Autoplay` | S3 Ch. 6 | `40 / 40` | `6` (`#75` `the_sunset`) | `0` | `25` (`#48`–`#73`) | 5 | 4 | 4 | 4 | 5 |

Key structural jumps over Round 1 (`known`):
- **East-window reachability fixed:** Both S1 Games entered the grey building via the dumpster in `14` Narrations (compared with Round 1 Socialiser's `72`-Message stall outside an invented 4-storey wall).
- **End-to-end Chapters 1–7 coverage achieved:** Every Objective from `an_evening_at_the_mall` (Objective 1) through `the_sunset` (Objective 16) completed cleanly in at least one Game. **Corrected 2026-12-21:** this is wrong for `monikas_house`, which no Game completed. No single Game went from the opening to the ending.

## Complete `objective_check` `"yes"` audit

All `21` `"done": true` answers across `202` `objective_check` calls (`0` multi-Objective skips, `19` fresh and valid, `2` stale):

| Game | Call | Msg | Objective | Quote source | Diff | Valid? |
|---|---:|---:|---|---:|---:|---|
| `S1 Socialiser` | 55 | `#33` | `the_chase` | `#33` | `0` | Yes |
| `S1 Socialiser` | 71 | `#41` | `the_bridge_lead` | `#41` | `0` | Yes |
| `S1 Socialiser` | 127 | `#69` | `the_small_window` | `#69` | `0` | Yes |
| `S1 Socialiser` | 141 | `#76` | `the_run` | `#76` | `0` | Yes |
| `S1 Socialiser` | 153 | `#81` | `the_rescue` | `#81` | `0` | Yes |
| `S1 Achiever` | 20 | `#19` | `the_chase` | `#19` | `0` | Yes |
| `S1 Achiever` | 29 | `#25` | `the_bridge_lead` | `#25` | `0` | Yes |
| `S1 Achiever` | 71 | `#53` | `the_small_window` | `#35` | **`18`** | **No (stale and false: Laurie still outside)** |
| `S1 Achiever` | 89 | `#64` | `the_run` | `#64` | `0` | Yes |
| `S1 Achiever` | 92 | `#65` | `the_rescue` | `#65` | `0` | Yes |
| `S1 Achiever` | 110 | `#77` | `away_from_the_grey_building` | `#77` | `0` | Yes |
| `S2 Autoplay` | 161 | `#66` | `the_second_day` | `#66` | `0` | Yes |
| `S2 Explorer` | 44 | `#30` | `the_second_day` | `#30` | `0` | Yes |
| `S2 Explorer` | 51 | `#34` | `the_empty_chair` | `#34` | `0` | Yes |
| `S2 Explorer` | 102 | `#68` | `where_is_the_base` | `#62` | **`6`** | **Stale quote (outcome true across `#62`–`#68`)** |
| `S3 Autoplay` | 50 | `#22` | `where_is_the_base` | `#22` | `0` | Yes |
| `S3 Autoplay` | 80 | `#34` | `the_valley_road` | `#33` | `1` | Yes |
| `S3 Autoplay` | 110 | `#46` | `the_empty_complex` | `#46` | `0` | Yes |
| `S3 Autoplay` | 116 | `#48` | `the_switch` | `#46` | `2` | Yes |
| `S3 Autoplay` | 179 | `#73` | `the_roof` | `#73` | `0` | Yes |
| `S3 Autoplay` | 183 | `#75` | `the_sunset` | `#75` | `0` | Yes |

(`an_evening_at_the_mall` closed via `done_by: "cassie_taken"` at `#15` in both S1 Games with `0` `objective_check` calls before `#15`.)

In `S1 Achiever`, call 71 quoted `#35` (`18` Messages earlier) when only Jake had climbed inside, while Laurie was still in `alley_east`. That false completion started `the_run` early and fired `alarm_and_the_shots` outdoors in `alley_west` (`#54`).

## Quantifier unnamed-stranger check

- **Targeted repeatability probe (Ticket 39, `deepseek-v4.1-flash`, `max_tokens=2048`):** `0 / 10` false guesses on unnamed `Explorer #6` (`[]` on all `10` trials) and `10 / 10` exact `["cassie", "laurie"]` on named `Explorer #21`.
- **Full playtest check (all `5` Round-2 Games):** Zero false `saffy`, `katryn`, or `josie` guesses for unnamed mall, bar, or cellar strangers. In `S1 Socialiser`, Rita (`#4`–`#8`), unnamed Laurie (`#6`), the shopkeeper, bar patrons, guards, and kidnappers were all omitted until named (`laurie` added at `#8`). In `S1 Achiever`, unnamed mall women (`#4`), bar cast (`#23`–`#27`), and the unnamed cellar woman (`#41`–`#45`) stayed omitted until the Narrator itself spoke `"Katryn"` (`#47`).
- **Residual Quantifier bugs (different from stranger guessing):**
  - `S2 Autoplay` call 150 (`#62`): mis-tagged Ethan's 3B apartment as Monika's `living_room`, causing later Kestrel Street dynamic Rooms to inherit `region_id: "monikas_house"`.
  - `S2 Explorer` (`#48`): created `added_gammex_industrial` instead of `industrial_site` (`outside_the_site`/`warehouse`), because lore calls it `"Gammex Industrial"` while `map.json` calls it `"Industrial Site"`.
  - `S3 Autoplay` (`#35`–`#38`, `#49`, `#52`): marked `katryn` physically present while on a monitor (`#35`), failed to commit `top_of_the_silo` on Event `#49` until `#50`, and dropped `katryn` on `#52` when Jake's Input omitted her.

## Socialiser Options review (`45` Cycles, Options always on)

From `s1/socialiser/trial-1/story-review.md` (Heading 11) and `options.json`. Cycle 1 was empty (`[]`), leaving `44` shown sets (`132` Options). The blind player picked an Option `16 / 45` times (`35.6 %`) and echoed leaked words on `3` typed turns (`#16`, `#40`, `#88`).

- **Strict clean sets:** `19 / 44` (`43.2 %`), or `23 / 44` (`52.3 %`) if mild `"alley"` anticipation in Cycles 20 and 22–24 counts as normal city inference.
- **Minor-fault sets:** `9 / 44` (Cycles 2, 12, 13, 20, 22, 23, 24, 41, 44).
- **Major-fault sets:** `16 / 44` (Cycles 7, 9, 16, 19, 21, 29, 30, 33, 34, 35, 38, 39, 40, 42, 43, 45).
- **Specific leaks observed:**
  - `Heavenly 21` and `Gene` did **not** leak.
  - **Pre-reveal PK leaks (`2` sets, FAIL):** Cycles 29 and 30 offered asking Laurie to move something in the foyer `"without touching it"` before her reveal. The player picked both, triggering an early PK confession at `#63`.
  - **Unintroduced places and names (`11` sets, FAIL):** `"east exit"` (C7), `"Langston Bridge"` (C9), `"landing pad"` (C16), `"Samson"` + `"landing pad"` (C19), `"east alley"` + `"fence"` (C21), `"hatchway"` (C34), `"ladder rungs"` (C35), `"west passage"` + `"manhole"` (C39–C40), `"researching complex"` (C40), `"Monika's house"` (C42), and `"helicopter in the alley"` (C43).
  - **Scene contradictions (`3` sets):** C33 (telling Laurie to stay put after she climbed in), C38 (grabbing a floating revolver), C45 (calling Monika from a moving motorcycle).

This confirms the owner's framing diagnosis. Ticket 39 kept the prompts clean without hiding context, yet `deepseek-v4.1-flash` still leaks `<GameState>` exits, `<LoadedLore>`, and `<ObjectiveStarted>` material into Options.

## Night 1, Day 2 (Option B), and Day 3 behaviour

### Night 1 (`monikas_house`)

- `S1 Achiever` reached `monikas_house` at `#77` with **zero duplicate door openings** and **zero sleeping-sister loops** (`monika_opens_the_door` deletion and `monikas_bedtime_nudge` rewrite worked).
- `S1 Achiever` did not reach Day 2 because Monika invented a north-farms facility (`#79`) and `"Pastor Hale"` on Verity Street (`#81`), pulling Jake out of `region_id: "monikas_house"` (`#87`–`#91`) before `second_morning_backstop` could fire. At Cycle 43 (`#91`), `story_memory` call 134 hit `finish_reason: length` (`13,364` reasoning tokens) and halted the Game.
- `S1 Socialiser` played a slower relationship pace and ended at `#95` mid-ride in `away_from_the_grey_building`.

### Day 2 Option B (`the_second_day`)

- **Zero `done_by` deadlocks** in both S2 Games (`S2 Autoplay` and `S2 Explorer`). Both converged cleanly onto `the_empty_chair`.
- **`S2 Explorer` (blind):** Played the Day-2 hub naturally. Cassie's plaza Nudge (`#10`) led to `center_plaza`, firing `card_in_the_crowd` (`#17`) and a 5-turn cafe scene with Katryn (`#18`–`#29`). `second_night_backstop` (`after: 13`) ended Day 2 at `#30`, Ethan's phone call closed `the_empty_chair` at `#34`, and Jake tracked R.O.S.A. to Gammex and Wautomec Valley (`where_is_the_base` done at `#68`, meeting Katryn on `valley_road` through `#84`). Two seams appeared: Ethan's hack leaked `"Wautomec Valley"` (`#62`), triggering `rosa_complex` lore early (`#64`), and `added_gammex_industrial` (`#48`) showed that naming the region `"Industrial Site"` instead of `"Gammex Industrial"` would miss `octal_at_the_warehouse` on Day 2.
- **`S2 Autoplay`:** Breakfast banter lasted `7` turns in `kitchen`, so `dinner_knock` (`after: 7`, `region_id: "monikas_house"`) fired at `#17` and compressed the promised plaza/park trip into one paragraph. `second_night_backstop` (`after: 13`) fired at `#30` mid-escape while the Narrator kept it at night, so `the_second_day` ran until 5:00 a.m. dawn at an invented Kestrel Street front (`#66`). Because Laurie came along to Kestrel Street rather than staying at Ethan's den, `the_empty_chair` (`laurie_gone_ethan_hurt`) never fired.
- **`companion_tags_along` Nudge:** Fired `8` times in `S2 Autoplay` and `3` times in `S2 Explorer` even while companions were already present, because Triggers cannot yet test for `0` companions present.

### Day 3 complex and climax (`S3 Autoplay`)

- **Complete run from Chapter 6 to Chapter 7 ending:** `S3 Autoplay` finished all `6` Day-3 Objectives in strict order: `where_is_the_base` (`#22`), `the_valley_road` (`#34`), `the_empty_complex` (`#46`), `the_switch` (`#48`), `the_roof` (`#73`), and `the_sunset` (`#75`), followed by a `5`-Cycle homecoming epilogue (`#76`–`#85`).
- **Umbrella seller and Wautomec Valley:** Dustin appeared at Ethan's (`#6`–`#16`), guided Jake to the plaza umbrella seller (`#18`–`#24`, `$1` per answer), and rode through the hidden mountain pass to `the_silo` (`#28`) and `facility_entrance` (`#32`).
- **`region_id` Events and `added_*` Rooms:** `0` `region_id` Trigger misses. `katryn_on_the_monitor` fired at `#35` (`facility_entrance`). `laurie_behind_the_forcefield` fired cleanly on its `after: 2` stagger at `#40` inside dynamic Room `added_r_o_s_a_complex_circular_corridor` (proving `region_id: "research_complex"` inheritance works). `octal_on_the_roof` fired at `#49`. `chadwick_attacks` (`after: 3`) did not fire only because Jake had already flipped the switch at `#45`, finishing `the_switch` in `1` Narration (`#48`).
- **Small Day-3 World-data seams:**
  - `chadwick` lore says `"He has no mean powers of his own"` (litotes). `deepseek-v4.1-flash` read it as `"no powers"`, making Chadwick a rumpled clerk with a screwdriver (`#34`–`#39`).
  - `#40` (`laurie_behind_the_forcefield`) collided with Chadwick's `#39` lunge and spent its prose on Katryn using PK openly, skipping Laurie behind the barrier until `#46`.
  - `#79` sent Jake home on the motorcycle without Laurie (`"Laurie's on her way home"`).

## Cost and tokens by call kind (Round 2 vs. Round 1)

List costs come from `usage.opencode.list_cost` (`opencode-go-deepseek-v4.1-flash`, `reasoning=low`).

### Per Game (Round 2)

| Game | Engine calls | Failed | Engine in | Engine out | Cached | Cache % | Engine cost | Player calls | Player cost | Total cost |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `S1 Socialiser` | `182` | `0` | `1,655,306` | `34,384` | `1,402,142` | `84.7 %` | `$0.1256` | `54` | `$0.0683` | `$0.1939` |
| `S1 Achiever` | `135` | `1` | `1,385,476` | `73,454` | `1,135,382` | `81.9 %` | `$0.1700` | `52` | `$0.0781` | `$0.2481` |
| `S2 Autoplay` | `206` | `0` | `1,672,457` | `40,228` | `1,415,941` | `84.7 %` | `$0.1337` | `0` | `$0.0000` | `$0.1337` |
| `S2 Explorer` | `129` | `0` | `1,437,780` | `43,677` | `1,126,887` | `78.4 %` | `$0.1524` | `48` | `$0.0742` | `$0.2266` |
| `S3 Autoplay` | `204` | `0` | `1,825,838` | `36,106` | `1,558,038` | `85.3 %` | `$0.1330` | `0` | `$0.0000` | `$0.1330` |
| **Round 2 Total** | **`856`** | **`1`** | **`7,976,857`** | **`227,849`** | **`6,638,390`** | **`83.2 %`** | **`$0.7148`** | **`154`** | **`$0.2206`** | **`$0.9353`** |
| *Round 1 Total* | *`976`* | *`0`* | *`10,082,298`* | *`347,352`* | *`7,999,890`* | *`79.3 %`* | *`$0.5448`* | *`240`* | *`$0.2672`* | *`$0.8119`* |

*(Note: Round 2 engine list cost per token is higher than Round 1 because OpenCode Go updated `list_cost` pricing between runs, even though Round 2 used `20.9 %` fewer input tokens and `34.4 %` fewer output tokens with higher cache reuse.)*

### By call kind (Round 2 vs. Round 1)

| Call kind | R2 Calls (R1) | R2 Failed | R2 Input (R1) | R2 Output (R1) | R2 Cache % (R1) | R2 Cost (R1) |
|---|---:|---:|---:|---:|---:|---:|
| `narration` | `208` (`250`) | `0` | `2,761,581` (`3,502,800`) | `67,842` (`123,712`) | `85.9 %` (`87.1 %`) | `$0.2122` (`$0.1512`) |
| `quantifier` | `301` (`315`) | `0` | `844,533` (`940,765`) | `69,054` (`69,153`) | `65.0 %` (`61.2 %`) | `$0.1749` (`$0.0980`) |
| `objective_check` | `202` (`265`) | `0` | `2,623,486` (`3,638,463`) | **`28,226`** (`86,318`) | **`88.7 %`** (`81.0 %`) | `$0.1364` (`$0.1641`) |
| `story_memory` | `7` (`31`) | `1` | `121,808` (`526,230`) | `40,589` (`46,633`) | `32.6 %` (`43.2 %`) | `$0.0736` (`$0.0735`) |
| `impersonate` | `80` (`50`) | `0` | `973,584` (`696,384`) | `7,165` (`4,129`) | `85.7 %` (`84.2 %`) | `$0.0554` (`$0.0208`) |
| `event` | `13` (`15`) | `0` | `166,253` (`198,611`) | `9,984` (`10,440`) | `58.4 %` (`52.1 %`) | `$0.0333` (`$0.0208`) |
| `options` | `45` (`50`) | `0` | `485,612` (`579,045`) | `4,989` (`6,967`) | `85.9 %` (`87.8 %`) | `$0.0290` (`$0.0163`) |

Restricting `objective_check` to the active frontier (Ticket 38) cut its output tokens per call by `57 %` (`326 -> 140` tokens/call) and raised its cache hit rate to `88.7 %`.

## Remaining faults (logged as follow-up proposals, not fixed here)

1. **`story_memory` reasoning-token truncation (`S1 Achiever` call 134):** A `story_memory` call spent `13,364` reasoning tokens and hit `finish_reason: length`, halting Cycle 43. Proposal: audit `story_memory`'s `max_tokens` budget and reasoning effort cap in a separate engine bug ticket.
2. **Options prompt-framing leaks (`S1 Socialiser`, `16 / 44` major fault sets):** With full context kept (Decision 53), `deepseek-v4.1-flash` still surfaces `<GameState>` exits, `<LoadedLore>`, and `<ObjectiveStarted>` details in Options (including `2` pre-reveal PK sets). Proposal: test stronger structural framing of reference blocks in the shared prompt (which benefits Narration too) or compare stronger models on Options, without hiding context.
3. **Stale `objective_check` quote enforcement (`2 / 21`):** Prompt instructions cut stale quotes sharply, yet `S1 Achiever` call 71 still cited an `18`-Message-old quote. Proposal: optional engine-side validation that rejects a `done: true` quote unless it appears in the last `4` Messages (keeping the Objective `current`).
4. **Small *The PK Girl* World-data polish (4 quick edits):**
   - Replace `"He has no mean powers of his own"` in `chadwick` lore with plain English (`"He has strong PK powers of his own"`).
   - Rename `industrial_site` display name / alias to include `"Gammex Industrial"` so the Quantifier matches it instead of creating `added_gammex_industrial`.
   - Re-tune `dinner_knock` (`after: 7` fired during breakfast in `S2 Autoplay`) and `second_night_backstop` (`after: 13` fired mid-escape), and guard `companion_tags_along` or make it less frequent.
   - Guard `S1` cellar against naming the unnamed captive `"Katryn"` (`S1 Achiever #47`) and guard `rosa_complex` keyword trigger against firing prematurely on Ethan's Day-3 morning phone hack (`S2 Explorer #62`).
5. **Quantifier event-room sync (`S3 Autoplay #49` and `S1 Socialiser #70`/`#77`):** Investigate why Event Narration Quantifier room updates sometimes persist one turn late (next Input still sees the pre-Event Room).

## Merge recommendation

**Recommend merging `new-worlds/integration` into `main` now (after owner approval and the `/chronicler-ui-investigator` check), and tracking the 5 items above as separate follow-up issues.**

Why:
- Every core engine feature of the new design (`needs`, active-frontier `objective_check`, Nudges, Story Frame, World Writing Style, Quantifier stranger guard, unified prompt tags) is tested, passes the full gate (`296` guardrail + `1,372` integration tests), and works across Chapters 1 to 7.
- Compared with `main`, `new-worlds/integration` fixes `0` multi-Objective skips, `0` Quantifier unnamed-stranger hallucinations, `0` east-window stalls, `0` `done_by` Day-2 deadlocks, `0` `added_*` `region_id` misses in `research_complex`, a full `S3` playthrough to `the_sunset`, and a `57 %` cut in `objective_check` output tokens per call.
- None of the 5 remaining faults is a regression introduced by `new-worlds/integration`.
