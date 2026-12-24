# Build: the Go gate keeps its own log and its run times

Type: build
Status: open
Blocked by: —

## Question

Can an agent find the output of a gate run, and can the owner see how long the gates really take, without a search through session logs?

## Context

- **Why.** [the audit](../../../wiki/reports/test-and-trial-audit-2026-12-23.md) had to read sessions to time the Go gate, because it keeps no history. The accepted figure of 171 s has no trace validation. The five full passes on the evening of the merge took 261 to 415 s, and most changes on `main` start trace validation.
- **Each agent sends the output to a file by hand.** On 2026-12-23 one file was outside `tmp/`. It counted as a changed input of the reused steps, so their passes were not stored. One other run never started, because `tmp/` did not exist.
- **What exists [K, Go `ad4735d`].** `scripts/gate.sh` runs itself again inside `scripts/gate_slot.py` (`scripts/slot.py` knows the wait). `step` times each step. `scripts/gate_reuse.py` stores passes under the user's cache folder and leaves `tmp/` out of its keys.

## Plan

1. The gate writes all its output to its own file in `tmp/`, creates the folder, and prints the path first. The output still goes to the terminal. A few of the newest logs stay, and older ones go.
2. Each run ends with one record in one file for the whole machine, in the cache folder. So a removed worktree does not take its history with it. A record holds: the time, the checkout, the commit and whether it had changes, the kind of gate, the result, the failed step, the seconds waited for a slot, the seconds of each step, and which steps were reused or skipped.
3. One small command prints the median and the range of the passed full gates, with and without trace validation, and the count of failures by step.
4. Update `ENVIRONMENT.md` and the gate line of `AGENTS.md`.

## Not in scope

- A faster gate, and a check that fails on a slow gate.
- The history of the Rust gate.

## Failure modes

- **The log or the record cannot be written.** The gate warns, and its result does not change.
- **The gate is stopped by a signal.** It still ends all its processes, exits with the same code as today, and writes a record that says so. A pipe to a second program can break this, so test it.
- **Two gates end at the same time.** Both records are whole.

## Done when

1. A passed, a failed and a stopped run each leave a log and a correct record. A pass is reused on the next run while the log exists.
2. The time of each step in the record equals what the gate printed.
3. `public_check.sh` and the full gate pass, and the owner has approved the merge.
4. The Answer says when to look at the numbers: after about a week of normal work. The owner then sees them beside the 3 minutes that he accepted.
