# Task: build the mutation command

Type: task (AFK)
Status: open
Blocked by: —

## Question

Build a `build.py` command that runs mutation testing in two forms: on the functions the branch changed (at review time), and over all production code (unattended, about once a month). It lists survivors for the author to fix or mark accepted. It never stops the build.

## Context

Owner decisions in [ticket 06](./06-grilling-mutation-testing-value.md) round 3 (2026-11-29): option C (review-time run on changed functions, plus a periodic full run), never a gate. The setup that worked for 22 hours is in [ticket 11](./11-research-full-mutation-run.md): a locked linked worktree, a `cargo` shim that holds the build slot per mutant, nextest over lib + `storage`, `bootstrap`, `http`, `llm`, `--fail-fast`, and a timeout long enough for slot waits. Coordinator decision: leave out code whose survivors are low value (`Debug` impls, log-only functions, the mock provider), about 30 % of ticket 11's survivors. The run rules come from ticket 07.

## Done when

- The changed-functions form lists the survivors of a branch against `main`; the full form reproduces ticket 11's counts within noise on the same commit.
- An accepted survivor is marked in the code or in one config file, with a reason.
- `AGENTS.md` and the guardrails doc name the command and say it is never a gate.

## Decided in the follow-up grilling (2026-11-29)

- The after-plan workflow runs the changed-functions form on every effort that touches production code in `src/`.
- Each survivor gets a test that catches it or an accepted mark with a reason; the workflow does not finish while a survivor has neither. The build never fails on it.
- The full run starts only when the owner asks; an agent starts it in a worktree.
- The run rules are [ticket 07](./07-grilling-mutation-shared-tree-safety.md)'s Answer. The worktree goes where `AGENTS.md` puts linked worktrees (`/workspace/worktrees/chronicler-engine/<name>`), not under `tmp/` as ticket 11's did.
- Coordinator: accepted survivors live in one config file with a reason per entry (no attribute, no new crate); runs leave out `Debug` impls, log-only functions and the mock provider.

## Decided in the second follow-up round (2026-11-29)

- Order of work: ticket 13, then this ticket, then tickets 14–18, which prove their tests with this command.
- Place in the after-plan workflow: after the code-review fixes; one run per effort over every production function the effort changed, also for an effort built in several slices (a survivor fix then lands in a follow-up commit).
- No limit on run length; the run goes on unattended while the other workflow steps run, and only the survivor fixes wait for it.
- A full run the owner asks for is handled like ticket 11: scouts sort the survivors, missing tests become task tickets, low-value survivors get accepted marks.
- Coordinator: a review-time run starts its worktree at the last commit and copies in only the effort's changed files; an effort that changes no production function gets no run.
- Builds (owner, option B, settling a conflict between "before the full build" and "in parallel"): the full build runs while the mutation run goes on; when survivors needed new tests, `python build.py --no-browser` runs once more at the end to check them.
- **known** The ticket 11 run left 9 game servers (`target/debug/chronicler_engine --world test … --port 30xx`) running from its worktree after it ended; a mutant can break a server's shutdown. The command must stop the servers its run started before it removes or reuses the worktree.
