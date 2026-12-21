# Build: The PK Girl PK powers secrets and reveal framing

Type: build (AFK)
Status: claimed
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
