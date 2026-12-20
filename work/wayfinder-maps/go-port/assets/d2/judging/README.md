# D2 Judging Summary

Each extracted candidate was placed in its own Go worktree branched from `go-port/03-d2-interface` (`94af08e`), given a strictly-scoped compile-fix pass (compile errors only; zero logic or lint changes), and scored with `./scripts/judge_d2.sh <pkg> --verbose` (`go vet`, `golangci-lint`, `go test -race` on all 34 scenarios across SQLite and memory, AST separation check, and 100-run `rapid` differential test).

In parallel, `judge-hydrogen` read anonymized copies (`Design A` = GLM 5.3, `Design B` = DeepSeek, `Design C` = Sonnet; zero model names, zero judge scores) and wrote [reading-blind.md](reading-blind.md).

## Suite bug found during judging

On Sonnet's first judge run, `migrations/contiguous_immutable_ddl_only_S1` failed on Sonnet's `CREATE TRIGGER swipes_contiguous ... BEGIN SELECT RAISE(ABORT, ...); END;` because `storesuite`'s `txKeywordRe` matched any bare `BEGIN` token instead of standalone transaction statements (`BEGIN [DEFERRED|IMMEDIATE|EXCLUSIVE] [TRANSACTION];`). Fixed on `go-port/03-d2-interface` (`94af08e`) with unit tests (`TestTxKeywordRe`), merged into `03-d2-judge-sonnet`, and used as the base for `03-d2-judge-glm` and `03-d2-judge-deepseek`.

## Scoreboard

| Metric | Seat 1 (`glm` / Design A) | Seat 2 (`deepseek` / Design B) | Seat 3 (`sonnet` / Design C) |
|---|---|---|---|
| Package root | `internal/adapters/storage/chroniclerstore` | `internal/adapters/storage/deepseek` | `internal/adapters/storage/chronicle` |
| Judge branch (pushed) | `go-port/03-d2-judge-glm` (`e317d02`) | `go-port/03-d2-judge-deepseek` (`7371ddb`) | `go-port/03-d2-judge-sonnet` (`a3c85e3` + merge `94af08e`) |
| Compile fixes | 4 tiny fixes (1 cast, 1 generic param, 1 unused import, 1 exported field; `+4/-5`) | 2 unused imports (`+0/-2`) | **0 extra fixes** (folded own Q7 `ledger.go` erratum block) |
| Code lines (no blanks/tests) | 5,663 (369 comments) | 3,851 (0 comments; `impl` ~3,300 > 2,000 cap) | **3,571** (119 comments; all packages < 2,000) |
| `go vet` | clean | clean | clean |
| `golangci-lint` findings | 41 (`glm-lint.txt`) | 28 (`deepseek-lint.txt`) | **8** (`sonnet-lint.txt`) |
| Scenarios passed (of 34) | 25 / 34 | 34 / 34 | **34 / 34** |
| AST separation (`S8`) | passed | passed | **passed** |
| `rapid` differential (100 runs) | passed | **DEADLOCK (900 s timeout)** | **passed** |
| `-race` reports | 0 | 0 | **0** |
| Blind reading rank | #2 | #3 | **#1** |

## Failure notes

- **Seat 1 (`glm` / Design A):** 8 of 9 scenario failures came from a single SQL typo in `records/llm.go` (`llmColumns` already ended with `FROM llm_messages`, and the queries appended `FROM llm_messages` a second time). The 9th failure was returning `[]MemoryEntryID{}` instead of `nil` on empty-slice `SaveMemoryEntries` (S29). Blind reading also found a write-reentry deadlock (`writeMu` held across `OnCommit`) and an unclosed `keeperPool` in `OpenMemory`.
- **Seat 2 (`deepseek` / Design B):** Passed all 34 scenarios in 21.6 s, then deadlocked inside `TestRapid/Differential` and timed out at 900 s. Stack trace: `impl.(*Store).Worlds` -> `visibleWorlds` -> `hasTombstone` blocked in `database/sql.(*DB).conn` — the exact `OpenMemory` `MaxOpenConns(1)` nested-cursor deadlock that `judge-hydrogen` predicted by static reading before running anything. (Note: `judge_d2_report.py` originally printed `rapid differential: not run` because Go emitted a package-level timeout panic rather than a subtest fail event; `judge_d2_report.py` has since been updated on `go-port/03-d2-interface` to report timeouts explicitly.)
- **Seat 3 (`sonnet` / Design C):** Passed **34/34** scenarios, separation, and 100-run differential `rapid` with zero race reports, zero extra compile fixes, and #1 in the blind reading. All 8 lint findings are trivial (`errcheck` on two `defer Close()` calls, one `QF1001`, five `S1016` struct-literal conversions in `export.go`).

## Winner

**Seat 3 (`sonnet`, `chronicle`, Design C)** is the clear winner on both automated judging and blind reading, forming the base of [../target-design.md](../target-design.md) with targeted cherry-picks from Design A (private `stored*` JSON DTOs, surgical World updates, `RowsAffected` checks on `messages.active_swipe_index`, active-ID filter cleanliness) and Design B (post-write `mutated = true` placement, Go-side `ValidMessageKind` defense in depth), plus the pure-Go `memstore` decision required by Lever 1 (escalated to the owner).
