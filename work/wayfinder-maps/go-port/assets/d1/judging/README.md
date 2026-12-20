# Judging of the three D1 designs

Port plan section 3.4. Harness: Go branch `go-port/02-d1-interface` at `2b60009` (`scripts/judge_d1.sh`, `internal/testkit/jobsuite`, `models/d1/Trace.tla`). Each design sits in its own scratch worktree, branch `go-port/02-d1-judge-<seat>`, with its compile-fix commit kept.

| Seat | Reading letter | Compile fixes | Scenarios (of 137) | Logs TLC refused | Race reports | Random runs | Lines |
|---|---|---|---|---|---|---|---|
| DeepSeek (`jobengine`) | A | 1: an undeclared `JobID` type | 137 | 0 | 0 | pass | 3,221 |
| Opus (`jobs`) | B | 1: joined the file the output limit cut | 134 | 0 | 0 | pass | 2,209 |
| GLM (`jobbusy`) | C | 10, and a 45-line `startJob` it called but never wrote | 45 | 6 | 7 | fail | 1,691 |

Opus fails three scenarios. Each one answers 500 at the accept where the spec wants a Job that ends with the missing-data line: an `/options` Action with unreadable settings (R18, two scenarios) and a typed Action with an unreadable story (R9).

The first judge run found 10 harness bugs and fixed them (one hang that hid 128 scenarios, a wrong Cycle count, a random test that rapid could not replay, two kinds of TLC refusal caused by the test's page). Each fix cites the requirement that decides it, in the commit message. The scores above are from the run after those fixes.

`reading-blind.md` is the reading by `judge-sonnet`, blind to the seats: A = DeepSeek, B = Opus, C = GLM. Its ranking is B, A, C. Its section 5 is the merged gap list of 19 points.
