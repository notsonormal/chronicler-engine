# Audits

An audit, on this page, is work that read the code, the text, or the work records against one question and reported findings for someone else to decide. This page lists 17 audits from 2026-08-12 to 2026-12-05, and four smaller audits inside closed maps. It links each audit to the other audits that found the same problem, and to the work that still waited on it on 2026-12-06.

Written on 2026-12-06. All claims about code are as of `7c448716`. Each status comes from the `Status:` line of a ticket or the folder of a one-off issue, read on 2026-12-06. No status comes from the summary in a map, because some map summaries were wrong (section 3.3).

The page has five sections:

1. [The audits at a glance](#1-the-audits-at-a-glance): one row per audit, by date.
2. [One problem, several audits](#2-one-problem-several-audits): the problems that two or more audits found, and where each one went.
3. [What waited on 2026-12-06](#3-what-waited-on-2026-12-06): the owner decisions, the build work, and the records that were wrong or missing.
4. [The audits, one by one](#4-the-audits-one-by-one): one entry per audit, with its records.
5. [Related work that is not an audit](#5-related-work-that-is-not-an-audit).

## 1. The audits at a glance

| Date | Audit | Question | Size | State on 2026-12-06 |
|---|---|---|---|---|
| 2026-08-12 | [Plans audit](#plans-audit) | Which plans are still valid after the big refactor? | every plan in `docs/plans/` | Done the same day. 12 plans deleted and 8 rewritten (`4723449a`) |
| about 2026-08-20 | [Metacognitive audit](#metacognitive-audit) | Which of eight cognitive traps do the owner's own sessions show? | 30 sessions | Map closed. Ticket 07, the check of its one rule, open |
| 2026-09 to 2026-10 | [Audits inside closed maps](#audits-inside-closed-maps) | Test coverage, spec drift, and guardrail scope | 4 records | All closed |
| 2026-10-03 | [Deletion audit](#deletion-audit) | Which modules fail the deletion test? | 5 groups, DC1 to DC5 | Done the same day (`11c29711`) |
| 2026-10-18 to 2026-10-23 | [Skills and AGENTS.md audit](#skills-and-agentsmd-audit) | Do `AGENTS.md` and the skills meet five written criteria? | every skill | Done. 9 skills deleted (`44eac750`) |
| 2026-10-23 | [Glossary audit](#glossary-audit) | What goes against `CONTEXT.md`? | the whole repo | Done. A new `CONTEXT.md` (`253259b1`) |
| 2026-10-25 | [Retro bucket audit](#retro-bucket-audit) | Does the fix of each retro ticket change what the next agent does? | 66 tickets | 30 tickets closed. Tickets 23 and 35 still open |
| 2026-11-08 | [Invariant audit](#invariant-audit) | Which rules does the engine rely on but not enforce at every write? | 53 findings | Map open. 1 of 19 tickets resolved |
| 2026-11-08 to 2026-11-09 | [State-machine sweep](#state-machine-sweep) | Which implicit state machines exist, and what does each one get? | 54 catalogue rows | Map open. 5 of 6 tickets resolved. 4 of its 14 issues closed |
| 2026-11-10 | [Fable audit](#fable-audit) | Does the engine do what it means to do, safely, for a stranger? | 5 reports, 31 decisions | Map open. 1 of 8 tickets resolved |
| 2026-11-11 to 2026-11-22 | [Nuance audit](#nuance-audit) | Where can an agent do a recurring job two ways, with no check to choose? | 44 sites | Map open. 0 of 8 tickets resolved |
| 2026-11-21 | [Comment audit](#comment-audit) | Which comments are tautologies, excuses, stale, or decision records? | 3,454 comment blocks | Map open. 0 of 8 tickets resolved |
| 2026-11-28 | [Uncomplect audit](#uncomplect-audit) | Where does the code make one decision twice? | 29 findings | Map open. 1 of 14 tickets resolved |
| 2026-11-28 | [Guardrail correctness audit](#guardrail-correctness-audit) | Do the guardrails fire correctly? | 8 claims | Issue 25 closed. Issues 24, 26, and 27 pending |
| 2026-11-28 to 2026-11-29 | [Ambition audit](#ambition-audit) | How far do four absurd targets get, and what stops each one? | 4 tracks, 15 patches | Findings sent to existing maps and new issues. 7 of its issues pending |
| 2026-11-29 | [Guardrail value audit](#guardrail-value-audit) | What does each guardrail cost, and what is it worth? | 61 guardrails | Done (`dafcf56c`) |
| 2026-12-03 to 2026-12-04 | [Agent-text audit](#agent-text-audit) | Which agent-facing text helps, and does any of it harm? | 1,523 claims, 18 trial runs | Done (`56415d33`). Issues 49 to 52 pending |
| 2026-12-05 | [Architecture review](#architecture-review) | Where are the shallow modules and the leaks? | 8 candidates | No work record took its findings |

## 2. One problem, several audits

The audits rarely cite each other. Each problem below was found by two or more audits, or by one audit and another record. Section 4 gives the id scheme of each audit, such as B3, world-04, and U1. A *failing test* here is a test that an audit wrote, which fails while the bug exists.

### 2.1. The Trigger that fires followed `HashMap` order

- Found by: the state-machine sweep (B3), the invariant audit (world-04), the uncomplect audit (U1, the order half), and the ambition audit, which wrote a failing test. Fable decision D7 e (2026-11-10) let the fix go ahead before its ticket.
- Went to: [issue 14](../../issues/closed/14-bug-trigger-choice-follows-hash-order.md).
- On 2026-12-06: issue 14 was closed. Commit `5202a557` (2026-11-29) made Triggers follow the Character id order, then the file order. [Invariant ticket 01](../../wayfinder-maps/invariant-audit/issues/01-grilling-game-rules.md), which holds world-04, was still open with no answer.

### 2.2. The domain code reads the clock, so two added Rooms in one second share one id

- Found by: the state-machine sweep (B9), the uncomplect audit (U1, the clock half), the ambition audit (a failing test), and the agent-text audit. In the agent-text trials, two runs fixed the call site and left `Room::new_dynamic` reading the clock.
- Went to: [issue 05](../../issues/pending/05-bug-added-room-id-from-whole-seconds.md) and [issue 52](../../issues/pending/52-chore-the-domain-code-reads-the-clock.md).
- On 2026-12-06: both were pending. Issue 52 asks for a guardrail that bans the clock under `src/domain/`. The closed hex-comparison map had decided against a wider clock ban (C-31, in its `assets/conclusion.md`), and issue 52 does not mention that decision.

### 2.3. A World update writes the World row and the map row with no transaction

- Found by: the state-machine sweep, the invariant audit (storage-04), and the ambition audit, which wrote a failing test and a fix as a patch.
- Went to: [issue 08](../../issues/pending/08-bug-world-update-writes-the-map-outside-the-transaction.md) and [invariant ticket 07](../../wayfinder-maps/invariant-audit/issues/07-task-all-or-nothing-world-edit-and-reset.md). Both records describe the same defect.
- On 2026-12-06: both were open. The ambition audit's fixes for issues 08, 09, and 15 existed only as patches in its evidence folder.

### 2.4. The four one-line fixes of the invariant audit

- Found by: the invariant audit. Fable decision D7 e put all four fixes in [fable ticket 02](../../wayfinder-maps/fable-audit/issues/02-task-engine-fixes.md), change 10. The four findings are these:
  - world-04. The Trigger that fires follows `HashMap` order.
  - llm-07. A byte slice at index 500 panics a model call.
  - llm-08. A config error makes both Agents disappear without a message.
  - llm-04. An empty Message text reaches the provider.
- Went to: world-04 was fixed through issue 14 (`5202a557`). llm-07 was fixed through [Uncle Bob quality tools ticket 13](../../_closed/unclebob-quality-tools/issues/13-task-fix-error-body-slice.md) (`38ae6aa8`, 2026-11-29).
- On 2026-12-06: llm-08 and llm-04 were not fixed, and fable ticket 02 was open. Invariant tickets 01 and 06 had no answer for the two fixes made elsewhere.

### 2.5. One model call reads its Connection twice, and the second try follows every kind of error

- Found by: the uncomplect audit (U4 and U7) and the nuance audit (N13, in which each model call decides for itself whether to record and retry). Outside the audits, the weekly retro of 2026-11-04 found it too (R12, in its [ticket 05](../../wayfinder-maps/weekly-retro-2026-11-04/issues/05-grilling-product-fault-routes.md)).
- Went to: commit `1fa05a1c` (2026-11-28) shared the second try across the Agent calls, as [long-term memory ticket 20](../../_closed/long-term-memory-and-state/issues/20-retry-frame-and-refusal-cause.md). [Uncomplect ticket 07](../../wayfinder-maps/uncomplect-audit/issues/07-task-narrow-the-second-try.md) narrows the second try. [Nuance ticket 05](../../wayfinder-maps/nuance-audit/issues/05-grilling-model-calls-and-lists.md) chooses the policy.
- On 2026-12-06: uncomplect ticket 07, nuance ticket 05, and weekly retro ticket 05 were open.

### 2.6. The guardrail exemption lists held dead entries

- Found by: the guardrail correctness audit, the comment audit, the nuance audit (N32), and the uncomplect audit (U28). The comment audit found a TODO over `PATH_EXEMPT_PATHS` in `free_fn.rs`, and 2 of its 5 paths no longer existed. N32 found that a stale entry fails one list and not another.
- Went to: [issue 26](../../issues/pending/26-chore-dead-entries-in-the-guardrail-registers.md), [uncomplect ticket 12](../../wayfinder-maps/uncomplect-audit/issues/12-task-small-findings-batch.md), and [comment ticket 01](../../wayfinder-maps/comment-audit/issues/01-task-fix-the-four-bad-comments.md).
- On 2026-12-06: all three were open.

### 2.7. Old stored data stays readable, against the rule "no backward compatibility"

- Found by: the comment audit, which found about 10 comments that defend old-data paths, and the nuance audit (N02). N02 counted 11 migration steps that backfill old rows, and serde aliases that keep old keys readable.
- Went to: [comment ticket 03](../../wayfinder-maps/comment-audit/issues/03-research-backward-compatibility-paths.md), [comment ticket 04](../../wayfinder-maps/comment-audit/issues/04-grill-decide-each-compatibility-path.md), and [nuance ticket 02](../../wayfinder-maps/nuance-audit/issues/02-grilling-storage-and-data.md). The nuance map lists the sites that the two audits share.
- On 2026-12-06: all three were open.

### 2.8. Each Swipe row stores whole Character cards

- Found by: the state-machine sweep (B8), the uncomplect audit (U20), the fable audit (a "store the ids first" note in its `decisions.md`), and the architecture review, which cites U20.
- Went to: uncomplect ticket 13, which the owner moved to [Character and Persona editor ticket 01](../../wayfinder-maps/character-and-persona-editor/issues/01-grilling-stored-shape-of-the-swipe-state.md) on 2026-12-05.
- On 2026-12-06: that ticket and its build ticket 03 were open.

### 2.9. The generated structure index in `AGENTS.md`

- Found by: the skills and AGENTS.md audit, the retro bucket audit, and the agent-text audit. On 2026-10-23 the owner kept the index after the skills audit. On 2026-10-25 the retro bucket audit's decision D1 kept it again, recorded as Won't do 09. On 2026-12-04 the agent-text audit measured no gain from the index, which added about 8,500 tokens to every turn.
- Went to: commit `56415d33` (2026-12-05), which deleted the index and its four generator scripts. That commit supersedes D1.
- On 2026-12-06: [weekly retro ticket 04](../../wayfinder-maps/weekly-retro-2026-11-04/issues/04-grilling-tooling-trial-harness-target-dirs.md) (open) still named Won't do 09 as a decision in force. [Retro ticket 136](../../wayfinder-maps/retro-issue-bucket/issues/136-index-script-ignores-help.md) lost its cause in the same commit, but it was still open.

### 2.10. The cost of the guardrail tier

- Found by: the ambition audit and the guardrail value audit. The ambition audit's delete-half track left the tier, about 8,200 lines and 309 tests, to the owner. The guardrail value audit then judged 61 guardrails. It recommended keeping 37, making 5 quicker, replacing 11, and deleting 8.
- Went to: [issue 44](../../issues/closed/44-task-guardrail-value-audit.md) and [issue 45](../../issues/closed/45-task-apply-the-guardrail-value-audit.md), both closed with `dafcf56c` (2026-11-29).
- On 2026-12-06: the tier stayed. The architecture and guardrails binaries ran 268 tests in 9.2 to 11.0 s. At audit time, they ran 309 tests in 26 to 34 s.

### 2.11. The summary line on line 2 of each source file

- Found by: the comment audit and the nuance audit (N38). The comment audit found that 206 of 409 Rust summaries only restate the path. N38 found that the header rule and its exemptions disagree.
- Went to: commit `56415d33` (2026-12-05), which deleted the rule and its guardrail.
- On 2026-12-06: [comment ticket 06](../../wayfinder-maps/comment-audit/issues/06-grill-what-a-module-summary-says.md) had lost its premise, but it was still open.

### 2.12. `SettingsTestGuard` guards nothing

- Found by: the nuance audit and the agent-text audit. The nuance audit counted 104 uses of the guard and wrote "I don't know" about whether the tests need it (`nuance-audit/assets/candidates/forms-tests.md`, §10d). The agent-text audit deleted the doc rule that asked for the guard.
- Went to: [issue 49](../../issues/closed/49-chore-settings-test-guard-guards-nothing.md).
- On 2026-12-06: issue 49 was pending. Neither record links the other.

### 2.13. Typed text enters the prompt unescaped

- Found by: the fable audit (S6), which showed that a typed `</LastMessage>` closes a prompt block. The ambition audit widened the finding to every prompt layer.
- Went to: [fable ticket 02](../../wayfinder-maps/fable-audit/issues/02-task-engine-fixes.md), change 7.
- On 2026-12-06: fable ticket 02 was open.

### 2.14. A failed Job can leave no failure line

- Found by: the state-machine sweep (A2) and the invariant audit (gate-05). In A2, the write of the failure line itself fails. In gate-05, a Job that panics writes no line, so the status reads Ready.
- Went to: [issue 12](../../issues/closed/12-bug-failed-job-with-no-failure-line.md), which `5202a557` closed as a documented limit, and [invariant ticket 10](../../wayfinder-maps/invariant-audit/issues/10-task-failure-line-after-a-panic.md).
- On 2026-12-06: invariant ticket 10 was open, blocked by invariant ticket 03.

The fable audit also checked its own leads against the earlier records (`fable-audit/assets/leads/pass3-known-or-new.md`). Of 59 leads, a record already named 24, and 10 of those 24 were in the files of the state-machine sweep. Only 11 leads were new. Its story report found 16 of its 26 causes already recorded.

## 3. What waited on 2026-12-06

### 3.1. Decisions that wait for the owner

On 2026-12-06, 19 grilling tickets in audit maps waited for the owner, and none was resolved. Two more grilling tickets outside the audit maps held audit findings. In the table, "Can start" means that the ticket's `Blocked by:` line names no open ticket.

| Map | Ticket | Can start? |
|---|---|---|
| Invariant audit | [01 Game rules](../../wayfinder-maps/invariant-audit/issues/01-grilling-game-rules.md) | yes |
| Invariant audit | [02 runtime World validation](../../wayfinder-maps/invariant-audit/issues/02-grilling-runtime-world-validation.md) | no, after 01 |
| Invariant audit | [03 small product rules](../../wayfinder-maps/invariant-audit/issues/03-grilling-small-product-rules.md) | yes |
| Invariant audit | [11 story record writes](../../wayfinder-maps/invariant-audit/issues/11-grilling-story-record-writes.md) | yes |
| Uncomplect audit | [01 three product choices](../../wayfinder-maps/uncomplect-audit/issues/01-grilling-three-product-choices.md) | yes |
| Uncomplect audit | [02 configuration inside one generation](../../wayfinder-maps/uncomplect-audit/issues/02-grilling-configuration-inside-one-generation.md) | yes |
| Uncomplect audit | [03 reopen three earlier decisions](../../wayfinder-maps/uncomplect-audit/issues/03-grilling-reopen-three-earlier-decisions.md) | yes |
| Nuance audit | [01 agent rules](../../wayfinder-maps/nuance-audit/issues/01-grilling-agent-rules.md) | yes. It unblocks 02 to 05 |
| Nuance audit | [02 storage and data](../../wayfinder-maps/nuance-audit/issues/02-grilling-storage-and-data.md), [03 HTTP](../../wayfinder-maps/nuance-audit/issues/03-grilling-http.md), [04 tests](../../wayfinder-maps/nuance-audit/issues/04-grilling-tests.md), [05 model calls and lists](../../wayfinder-maps/nuance-audit/issues/05-grilling-model-calls-and-lists.md) | no, after 01 |
| Comment audit | [02 how strict is the target](../../wayfinder-maps/comment-audit/issues/02-grill-how-strict-is-the-target.md) | yes. It unblocks 05 and 06 |
| Comment audit | [07 comment-fixer detection](../../wayfinder-maps/comment-audit/issues/07-grill-comment-fixer-detection.md) | yes |
| Comment audit | [04 each compatibility path](../../wayfinder-maps/comment-audit/issues/04-grill-decide-each-compatibility-path.md) | no, after research ticket 03 |
| Comment audit | [05 enum variant doc guardrail](../../wayfinder-maps/comment-audit/issues/05-grill-enum-variant-doc-guardrail.md), [06 module summary](../../wayfinder-maps/comment-audit/issues/06-grill-what-a-module-summary-says.md) | no, after 02 |
| State-machine sweep | [06 behaviour and costly dispositions](../../_closed/state-machines-next/issues/06-grilling-decide-the-behaviour-and-review-the-dispositions.md), with about 10 open questions | yes |
| Metacognitive audit | [07 confirm the rule](../../_closed/metacognitive-audit/issues/07-confirm-vulnerability-and-derive-rule.md) | yes |
| Character and Persona editor | [01 stored shape of the Swipe state](../../wayfinder-maps/character-and-persona-editor/issues/01-grilling-stored-shape-of-the-swipe-state.md), with uncomplect U20 | yes |
| Weekly retro 2026-11-04 | [05 product fault routes](../../wayfinder-maps/weekly-retro-2026-11-04/issues/05-grilling-product-fault-routes.md), with uncomplect U4, U8, and U10 | yes |

Two of these tickets ask one question. Invariant ticket 03 holds gate-06: the mode, posture, or preset of a Game can change during a plain Job. Uncomplect ticket 02 holds U4 and U17, about the configuration inside one generation. The uncomplect overlap list (`uncomplect-audit/assets/overlap.md`) records that gate-06 is U17 and the second half of U4.

### 3.2. Build work that nobody started

This work had a decision, or needed none, and nobody had started it on 2026-12-06.

- **Fable audit.** The owner decided tickets 01 to 07 on 2026-11-10 and 2026-11-22, and none of them is blocked. [Ticket 01](../../wayfinder-maps/fable-audit/issues/01-task-security.md) holds a security defect found on 2026-11-10 at `b0c8fe41`. One request from any web page sends the environment API key to an address that the page chooses, because no route checks `Origin` or `Host`.
- **Invariant audit.** Task tickets 04, 06, 07, 08, 13, 14, 15, 17, and 18 have no open blocker.
- **Uncomplect audit.** Task tickets 10, 11, and 12 have no open blocker. Ticket 04 needs only a record repair (section 3.3).
- **Comment audit.** Ticket 01 fixes four comments, and other commits had already fixed two of them. Research ticket 03 has no blocker.
- **Nuance audit.** The repeat probes, tickets 06 and 07, have no blocker. Ticket 06 asks: "Before any change: which form do fresh agents take at each of the 14 high sites today?"
- **One-off issues.** 24 pending issues came from audits.
  - From the state-machine sweep: [05](../../issues/pending/05-bug-added-room-id-from-whole-seconds.md), [06](../../issues/pending/06-bug-overflow-guard-asks-for-a-one-token-answer.md), [08](../../issues/pending/08-bug-world-update-writes-the-map-outside-the-transaction.md), [09](../../issues/pending/09-bug-a-world-without-its-map-stops-the-seeding.md), [10](../../issues/pending/10-bug-games-list-order-docs-disagree.md), [11](../../issues/closed/11-bug-preview-send-loses-its-draft-game.md), [15](../../issues/closed/15-bug-a-refused-accept-on-a-deleted-game-raises-its-counters.md), [16](../../issues/pending/16-bug-world-posture-and-detail-saves-can-overwrite-each-other.md), [17](../../issues/closed/17-bug-dashboard-doc-omits-forget-points-priority-and-client-state.md), and [18](../../issues/closed/18-bug-a-refused-request-ends-the-pending-state-of-an-accepted-send.md).
  - From the guardrail correctness audit: [24](../../issues/closed/24-bug-guardrail-severity-is-not-wired-to-behaviour.md), [26](../../issues/pending/26-chore-dead-entries-in-the-guardrail-registers.md), and [27](../../issues/pending/27-note-guardrail-audit-claims-that-did-not-hold.md).
  - From the ambition audit: [30](../../issues/pending/30-feature-stream-the-narration-to-the-screen.md), [33](../../issues/pending/33-chore-land-the-ambition-audit-deletions.md), [34](../../issues/pending/34-bug-the-lib-tests-need-dev-dependencies-that-windows-does-not-get.md), [37](../../issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md), [39](../../issues/closed/39-question-release-send-when-the-narration-is-saved.md), [40](../../issues/pending/40-chore-keep-the-audit-properties-and-proofs-as-regular-checks.md), and [42](../../issues/pending/42-chore-the-other-deletion-ideas-of-the-ambition-audit.md).
  - From the agent-text audit: [49](../../issues/closed/49-chore-settings-test-guard-guards-nothing.md), [50](../../issues/closed/50-chore-no-test-that-autoplay-takes-clicks-while-checking-or-preview.md), [51](../../issues/pending/51-chore-the-posture-tests-do-not-check-the-request-the-browser-sends.md), and [52](../../issues/pending/52-chore-the-domain-code-reads-the-clock.md).

### 3.3. Records that were wrong or missing on 2026-12-06

Each record below disagreed with git or with another record, or did not exist. This page repairs none of them.

1. [Uncomplect ticket 04](../../wayfinder-maps/uncomplect-audit/issues/04-task-the-uncommitted-model-call-work-lands.md) was open with no answer. The work that it waits for is commit `1fa05a1c` of 2026-11-28, with parent `e42069cf` and 19 `.rs` files. Ticket 04 blocks ticket 05, and ticket 05 blocks tickets 06 and 07.
2. The [invariant audit map](../../wayfinder-maps/invariant-audit/map.md) called statechart-models tickets 14 and 15 open. The [statechart-models map](../../_closed/statechart-models/map.md) was closed, with all 16 tickets resolved.
3. Invariant tickets 01 and 06 had no answer for world-04 and llm-07, which were fixed through other records (section 2.4).
4. [Comment ticket 06](../../wayfinder-maps/comment-audit/issues/06-grill-what-a-module-summary-says.md) asked about a rule that `56415d33` deleted. Commits `56415d33` and `dafcf56c` fixed two of the four comments in comment ticket 01.
5. [Weekly retro ticket 04](../../wayfinder-maps/weekly-retro-2026-11-04/issues/04-grilling-tooling-trial-harness-target-dirs.md) named Won't do 09, which keeps the structure index, as a decision in force. `56415d33` deleted the index (section 2.9).
6. [Retro ticket 136](../../wayfinder-maps/retro-issue-bucket/issues/136-index-script-ignores-help.md) was open, but its own re-check of 2026-12-05 says that its cause can no longer happen.
7. The [state charts effort page](../work-streams/state-charts.md) counts 11 defect issues from the state-machine sweep. The records hold 14: the eleven, plus 08, 17, and 18.
8. Two audits had no work record. The agent-text audit keeps its trial data (1.2 GB) in `/workspace/evalruns/`, which no record owns. The report of the architecture review exists only at `/tmp/architecture-review-20261205-2114.html`.

## 4. The audits, one by one

Each entry has the same fields: When, Question, Method, Found, Outcome, On 2026-12-06, and Links. Short entries leave some fields out. Session ids are pi sessions. Paths are relative to the repo root.

### 4.1. The product and its code

#### State-machine sweep

- **When.** The owner asked for both scans. Scan 1 and the charting were on 2026-11-08, at `8b23151c`. The second scan was on 2026-11-09, at `8eb0b057`. No record names a session.
- **Question.** Which implicit state machines does the code have, and which disposition does each one get?
- **Method.** Five read-only scouts, one per area, worked from one brief ([`scan-brief.md`](../../_closed/state-machines-next/assets/scan-brief.md)). The lead session read the code behind the main claims. Then five scouts from another model family scanned again, with the same brief and no access to the first results ([`02-second-scan.md`](../../_closed/state-machines-next/assets/02-second-scan.md)).
- **Found.** The catalogue had 54 rows at charting, with ids A1 to G15, and 42 rows were in scope ([`catalogue.md`](../../_closed/state-machines-next/assets/catalogue.md)). The second scan added row B12, so the file has 55 rows. Defects among the rows:
  - B9. Two added Rooms in one second share an id.
  - C4. A prompt that still overflows asks for a 1-token answer.
  - B3. The Trigger that fires follows `HashMap` order.
  - B11. A refused accept on a deleted Game raises its change counters.
  - G1. One `sendPending` flag serves every sender.
  - B1 and B12. Two reads in two steps race with a write.
- **Outcome.** On 2026-11-09 the owner decided a rule with five dispositions. They are leave it, make it explicit in the code, a model-based test, a TLA+ model with a verify skill, and a diagram. A disposition other than "leave it" needs a code path that someone read, not an inferred one. The sweep filed 14 one-off issues. Commit `5202a557` (2026-11-29) closed issues 07, 12, 13, and 14.
- **On 2026-12-06.** The [map](../../_closed/state-machines-next/map.md) was open. Tickets 01 to 05 were resolved. Ticket 06, the owner's behaviour questions, was open, and every disposition that costs work waits on it. 10 of the 14 issues were pending.
- **Links.** [Effort: state charts and state machines](../work-streams/state-charts.md) tells the wider story. Sections 2.1, 2.2, 2.3, 2.8, and 2.14.

#### Invariant audit

- **When.** 2026-11-08, at `8b23151c`. The owner charted the map in three grilling rounds. No record names a session.
- **Question.** Which properties does the engine rely on but not enforce at every write path, and where should each one be enforced?
- **Method.** Six read-only scouts, one per theme: story, gate, world, llm, http, and storage. They used only grep and read, cited `file:line` for each claim, and labelled each finding VERIFIED or INFERRED. A coordinator merged and ranked the findings ([`REPORT.md`](../../wayfinder-maps/invariant-audit/assets/REPORT.md)).
- **Found.** 56 findings, 53 of them unique, with ids of the form `<theme>-NN`. The ranking put 18 in tier 1, 3 in tier 2, 4 in tier 3, and 27 in tier 4. The coordinator rejected one finding, http-07, as false. Examples:
  - gate-02. A request could write a Game other than the one its header check verified.
  - llm-01. A Quantifier answer that names Characters instead of ids empties the scene.
  - world-02. A World with no Scenario makes a Game that cannot be played.
  - gate-07. A refused reset stops the running Job and leaves an orphan Game.
- **Outcome.** On 2026-11-08 the owner decided that this map owns every finding, including the findings that other maps name. He also decided that each enforcement gets a test that fails without it. Ticket 05, one read of the active Game per request, was built in `bad465e2` and merged in `c106edbb` on 2026-12-05. The ambition audit added tickets 17 to 19.
- **On 2026-12-06.** The [map](../../wayfinder-maps/invariant-audit/map.md) was open, with 1 of 19 tickets resolved. Ticket 16, the outside rerun, is blocked by every other ticket. The audit has no evidence folder.
- **Links.** Sections 2.1, 2.3, 2.4, and 2.14.

#### Fable audit

- **When.** 2026-11-10, at `b0c8fe41`. On 2026-11-09 the owner asked for a test of the new model Fable 5.2. His only requirement was "Don't waste time on anything 'low value'". No record names the session. It is probably `01a1c227-ca5c-755d-9f32-a1b32e7f9ed6` (inferred from the commit and the opening request).
- **Question.** Does the engine do what it means to do, safely, and is it the right thing for a stranger to use?
- **Method.** The audit wrote five reports: engine defects, story damage, product and release, code lenses, and the development environment ([audit catalogue](../../wayfinder-maps/fable-audit/assets/audit-catalogue.md)). The agents ran fake model servers, three Autoplay trials, a mutation run, and a first start as a stranger. 32 questions went to the owner.
- **Found.** Each finding id starts with a letter for its report, such as E1 or S1. Examples:
  - E1. Any web page can make the engine send the environment API key to an address of its choosing.
  - E2. After Ctrl-C the port closes, but the process keeps calling the model until the Budget ends.
  - E4. A Narration that the model cut at its token limit reads "Ready".
  - E5. The story log renders `javascript:` links from model text.
  - S1. A World made from the form's own placeholder examples blanks the whole dashboard.
  - P6. A stranger cannot start, because `README.md` names no API key.
- **Outcome.** The owner made 31 decisions, recorded in [`decisions.md`](../../wayfinder-maps/fable-audit/decisions.md). He made D1 to D21 on 2026-11-10, and D22 to D31 on 2026-11-22. 14 decisions were put in place by a ticket, and 13 kept things as they were. Of the other four, one waits for a release, one waits for model credit, one is undecided, and one was housekeeping. The decisions became eight task tickets. Only ticket 08 was built: commit `dafcf56c` (2026-11-29) made the build journal record the first failed step.
- **On 2026-12-06.** The [map](../../wayfinder-maps/fable-audit/map.md) was open. Tickets 01 to 07 were open, and none was blocked. Evidence is in `~/.local/share/chronicler-evidence/fable-audit/` (80 MB).
- **Links.** [Mutation testing](mutation-testing.md) has its mutation run. Sections 2.1, 2.4, 2.13, and 3.2.

#### Uncomplect audit

- **When.** 2026-11-28, at `e42069cf` plus 19 uncommitted model-call files. The owner had installed the [uncomplect skill](https://github.com/joelhooks/skills/blob/main/skills/uncomplect/SKILL.md) that day. Session `01a21f9a-9b73-727b-9473-028ccdcc2bac`. Commit `d85268a5` added the skill and the map together.
- **Question.** Where does the code make one decision twice? For each case, what is the smallest move that separates the two copies, what does the move delete, and what fence stops a second copy from coming back?
- **Method.** One report per area, with the code quoted in each ([`REPORT.md`](../../wayfinder-maps/uncomplect-audit/assets/REPORT.md)). An overlap list compares each finding with every other open record ([`overlap.md`](../../wayfinder-maps/uncomplect-audit/assets/overlap.md)).
- **Found.** 29 findings, U1 to U29, in three groups. U1 to U10 can give a wrong result today. U11 to U20 are rules with several homes. U21 to U29 are smaller. Examples:
  - U4. One model call reads its Connection twice, so an edit between the two reads can size the prompt for one Connection and send it to another.
  - U7. The second try follows every kind of error, including a failed record write, a config error, an HTTP 4xx answer, and `AnswerTooLong`.
  - U16. No code reads the change counters per kind. Deleting them removes about 401 production lines, 1,257 test lines, and a 261-line spec.
  - U20. Each Swipe row stores whole Character cards.
- **Outcome.** The audit wrote 14 tickets. Ticket 13 moved to the Character and Persona editor map on 2026-12-05.
- **On 2026-12-06.** The [map](../../wayfinder-maps/uncomplect-audit/map.md) was open, with 1 of 14 tickets resolved. Ticket 04 was stale (section 3.3). The audit has no evidence folder, because the area reports quote the code.
- **Links.** Sections 2.1, 2.2, 2.5, 2.6, and 2.8.

#### Ambition audit

- **When.** Overnight from 2026-11-28 to 2026-11-29, on branch `long-term-memory-2` at `d0c84fc1`. Session `01a2244c-e8fa-711c-98b3-d3f3364ab150`.
- **Question.** How far does each of four absurd targets get, and what stops it? The targets were builds 100 times faster, half the code deleted, every bug fix turned into a property, and every invariant proved. The agent rules said: "A target that is not reached is a valid result. A target reached by cheating is a failed result."
- **Method.** Each track had a read-only scout, an experimenter in its own locked worktree, an Opus reviewer, and a fixer. The reviewer undid the fixes and reran the proofs and the timings. One codemode script drove 13 subagent calls and 4 scouts ([`README.md`](../../issues/assets/ambition-audit-2026-11-28/README.md)).
- **Found.** No target was reached, and each one stopped at a structural cause.
  - The faster-builds track stopped at the machine-wide build slot. On 2026-11-28, 186 runs waited 17,186 s for the slot and spent 9,794 s in their steps.
  - The delete-half track deleted 824 lines. 77 % of the Rust code is test code, and each of the 590 spec scenarios needs a test.
  - The bugs-to-properties track turned 5 of 53 real fixes into properties.
  - The invariants track proved 3 of 60 invariants with Kani, found 9 broken, and left 26 unchecked, because Kani fails at about 3.7 GB of memory.
  - Five open bugs gained failing tests: issues 05, 08, 09, 14, and 15.
- **Outcome.** On 2026-11-29 the owner answered its questions (commit `22ffc107`). He sent every finding to existing maps or to new one-off issues, instead of charting a new map. The findings went to these records:
  - one-off issues 30 to 34, 37, 39, 40, and 42
  - fable tickets 02, 06, and 07
  - invariant tickets 04, 05, 07, 11, and 17 to 19
  - long-term memory ticket 21

  The build slot finding went to [retro ticket 129](../../wayfinder-maps/retro-issue-bucket/issues/129-build-slot-has-no-order.md), then to [issue 54](../../issues/closed/54-test-runs-leave-the-build-slot.md) and [issue 55](../../issues/closed/55-the-build-slot-serves-its-waiters-in-order.md). Both issues closed on 2026-12-06. [Effort: build and test speed](../work-streams/build-and-test-speed.md) tells that story.
- **On 2026-12-06.** On 2026-11-29 all 15 patches still applied at `8e1f2c77`. Evidence is in `~/.local/share/chronicler-evidence/issues/40/ambition-audit/` (16 MB). The saved C4 proof (N=3) cannot reproduce the N=5 result that the report claims.
- **Links.** Sections 2.1, 2.2, 2.3, 2.10, and 2.13.

#### Architecture review

- **When.** 2026-12-05, at `06375654`. Session `01a24800-fd5a-7575-9d18-a2fcba6793de`, which used the `improve-codebase-architecture` skill.
- **Question.** Where are the shallow modules and the leaks, and which deepening comes first?
- **Method.** Three read-only scouts each read one area. The areas were the generation core, the storage and domain code, and the HTTP, bootstrap, and LLM code. The lead session checked the key claims by hand and against the uncomplect audit.
- **Found.** 8 candidates, 6 marked "Strong" and 2 marked "Worth exploring". It also listed 6 smaller candidates and 6 areas that it judged deep enough. The first recommendation was one author for the sentence of a failed answer.
- **Outcome.** No work record took the findings. In the session, the owner said that he did not want to be distracted "unless it would have a strong effect long term". The session moved on to the [Character and Persona editor map](../../wayfinder-maps/character-and-persona-editor/map.md). The scouts' notes were then used to check the claims of that map, and 7 claims were corrected.
- **On 2026-12-06.** The report existed only at `/tmp/architecture-review-20261205-2114.html`, and the scout notes only in the git-ignored `tmp/arch-review/`. Neither is in git.

#### Deletion audit

- **When.** 2026-10-03. Session `01a0ff7f-cae4-772e-b68d-461d241edff0`.
- **Question.** Which modules in `src/` fail the deletion test of `/codebase-design`?
- **Method.** Five read-only scouts read five slices of the code, and the lead session ran shell scans. The owner had to say twice: "Do not literally delete anything … Only generate a report in tmp/".
- **Found.** About 67 dead re-export lines, about 11 dead functions and fields, 7 split concepts to merge, and 5 wrappers with one caller to inline. One of the dead functions was `validate_loaded_data`, which nothing called.
- **Outcome.** Commit `11c29711` made the changes the same day, as Phase 5 of a dashboard plan. `git show 11c29711:docs/plans/dashboard-ui-updates-followups-plan.md` prints the plan. The report in `tmp/deletion-audit/` was lost.

### 4.2. Rules, comments, and agent-facing text

#### Plans audit

- **When.** 2026-08-12. Session `019ff7a8-12d1-700f-b0eb-1530ced86051`.
- **Question.** After a big refactor, which plans in `docs/plans/` were still valid, which were useless or made no sense, and which needed updates?
- **Outcome.** Commit `4723449a` deleted 12 plans and added 8 rewritten plans with names that end in `-revised`. The owner gave his reason to rewrite them instead of editing them: "Updating them in place would surely end up with a completely messed up plan". The audit file `tmp/plan_audit_final.md` was lost.

#### Skills and AGENTS.md audit

- **When.** 2026-10-18 to 2026-10-23. Session `01a14ece-01c4-701d-9569-fcd73a1d7381`.
- **Question.** Do `AGENTS.md` and each skill meet five criteria that the owner pasted in? The criteria covered line limits, depth, personas and urgency, and execution safety. Later in the session, the owner asked the agent to "consider the bitter lesson on these changes".
- **Outcome.** Commit `44eac750` deleted nine skills, rewrote three, and added test-hygiene guardrails. The owner kept the structure index in `AGENTS.md`. He wrote: "Skip the STRUCTURE change, keep it in AGENTS.md for now". The commit is the only record.
- **Links.** Section 2.9.

#### Glossary audit

- **When.** 2026-10-23. Session `01a16ad0-4118-77ca-953f-4e6a55b9009e`.
- **Question.** What in the code goes against `CONTEXT.md` and its avoid list, what should be added, and what is inconsistent?
- **Found.** The audit found that "most of the confusion comes from `CONTEXT.md` itself". It named avoided words that other entries use, terms with no entry, entries that disagree, and one wrong behaviour sentence.
- **Outcome.** Commit `253259b1` (2026-10-25) rewrote `CONTEXT.md` as 35 entries in two sections. The same commit aligned the code, the product text, and the docs with the new glossary, for example Character in place of NPC. `git show 253259b1:docs/plans/glossary-alignment-plan.md` prints the plan. The audit files were lost.

#### Nuance audit

- **When.** A pilot started on 2026-11-11. The report is dated 2026-11-22, at `dad238e1`. Session `01a1cd0a-0443-72e6-aec4-9b956f34f61e`.
- **Question.** Where can an agent take two or more defensible ways to do a recurring job, with no build check to choose between them? What does a wrong choice cost?
- **Method.** A pilot on 202 blocks of text at 23 sites, then a breadth-first pass over the repo, then a second reader ([`report-2.md`](../../wayfinder-maps/nuance-audit/assets/report-2.md), [`sites-2.md`](../../wayfinder-maps/nuance-audit/assets/sites-2.md)).
- **Found.** 44 sites, N01 to N44, with 14 high, 24 medium, and 6 low. Examples:
  - N01. The World handler uses a default for a value that is absent, and the Games handler refuses the same value.
  - N02. Old stored data is kept readable, migrated, or wiped, case by case.
  - N04. A new `.expect()` has five ways to switch off the panic rule.
  - N14. The after-plan skills tell agents to update older code to a new pattern, with no rule for when to stop.
  - N15. `AGENTS.md` says "Do not commit without explicit approval", and `simple-after-plan` says "Then commit". Both texts still said so at `7c448716`.
- **On 2026-12-06.** The [map](../../wayfinder-maps/nuance-audit/map.md) was open, with 0 of 8 tickets resolved. No high site had an intended reading yet. Evidence is in `~/.local/share/chronicler-evidence/nuance-audit/`. Its second snapshot is gone, so `verify_sites2.py` cannot run again from the evidence. `git show dad238e1:<path>` gives the same files.
- **Links.** Sections 2.5, 2.6, 2.7, 2.11, and 2.12.

#### Comment audit

- **When.** 2026-11-21. Session `01a1fb9e-4a4c-77fa-ba72-2fb5272cbacb`. No commit is named. The audit read the working tree of that day.
- **Question.** Which comment blocks are tautologies, excuses, stale, or real decision records, and what do the comment rules, the guardrails, and the comment-fixer skill do about them?
- **Method.** A script split the repo into 3,454 comment blocks. Ten subagents labelled about 350 blocks each. DeepSeek failed every chunk, so the final labels came from GLM and Qwen. The lead session ran a keyword sweep and a reference sweep, and checked a hand sample ([`REPORT.md`](../../wayfinder-maps/comment-audit/assets/REPORT.md)).
- **Found.** The labels were Tautology 173, Excuse 2, Stale 2, Decision Record 840, and Other 2,437. A hand sample put the real decision records at 550 to 600, so about one Decision Record label in three was wrong. 42 enum-variant docs restate the variant name, because a guardrail forces a doc on each variant. The comment-fixer skill skips `.toml` files and has no check for stale references.
- **On 2026-12-06.** The [map](../../wayfinder-maps/comment-audit/map.md) was open, with 0 of 8 tickets resolved and no rule decided. Evidence is in `~/.local/share/chronicler-evidence/comment-audit/comment-audit-Nov/`. Ticket 06 had lost its premise (section 3.3).
- **Links.** Sections 2.6, 2.7, and 2.11.

#### Agent-text audit

- **When.** 2026-12-03 to 2026-12-04, at `0aebe1a9`. Session `01a23e18-6c76-7797-989e-ae5441d76198`.
- **Question.** Which agent-facing text helps an agent, and does any of it harm?
- **Method.** Six passes split 202 files into 1,523 claims and gave each claim a class: restates 329, enforced 383, enforceable 229, judgement 375, process fact 179, and stale 28. Then a pre-registered trial compared three versions of the repo, each an orphan commit: the full text, the domain docs only, and a minimal root file. Probes and three blinded judges scored 18 headless runs ([`RESULTS.md`](../../issues/assets/agent-text-audit-2026-12-04/RESULTS.md)).
- **Found.** No text was harmful. The median scores were 9.75, 9.75, and 10.0, so both pre-registered rules failed. Each rule needed a gain of 2.0 points. No full-text run opened a process doc or loaded a skill, so the trial measured only the text that every turn loads. A second trial found that the generated structure index gave no gain.
- **Outcome.** The owner decided each part by hand. Commit `56415d33` (2026-12-05) made the cuts. It shrank the root `AGENTS.md` from 29.5 KB to 3.7 KB, deleted the structure index and the line-2 summary rule, and added gate checks for the mechanical rules. Four follow-up issues came from it, 49 to 52.
- **On 2026-12-06.** No map or issue owned the audit. Its records were only in `work/issues/assets/agent-text-audit-2026-12-04/`, and its trial data (1.2 GB) was in `/workspace/evalruns/`.
- **Links.** Sections 2.2, 2.9, 2.11, and 2.12.

### 4.3. The build and the guardrails

#### Retro bucket audit

- **When.** 2026-10-25, at `253259b1`. No record names a session.
- **Question.** Of the 66 open tickets of the retro bucket, does the proposed fix change what the next agent does? The record is [`audit.md`](../../wayfinder-maps/retro-issue-bucket/audit.md).
- **Method.** One read-only pass sorted the tickets into five fix classes: mechanical, wrong prose, output request, vigilance rule, and model slip. Each class got a verdict on whether that kind of fix works.
- **Found.** Tickets went stale faster than anyone handled them: 10 of 85 went stale before anyone acted. Prose did not change behaviour where the repo had tried it. A rule that two retros accept and nobody applies shows that the problem costs little.
- **Outcome.** 30 tickets closed. The owner made decisions D1 to D5 on 2026-10-25. D1, which kept the structure index, was superseded on 2026-12-05 (section 2.9).
- **On 2026-12-06.** Of the tickets that the audit left open, only 23 and 35 were still open. Commit `4c4ec91e` published the audit and deleted its triage record.

#### Guardrail correctness audit

- **When.** 2026-11-28, re-checked at `e42069cf`. Commit `d85268a5` added its issues together with the audit maps. The audit has no report and no map, only one-off issues.
- **Question.** Do the guardrails fire correctly?
- **Found.** Three findings held:
  - Nothing reads the warning severities ([issue 24](../../issues/closed/24-bug-guardrail-severity-is-not-wired-to-behaviour.md)).
  - Two doc rules disagree about a test file anchor ([issue 25](../../issues/closed/25-bug-two-doc-rules-disagree-about-a-test-file-anchor.md)).
  - Two exemption entries are dead ([issue 26](../../issues/pending/26-chore-dead-entries-in-the-guardrail-registers.md)).

  Five claims did not hold ([issue 27](../../issues/pending/27-note-guardrail-audit-claims-that-did-not-hold.md)). All five came from reading code without making the rule fire.

#### Guardrail value audit

- **When.** 2026-11-29, at `bfe5da9a` with uncommitted changes. The owner asked the agent to "think about the slower guardrails, what value they are and whether they can be replaced with something else that would be quicker".
- **Question.** For each guardrail, what does it cost, what has it caught, what does it protect, and is there a cheaper replacement?
- **Method.** A read-only audit wrote [`audit.md`](../../issues/assets/44-guardrail-value-audit/audit.md), and a scout measured the cost of the guardrail step. The audit made each rule fire before it judged the rule.
- **Found.** Most of the step's time went to repeated parsing, not to checks. Value did not follow the cost. The rule that caught the most, long comment runs, took less than 0.5 s. Four arch-lint rules, part of a 4.60 s step, never fired in any session. Four rules tied code to folder names.
- **Outcome.** The audit recommended keeping 37 guardrails, making 5 quicker, replacing 11, and deleting 8. Issue 45 applied it in `dafcf56c` (2026-11-29).
- **Links.** Section 2.10.

### 4.4. Audits inside closed maps

These smaller audits sit inside closed maps of the old layout. Their records are history.

| Record | Date | What it found |
|---|---|---|
| [Dashboard test audit](../../_closed/dashboard-ui-review/assets/test-audit/specs.md) | 2026-09-29 | 146 scenarios declared and 146 covered. It fed tickets 31 to 34 of that map, all resolved. |
| [Browser harness audit](../../_closed/ui-verification-redesign/assets/harness-audit.md) | after 2026-09-13 | Of 26 browser tests, 13 checked behaviour that only a browser can show. `POST /worlds/:key/posture` had no HTTP test at all. |
| [Inherent impl locality audit](../../_closed/inherent-impl-locality/issues/02-run-audit-and-confirm-violation-set.md) | no date | Closed without a run, because the trial in ticket 01 already gave the set of 27 violations. It recorded three differences from the manual scan, among them two types that the scan missed. |
| [Codebase audit partition](../../_closed/test-strategy-execution/issues/10-partition-codebase-audit.md) | no date | Split the audit of 1,177 tests by component and intent, into tickets 16 to 19. Tickets 18 and 19 closed as won't-do on 2026-10-25. |

## 5. Related work that is not an audit

These records review the code or the ideas, but they do not ask one question and report findings. This page leaves them out.

- [Conceptual integrity](../../wayfinder-maps/conceptual-integrity/map.md) and [reframe](../../wayfinder-maps/reframe/map.md), both open. On 2026-12-03 they replaced the [code concepts](../../_closed/code-concepts/map.md) map, which is closed.
- [Comparison research](../../wayfinder-maps/comparison-research/map.md), open. It decided 191 ideas from two comparison pages, and its overlap list cites the state-machine sweep.
- The closed dashboard UI reviews, `work/_closed/dashboard-ui-review/` and `work/_closed/dashboard-ui-review-phase2/`.
- The mutation runs ([Mutation testing](mutation-testing.md)) and the [Uncle Bob quality tools map](../../_closed/unclebob-quality-tools/map.md) ([Effort: test quality](../work-streams/test-quality.md)). Neither calls its work an audit.
