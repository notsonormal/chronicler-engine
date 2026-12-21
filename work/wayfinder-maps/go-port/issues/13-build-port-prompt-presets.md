# Build: Prompt Presets (S10)

Type: build
Status: resolved
Blocked by: 07

## Answer

Done on 2026-12-21 (**known**). Merged into `/workspace/chronicler-engine-go` `main` at **`27330c5`** (`Merge S10: Prompt Presets, GenerationParameters, and atomic preset invariants`).

- **Scenarios covered (+45 -> 643 / 843 tagged: 463 server + 180 browser):**
  - `docs/specs/prompt_presets.md`: **43 / 43** (`internal/scenarios/prompt_presets_test.go`, `prompt_presets_more_test.go`).
  - `docs/specs/browser_prompt_presets.md`: **2 / 2** (`tests/browser/prompt_presets.spec.ts`).
  - Also updated `changes_test.go` (#4) and `screen_protocol_test.go` (#16, #18) for Prompt Presets routes, and replaced three S7 placeholder route stubs in `dashboard_part1.spec.ts` (#28) and `screen.spec.ts` (#16, #19) with the real S10 Prompt Presets panel.
  - Skipped: 0 in Prompt Presets specs.
- **Prompts & invariants:**
  - `internal/promptproof/presets_test.go`: **10 / 10** byte-for-byte shipped-preset fixtures across both `novel` and `interactive_fiction` modes (`system`, `quantifier`, `impersonate`, `options_default`, `options_roadway_domains`).
  - `GenerationParameters` (`Temperature`, `TopP`, `Custom` + refused engine keys) validated in `domain/preset`, persisted via SQLite migration 5 (`preset_parameters`) and `memstore`/`ExportGame`, and wired into model calls while keeping Connection `MaxOutputTokens` (clamped by window headroom) as `MaxTokens`.
  - `internal/application/presets/presets_rapid_test.go`: 100-run `rapid` reference-model sequence test.
  - Promoted `prompt-presets` into `TestScreenPartDOMParityAgainstRust` (matches Rust; keeps intentional D2 `options_roadway_domains` `IsDefault: true` invariant, recorded in `docs/fit-notes.md` §5–§6).
- **Group (i) ticket read:** `invariant-audit` `08` (`storage-10`, deleted-preset race) — **closed for Go**: `DeletePreset`, `CreateGame`, `UpdateGameSettings`, `SaveSettings`, `SavePreset`, and `SetModeDefault` enforce preset existence and in-use checks atomically inside a single write transaction in both `sqlite` and `memstore`, verified by 30-iteration concurrent `testPresetDeleteRace` in `storesuite`. Noted in `work/wayfinder-maps/invariant-audit/issues/08-task-close-the-create-and-delete-races.md` (`storage-07` `UNIQUE(games.name)` remains open on that ticket).
- **Size, test binaries & gate:**
  - Real Go production lines (excl. `internal/testkit/`): **28,825** (`+568` for S10 vs `330` pre-rebaseline guess).
  - Test binaries: **36** total, **4** SQLite-linked.
  - Full `./scripts/gate.sh`: **259 s** (180/180 Playwright passed, 0 lint issues, TLC 0 errors, `public_check: no finding`).

## Question

Does the Go version do what slice S10 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S10. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.

## Done when

The done-when of block S10 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.
