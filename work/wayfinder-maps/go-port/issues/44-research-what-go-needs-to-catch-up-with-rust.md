# Research: what Go needs to catch up with Rust

Type: research
Status: resolved
Blocked by:

## Question

What must change in the Go version so that it does everything that Rust `main` does now, and in which slices should [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) build it?

## Context

- **Why now (owner, 2026-12-23).** Ticket 28 ports the Rust changes in one pass, and its scope is only known when somebody has read them. The owner asked for that investigation in advance, as its own ticket.
- **The range [K].** The last sync is Rust `0ca44729` (`shared.lock` in the Go repo). The end is Rust `main` at `8c4dbd92`. Outside `work/` it changes 255 files (+11,436, −2,734): 47 shared files (+903, −462), `src/` 119 files (+6,493, −1,005, of which about 3,900 added lines are not tests), `tests/` 43 files, and `scripts/`, `eval/` and `build.py` 22 files.
- **Everything of `new-worlds/integration` is in Rust `main` [K, 2026-12-23].** Several `new-worlds` tickets are still open, so more can come.
- **The Go baseline [K].** Go `main` at `022fb62`. [Ticket 43](43-build-remove-the-methods-that-only-tests-call.md) runs at the same time and removes unused methods of `internal/application/jobs` and others. Name functions as well as lines, because the lines move.
- **What the port missed before.** The specs alone were not enough. A new Game lost its first lore entries because no spec scenario stated it, and every test passed ([ticket 40](40-build-start-a-game-with-the-lore-its-opening-names.md)). Old LLM messages were never deleted because the test did the deleting itself ([ticket 41](41-build-fail-the-gate-on-product-code-that-nothing-calls.md)). So read the Rust code of each change, and not only its scenario.
- **What ticket 28 already knows.** Its Context lists inputs from other tickets, one rule that turned around (an event Narration now moves the player), and two changes to land in Rust before the sync. Check each one, and correct it when it is wrong.

## Plan

1. **Read the change by behaviour, not by file.** Group the commits of the range into behaviours, such as the Objective check, nudges, or the story frame. The `new-worlds` tickets say why each one exists.
2. **For each behaviour, record:** what the player or the World author sees; the Rust functions that hold the rule; the new, changed and removed scenarios; the Go functions that must change; and whether Go has nothing, a part, or the opposite today.
3. **Look for rules that no scenario states.** Compare the Rust code and its unit tests with the specs. Give each such rule its own row, with a proposed scenario text.
4. **Try the sync.** In a throwaway worktree of the Go repo, run `scripts/sync_shared.py` from Rust `8c4dbd92` and then the Go tests. Record what fails and why. This checks the list from the other side: a failure that no row explains is a missing row. Remove the worktree. Do not push or merge it.
5. **Check the parts that cost the most when they are found late:** the database schema and its migration, `ports.Store` and both stores, the Job and its TLA+ model (`models/d1/`), the prompts that must match byte for byte, the settings and preset slots, `/debug/state`, and the export with the Python trial tools (branch `go-port/18-trial-export`).
6. **List what Go does not need**, with the reason: Rust test layout, tools of the Rust repo, and agent files.
7. **Propose the slices for ticket 28.** Each slice fits one agent session, leaves the gate green, and names its order, its size in Go lines (a guess, with its basis) and its main risk. Say how to handle the sync, because it changes all shared files at once while the slices land one by one.
8. **List the questions for the owner.** Only those that the specs, the tickets and the Rust code do not answer, each with a recommendation.

## Not in scope

- No change to Go `main`, to Rust code, or to a shared file.
- No build of any slice. No full gate, and no browser tests.
- No review of the Rust design. A fault found in the Rust code is one line in the report.

## Done when

1. `work/wayfinder-maps/go-port/assets/rust-catch-up.md` holds the results of plan steps 2 to 8. Each claim about code cites a file and a function, and says when it is inferred.
2. Every commit of the range that touches a file outside `work/` belongs to a behaviour or to the "not needed" list, and every new, changed or removed scenario belongs to a row.
3. Each failure of the trial sync is explained by a row.
4. The coordinator has checked a sample of the rows against the code, and has written the brief of ticket 28 from the report.

## Answer

Done on 2026-12-24: [the report](../assets/rust-catch-up.md). About 2,700 lines of production Go and 4,000 lines of tests (inferred), in five slices that each sync to their own Rust commit. Scripts checked that all 64 commits, all 44 new or changed scenarios and all 14 failures of the trial sync have a row. The coordinator checked a sample against the code and corrected four points, listed at the top of the report. Not done: not every changed Rust unit test was read, so each slice of ticket 28 reads those of its own behaviour.
