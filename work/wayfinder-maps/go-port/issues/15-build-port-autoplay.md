# Build: Autoplay (S12)

Type: build
Status: resolved
Blocked by: 06, 14

## Question

Does the Go version do what slice S12 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S12. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.

## Done when

The done-when of block S12 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

- **Merged commit [K]:** Go `main` at `9cc7b76` (`Merge S12: Autoplay, Model 1 Autoplay traces, and 100% spec coverage`). Shared files verified unchanged against Rust `main` (`0ca44729`, 0 shared files changed).
- **Scenarios covered and skipped [K]:** **41 new scenarios covered** (`autoplay.md` 32/32, `changes.md` #6 -> 8/8, `browser_autoplay.md` 8/8). Total tagged: **843 / 843** (`624` server + `219` browser) — **`internal/guardrails/skips.go` is completely empty (0 skips)!**
- **Done-when proof [K]:**
  - Autoplay holds its Game between Jobs over D1's busy state with lock-safe `AutoplayPause` (`take` under `e.mu`, `wait` unlocked) and `POST /autoplay` (75 words-table routes total).
  - **5 / 5** Model 1 Autoplay traces validated by TLC (`models/d1/logs/autoplay.ndjson`, plus live `TestAutoplayTraceValid` wired into `scripts/gate.sh`, 0 errors), covering multi-cycle pause & concurrent refusal, Stop during live Job, Stop between Jobs, Job failure ending run, and accept-time read fault (`ActRunAcceptFails`).
  - Budget validation (1–100, default 10, refused 400 before busy), cycle counting (`KindNarration`/`KindEvent`), Stop, Reset, Delete, multi-Game isolation, and `HoldGameSettings` busy-before-name ordering (per `models/d1/spec.md` G34) all covered.
  - 100-run `rapid` Autoplay lifecycle suite (`TestRapidAutoplayLifecycle`, `CHRONICLER_FULL_RAPID=1`, wired into `scripts/gate.sh`) passed, including concurrent two-Game Autoplay runs.
  - Also fixed a nil-vs-empty-slice mismatch in `memstore.ListImageHashes` caught by `TestRapid/Differential` (`23873ed`).
- **Go lines added vs guess [K]:** Real production lines grew from `35,788` to `35,936` (**`+148`** vs the `80`-line guess; includes `POST /autoplay`, `AutoplayPause`, and `HoldGameSettings` busy ordering). Testkit lines: `14,822`. Packages: **47**, test binaries: **39** (**4** SQLite-linked). Every file stays within the 2,000-line budget.
- **Full gate [K]:** `./scripts/gate.sh` passed in **560 s** (`219 / 219` Playwright browser tests green, `golangci-lint`, `go vet`, `-race`, all 3 TLA+ models + live trace validation, all `rapid` suites, and `scripts/public_check.sh` all green).
- **Group (i) tickets read [K]:** None (`port-plan.md` S12 lists none; `pending 03` Autoplay run history is post-switch).
- **`docs/fit-notes.md` rows added [K]:** Added §2 row noting `SaveGameSettings` busy-before-Display-name ordering (`models/d1/spec.md` G34 / `autoplay.md` #14 & #32 vs `screen.md` I.2), and updated §1 coverage summary to `843 / 843 (0 skipped)`.
