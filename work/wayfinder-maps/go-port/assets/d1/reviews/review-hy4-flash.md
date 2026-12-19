Position: **disagree — the package is not ready** (known from direct scenario reads; the interleaving claims below are inferred from the TLA+ rules). Several rules the blind designer will copy are wrong or unstated, including one that contradicts a source scenario and one that cannot be represented in the model.

Ideal fix: regenerate spec + model from one scenario→rule matrix after the owner rules every open gap; the edits below are patches toward that, not the ideal.

## 1. Fidelity sample (44 requirements)

Verified as consistent with their cited scenarios: R1(spec.md:44), R2(:55), R3(:57), R5(:73), R5a(:75), R6(:77), R7(:79), R8(:83), R10(:87), R11(:89), R14(:97), R16(:101), R17(:103), R18(:107), R19(:109), R19a(:120), R20(:124), R20a(:126), R20b(:128), R22(:141), R23(:143), R23a(:150), R23b(:152), R23c(:154), R23d(:156), R24(:160), R25(:167), R26(:169), R28(:194), R29(:196), R30(:198), R31(:200), R32(:202), R33(:213), R34(:217), R35(:219), R36(:229), R37(:231), R38(:252), R40(:256), R41(:260), R42(:262), R43(:264).

Failures:

- **spec.md:63 (R4) — major.** Citation `[story-memory spec 19]` is wrong: `docs/specs/story_memory.md:260` is the *write ahead after* Narration, not the writer before the narrator. That rule is `story_memory.md:39,116` and `dashboard.md:242`. Also R4 omits the second Quantifier after an event Narration (`actions.md:66`, `dashboard.md:70`) which the model runs (`JobBusy.tla:555`). Fix: correct the citation; add step 4a “the Quantifier runs again after the event Narration”.
- **spec.md:99 (R15) — major.** “whose analysis failed keeps the Swipe and the state that its analysis saved” is self-contradictory and misreads `swipe_new.md:259,286`: both are *event call* failures after a successful analysis. Fix: split into “failed event call keeps the saved Swipe and the state its analysis saved (swipe_new 23)” and “event Retry whose own call failed keeps the earlier Swipes (swipe_new 21)”.
- **spec.md:85 (R9) — minor.** `swipe_new 23` is not a record-read failure. Fix: cite only `failure_display 13,14,16,17`, move swipe_new 23 to R15.
- **spec.md:95 (R13) — minor.** `autoplay 23` covers a Trigger in Impersonate, not a failed Impersonate giving the Action back. Fix: cite `browser_dashboard 58` for that sentence only.
- **spec.md:137 (R21a) — major.** `rewrite.md:437` (scenario 33) requires that deleting the last Message restores the earlier Message’s chat. R21a omits this, and the model has one chat per Game (`JobBusy.tla:78` `chatAt`; `:354` clears it), so it *cannot* hold the restored chat. Fix: add the rule and hold a chat per Message, or declare “only the last Message’s chat is in scope” and mark rewrite 33 out of scope.
- **spec.md:229 (R36) — minor.** `options.md:327` (scenario 27) does not state what the status shows while the call is held. Fix: mark this `(inferred)`, or cite `dashboard.md:342` (scenario 23) explicitly for the step label.
- **spec.md:254 (R39) — major.** It cites `failure_display.md:34` (Trigger Role) and says “only the Role that failed is marked”, but spec.md:37 defines Role as only Narrator, Quantifier, Options Agent, and `JobBusy.tla:36` models only those three. Fix: add Trigger and Story memory to the Role words and model, or drop scenario 2 and mark those banners out of scope.

## 2. Coverage gaps (scenarios touching Job/busy/failure line with no rule)

- **dashboard.md:137 (scenario 8) — major.** A Stop that cannot read the dock answers 500 and *leaves the Job running*. R27(spec.md:182) says a Stop ends every Job at once; model Stop always kills (`JobBusy.tla:427`). Add a requirement/gap for failed Stop, or weaken R27 to “a Stop that completes”.
- **dashboard.md:150 (scenario 9) — minor.** A status read whose Game cannot be read shows a missing-data line. R34(spec.md:217) says only a Job’s end writes a line. Add this source of a line.
- **dashboard.md:56,113 (scenarios 3,6) — minor.** Debug `is_busy`/`state` expose Busy, Step and failure kind; R7/R32 cover only the status display. Add one sentence or mark debug out of scope.
- **dashboard.md:160,213,223 (scenarios 10,14,15) — minor.** No active Game / unreadable Game renders Ready and enabled controls; R32/R33 are silent.
- **autoplay.md:315,329,344,378 (scenarios 20,21,22,24) — major.** Disabled story-log controls, disabled option buttons, Retrigger/Next-swipe disabled, the Games-fragment run badge, and the Save-disabled reason are all observable; R22/R26 cover only refusals and R33 only the four action controls. Add a “controls during a run/tail” requirement.
- **screen.md:95 (scenario 6) — major.** A request with no header, or with the active Game’s header, acts on the active Game. R31(spec.md:200) says “Each Game-bound request names it”; model `PageReq` requires `page = active` (`JobBusy.tla:177`). Add the no-header rule.
- **screen.md:423 (scenario 27) — minor.** No active Game → Game-bound route 400; not in R31/R32.
- **rewrite.md:567 (scenario 44) — major.** `POST /rewrite/show` raises the revision. R41(spec.md:260) lists only busy-state changes. Add “a write to a Rewrite chat raises the revision”.
- **story_memory.md:334,346 (scenarios 23,25) — major/minor.** Scenario 25 says a Job ending with a failure line writes nothing ahead (conflict below). Scenario 23’s story-memory failure banner has no Role/health rule.
- **actions.md:60 (scenario 5) — folded into F1; rewrite.md:310,360 (scenarios 21,32) — minor.** Using a Draft on the opening Narration feeds the next Continue/Impersonate; a Rewrite chat survives a new server process. Neither is in R21/R21a.
- **changes.md:30,77 (scenarios 2,5) — minor.** Server id per process and “failed save leaves revision” are not in R41–R43; R43 covers only refusals and late answers.

## 3. Internal conflicts

- **spec.md:91 (R12), spec.md:160 (R24) vs `story_memory.md:346` and `JobBusy.tla:166-174` — major.** `AfterFront` sends a failed Job into WriteAhead when `j.wa` is true (`QuantifyFails`:541, `EventFails`:567), but scenario 25 says a Job that ends with a failure line writes nothing ahead. Fix: in `AfterFront`, require `j.fail = "none"` for the `WriteAhead` branch; keep Options after failure (`options.md:333,344,353`). Add the rule to R12/R24.
- **spec.md:130,219 (R21, R35) vs `JobBusy.tla:307` — major.** `UseAccept` clears `failure` for *every* Draft use, including a typed Input where R21 starts no Job and R35 lists no clearing event. Fix: clear failure only when `gets` (a Job starts); leave `evCtx` alone for typed Inputs.
- **spec.md:182 (R27) vs `dashboard.md:137` — major.** See coverage C1.
- **spec.md:200 (R31) vs `screen.md:95` — major.** “Each Game-bound request names it” is false without a header.
- **spec.md:217 (R34) vs `dashboard.md:150` — minor.** See coverage C2.
- **spec.md:44 (R1) — minor.** “use of a Draft ... (R20)” points at the Rewrite *request* rule; should be R21.

## 4. Model vs spec

- **model/README.md:3 — minor.** Claims every invariant/property names its R and scenario; `TypeOK`(:678), `DockSetIsReal`(:716), `GoneGameHoldsNothing`(:701) and all `NR_*`(:750+) do not. Fix: soften the sentence.
- **model/README.md:5 — minor.** Says the state includes “what the status display and the action controls show”; only `Display(g)`(:110) is present — no controls state. Fix: drop the controls claim or add a derived `Controls(g)`.
- **spec.md:323 (§7) — major.** Says “that the active Game names a stored Game is held by the model as `GoneGameHoldsNothing`”. `JobBusy.tla:701` says a *gone* Game holds no Job/run; it does not check the active Game. Fix: correct the sentence; if the active-Game guarantee is wanted, add it as an explicit invariant.
- **`JobBusy.tla:777,782` — acceptable, with caveat.** `LateAnswerChangesNothing` and `RefusalWritesNothing` hold by construction (those actions are defined as `UNCHANGED`). README:70 admits this. They are executable restatements of R29/R25, not discoveries; label them as design rules so a blind designer does not read them as proof.
- **`JobBusy.tla:201,394` — minor code assumption.** `AddLen("typed")=3` and `add=3` for an option Action, while `WriteOk`(:483) appends exactly two Messages (Input + Narration, R3). Fix: use 2, or comment that these are only `MaxMsgs` headroom.
- **`JobBusy.tla:204` — minor.** `KindOf` is unused leftover. Remove it.
- **`JobBusy.tla:511 vs :600` — minor.** R40 says panic “at any Step”; the model handles a Write-step panic only through `WriteFails(s,"Internal")`, not `Panic`. Fix: name this in R40 or in the model comment.
- **`JobBusy.tla:233` — minor.** `Accept500` is allowed while a non-Front tail runs (`~SendHeld`), but R26 refuses stale-end requests during a tail. No scenario resolves it. Add a rule or tighten the guard to `~Busy`.
- **Not modeled, accepted if spec remains final:** R18’s 400 for a story with no scene text, R32’s read/accept race, R36’s word timing, and R41–R43 (README:71 admits revision). Failure-line wording is grouped into `Call/Empty/...` (`JobBusy.tla:31`), so R37’s distinct lines are only in spec.md:231, not checked.

## 5. The 15 gaps

Agree with G1, G2, G3, G4, G5, G6, G7, G8, G9, G10, G11, G12, G14, G15, with notes:

- **G6 (spec.md:288):** agree, but the model’s opening Retry never calls `NarrationSaved` (`JobBusy.tla:490`), so dock emptiness after that Retry is undefined. State it.
- **G12 (spec.md:304):** agree; note `options.md:340` still names the Options agent in the *failure banner*, which is not the status display — say so explicitly.
- **G13 (spec.md:308) — partly disagree.** Agree that a failed Job holds Send through its tail; disagree that its tail includes write ahead. `story_memory.md:346` says no write ahead after a failure; the model currently does it. Fix G13 text with the `AfterFront` change above.
- **G14 (spec.md:312):** agree. The model also drops a set when `ng.dockSet > s` (`JobBusy.tla:530`), an extra case not in the recommendation; state it or remove it.
- **G15 (spec.md:316):** agree as recommendation, but it is still a guess; a blind designer must be told it is an owner ruling, not a scenario.

## 6. Blind-designer gaps

- Undefined: “the words of the request” (R25:167) — no table maps request→words; `screen.md:345` (scenario 20) owns it but is not cited.
- Missing failure-line text: R37 explicitly leaves unnamed lines to `failure_display`, which the blind designer cannot read. Two lines are quoted, the rest (unnamed, empty, unreadable, spent-budget, prompt-too-long, missing-key, per-provider, room, save, missing-data, contradiction, event) are described only by role. If the Go implementation must show exact words, the deliverable is incomplete; quote them or state that the fixed interface supplies them.
- Ambiguous order: R4 does not say the Quantifier re-runs after an event Narration (F1); R12/R24 leave write ahead after failure ambiguous (§3); R21 does not say whether the use on a typed Input clears the failure line (§3).
- R21a + model use one chat per Game; earlier-Message chat restoration cannot be implemented from these files.

## 7. Leaks / deprecated words

- **leakcheck.md:6,35 — minor.** The deliverable itself contains the private path `work/_closed/turn-state-model/...` and reproduces the deprecated-word list (`turn`, `lock`, `backend`, etc.). Fix: strip the research command and word list from the shipped copy; keep them in a research note. The statement “no deprecated term in spec.md/JobBusy.tla/README.md” is true; the leak is in leakcheck.md itself.
- No Rust identifier, `.rs` path, or `src/` path in `spec.md` or `model/*`; `story_memory` (`JobBusy.tla:591`) is a spec-file citation, as leakcheck explains. Acceptable.

## Verdict

**Not ready.** Required before sign-off: F1, F2, F5, F7; model-vs-spec items §3 first two bullets and §4 `GoneGameHoldsNothing`; coverage C1, C5, C6, C8 and the story_memory 25 write-ahead conflict; G13 rewrite; and the leakcheck.md strip. The rest are minor but should land in the same pass.
