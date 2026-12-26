# Grilling: guard against stale Objective check quotes

Type: grilling
Status: resolved
Blocked by: —

## Question

Should the engine reject an Objective check `done: true` answer when its quote is missing from recent Messages? Or should Objective completion stay strictly prompt-driven?

## Context

- **Prior decision.** Decision 33 of [ticket 21](21-grilling-how-a-story-moves-on.md) decided that `objective_check` quotes the sentence showing the outcome for debugging, but the engine never drops a `"yes"` because of its quote. In [ticket 24](24-task-check-split-parts-and-the-full-story-on-stored-runs.md), exact-string quote dropping rejected `1` wrong `"yes"` and `16` right ones (mostly from minor paraphrase).
- **Round-2 evidence (known, [Round-2 report](../assets/new-design-playtest-report-round-2.md) and [HTML overview](../assets/pk-girl-round2-overview.html)).**
  - Ticket 38's active-frontier rule eliminated all multi-Objective skips (`0` skips across `202` calls and `21` `"yes"` answers).
  - `19/21` quotes were fresh (`0–2` Messages old).
  - **Two quotes were stale:**
    1. `S1 Achiever` call 71 (`#53`) quoted Message `#35` (`18` Messages stale and factually false while Laurie was still outside in `alley_east`), which ended `the_small_window` early and caused `alarm_and_the_shots` to fire outdoors in `alley_west` (`#54`).
    2. `S2 Explorer` call 102 (`#68`) quoted Message `#62` (`6` Messages stale, though the outcome genuinely completed across `#62`–`#68`).
- **Tension.** A stale-quote guard catches genuine false positives like `S1 Achiever #53`, but could delay or drop a legitimate multi-Message completion like `S2 Explorer #68` if the window is too narrow or exact string matching is brittle.
- **Interaction with solo entry (2026-12-21, known).** Live hand play (`db/chronicler_3000.db`, Game `The PK Girl — 21 Dec 2026 (1)`) confirmed that when `Objective check` honestly refuses a false `"yes"` on `the_small_window`, a solo-entry player deadlocks permanently because `the_small_window` and `the_run` gate on `"{{user}} and Laurie"` and never load `the_alarm_chase`. [Ticket 51](51-build-the-pk-girl-grey-building-entry-and-companion-gates.md) fixes that World-data trap so blocking stale quotes does not strand solo-entry players.

## Options to decide

1. **Keep Decision 33 (prompt-only):** Leave the engine accepting every `done: true`, and tighten only the `objective_check` prompt or test stronger models.
2. **Recent-window check:** Reject `done: true` unless the quote (using normalised or fuzzy substring matching) matches text in the last `N` Messages (for example, `4` or `6` Messages) since the Objective became current.
3. **Eval first:** Measure a normalised recent-window check offline across all Round-1 and Round-2 `objective_check` calls before changing engine code.

Use `/grilling`. Words are from `CONTEXT.md`.

## Output

The decision under `## Answer` (noting whether Decision 33 is kept or revised), and any build ticket it calls for.

## Answer

Resolved with the owner on 2026-12-21. Decision 33 is kept.

1. **No engine guard on the quote (Decision 33 kept).** The engine accepts every `done: true` answer, whatever the age of its quote. A guard on the quote's age fails as often as it helps: in Round 2 it would catch the one wrong "yes" (`S1 Achiever` call 71, `the_small_window`) and lose the one right "yes" whose quote was old (`S2 Explorer` call 102, `where_is_the_base`). A stricter rule, "the quote must be newer than the last no", rejects both too. A rejected "yes" can also leave an Objective stuck, which is harder to see than an early end. The owner's principle: trust the model, and do not second-guess it with brittle checks.
2. **The wrong "yes" came from the data.** The Objective check said "no" from `#35` to `#51`, correctly. At `#53` it quoted `#35`, where Jake climbed in through the window alone while Laurie stayed outside. The `done_when` "{{user}} and Laurie have got into the grey building" names two people who can enter at different times, which decision 32 of [ticket 21](21-grilling-how-a-story-moves-on.md) rules out. [Ticket 46](46-build-the-pk-girl-round-2-data-polish.md) rewrites it to name one end state (Laurie inside the grey building with Jake), and checks the other `done_when` sentences of The PK Girl against decision 32.
3. **No change to the Objective check prompt.** One failure whose cause is in the data does not justify another rule. Prompt structure across all calls is [ticket 43](43-grilling-stop-options-and-impersonate-leaks-without-hiding-context.md)'s question.
4. **The playtest tools show the age of each quote.** [Ticket 52](52-build-show-the-age-of-each-objective-check-quote-in-a-trial-pack.md) adds the quote, the Message that holds it and its age to the Objectives table of a trial pack, and flags a quote older than 4 Messages, so a person can spot a stale one without the hand audit of Round 2.
