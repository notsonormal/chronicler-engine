# Build: rework the first slice to the two designs (S1)

Type: build
Status: claimed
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
