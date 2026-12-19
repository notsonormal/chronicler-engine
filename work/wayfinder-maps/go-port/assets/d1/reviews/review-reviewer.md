# Review of D1 (spec.md, JobBusy.tla, README, leakcheck): ready after fixes

I sampled 30 requirements against the cited scenarios and read every listed spec, plus CONTEXT.md. I did not run TLC. I did not read VISION.md or PRODUCT.md, because nothing I checked depended on them. Paths below are relative to `d1/`. Citations use the file name without `.md`, as the spec does.

## 1. Fidelity

| # | file:line | Sev | Finding | Fix |
|---|---|---|---|---|
| F1 | spec.md:150 (R23a) | major | R23a says "nothing of that Cycle is stored" for a failed narrator call. autoplay 4 says the story keeps the Impersonate Input and gets no Narration. Only a failed Impersonate Job stores nothing (autoplay 31). | Split into two cases. A failed Continue or Option Job keeps its Input. A failed Impersonate Job stores nothing. |
| F2 | spec.md:150 | major | autoplay's intro ends a run on any Job that ends with a failure line. This includes a contradiction, an event failure and a missing-data failure. R23a lists only four kinds, and the model ends the run on any failure. | State the general rule, then the two exceptions. |
| F3 | spec.md:63-71 (R4), 130 (R21) | major | actions 5 and dashboard 4 say the Quantifier runs again on the event Narration. The model does this (`EventOk` goes to `Quantify`). R4 lists one Quantifier step, and R27 has no row for it. | Add a Step "5. the Quantifier reads the event Narration, with no further Trigger". Add the dashboard 4 row to R27. |
| F4 | spec.md:91 (R12), 63-71 (R4) | major | story_memory 25 says a Job that ends with a failure line writes nothing ahead. R12 says "the tail still runs". The model runs `WriteAhead` after a failure (`AfterFront` at JobBusy.tla:166). | In R12, say that only the Options Step runs after a failure. Fix `AfterFront` so a failed Job skips `WriteAhead`. |
| F5 | spec.md:95 (R13), JobBusy.tla:166 | major | story_memory 24 says an Impersonate Job writes ahead after its Quantifier. This gives it an early free of Send and a tail. R13 and the model give an Impersonate Job no tail. `AfterFront` returns Done when `j.narr` is false. | Add the write ahead to R13 and R24. Model it for the `Imp` kind and for the use of a Draft on an Impersonate Input. |
| F6 | spec.md:130-135 (R21) | major | R21 says that on a Narration or an event Narration "a Trigger can fire". rewrite 16 says a use on an event Narration moves nobody. The model sets `fire` false for an event Narration. R21 also omits the write ahead after a use (story_memory 31 and 40). | Say that an event Narration moves nobody and fires no Trigger. Add the write ahead. |
| F7 | spec.md:219-227 (R35), JobBusy.tla:427 | major | options 3 and 6 say a Stop makes the dock show the previous set again. So a Stop clears the Options failure. The model does this (JobBusy.tla:427). R35 and R27 do not say it. | Add "a Stop clears the Options failure" to R35 and R19. |
| F8 | spec.md:228 (R35), JobBusy.tla:303 | minor | R35 says only "the accept of a request that starts a Job" clears the line. `UseAccept` on a typed Input starts no Job, yet clears the failure line. | Either list the use of a Draft in R35, or stop the model clearing the line there. |
| F9 | spec.md:99 (R15) | minor | "whose analysis failed keeps the Swipe" does not match swipe_new 23. In that scenario the analysis succeeded and the event Narration failed. | Reword: "a Retry that wrote its text keeps the Swipe and the state its analysis saved, whatever fails after it". |
| F10 | spec.md:120 (R19a), JobBusy.tla:575 | major | The model also drops a late set when a newer set exists (`ng.dockSet > s`). R19a mentions only a newer Narration. A newer `/options` set that arrives before the late set is dropped in the model, and no scenario or gap covers it. | Add this to R19a as a new gap. |
| F11 | spec.md:103 (R17) | major | In the model, a Retrigger runs the Quantifier and then the Options Step. It also clears the dock (`EventOk` sets `NarrationSaved`). R17 and retrigger.md do not say this. | Add a gap and a recommended answer. |
| F12 | spec.md:97 (R14) | minor | R14 does not say what a Retry of an event Narration does. swipe_new 10, 11, 13 and 21 say it redoes the event Narration from its stored record, runs the Quantifier, moves nobody and fires no Trigger. The model also runs Options after it, which no scenario states. | Add one sentence to R14, and put the Options question in G6. |
| F13 | spec.md:44-53 (R1) | minor | R1 cites "rewrite 3" for "Another Draft". The scenario for "Another Draft" is rewrite 4. | Cite 4. |
| F14 | spec.md:85 (R9) | minor | R9 cites swipe_new 23. That scenario is an event failure, which is R11 or R15. | Move the citation. |
| F15 | spec.md:124 (R20), 128 (R20b) | minor | R20 omits "the chat holds no request" after a 500 (rewrite 26). R20b cites rewrite 25 but does not state it: a show of a Draft of an earlier request is refused. | Add both. |
| F16 | spec.md:194 (R28) | minor | browser_dashboard 60 says the unsaved Action is kept per Game, and it comes back on its own Game only. R28 cites 60 but does not say this. The model has an Action box per Game. | Add the rule. |
| F17 | spec.md:200 (R31) | minor | browser_dashboard 31 says a Reset or a create that the page sent also makes the page stale. The model's `ResetGame` keeps the Game and `page` unchanged, so this is not modelled. R31 also omits that a refused send keeps the typed text (browser_dashboard 49). | State both. In the model, make a reset change the Game's identity for the page, or document the abstraction. |

## 2. Coverage

Scenarios that touch the Job, busy state or failure line and have no requirement:

**dashboard**
- Scenario 3: the dock controls are disabled while a Job runs, and `is_busy` is true. R33 and autoplay 20 say nothing about the dock or the Option buttons.
- Scenario 8: a Stop that cannot read the dock answers 500 "The Generation was not stopped." and the Job goes on.
- Scenario 9: a status display that cannot read the Game shows the missing-data line and is not idle.
- Scenarios 10, 14 and 15: with no active Game the status display shows Ready and the controls are enabled. Unreadable status leaves the controls enabled.
- Scenario 18: the story-memory line sits at the end of the story log, under the pending row.
- Scenario 6: the debug state "Busy / Failed / Idle". This may be out of scope. If so, say so.

**failure_display**
- Scenarios 1 to 4: role health is engine-wide, the banner has a dismiss control, and the Trigger Role exists. R39 and the Roles row list only three Roles. CONTEXT.md lists Narrator, Quantifier, Options, Trigger and Story memory.
- Scenario 22 is only partly covered.

**story_memory**
- Scenarios 23 and 26: a failed write ahead keeps the Narration, shows no failure line, and the banner names the story memory. No requirement states this.
- Scenarios 29 and 32: a Draft Job runs a writer call before its Draft call, and a Stop there keeps the earlier entries. R4 describes this for an Action only.

**autoplay**
- Scenarios 21 and 22 and actions 30: the Games list shows a run badge and held-settings markers. The Save control is disabled with a reason.
- Scenario 20: Edit, Delete, Previous swipe, Retry and Rewrite are disabled in the story log while a Job or run holds the Game.
- Scenario 24: the Retrigger and Next swipe controls are disabled during a run.

**options**
- Scenario 23: an `/options` Job whose settings read fails ends with the missing-data failure line. This contradicts G12.

**rewrite**
- Scenarios 18 and 35 and screen I.9: a request on a Message that is no longer last answers 409 "The last Message changed, so …". This is not in R20b or R31.
- Scenario 42: the panel shows "Writing a Draft…" and disables its controls.
- Scenario 44 and changes intro: Rewrite-chat writes raise the revision. A saved failure line also raises it.

**screen**
- I.8: with no active Game every Game-bound request answers 400 "No active game".
- I.2: the order of the checks. See item 6.

**Other**
- games 18 and 20: the active Game cannot be deleted (400). A delete of a Game that is not active answers success.
- R37 has no row for a settings read failure (actions 42).

## 3. Internal conflicts

- **C1 (major).** R25 (spec.md:167) says "the busy check comes first". screen I.2 gives exceptions: the cycle count of `/autoplay` is validated first (autoplay 10, where a budget of 0 answers 400 while the Job goes on). A missing `message` or `draft` is checked first. Text Check runs first on `/action/check`. The Display name of a Save is validated first. R23 also gives a 400 for a bad budget without saying which check comes first. Fix: state the order of checks in one place.
- **C2 (major).** G12 says the Options failure shows in the dock only, never in the status display. options 23 shows an `/options` Job writing a failure line, and the model has no path for it. Fix: say "an Options Agent failure goes to the dock and the banner. A failure to read a record in an `/options` Job writes the failure line."
- **C3 (minor).** R33 says More actions is enabled during a tail. G1 says only the Action-type items are enabled. Fix: refer to G1 in R33, or put the rule in R33.
- **C4 (minor).** §0 says the model checks §2 to §5. README says R41 to R43 are not in the model. Fix: change §0 to "§2 to §4".
- **C5 (major).** §0 (spec.md:12) says the model is "the final word" for the order of steps. F3 to F6 show the model deviates from scenarios. Fix the model, or say that a scenario wins over the model.

## 4. Model vs spec

**Claims the model does not hold**
- R23b is cited on `RunJobsOnlyInRun` (JobBusy.tla:698). A run is one boolean per Game, so a stale run A cannot be told apart from run B. The hazard in autoplay 19 and 28 holds by construction and is not checked.
- R3 is cited on `OneFrontJob`. An accept is one atomic step, so the check-then-act race cannot occur in the model.
- R23c is not checked. `autoplay.cfg` has `GameOps = {}`, and `games.cfg` has Budget 0 and no `"Run"`. The `GoneGameHoldsNothing` run part is vacuous in every config, and only the reach base combines a run with `GameOps`.
- The `guide` request kind is in no config's `KindsOn`.
- `RunEnds` (JobBusy.tla:822) is weak. Its escape `Len+3 > MaxMsgs` is true from the first completed cycle onward when `MaxMsgs = 5`.

**By construction**
- README admits `LateAnswerChangesNothing` and `RefusalWritesNothing`.
- Also by construction, so list them in the README: `StopLeavesIdle`, `StopGivesActionBack`, `FailedJobGivesActionBack`, `JobWritesOwnGameOnly`, `StoryKeepsOpening` and `ReadyMeansNothingHolds`.
- `Refused` is a pure stutter. Its guard `SendHeld \/ Busy` equals `Busy`, so it adds nothing.
- Acceptable at spec level if the README says these are acceptance tests for the Go design.

**Weak property**
- `FailureClearedOnlyBy` uses `NewWork` for any Game, so a Retry on Game 2 justifies clearing Game 1's line.

**Owner-rule breaches**
- `DockSetIsReal` is marked "(model check)" and names no scenario.
- The stamps, `jb`, `late` and `next` are model internals. The README discloses them. This is acceptable.
- Apart from the `story_memory` file-name citation, I found no code assumption. The model does assume the failure line, the Action box and the cycle count are written in one atomic step at Job end (`FinishGame`).

## 5. The 15 gaps

| G | Position | Reason |
|---|---|---|
| G1 | agree with the answer; not a gap | screen I.2 states exactly this rule. Cite screen I.2 and mark it resolved. |
| G2 | agree | |
| G3 | agree | The reference to `invariant-audit 03` is not readable by designers. Restate its content. |
| G4 | agree | |
| G5 | agree | |
| G6 | partly agree | Extend it to the use of a Draft on the opening (rewrite 21 has no analysis rule), the Retry of an event Narration, and Options after a Retrigger. |
| G7 | agree | |
| G8 | agree | It is consistent with "the Job reads the settings it started with", because a Save is refused until Send frees. Say so. |
| G9 | agree, but it is not a gap | The autoplay.md intro says "An Impersonate, in every other case", and scenarios 1 and 5 show it. Remove "(inferred)" in R23 and cite the intro. |
| G10 | agree | screen 5 and games 14 support it. |
| G11 | agree | |
| G12 | partly disagree | See C2. |
| G13 | agree | The recommended answer follows options 17 to 19 and 27 and dashboard 23. Its stated reason is weak, because the model writes the line only at Job end anyway. |
| G14 | agree | |
| G15 | agree | Keep the "guessed" label. It also needs the Stop and Options-failure rules (F7). |

New gaps the model builds and no scenario states:
- The Retrigger tail (F11).
- A late set dropped by a newer `/options` set (F10).
- Options after the Retry of an event Narration (F12).
- Impersonate and use-of-Draft write ahead (F5).
- A reset or create makes the page stale (F17).
- The given-back Action after a Stop of an `/options` or `/guide` Job. The model gives it back (`fromBox`). No scenario says so.

## 6. What a blind designer cannot find

- **B1 (blocker).** The words of failure lines and refusals are delegated to files the designer cannot read. R37 says "owned by `failure_display`: the design uses them as the spec states them" (spec.md:231). §0 says "You cannot read them". §7 says the wording is out of scope. Only two lines are quoted.
  - Missing, but fixed by scenarios: the 401/403 line "The API key was refused. Check it in Settings.", 402 "The provider reports no credit left.", 429 "Too many requests. Wait a moment and try again.", "The event narration failed." (actions 21 and retrigger 9), and the missing-data line "The data for this request is missing: <record>." with its record names (the game, the persona, the start state, the settings, the preset, the story, the world, the saved state).
  - Missing, with no fixed words in any scenario: the lines for an unnamed failure, an empty answer, an unreadable answer, a spent token budget, a too-long prompt, the missing key, a missing Room, a failed save and a contradiction.
  - Fix: inline the fixed texts. For the others, say "wording is the design's, one clamped line each, with the raw text in the disclosure".
- **B2 (major).** R25 uses "<the words of the request>" with no table. Add one row per request: Action "the Action was not sent". The rewrite words are in rewrite.md:22-25: "the Draft was not started", "shown" and "used". Others are "the Retry was not started" (swipe_new 25) and "The Generation was not stopped." (dashboard 8). The rest do not appear in any scenario I read. Also give the second line of the stale-Game refusal (R31 truncates it with "...") and of the last-Message refusal.
- **B3 (major).** R23d gives no label for Autoplay progress. Add "Autoplay: cycle <n>/<budget> <step label>" while a Job runs and "Autoplay: cycle <n>/<budget>" between two Jobs. State what <n> counts: the cycle in progress. Add "Ready" as an exact word.
- **B4 (major).** R27 lacks rows for these Stop points:
  - the writer before the narrator call: no Message;
  - the write ahead: the Narration stays;
  - the Draft writer: earlier entries stay (story_memory 32);
  - the Quantifier after an event Narration (dashboard 4).
- **B5 (minor).** Undefined words: "strip", "Options failure", "failure banner", "Action box", "status display", "Retrigger", "event continuation", "event record", "revision", "pending row".
- **B6 (minor).** The spec uses HTTP codes (400, 409, 500) and says the design chooses its own transport. State that the codes are the interface's.
- **B7 (minor).** R26 omits Reset, Game switch, Game delete and Game create. These are never refused for busy (screen I.2). R30 covers them only in prose.
- **B8 (minor).** The `story_memory` Role and the `Trigger` Role are missing from the Roles row. R5a sits under a "Narration Job" heading but is not about a Job.

## 7. Leaks and deprecated words

- No Rust path or identifier found. `story_memory` in JobBusy.tla is the name of a spec file, as leakcheck.md says. Acceptable.
- No deprecated CONTEXT word found. `Turn`, `Narrator Action`, `Replay blob` and the "Avoid" words were absent in `grep -w`. The spec uses "run" alone and "analysed". These are not on the deprecated list, but "run (alone)" is under Game "_Avoid_" and Autoplay run. Use "Autoplay run" or "run of Autoplay" on first mention.
- `invariant-audit 03` (spec.md:230, 256, G3) and "owner Q4" are not readable by designers. Inline their content.
- R16's "(the Scenario)" clashes with CONTEXT's note that "scenario" in docs/specs means a spec scenario. Capitalisation separates them, but the spec uses "scenario" with both meanings.

## Verdict: ready after fixes

Must-fix before sign-off:
1. B1, B2 and B3: put the texts the designer needs into the spec.
2. F1, F2, F7 and C1: correct R23a and R25, and add the Stop-clears-Options-failure rule.
3. Model: F3 to F6, F8 and F10. Make a failed Job skip the write ahead, give an Impersonate Job a write-ahead tail, and fix the Draft-on-event rule. After the edits, rerun the configs.
4. Add the gaps listed in item 5. Fix C2 (G12) and C5. Fix the `RunEnds` escape and the R23c config.
5. Complete R27 (B4) and add the missing coverage requirements from item 2: dock and Games-list controls, refusal of a stale last Message, "No active game", and story-memory failures.

Fixes 1 and 2 are text only. Fix 3 needs a model edit and a TLC rerun.

Ideal fix: the same as the fixes above, with the failure and refusal word table moved into the spec so designers do not need the source scenarios.
