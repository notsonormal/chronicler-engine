# Task: clean-room design of the storage shape (D2)

Type: task
Status: resolved
Blocked by: 02

## Question

Does the Go version do what slice D2 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block D2. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** The clean-room design of storage: a database built from empty by fixed migrations, stored structs apart from domain types, shipped Worlds and presets read-only with the person's edits as copies.
- **Steps:** section 3.3, with steps 1, 3, 4, 5 and 6 of section 3.2. **Judging:** section 3.4, design (b). **Seats:** section 3.5.
- **Input from ticket 02:** what one Job saves in one step.
- **Also in this design:** the read-only `chronicler export` of a Game as JSON (slice T, plan Question 3). The export is a view of the storage shape, so this design fixes its format.
- **Done when:** the owner signed off the storage facts and answered the gap list; the target design is a section of `docs/design.md`; the list of differences from the first slice is in the Answer.

## What already exists (from ticket 02)

D1 ran every step that D2 repeats. Its files in [`assets/d1/`](../assets/d1/) are the worked example:

- **The walled designer run:** [`runs.md`](../assets/d1/runs.md) (the flags, the canary, the times), [`run.sh`](../assets/d1/run.sh) and [`cont.sh`](../assets/d1/cont.sh). Each seat runs the `pi` CLI with no tools, no context files and no skills, from its own folder.
- **The prompt:** [`designer-prompt.md`](../assets/d1/designer-prompt.md) (the answer's 9 sections, Go files in `// file: <path>` blocks), assembled with the spec, the model and the interface into [`prompt-full.md`](../assets/d1/prompt-full.md). The leak check is [`leakcheck.md`](../assets/d1/leakcheck.md).
- **From answer to code:** [`extract_design.py`](../assets/d1/extract_design.py) writes the Go files of an answer into a checkout. Each design sits on its own Go branch (`go-port/02-d1-judge-<seat>`).
- **The judge:** the Go repo's `scripts/judge_d1.sh` scores a design against the D1 suite. The D2 judge is `storecontract`, the migration tests and `rapid` sequences (plan, section 3.4 b). [`judging/README.md`](../assets/d1/judging/README.md) and [`judging/reading-blind.md`](../assets/d1/judging/reading-blind.md) show the scoring and the blind reading.
- **The gaps:** [`gap-scout-2.md`](../assets/d1/gap-scout-2.md) shows how a non-blind scout answers each gap row from the Rust code.

## Lessons from ticket 02

- **Opus at thinking `xhigh` writes nothing:** it spent its whole output limit of 128,000 tokens on thinking. Run it at `high`, and continue a cut answer in the same walled session with `cont.sh`.
- **`extract_design.py` drops a code block with no `// file:` line.** Opus's continuation started without one, and half a file was lost until the coordinator joined it by hand. Check each answer's file list against its text.
- **A designer cannot read `docs/specs/`.** Every word that the player reads and that a scenario fixes must be in the spec itself.
- **Check the judge before you score.** Three of Opus's first failures were errors in the suite: Rust answered as Opus did. Read what Rust does before a failure counts against a design.
- **The usage of the seats.** The Opus seat and every `anthropic/*` role use the owner's Claude usage.

## Inputs from ticket 02

- **What one Job saves in one step:** `models/d1/spec.md` in the Go repo, R5 and §2 (the text save stores the Input and the Narration together), and the `jobspec.Store` port (`internal/application/jobspec/ports.go`, one `Update` is one atomic commit of one Game). [`compare-slice1.md`](../assets/d1/compare-slice1.md) section 3 lists the 28 `Store` methods and the 20 that slice 1's storage lacks.
- **The name in a settings-read failure line.** Rust says "the game", because the settings sit in the game record. The D1 suite expects "the settings", because the contract reads them apart. This design decides where the settings live, and the suite or the contract follows ([`judging/README.md`](../assets/d1/judging/README.md), "Open").
- **One server process for each database** (invariant-audit 13, gate-04). D1 left it out of scope. A file lock on the database belongs to the storage design.

## Owner decisions (2026-12-20)

- **Gaps and stops:** D2 handles gaps as D1 did. A non-blind scout resolves each gap from current Rust behaviour by default, and only a case where Rust looks like a bug or clashes with an owner rule goes to the owner. The owner sees D2 once, with a full explanation of the target design before approval.
- **Walled designer seats (via `pi --no-tools`):**
  - Seat 1: `opencode-go/glm-5.3` (thinking not supported; cheaper than `glm-5.4` and stronger than Flash).
  - Seat 2: `opencode-go/deepseek-v4.1-flash` (`--thinking max`).
  - Seat 3: `anthropic/claude-sonnet-5-5` (`--thinking high`, replacing Opus to save Claude weekly usage).
- **Other D2 roles:** Spec writing, spec review, compile-fix, and blind reading run on Antigravity subagents (`strong-implementer`, `reviewer`, `implementer`, `scout`, `judge-hydrogen`). Note: `google-ai-ultra/*` in `pi` is out of quota and does not share the Antigravity budget.

## Done when

The done-when of block D2 holds. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

Done on 2026-12-20. The owner approved the target design and all three escalations on 2026-12-20, and approved the merge into Go `main`. Merged into the Go repo's `main` as `233ab09` (branch `go-port/03-d2-interface`, `439fa02`).

- **Owner escalation decisions (2026-12-20):**
  1. **Gap #2 (`OpenMemory`):** pure-Go `memstore` (zero `modernc.org/sqlite` import), verified byte-for-byte against `OpenSQLite` by `storesuite` and 100-run `rapid` differential tests.
  2. **Gap #6 (`DefaultSettings` on reopen):** Option A — validate `DefaultSettings` before lock/WAL/migrations on brand-new databases (`user_version == 0`), and skip `DefaultSettings` validation on reopen (`user_version > 0`).
  3. **Gap #27 (`data/prompt_presets/options/roadway_domains.json`):** Option A — force `IsDefault = true` on all shipped presets at open so every shipped preset is read-only and copy-on-edit (and fix `"is_default": true` in `roadway_domains.json` on the next shared-data sync).
- **The spec and leak check:** spec version 1 (`S1` to `S34`), including the `GameExport` JSON format for slice T (`S33`, `S34`). The live copy is `docs/storage-spec.md` in the Go repo; [`assets/d2/spec.md`](../assets/d2/spec.md) is the archive. Leak check found 0 Rust names ([`assets/d2/leakcheck.md`](../assets/d2/leakcheck.md)).
- **The target design:** [`assets/d2/target-design.md`](../assets/d2/target-design.md), written into section 9 of the Go repo's `docs/design.md` without the judging history. Base: Design C (Sonnet, branch `go-port/03-d2-judge-sonnet` at `417cde3`, renamed in S1 from `chronicle` to `internal/adapters/storage/sqlite/` with sub-packages `schema`, `dbx`, `catalog`, `play`, `ledger`), plus pure-Go `memstore` and specific cherry-picks from Design A (private `stored*` JSON DTOs, surgical World section updates, `RowsAffected` on `active_swipe_index` updates) and Design B (post-write `mutated = true` flag, Go-side `ValidMessageKind` validation).
- **The judging:** [`assets/d2/judging/README.md`](../assets/d2/judging/README.md), [`assets/d2/judging/reading-blind.md`](../assets/d2/judging/reading-blind.md), and [`assets/d2/gap-scout.md`](../assets/d2/gap-scout.md). The suite runs 34 contract/migration/lock/export scenarios across both backends, AST separation (`S8`), and 100-run differential `rapid` under `-race`:
  - Design C (`anthropic/claude-sonnet-5-5`, `go-port/03-d2-judge-sonnet`): **34/34** scenarios, separation passed, 100-run `rapid` passed, 0 races, 0 extra compile fixes, 3,571 lines across 6 packages all < 2,000, blind rank **#1**.
  - Design A (`opencode-go/glm-5.3`, `go-port/03-d2-judge-glm`): **25/34** scenarios (8 from one duplicated `FROM llm_messages` typo, 1 from empty-slice `SaveMemoryEntries`), separation passed, 100-run `rapid` passed, 0 races, 4 tiny compile fixes, 5,663 lines, blind rank **#2** (blind reader also caught a `writeMu` held across `OnCommit` deadlock and leaked `keeperPool` on `OpenMemory`).
  - Design B (`opencode-go/deepseek-v4.1-flash`, `go-port/03-d2-judge-deepseek`): **34/34** scenarios, separation passed, **`TestRapid/Differential` deadlocked (900 s timeout)** in `visibleWorlds -> hasTombstone` on a single-connection `OpenMemory` pool (exact bug predicted by static blind reading), 0 races, 2 unused-import compile fixes, 3,851 lines (`impl` ~3,300 > 2,000 cap), blind rank **#3**.
- **Differences from the first slice:** [`assets/d2/compare-slice1.md`](../assets/d2/compare-slice1.md) inventories slice 1's storage packages (`sqlitedb`, `catalogue`, `stories`, `memstore`, `storecontract`), callers, and the migration order for ticket 04. Also settles the D1 open point: per-game settings live on `Game` (`*ReadError{Record: RecordGame}` -> `"the game"`), while app-wide Settings use `RecordSettings` (`"the settings"`).
- **Spec scenarios:** 34 storage scenarios (`S1`–`S34`) covered in `internal/testkit/{storecases,storesuite}`, 0 skipped. Product `docs/specs/` scenarios remain wired in ticket 04 (S1) when the adapter replaces slice 1 storage.
- **Go lines:** the plan guessed 0 production lines (docs). Merge `233ab09` adds 1,257 production contract lines (`internal/application/storespec`), 3,913 testkit lines (`storekit` 557 + `storecases` 1,772 + `storesuite` non-test 1,584), 104 test lines (`storesuite/*_test.go`), 306 judge script lines (`scripts/judge_d2.sh`, `scripts/judge_d2_report.py`), 232 spec lines (`docs/storage-spec.md`), and 68 net lines in `docs/design.md`. No adapter implementation is merged yet: ticket 04 brings Design C + pure-Go `memstore`.
- **Gate:** 33 s warm with Playwright browser tests (10/10 green, TLC trace validation green, `golangci-lint` 0 issues, `public_check` 0 findings); `./scripts/judge_d2.sh --selfcheck` passed (0/34 on refusing stub, 0 races).
- **Departures:** Seat 1 used `opencode-go/glm-5.3` and Seat 3 used `anthropic/claude-sonnet-5-5` at `--thinking high` (approved by owner on 2026-12-20); spec review, compile-fix, and blind reading ran on Antigravity subagents because `google-ai-ultra/*` in `pi` was out of quota.
- **The group (i) tickets read:**
  - `invariant-audit` 07: `storage-04` (World + Map written atomically) became `S11` (`SaveWorld` one transaction); `gate-07` (Reset creates replacement Game, moves `LLMMessage` rows, deletes old Game, and sets active pointer atomically) became `S24`.
  - `invariant-audit` 08: `storage-07` (duplicate stable Game names) became `S20`/`S23`/`S24` (`UNIQUE(name)` in SQLite, `ErrDuplicateName`); `storage-10` (concurrent assign/delete preset race) became `S15` (atomic in-use check against Games and `ModeDefaults` inside `DeletePreset`).
  - `invariant-audit` 11: all 7 story-record findings (`storage-01`, `storage-02`, `storage-03`/`story-02`, `story-01`/`storage-08`, `story-03`, `story-04`, `story-05`) became `S26`–`S28`: atomic Message + first Swipe insert, `DEFERRABLE INITIALLY DEFERRED` composite FK `messages(id, active_swipe_index) -> swipes(message_id, idx)`, `swipes_contiguous` trigger, row-count checks on every Swipe update, single closed `MessageKind` with SQL `CHECK`, no silent read-side repair (`*ReadError{Record: RecordStory}`), and last-Message enforcement on `AddSwipe`/`SetRoom`/`SwitchSwipe`/`UseDraft`.
  - `invariant-audit` 12: all 6 schema findings (`storage-05`/`world-10`, `storage-06`, `storage-09`, `storage-11`, `storage-12`, `storage-13`) became `S1`, `S2`, `S11`, `S16`, `S26`: Map stored 1-to-1 on `worlds`, private stored structs with explicit column lists, `messages.game_id` `NOT NULL` with no `DEFAULT 1`, missing Settings fails loudly (`*ReadError{Record: RecordSettings, Err: ErrMissingSettings}`), fixed-width UTC `RFC3339Nano` text timestamps across all writers, and `user_version > len(Migrations())` refused before WAL with `ErrSchemaTooNew`.
  - `invariant-audit` 13: `gate-01` (dangling active Game pointer fails loudly on `ActiveGame`/`ListSavedGames`; `SetActiveGame` verifies existence) became `S21`/`S22`; `gate-04` (one process per DB file via non-blocking exclusive `flock` on `<abs>.lock` returning `ErrDatabaseLocked`) became `S4`. (`gate-03` was resolved in D1.)
  - `nuance-audit` 02: `N02` (clean migrations from empty with no legacy backfill/serde-rename baggage) became `S1`/`S2`/`S8`; `N06` (read-only shipped overlay for Worlds/Characters/Personas/Presets plus fresh-only `DefaultSettings` seeding validated before lock/WAL/migrations) became `S9`/`S15`/`S16`; `N12` (every Store write method and `Update` is one atomic transaction) became `S6`.
