# Planting faults in the Go code takes one command, and the reviewer does it

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can a builder and a reviewer see which faults no test notices, with one command each, and does the slice review ask for it?

## Context

Source: `/retro` 2026-12-25 of [the Rust catch-up](../../go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md), coordinator session `01a299f5-da2b-77a4-aa3b-9ea1088fc873`. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/246/`.

**A builder's own faults do not show the gaps.** Each brief told the builder to plant faults. Then a reviewer planted other faults in the same code:

| Slice | What the builder reported | What the reviewer found |
|---|---|---|
| Nudges (go-port 50) | 8 of 8 faults caught | 12 of 22 faults passed all tests |
| Storage of the Objective check (51) | two gaps found and closed, one left for the next slice | one fault that would delete most stored LLM messages at the upgrade, and nine smaller ones |
| The Objective check in the Job (52) | all caught but one harmless fault, whose search led to a real bug: the SQLite store dropped a quote | five faults passed |
| Events move the player (53) | one gap found and closed | more than ten faults passed |

- **known** These were gaps in the tests. The product code was right in almost every case.
- **known** `slice-review.md` forbids the reviewer to run a test. The first three slice reviews followed it, and found such gaps only by reading. From the fourth slice on, the coordinator's brief allowed it.
- **known** Nine agents wrote a script of their own for this, about 119,000 characters in all. Most of them copied the tree or edited files and restored them.

**Two ways that work without a copy or a restore, both tried on 2026-12-25:**

- **One chosen fault.** `go test -overlay <file.json> ./...` builds with a changed copy of one file and leaves the tree alone. Two real faults were caught in 17 s and 8 s on a quiet machine.
- **All small faults in the changed lines.** `gremlins` 0.9.2 is already pinned in the Go repo's `mise.toml`, and no session of this effort used it. `gremlins unleash --diff <base> ./...` took 101 s for the nudge slice and found 5 faults that no test of the package noticed, after the review and its fixes. For the whole catch-up it took about 15 minutes: 286 caught, 64 not noticed, 154 on lines that the package's own tests do not run.

**Their limits:**

- **known** `gremlins` runs only the tests of the changed package. 24 of the faults that it left were planted again against all packages: 13 were caught, 10 were not, 1 did not compile. Three of the 10 are harmless, because they are in a check that no caller can reach. The others need a reader.
- **known** `gremlins` changes operators only. It cannot drop a field on the way to the database, which was the worst gap of the nudge slice.
- **known** It leaves files of failed random tests in the tree (`testdata/`), so it must run in a copy.
- **known** Four faults at once on a busy machine took about three minutes each.

## Plan

1. Add `scripts/faults.py` to the Go repo with two commands. `plant <file> <old> <new>` runs all packages with one fault. `changed <base>` runs `gremlins` in a temporary copy, plants again what it leaves against all packages, one at a time, and lists what no test noticed. Files of tests and of `internal/testkit` are left out.
2. Name the script in one line of the Go repo's `ENVIRONMENT.md`.
3. Change `.agents/skills/simple-after-plan/slice-review.md`: the reviewer may run tests, and plants faults of his own choice, first where stored data and rules change. The builder runs `changed` before he reports.

## Not in scope

- A step of the gate. The owner decided on 2026-11-29 that this runs on demand and never fails a build.
- The rule for tests that repair state: [ticket 23](23-unconditional-mutation-check.md), which the owner put off.

## Done when

1. `plant` with `n == 0` changed to `n >= 0` in `convert_objective_check.go` names the failing test, and `git status` is clean after it.
2. `plant` with a text that is not in the file, or is there twice, stops with a message. A fault that does not compile is reported as that, not as caught.
3. `changed ad4735d` at `1d6c58c` finds the faults of the evidence file `grem-branch.out` again, or the Answer explains the difference.
4. The change of the skill has passed the self-review of `AGENTS.md`.
