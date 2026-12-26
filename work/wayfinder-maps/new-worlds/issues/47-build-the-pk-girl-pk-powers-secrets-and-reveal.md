# Build: The PK Girl PK powers secrets and reveal framing

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Move every PK-bearing Character's psychokinetic powers into their Character card `secrets` field. Give Laurie explicit pre-reveal restraint, and organize *The PK Girl*'s PK power reveal beat and aftermath cleanly.

## Context

- **Origin (owner, 2026-12-20 and 2026-12-21).**
  - Decision 54 ([ticket 21](21-grilling-how-a-story-moves-on.md)) established that PK powers need pre-reveal restraint, dramatic weight when revealed, and unprompted Character aftermath (explaining, apologising, or asking Jake to keep the secret even if he does not confront them).
  - On 2026-12-21, after reviewing Round 2, the owner directed that **every Character with PK powers should have those powers recorded in their `secrets` field**, and **Laurie specifically should state that she tries to avoid using her powers pre-reveal unless the situation is truly dangerous or they are really stuck**, with a dedicated ticket organizing the PK power reveal cleanly.
- **Round-2 evidence (known, [Round-2 report](../assets/new-design-playtest-report-round-2.md)).**
  - In `S1 Socialiser`, Cycles 29 and 30 produced pre-reveal PK Options leaks that triggered an early dumpster confession (`#63`).
  - In `S3 Autoplay #40`, Katryn used PK during Chadwick's lunge without strong narrative weight.

## What already exists (known, `new-worlds/integration@2f6517c9`)

Inspection of `data/characters/the_pk_girl/*.json` shows inconsistent `secrets` coverage across the PK-bearing cast:

- `cassie.json`: `secrets` is empty (`""`), even though Cassie has PK powers.
- `laurie.json`: `secrets` notes that she dreads letting `{{user}}` see her use PK openly, but does not state that she avoids using her powers pre-reveal unless truly dangerous or really stuck.
- `saffy.json`: `secrets` mentions only her father and revenge, not her PK powers.
- `katryn.json`: `secrets` mentions changing sides and the PK battery, not her own PK powers.
- `octal.json`: `secrets` mentions his power is weaker than he shows (`"the weakest of us all"`).
- `monika.json`: `secrets` notes her quiet fear of Laurie's power when PK comes out into the open.
- `data/worlds/the_pk_girl/lorebook.json` (`pk_powers`, `chadwick`), `world.json` (`global_rules`), `triggers.json` (`pk_aftermath_escape`, `pk_reveal_at_monikas`, `laurie_behind_the_forcefield`), and `objectives.json` hold the current PK secrecy and aftermath rules added in [ticket 36](36-build-the-pk-girl-data-for-the-new-design.md).
- `PromptAssembler` renders `secrets` under `Secrets (dramatic irony):` on Character cards for Narrator, Event, Impersonate, Draft, Options, Objective check, and Story memory.

## The build

1. **Audit every PK-bearing Character card** in `data/characters/the_pk_girl/` (`laurie.json`, `cassie.json`, `saffy.json`, `katryn.json`, `octal.json`, plus `monika.json` for her reaction to the secret):
   - Add each PK bearer's psychokinetic ability and concealment stance to their `secrets` field (especially filling `cassie.json`, `saffy.json`, and `katryn.json`, and tightening `octal.json`).
   - In `laurie.json`'s `secrets`, explicitly state that she tries to avoid using her powers before a reveal unless the situation is truly dangerous or they are really stuck, and dreads exposing them in front of `{{user}}`.
   - Remove redundant or contradictory pre-reveal statements from public `description` or `scenario` fields where putting them in `secrets` gives cleaner dramatic-irony framing without hiding context (decision 53).
2. **Organize the PK power reveal and aftermath:**
   - Review `world.json` (`global_rules`), `lorebook.json` (`pk_powers`), and the PK-related Nudges and Objectives (`pk_aftermath_escape`, `pk_reveal_at_monikas`, `monikas_house`, `laurie_behind_the_forcefield`) together so they form one clear progression:
     1. Pre-reveal: active restraint unless truly dangerous or stuck, with at most subtle, ambiguous slips.
     2. Reveal moment: unmistakable shock and fear of exposure whenever powers are used openly in front of `{{user}}`.
     3. Aftermath: Laurie, Cassie, or Monika brings it up directly (explaining, apologising, or swearing Jake to secrecy) even if `{{user}}` does not confront them.
   - Check that `pk_aftermath_escape` and `pk_reveal_at_monikas` do not clash with `laurie.json`'s pre-reveal restraint or spoil powers if Laurie genuinely never revealed them during the escape.
3. **Document the `secrets` framing pattern** in one short bullet in [notes-for-writing-a-world.md](../assets/notes-for-writing-a-world.md) so future Worlds with hidden abilities reuse the same structure.

## Checks

- `python scripts/validate_data.py` and `python build.py clippy`.
- **Outside check:** Start a probe server on a fresh database, play 10 Cycles of Scenario 1 (`an_evening_at_the_mall`) with Options on (`opencode-go-deepseek-v4.1-flash`, under `$0.04`), and report:
  1. Every Character `secrets` block rendered in the prompt.
  2. Whether Laurie avoids casual PK use before genuine danger.
  3. Whether any pre-reveal Option leaks PK powers, and if a reveal occurs, whether the aftermath carries narrative weight.

## Not in scope

- Hiding `secrets` from Options or Impersonate (ruled out by decision 53, and Options framing is investigated in [ticket 43](43-grilling-stop-options-and-impersonate-leaks-without-hiding-context.md)).
- Non-PK Round-2 data fixes such as Chadwick's litotes or Day-2 Trigger timings ([ticket 46](46-build-the-pk-girl-round-2-data-polish.md)).

## Failure modes

- **Moving PK out of `scenario`/`personality` leaves the narrator unsure what powers each Character has.** Keep concrete ability facts inside `secrets` (which the narrator always reads as dramatic irony) so the narrator still knows every power while framing it clearly as hidden from `{{user}}`.
- **`pk_aftermath_escape` fires before any reveal happened.** Phrase its Nudge conditionally ("If Laurie or Cassie used PK openly in front of {{user}}...") so it never forces a confession when powers stayed hidden.

## Answer

Completed on 2026-12-21 on `new-worlds/47-pk-secrets`. Only World data and one notes bullet changed (11 files). No engine code changed.

**Changes (known):**
- **Character `secrets`:** each PK bearer now records the ability and the stance on hiding it, and the same facts left the public `personality` and `scenario` fields. The Narrator still sees every power, as dramatic irony (decision 53).
  - `cassie.json`: holds PK, a weaker form of Laurie's. It slips out only under sudden fright, as ambiguous quirks.
  - `laurie.json`: the most gifted holder. Before a reveal she avoids open use unless the danger is real or they are really stuck, and then picks the smallest, most deniable use. "Only imminent harm to Cassie makes her use it openly."
  - `katryn.json`: she holds PK of her own, keeps it hidden and never shows it casually.
  - `saffy.json`: she holds PK, does not hide it as the sisters do, and does not volunteer it.
  - `octal.json`: he holds PK, stronger than Laurie's, and hides none of it.
  - `monika.json`: she knows and guards Laurie's secret, and may bring it up gently once `{{user}}` has clearly seen PK.
- **Octal source correction (known):** the old `secrets` line "Katryn says that his power is 'the weakest of us all'" had the speakers reversed. In `pk-girl-decoded.txt` line 198789, Octal says it to Katryn: "Your power is the weakest of us all." The "weaker than he shows" claim also contradicted Laurie's "more powerful than I am. By far." The line now sits in Katryn's `secrets`, and Octal's `secrets` state that he hides nothing. The owner was told of this change and did not object.
- **One progression across the World data:**
  - **Pre-reveal:** `global_rules` and `pk_powers` give one rule. The Characters' `secrets` say who holds PK and who hides it.
  - **Reveal:** the `cellar_rescue` Trigger names the beat. Cassie's bent needle and the flying shirts read to `{{user}}` as strange luck. Only Laurie's open use, or an undeniable use by Cassie, is the reveal. This text is also tuned (see below).
  - **Aftermath:** the Nudges `pk_aftermath_escape` and `pk_reveal_at_monikas` are conditional on a clear open use and end with a line for when PK stayed hidden. The Objectives `away_from_the_grey_building` and `monikas_house` say "PK stays unmentioned" if it did not break open.
- **Review fixes:**
  - **`chadwick_attacks`:** Katryn steps in with what is at hand (a fire extinguisher, as in the source) and PK is not named.
  - **`pk_powers`:** "Octal and Chadwick use it freely."
  - **`global_rules`:** the Laurie and Cassie parenthetical is gone, and it ends "nothing is confessed".
  - **`laurie_behind_the_forcefield`:** the false "first time anyone speaks of PK" sentence is gone.
- **Extra wording in `cellar_rescue`:** the needle and shirts now read as a bad needle and a freak gust to `{{user}}`. I made this change after run 1 below, where they were enough for Laurie to confess.
- **Notes:** [notes-for-writing-a-world.md](../assets/notes-for-writing-a-world.md) has one bullet on the `secrets` framing. A bearer who hides nothing still records the ability in `secrets`.

**Play checks (known):**
- **Outside check (10 Cycles, Scenario 1 `an_evening_at_the_mall`, Options on, `opencode-go-deepseek-v4.1-flash`):**
  - Cost: about $0.020 ($0.0168 engine list cost plus $0.0032 player).
  - Result: no PK leak in Narration or Options before the cellar.
  - Evidence: `~/.local/share/chronicler-evidence/new-worlds/ticket-47/run/socialiser/trial-1/` and `~/.local/share/chronicler-evidence/new-worlds/ticket-47/blind-run.out`. The run did not reach the cellar.
- **Reveal test (cellar start):**
  - Setup: a probe copy of the World (`~/.local/share/chronicler-evidence/new-worlds/ticket-47/probe-seed/`) starts at the cellar. The setup file is `~/.local/share/chronicler-evidence/new-worlds/ticket-47/ticket47_reveal_setup.json`.
  - Run 1 (achiever style, about $0.021): the needle, shirts and a popped bulb were enough for Laurie to say, in the alley, that it "was not something I can explain as chance". The Nudge worked as written, but the beat was ambiguous. Evidence: `~/.local/share/chronicler-evidence/new-worlds/ticket-47/reveal-run1-achiever-ambiguous/`, `~/.local/share/chronicler-evidence/new-worlds/ticket-47/reveal-run1.db`.
  - Run 2 (bystander style, after the `cellar_rescue` fix, about $0.016, including two scripted actions): Laurie denied it when asked outright and kept to deniable slips, and Cassie was safe up the ladder. So the pre-reveal restraint works. Evidence: `~/.local/share/chronicler-evidence/new-worlds/ticket-47/reveal-run2-bystander/`, `~/.local/share/chronicler-evidence/new-worlds/ticket-47/reveal-run2.db`.
- **Total spend:** about $0.057. The two reveal runs go beyond the ticket's $0.04 outside-check cap, which covered the 10-Cycle run only. An earlier note of mine counted engine cost only.

**Still unproven in play (known):** the open-use reveal and its aftermath Nudges have no play evidence. Neither run produced an open use of PK that Jake clearly saw. Ticket 48 (synthetic chapter touch points) is where a cheap start point near the cellar fight would come from.

**Gate (known):** `python scripts/validate_data.py`, `python build.py clippy`, `python build.py --no-browser` and the full `python build.py` all pass. The full gate ran 296 guardrail, 1373 integration and 13 browser tests, all passing. Log: `logs/build_20261221_131315_407701.log` in the `nw-47` worktree.
