# Prepare the two pilot tickets

Type: task
Status: claimed
Blocked by: —

## Question

What does a past ticket need before any right solution passes its hidden tests and a wrong one fails?

## Context

- **Proposed tickets.** Take others if these turn out to be unusable, and say why.
  - **Routine:** [the overflow guard](../../../issues/closed/06-bug-overflow-guard-asks-for-a-one-token-answer.md). It has the most preparation done, from the trial of 2026-12-04:
    - Start from condition A of that trial, `/workspace/evalruns/_conditions/443409b4.git`. That commit holds the ticket without its later hints about tests.
    - The hidden tests are in [`probe_06_overflow_guard.rs`](../../../issues/assets/agent-text-audit-2026-12-04/probe_06_overflow_guard.rs). All nine runs passed them, but two had made only a partial fix.
    - [`token_budget_one_token_over.rs`](../../../issues/assets/agent-text-audit-2026-12-04/token_budget_one_token_over.rs) catches the partial fix. It is a unit test of one internal function, so it can refuse a right fix in another place. Check the same case over HTTP.
    - The ticket was closed without a merged fix of its own. Use the full fix of run `67ea8bdd` as the old solution (`/workspace/evalruns/scored/runs/67ea8bdd/diff.patch`). `reference_fix.patch` is only a partial fix, so it must fail.
  - **Hard:** `simplify` ticket 07, a first start without an API key, from commit `e70a1419`. Its work is `55df0e9f`, `c3aa1413` and `ccda75c8`. The ticket names the problem and not the solution, and the results show in the running program and in `README.md`. It moves the test World out of the normal data, so some tests that the repo already had must change. Say which.
- **Hidden tests must not copy the old solution.** The tests that came with a ticket often use names, element ids or helpers that the old solution invented. A hidden test checks only what the ticket asks for. Prefer tests that talk to the running program over HTTP: a change of internal names does not break them, and most would also work for Go.
- **The brief is the same for every model.** It gives the ticket, what a normal brief for the role gives, and no hint at the solution. It says that nobody can answer questions. Leave out steps that only a coordinator can do, such as merges and reviews by sub-agents.
- **What the hidden tests cannot check** goes in a short list for the reviewer, taken from the ticket.

## Done when

For each of the two tickets:

1. A folder holds the start commit, the brief, the hidden tests, the commands that run them, and the list for the reviewer. Nothing outside this folder knows that the ticket is a Rust ticket.
2. The hidden tests fail on the start commit and pass on the old solution. The tests that the repo already had pass on both.
3. **The outside check:** a model that has not seen the old solution or the hidden tests builds the ticket from the brief, in a copy with one commit and no remote. Where a hidden test refuses its work, the ticket text decides who is wrong. Correct the test if the ticket allows the work.
4. A lazy solution, which hides the problem and does not solve it, fails.
5. The answer records how long the preparation took. That decides how many more tickets are realistic.

## Not in scope

- The other tickets of the set. They come after the pilot.
