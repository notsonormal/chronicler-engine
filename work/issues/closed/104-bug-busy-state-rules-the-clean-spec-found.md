# Four busy-state rules that the Rust code breaks, found by the clean spec of the Go port

Type: bug
Source: go-port ticket 02, 2026-12-19. The TLA+ model of the Job and busy state reached these cases, no spec scenario stated them, and a scout read what the Rust code does. The owner chose the behaviour below on 2026-12-19. The new scenarios that state it are in `docs/specs/` (written with the D1 spec).

## The defects (known, read end to end by the scout at `main` on 2026-12-19)

1. **A failure in the tail of an earlier Job is lost** (gap G1, G4). After a newer Job is accepted, the earlier Job is no longer the active one, so its failure line is refused, and a panic in its tail is only logged. The player sees no line. Evidence: `src/application/pipeline/job.rs:256-274, 329-343, 1056-1077`; `job_writer.rs:97-107, 289-293`; `holder.rs:115-135`; `game_writer/status.rs:12-24`. No test covers it. Wanted: the line shows, and the newer Job's end does not clear it.
2. **A settings Save reaches a running Job** (G7). The Options toggle is read when the Options Step starts, from the stored settings, so a Save accepted during the tail can start or cancel the Options Step of the Job in flight. Evidence: `game_writer.rs:104-113`; `accept.rs:17-35`; `job.rs:962-966, 1170-1172`. Wanted: a Job keeps the settings it started with.
3. **The use of a Draft on a typed Input clears the failure line** (G14), although no Job runs. Evidence: `generation.rs:530-560, 74-76`; `accept.rs:206-219`; `tests/http/rewrite/using.rs:186`. Wanted: the line stays.
4. **A failed `/options` Action is not given back** (G15) when only its Options call fails: the dock shows the Options failure, no failure line shows, and the dashboard gives the Action back only on a failure line or a Stop. Evidence: `assets/dashboard-action-area.js:80-102, 448-480`; `job.rs:962-1010`; `tests/http/options.rs:272`. Wanted: the Action comes back to an empty Action box.

## Done when

Each new scenario of these four rules has a Rust test, and the tests pass. The Go repo gets the scenarios through its copy of the specs.

## Branch

`issue-104/busy-state-gap-scenarios` (worktree `worktrees/issue-104-gaps`). Its first commit adds the 17 new scenarios to `docs/specs/`. They cannot land on `main` alone: `validate_feature_spec.py` fails on a scenario with no test. So the branch adds a Rust test per scenario and fixes the four defects above, then merges with the owner's approval.

## Comments

- 2026-12-23: Closed on 2026-12-23 (owner): already fixed or settled. Fixed in Rust `main` (merge `23fe9eb1`, 2026-12-20) and in Go.
