# Build: rework the first slice to the two designs (S1)

Type: build
Status: resolved
Blocked by: 02, 03

## Question

Does the Go version do what slice S1 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S1. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** The first slice's Job, busy state, failure line and storage are rewritten to the target designs of tickets 02 and 03. Trace validation of model 1 runs in the gate.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.
- **The D1 inputs (ticket 02):** the [target design](../assets/d1/target-design.md) of the Job and busy state, and the [compare with slice 1](../assets/d1/compare-slice1.md), whose section 7 is a suggested order of work. The code base is design B on Go branch `go-port/02-d1-judge-opus`. The contract, the suite, the trace model and the spec are in the Go repo's `main` since `9d3db7d`. Design B's branch is pushed to `origin`, so a fresh clone has it.
- **The D2 inputs (ticket 03):** the [target design](../assets/d2/target-design.md) of the storage shape, and the [compare with slice 1](../assets/d2/compare-slice1.md) migration order. The SQLite code base is Design C (Sonnet) on Go branch `go-port/03-d2-judge-sonnet` (`417cde3`, pushed to `origin`), renamed to the permanent package path `internal/adapters/storage/sqlite/` (sub-packages `schema`, `dbx`, `catalog`, `play`, `ledger`), with cherry-picks from `go-port/03-d2-judge-glm` (`e317d02`, private `stored*` JSON DTOs & surgical World updates) and `go-port/03-d2-judge-deepseek` (`7371ddb`, post-write `mutated` flag & `ValidMessageKind`), plus a pure-Go `memstore` (zero `modernc.org/sqlite` import) verified against SQLite by `storesuite` and 100-run `rapid` differential tests. The contract (`internal/application/storespec`), permanent suite (`internal/testkit/{storekit,storecases,storesuite}`), `scripts/judge_d2.sh`, `docs/storage-spec.md`, and `docs/design.md` §9 are in Go `main` since `233ab09`.
- **Cross-design and sync notes for S1:**
  - **D1/D2 `RecordGame` alignment:** Per-game settings live on `Game` (`*ReadError{Record: RecordGame}` -> `"the game"`), while app-wide Settings use `RecordSettings` (`"the settings"`). Align D1 `jobsuite`'s accept-time settings-read fault to `RecordGame`.
  - **Naming & type unification:** Unify the temporary blind-design contract packages (`jobspec`, `storespec`) with `internal/domain/*` and `internal/application/ports` so each concept (`Game`, `Message`, `Settings`, `Store`) has one definition. When copying from the frozen candidate branches (`go-port/02-d1-judge-opus`, `go-port/03-d2-judge-sonnet`), adapt their old `Reading`/`SaveReading` names to the cleaned names (`QuantifierResult`, `SaveQuantifierResult`, `SaveSwipeState` on branch `go-port/naming-and-standards`, `4b73fd8`).
  - **Shared-file sync deferred from D2:** Rust `main` moved ahead of Go `shared.lock` (`7bef27a8`) with `new-worlds` changes including `769abe23` (PascalCase XML prompt tags like `<AvailableCharacterIds>`) and `docs/specs/objectives.md`. Run the S1 start-of-slice sync alongside updating `internal/application/prompt` so `internal/promptproof` stays green. Also update `data/prompt_presets/options/roadway_domains.json` (`"is_default": true`) when syncing shared data (owner decision on D2 Gap #27).
  - **Note on `scripts/gate.sh` in the main Go checkout:** `gofmt -l .` currently walks git-ignored `tmp/`; avoid untracked `.go` files in `tmp/` or exclude `tmp/` in `scripts/gate.sh`.
- **Checkpoint:** after this slice, run the measurement of section 4.4 and compare it with the 50 % stop numbers of section 4.2. Recount the lines (section 4.1).

## Done when

The done-when of block S1 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

Done on 2026-12-20 in `/workspace/chronicler-engine-go` `main`: merged S1 at `fa87eed` (`slice/s1-rework`, tip `b61ada1`), followed by `376ca0a` fixing a deterministic select race in `jobbridge_test.go`. Finished worktrees (`s1-rework`, `02-judge-opus`, `03-judge-sonnet`, `03-judge-glm`, `03-judge-deepseek`) removed; D1/D2 reference branches remain pushed on `origin`.

### What landed

- **Shared-file sync & prompt proof (`6d9941a`):** Synced 167 shared files from Rust `0ca44729` (843 declared scenarios across 43 specs), switched Narration/Quantifier XML tags to PascalCase (`<Role>`, `<Instructions>`, `<WritingStyle>`, `<GlobalRules>`, `<OutputFormat>`, `<LatestMessage>`, `<AvailableCharacterIds>`, `<AvailableRooms>`), regenerated Death Flag Rust fixtures from Rust `HEAD`, and verified `internal/promptproof` byte-for-byte. Shipped `data/prompt_presets/options/roadway_domains.json` stayed byte-identical to Rust `0ca44729` (`shared.lock` clean), with `datafiles.LoadShipped` forcing `IsDefault = true` on shipped presets per the D2 owner decision.
- **D2 storage & pure-Go `memstore` (`d255c26`, `e09cb9e`, `72956e1`):** Built `internal/adapters/storage/sqlite/` (`schema`, `dbx`, `catalog`, `play`, `ledger`) from Sonnet's base plus GLM/DeepSeek cherry-picks and all 10 `d2/target-design.md` §4 fixes (including read-only `-wal` `user_version` probe). Built pure-Go `internal/testkit/memstore` with zero `modernc.org/sqlite` or `database/sql` imports. Unified domain and storage types into `internal/domain/*` and `internal/application/ports`, retiring `internal/application/storespec` and `scripts/judge_d2*`. Proven with 34/34 `storesuite` tests (88 subtests), AST separation check, and 100/100 SQLite-vs-`memstore` `rapid` differential sequences.
- **D1 Job engine & trace validation (`aef4419`, `aed3093`, `b61ada1`):** Built `internal/application/jobs` (Design B base with single engine lock, Store-backed health, full settings snapshot, draft slot, shared `*revision.Ledger`, `RecordGame` alignment) and `internal/application/jobbridge` (per-Job isolated pending call/reading state). Proved 149 scenario traces + 100 `rapid` sequence traces through `models/d1/JobBusy.tla` via TLC (0 refused) plus 4 static traces in `./scripts/gate.sh`.
- **Legacy retirement & guardrails (`8ad80a7`):** Deleted legacy `busy/`, `job/`, `sqlitedb/`, `catalogue/`, `stories/`, `storecontract/`, old `memstore`/`savetext`, and `scripts/judge_d1*` (`-3,961` lines). Restricted `modernc.org/sqlite` in `internal/guardrails/imports.go` to `internal/adapters/storage/sqlite` and `internal/testkit/storesuite` (with `internal/bootstrap` as sole prod importer of `sqlite`).
- **`docs/fit-notes.md`:** Updated existing §1–§4 rows to match the reworked `jobs`, `jobbridge`, `sqlite`, and scenario counts; no new spec-vs-Rust disagreements were introduced.

### Scenarios covered and skipped [K, `376ca0a`]

- **Declared after sync (`0ca44729`):** **843** across 43 spec files (624 server, 219 browser; up from 813 / 42 with `docs/specs/objectives.md` and new scenarios).
- **Covered:** **111** total — **101** server scenarios (97 from Slice 1 plus `failure_display` 2, 23, 27, 28) + **10** browser scenarios in `tests/browser/`.
- **Skipped with written reasons (`internal/guardrails/skips.go`):** **732**. Note: `failure_display` Scenario 4 ("a missing API key is cleared when the key is set in Settings") remains honestly skipped (`"later slice: the Settings panel"`) because Settings editing lands in S4 (`ticket 07`).

### Lines, binaries, and gate time [K, `376ca0a`]

- **Go non-test lines (`packages.md` definition):** **31,065** (`17,048` excluding `internal/testkit/`; `14,017` in `internal/testkit/*`; `1,105` in `internal/guardrails`) vs Slice 1's 9,836 and the plan's +600 S1 guess / 15,900 100 % estimate. `_test.go` lines: **8,041**. Templates: **124**.
- **Test binaries:** `40` total; **`4` link `modernc.org/sqlite`** (`cmd/chronicler`, `internal/adapters/storage/sqlite`, `internal/bootstrap`, `internal/testkit/storesuite`).
- **Package line-budget watch items for Wave 2+:** `internal/application/jobs` is at 1,998/2,000 lines and `internal/adapters/storage/sqlite/catalog` is at 1,967/2,000 lines.
- **Gate time:** Full `./scripts/gate.sh` (including 10/10 Playwright browser tests) passed in **38 s** warm at `b61ada1`; `./scripts/gate.sh --no-browser` passed in **70 s** uncached at `376ca0a` (`sqlite -race` 43.3 s, `jobs -race` 14.3 s, `golangci-lint` 2 s, static TLC 6 s).

### Group (i) tickets read and closed for Go

- **[pending 52](../../../issues/pending/52-chore-the-domain-code-reads-the-clock.md):** Closed for Go in S1 — added a guardrail in `internal/guardrails/hygiene.go` forbidding `time.Now` in `internal/domain/` production files; all domain code accepts time as input. Note added on the ticket (Rust untouched until switch).
- **[invariant-audit 17](../../invariant-audit/issues/17-task-a-character-named-twice-is-present-twice.md):** Closed for Go in S1 — deduplicated `CharactersPresent` in both `quantifier.Read` and `rules.Apply` with unit tests proving repeated Character ids increment `times_met` once. Note added on the ticket.
- **[invariant-audit 18](../../invariant-audit/issues/18-task-one-clean-pass-leaves-a-turn-marker.md):** Closed for Go in S1 — made `calls.CleanAnswer` loop to a fixed point so nested/adjacent markers (`<thought>x</thought><channel|>text`, `<channel|><channel|>`) strip in one call and stay idempotent, with unit + `rapid` property tests. Note added on the ticket.

### Checkpoint 1 result (PASS after `1113144` — Wave 2 unblocked)

Full before/after measurements in [checkpoint-1-s1.md](../assets/checkpoint-1-s1.md). Initial run at `376ca0a` tripped all three stop numbers (56.15 s 3-copy median, 86.73 s `shared-type` max, 31,065 non-test / 17,048 real prod lines vs 15.9k) because TLA+ (TLC) ran inside plain `go test ./...` while writing uncacheable PID files under `tmp/judge/`, and `sqlite` `TestRapid` ran 100 on-disk SQLite sequences on every `go test ./...`. With owner approval (2026-12-20), commit `1113144` moved TLC (`CHRONICLER_TLC=1`, serial `-p 1`) and full SQLite `TestRapid` (`CHRONICLER_FULL_SQLITE_RAPID=1`, non-`-race`) to dedicated steps inside `scripts/gate.sh` (full gate passes in 55 s including 10/10 Playwright tests), moved `jobtlc` scratch files to `os.MkdirTemp`, and re-baselined [port-plan.md](../assets/port-plan.md) §4.1 to 24k real production lines (separately from `internal/testkit/`). Re-measurement at `1113144` passed all stop numbers: 3-copy `all` median **24.86 s** (<= 25 s), `shared-type` max **38.10 s** (<= 40 s), 3-copy targeted median **1.57 s**, anon memory growth **0.632 GiB**. Wave 2 (`05` S2, `06` S3) is unblocked.
