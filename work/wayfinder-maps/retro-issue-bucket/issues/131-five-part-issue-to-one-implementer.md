# A five-part issue goes to one implementer, which runs 93 minutes with three compactions

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

When must the coordinator split a ready issue into slices (the slice mode of `/simple-after-plan`) instead of giving it to one implementer?

## Context

Source: `/retro` 2026-11-29, the chief-of-staff session of [issue 45](../../../issues/closed/45-task-apply-the-guardrail-value-audit.md); implementer session `327c0e75-53e0-4b81-b142-455d19d09880`.

- **known** Issue 45 had five parts (delete 9 rules, move 10, delete import ordering, fix form-field safety, speed work) and an outside check across all of them. The coordinator gave all of it to one `strong-implementer`.
- **known** The run took 93.6 minutes and 226 turns, cost $14.07, reached the 200k peak context, and was compacted 3 times. It waited 586 s in total for the build slot.
- **known** The result was good: the full gate passed, and the two code reviews found no missing requirement. The reviews still found 10 smaller faults, fixed by a second implementer in 8 minutes.
- **inferred** Each compaction risks losing the decisions of the brief. Five commits, one per part, would also have given the owner smaller diffs to read.
- `/simple-after-plan` has a slice mode, but nothing says when to use it ("when the plan or the owner asks for it").

## Options to decide

- **A.** A rule in `/simple-after-plan` or the chief-of-staff skill: an issue with more than about three independent parts goes out in slices, one commit each.
- **B.** The plan review (`/improve-ai-plan`) proposes the slices, and the issue lists them.
- **C.** Nothing: one run cost less coordination than five, and the result held.
