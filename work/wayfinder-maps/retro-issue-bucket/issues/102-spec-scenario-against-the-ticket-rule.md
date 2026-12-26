# A spec scenario that the ticket's rule changes stays as it was, and the Spec review passes it

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

A ticket can decide a rule that makes an existing spec scenario wrong. The implementer can keep the scenario and bend the code to fit it, and the Spec review reads only the diff. How does the review find a scenario that the diff leaves as it was, but that the ticket's rule changes?

## Context

Source: `/retro` 2026-11-02, the coordinator session of layout-trials ticket 15 ([Try the history in the ME format](../../../_closed/layout-trials/issues/15-history-in-me-format.md)). Build session `f9547a3c`, Spec review session `30effee5`, Standards review session `2eafa64c`.

- **known** The ticket's owner rule D4 names three cases in which an LLM message does not record what was sent. One case is "A failed call stores an empty `raw_request_json`". D8 puts the repair in the ticket.
- **known** Spec Scenario 33.1 (`docs/specs/llm_messages.md`) said: "the record of that entry carries the failure text and no Raw JSON section".
- **known** The build made the real transport store the payload of a failed call. But `ScriptedModel` kept an empty payload on a scripted failure. The build report says "A scripted failure keeps an empty payload, so spec 33.1 is unchanged". So the code kept the old rule at the seam that the scenario's test uses.
- **known** The Spec review listed the D4 cases under "Checked and correct". Its brief (`.agents/skills/code-review/SKILL.md`, step 4) asks for (a) missing requirements, (b) scope creep and (c) wrong implementations. All three come from the diff. Neither reviewer read a spec file that the diff did not touch.
- **known** The coordinator found it while it checked the review findings against the D4 rule. The fix: a scripted failure carries the payload, and Scenario 33.1 and its test changed.
- **Won't do check.** "34 — A change to a port's contract does not list every caller" and the D3 group do not match: there the review caught each case, and here it did not.

## Options to decide

- **A.** Add a point (d) to the Spec sub-agent brief in `code-review/SKILL.md`: "existing spec scenarios and tests whose behaviour the spec changes, but which the diff leaves as they were. Search `docs/specs/` for the behaviour that the spec changes."
- **B.** The ticket or plan lists the scenarios that its rules change, and the implementer brief carries that list.
- **C.** No change. The coordinator's check of each finding caught it.

## More evidence (2026-11-23)

Source: `/retro` 2026-11-23 of [Share the retry of the Agent calls and keep the cause of a refused answer](../../../_closed/long-term-memory-and-state/issues/20-retry-frame-and-refusal-cause.md). Coordinator session `01a205a9`, build `9865e974`, Spec review `01031e86`, fixes `dfc4c3cd`. A second shape of the same gap: here the scenario was silent, not contradicted.

- **known** The build made a Quantifier or Options answer that is refused on both tries a failed call, so the role shows Degraded and the failure banner names it. Scenarios 2.5 (`docs/specs/actions.md`) and 24.5 (`docs/specs/options.md`) already script two unreadable answers, but asserted no banner. Their tests (`tests/http/actions.rs:504,517`, `tests/http/options.rs:222`) stayed green.
- **known** The build agent reported the change under "Two changes a person can see" and wrote "No test broke on this". It edited no spec. Its brief (step 3) asked for "specs that state retry or record behaviour", which is narrower than `docs/AGENTS.md:39` ("A behaviour change edits its spec and its test"). The session has no read of `docs/AGENTS.md`.
- **known** The Spec reviewer found the gap because the coordinator's brief named it as point (1), "say whether it contradicts any spec or test scenario". The stock brief of `code-review/SKILL.md` step 4 has no such point.
- **known** Fix 7 of `dfc4c3cd` added the banner step to both scenarios and an assertion to each test.
- **inferred** This favours A, or B in a form that covers a silent scenario: "for each change a person can see, name the scenario that pins it, or add a step".

## More evidence (2026-12-25, the Rust catch-up of the Go port)

Source: `/retro` 2026-12-25 of [the Rust catch-up](../../go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md), coordinator session `01a299f5-da2b-77a4-aa3b-9ea1088fc873`.

- **known** Option B worked. The research report listed the scenarios whose meaning changed, and each brief said to rewrite their tests. Of the 22 scenarios whose text changed, 20 have a changed test. In the other two, the change of the text needs no change of the test. A script compared both at Go `ad4735d` and `1d6c58c`.
