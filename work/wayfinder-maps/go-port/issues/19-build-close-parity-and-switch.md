# Build: parity close and the switch (S15)

Type: build
Status: claimed
Blocked by: 01, 02, 03, 04, 05, 06, 07, 08, 09, 10, 11, 12, 13, 14, 15, 16, 17, 18, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 33, 34

## Question

Does the Go version do what slice S15 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S15. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** Prove what the first slice did not prove, run the last test before the switch, and prepare the public repo.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.
- **The last test** (plan, section 8, Question 7): no scenario skipped without an approved reason, the full gate green, a real-model session by the coordinator with evidence, and one session of about 30 minutes that the owner plays on Go.
- **Windows** (Question 6): the `.exe` with `harper-ls.exe` and the mock model.
- **Going public** (Question 4): `scripts/public_check.sh --history`. If it finds a private string, the public repo starts from one clean first commit. The private clone keeps its history.
- **Owner stops:** the approved skip reasons, his play session, and the moment of the switch.
- **Order to the switch (map Notes):** the hardening wave is tickets 21–27 plus 29 (inherited defects), 30 (logging), 33 (owner rulings on inherited defects) and 34 (the Quantifier Character-match fix); ticket 28 catches up with Rust; then this switch. The one piece of work that belongs after the switch is ticket 31 (retire the migration-only checks), which is blocked by this ticket and does not block it. Ticket 32 (browser test speed research) is a read-only study; if the owner approves a build from it, that build joins before ticket 28 and this ticket waits for it.

## Done when

The done-when of block S15 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Comments

### 2026-12-21 — S15 automated prep (S15.1 + S15.2) complete; paused at Checkpoint 3 HITL Switch Gate

All automated parity-close checks and evidence collection are complete at Go `main` **`9cc7b76`** (full report: [checkpoint-3-s15.md](../assets/checkpoint-3-s15.md)):

- **Shared files sync [K]:** matches Rust `0ca44729` (0 files changed).
- **Spec coverage [K]:** **843 / 843** declared scenarios tagged (`624` server + `219` browser), **0 skipped** (`internal/guardrails/skips.go` empty).
- **Full gate [K]:** `./scripts/gate.sh` passed in **560 s** (**219 / 219** Playwright green, all 3 TLA+ models + live trace validation, `CHRONICLER_FULL_RAPID=1`, `-race`, `golangci-lint`, `public_check.sh`).
- **Pre-public check [K]:** `./scripts/public_check.sh` has **0 findings** on tracked files; `--history` has **40 findings** in early pre-S1 prototype commits -> confirms single clean initial commit export ([port-plan.md](../assets/port-plan.md) §8 Q4).
- **Trial tools T.2 live check [K]:** `trial.py run`, `resume`, `rebuild`, and `compare` on `origin/go-port/18-trial-export` (`e44ca7d4`) all exited `0` against Go `9cc7b76` using a local mock server (0 real API tokens).
- **Release bundles [K]:** fresh `windows-amd64/` (121 MB, PE32+ verified) and `linux-amd64/` (124 MB) built in `/workspace/chronicler-engine-go/tmp/release-s15/`.
- **Coordinator live Chrome session [K]:** `redmist_estate` on `OpenCode Go / deepseek-v4.1-flash` + live `harper-ls` 3.4.0, all **16 / 16** screen parts HTTP 200, **`35.3 MiB`** RSS, **6 verified PNG screenshots** (`s15-live-01`..`06.png`).
- **100 % speed check [K]:** 1-copy `all` median **`23.34 s`** (targeted **`0.93 s`**), uncached `go test -count=1 ./...` **`13.78 s`**, 3-copy targeted median **`2.78 s`**, **3-copy `all` median `68.86 s` (exceeds `30 s` target)** and 3-copy anon growth `3.485 GiB`. Root causes diagnosed in [checkpoint-3-s15.md](../assets/checkpoint-3-s15.md) §3.5 (`21.12 s` 1-copy compile+link across 39 binaries, `TestExportCLI` nested `go build`, `783 MB` uncached `render.New()` template parsing).

**Remaining owner HITL items before resolving this ticket (after Tickets 21–26 land on Go `main`):**
1. Rebuild fresh Linux and Windows release bundles (`scripts/release.sh`) from the post-Ticket-26 Go `main` commit.
2. Owner ~30-minute play session on post-Ticket-26 Go `main` (including Rewrite panel refit check per Decision 3A).
3. Native Windows mock smoke check on the rebuilt `windows-amd64/` release bundle.
4. Rulings on `Redmist Estate` / `Death Flag` public origin and single-clean-commit public export (Q4). **Origin ruled on 2026-12-21: the owner said every World may go public (`Redmist Estate` and `Death Flag` included).** The single-clean-commit export still needs his approval at the switch.
5. Approval to merge `origin/go-port/18-trial-export` (`e44ca7d4`) onto Rust `main` (Decision 4A), remove `shared.lock` / `scripts/sync_shared.py` / the 4-line shared-files note from Go `AGENTS.md`, and execute the repo switch.
