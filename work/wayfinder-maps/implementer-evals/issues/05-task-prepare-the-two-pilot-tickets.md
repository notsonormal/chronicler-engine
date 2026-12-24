# Prepare the two pilot tickets

Type: task
Status: resolved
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

## Answer

A past ticket needs one clear reading, tests that talk to the running program, and proof with right and wrong solutions. Both pilot tickets now have that. They are in `/workspace/implementer-evals/tickets/`, and the `README.md` there says how to add one. All results are from 2026-12-24.

| | Routine: `opening-scenarios` | Hard: `first-run-without-key` |
|---|---|---|
| Ticket | [issue 81](../../../issues/closed/81-feature-multiple-starting-scenarios-as-opening-swipes.md), several starting scenarios for a World | `simplify` ticket 07, a first start without an API key |
| Start commit | `e623e801` | `e70a1419` |
| Hidden tests | 13 | 15 |
| Start commit passes | 2 | 5 |
| Old solution passes | 13 | 15 |
| Lazy solutions pass | 11 (Retry forgotten), 9 (only the text changes) | 8 (only the words change) |
| Repo's own full gate, start commit and old solution | passes on both | passes on both |
| Outside check | Gemini 4 Neon medium, 13 of 13 | Sonnet 5.6 high, 15 of 15 |

1. **The overflow guard is not used.** Its text asks the engine to refuse every prompt over the input limit. The browser tests play in a window of 4,096 tokens, where a normal prompt is over that limit, so they need such a prompt to go out with a shorter answer.
   - The "full fix" of run `67ea8bdd` failed the browser tests in four of four runs. The trial of 2026-12-04 ran its gate without them, so nobody saw this.
   - The "partial" fix passed all 44 browser tests in three of four runs. One test timed out in the first run. `main` refuses in the same place since `a9c91fc2`.
   - A model would count as wrong for following the ticket. So the count of "two partial fixes" in the Context above was a wrong reading.
2. **The hidden tests accept other designs.** Sonnet chose another folder, another flag and other words than the old solution, and passed. No hidden test had to change after the outside check.
3. **The existing tests that a solution may change** are listed in each `ticket.toml`.
4. **The outside check used the copy with older history**, not a copy with one commit. The owner chose that copy in [ticket 04](04-task-seal-a-run.md), after this ticket was written.
5. **Preparation time.** About 25 minutes of an agent's work for each ticket, with the shared test kit in the first one. Then about two and a half hours of machine time for both, mostly builds and waiting. Ten more tickets are realistic. Finding tickets with one clear reading is the part that can fail.

**What this says about the pilot.** Both models passed every hidden test in their first attempt. These two runs do not count as results, but they are a warning: the hidden tests alone may not separate the settings, and the review may have to.

**For the runner (ticket 07):** its Context has the lessons on waiting time, browser tests and test loading. Evidence: `~/.local/share/chronicler-evidence/implementer-evals/pilot-ticket-checks/`.
