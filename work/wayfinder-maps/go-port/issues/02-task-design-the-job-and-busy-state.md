# Task: clean-room design of the Job and the busy state (D1)

Type: task
Status: resolved
Blocked by: 01

## Question

Does the Go version do what slice D1 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block D1. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** The clean-room design of the Job, the busy state, the failure line and the failure messages, with Autoplay and Draft. Its spec is a TLA+ model in spec words plus the spec scenarios. Model 1 is part of the result.
- **Steps:** section 3.2, steps 1 to 9. **Judging:** section 3.4, design (a). **Seats:** section 3.5.
- **Owner stops** (section 3.6): the sign-off of the spec, one `/lplan` round on the gap list, the choice of the target design, and any TLC counterexample that shows a gap in the specs.
- **Done when:** TLC passes model 1; the leak check finds 0 Rust names in the spec, the model and the prompts; each design is scored by section 3.4; the owner chose the target design; the target design is a section of `docs/design.md` in the Go repo; the list of differences from the first slice (step 9) is in the Answer. It is the work of ticket 04.
- Do not run it at the same time as a slice that changes Job or storage code (section 3.1).

## Done when

The done-when of block D1 holds. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

Done on 2026-12-20. The owner approved the target design on 2026-12-20, after he asked how it differs from the Rust design and whether one engine lock blocks two Games at once. The coordinator proposed to drop the separate sign-off of the spec, because every rule is today's behaviour from `docs/specs/`. The owner did not object. Merged into the Go repo's `main` as `9d3db7d` (branch `go-port/02-d1-interface`).

- **The spec and the model:** spec version 4 (R1 to R43, Q1 to Q7, gaps G1 to G40) and `JobBusy.tla` with 9 configurations, all passing. The live copy of the spec is now `models/d1/spec.md` in the Go repo. [`assets/d1/spec.md`](../assets/d1/spec.md) is the archive.
- **The target design:** [`assets/d1/target-design.md`](../assets/d1/target-design.md), written into section 7 of the Go repo's `docs/design.md` without the judging history. Base: design B (Opus, branch `go-port/02-d1-judge-opus`, package `jobs`), with design A's single engine lock.
- **The judging:** [`assets/d1/judging/README.md`](../assets/d1/judging/README.md). The suite has 157 scenarios. A (DeepSeek) and B (Opus) pass 147 each, with 0 races. B has 0 logs refused by TLC and A has 1. Their failures are rules added after they were written. C (GLM) does not build as delivered. The blind reading ranked B, A, C.
- **Differences from the first slice:** [`assets/d1/compare-slice1.md`](../assets/d1/compare-slice1.md): 29 call sites of `busy` and `job` (16 production, 13 test), and a 9-step order that keeps the build green. It is the work of ticket 04.
- **Spec scenarios:** the suite's scenarios are named by rule (R<n>), not by `docs/specs` scenario. 22 new scenarios came out of the gap work, in Rust `docs/specs/` (branch `issue-104/busy-state-gap-scenarios`, merged as `23fe9eb1`). Ticket 04 must give every rule a test or a written reason.
- **Go lines:** the plan guessed 0 production lines (docs and a model). The merge adds 839 production lines (the `jobspec` interface), 5,810 lines of test kit (`jobkit`, `jobsuite`, `jobtlc`, `jobflows` and the rest), 152 test lines, 1,455 model lines and 102 log lines. No engine is merged yet: ticket 04 brings design B.
- **Gate:** 35 s warm with the browser tests (trace validation 6 s).
- **Departures:** Opus wrote at thinking `high`, not the owner's `xhigh`: at `xhigh` it spent its whole output limit on thinking. The owner's 15 rulings on G1 to G15 changed the model once (the opening Retry runs the Quantifier).
- **The group (i) tickets read:**
  - fable-audit 03: D8 a (the note under a cut Narration) is out of scope (G6, §7). D9 (a Retry of the opening is not analysed) is reversed by the owner's ruling of 2026-12-19: the opening Retry runs the Quantifier (G5, R14).
  - invariant-audit 03: rule 1 (a settings change during a Job) became R26: a Job reads its settings once, at its accept. Rule 5 (a panic) became R40, the internal-error line. Rules 2 to 4 are outside the Job.
  - invariant-audit 10: R40. Rust already writes the line (failure_display 19 and 27).
  - invariant-audit 13: gate-03 (lock order) has no counterpart in Go, which has one engine lock and an observer that must not call back. gate-01 (the active pointer) and gate-04 (one server process for each database) are out of scope of the spec (§7). gate-04 is input to ticket 03.
  - nuance-audit 05: N13 (what a bad answer becomes) became the rows of R37 and the health rules of R39. Retries sit behind the Model port. N05 (a new preset type) is outside the Job.

