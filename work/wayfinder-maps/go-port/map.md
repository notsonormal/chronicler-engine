# Map: Port Chronicler to Go

Labels: wayfinder:map
Status: open

## Destination

The owner plays on the Go version and no longer on the Rust version. Every part of the parity list works in Go, and the last test before the switch passes ([port plan](assets/port-plan.md), sections 1 and 8, Question 7). Then the Go repo becomes the main repo, and this repo becomes the private archive. (Owner, 2026-12-19.)

## Notes

- **The plan.** [The port plan](assets/port-plan.md) holds the parity list, the slices, the clean-room designs, the checkpoints, the sort of the open work, the repo setup and the risks. The owner approved it on 2026-12-19. Each ticket of this map is one slice of section 2.4 and names the plan sections it follows. The plan wins over a ticket when they disagree. Fix the ticket.
- **The execution plan.** [The execution plan](assets/execution-plan.md) (approved by the owner on 2026-12-20: 1A–5A) is the operational runbook for running tickets 04 to 19 across autonomous `/goal` sessions: Batch 0 prerequisites (retro tickets 235 and 236), wave schedule, sub-slice splits under 200K context, per-slice lifecycle, checkpoints, and hard tripwires. `port-plan.md` still wins on scope and done-when.
- **Where the decisions are.** The [language-port](../../_closed/language-port/map.md) map decided the port: ticket 04 (the switch, the shared files, the stop rule, `harper-ls`), ticket 07 (the Go-native design and test strategy) and ticket 09 (the plan). A slice does not reopen them. A slice that finds one wrong stops and asks the owner.
- **The repos.** The Go repo is `/workspace/chronicler-engine-go` on `minipc`, with the remote `github.com/notsonormal/chronicler-engine-go` (private until the pre-public check of the plan, section 6.7, passes). Go is at `~/.local/go/bin`. The work records of the port stay in this repo. The Go repo never gets a ticket, a `work/` path or a workflow skill (owner, 2026-12-19).
- **Branches in the Go repo.** A slice works on a branch in a linked worktree of the Go repo. The coordinator merges it into the Go repo's `main` and pushes, after the slice's done-when and a review pass. This follows the first slice, which the owner let run unattended on the Go `main` (language-port ticket 03).
- **The shared files.** This repo owns `data/`, `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md` and the dashboard `assets/` until the switch. Each slice starts with a sync from this repo's `main` (plan, section 6.1). The new-worlds map still changes them in Rust. Its branch `new-worlds/integration` is not synced until it merges into `main`.
- **The stop rule.** The coordinator measures at the checkpoints of the plan, section 4.2: after ticket 04 (the rework) and after ticket 07 (Settings). When a stop number fires, the port pauses and the coordinator brings the owner the measurement.
- **Parallel slices.** Tickets 01 to 04 run in order. Later slices may run at the same time when their Blocked by lines allow it and they do not change the same packages. A clean-room design never runs at the same time as a slice that changes Job or storage code (plan, section 3.1).
- **Overnight runs.** The owner wants work to run while he is away. A slice runs unattended when it needs no owner answer. The stops that need the owner are: the spec sign-off and the gap lists of the clean-room designs (plan, section 3.6), a stop number, and a decision of language-port that looks wrong.
- **Specs, code and model check each other (owner, 2026-12-19).** A case that the code handles and no spec scenario states is a gap in the specs. Finding such gaps is one purpose of the TLA+ models. For each gap: read what the Rust code does, write it as a scenario in the Rust repo's `docs/specs/`, and fix the model. The owner rules only where the code looks wrong or disagrees with one of his rules.
- **Tickets stand alone.** A new session, in `pi` or in Antigravity, works from this map, its ticket and the plan, never from an earlier session's history. Before a session ends, it writes what the next ticket needs into that ticket: inputs, lessons, open questions to the owner, and the branches that hold code. Every branch that a later ticket needs is pushed.
- **Evidence rules.** Mark each claim known, inferred or guessed. A known claim cites a path at a recorded commit, or a URL with the date it was read.
- **Ideal final result (owner, 2026-12-19).** Build the best Go version, as if time were unlimited. Agent time is not a cost to the owner.

## Decisions so far

- **The plan** ([language-port 09](../../_closed/language-port/issues/09-task-write-the-port-plan.md)): approved by the owner on 2026-12-19. The blind designers are `opencode-go/glm-5.3-flash`, `opencode-go/deepseek-v4.1-flash` and `anthropic/claude-opus-5-5`.
- **The repo setup** ([01](issues/01-build-set-up-the-go-repo.md)): done on 2026-12-19, Go `main` at `28936b3`. The gate takes 20 s warm and 179 s cold. A browser flake was a bug in the shared JS ([issue 103](../../issues/pending/103-bug-scroll-anchoring-unpins-the-story-log-while-images-load.md)).

- **The Job and the busy state** ([02](issues/02-task-design-the-job-and-busy-state.md)): done on 2026-12-20, Go `main` at `9d3db7d`. The owner approved the target design: Opus's design as the base, with one engine lock. Spec and model live in the Go repo's `models/d1/`, the design in its `docs/design.md` section 7.
- **The storage shape** ([03](issues/03-task-design-the-storage-shape.md)): done on 2026-12-20, Go `main` at `233ab09`. The owner approved the target design and all three escalations: Sonnet's SQLite design as the base (permanent package `internal/adapters/storage/sqlite/` in S1) with cherry-picks from GLM 5.3 and DeepSeek, pure-Go `memstore` for `OpenMemory` (zero SQLite import), skip `DefaultSettings` validation on reopen (`user_version > 0`), and force `IsDefault = true` on all shipped presets at open. Contract (`storespec`), permanent suite (`storesuite`/`storecases`/`storekit`), spec (`docs/storage-spec.md`), and design (`docs/design.md` section 9) are merged into Go `main`.
- **Rework the first slice (S1) and Checkpoint 1** ([04](issues/04-build-rework-the-first-slice.md)): S1 merged to Go `main` (`fa87eed`, race-test fix `376ca0a`) on 2026-12-20 after Batch 0 (`7426675`, retro 235 & 236). 111 of 843 scenarios covered (101 server + 10 browser; `failure_display` 4 deferred to S4), `promptproof` green, 4 SQLite-linked test binaries of 40. Initial Checkpoint 1 tripped (56.15 s 3-copy median) due to TLC inside `go test ./...` breaking Go's test cache and on-disk SQLite `TestRapid`; with owner approval (Option 1), `1113144` moved both to dedicated steps inside `scripts/gate.sh` (full gate 55 s) and re-baselined [port-plan.md](assets/port-plan.md) §4.1 to 24k real production lines (17,048 today, excluding 14,017 in `internal/testkit/`). **Checkpoint 1 PASSED at `1113144`** ([checkpoint-1-s1.md](assets/checkpoint-1-s1.md)): 3-copy `all` median **24.86 s** (<= 25 s), `shared-type` max **38.10 s** (<= 40 s), targeted median **1.57 s**, anon memory growth **0.632 GiB**. Wave 2 (`05`, `06`) is unblocked.
- **Screen sync and shell server side (S2)** ([05](issues/05-build-port-screen-sync.md)): merged to Go `main` at `a11c359` on 2026-12-20. Model 2 (`models/screen/`, 84,880 distinct states, 0 errors, live + 100-run `rapid` trace validation in `scripts/gate.sh`), single `revision.Ledger` across `/changes` and `/screen`, `GET /debug/state`, typed `server.Routes()` with route-shadowing & HTTP/JS contract guardrails (`invariant-audit 15`, `nuance-audit 03`, `retro 225`), 144 / 843 scenarios tagged (`dashboard` 28/28, `screen` 20/29, `changes` 6/8), 4 SQLite-linked test binaries of 42, full gate 79 s.

## Not yet specified

- **Where the work records and the workflow skills live after the switch** (owner, 2026-12-19): a separate private repo, this repo as the archive, or a repo that several projects share. Until the owner decides, a slice brief names its steps in words and does not cite a skill (plan, section 6.6).
- **Which Worlds may go public:** the repo does not record where Redmist Estate and Death Flag came from. The pre-public check of ticket 19 needs the answer.
- **This repo after the switch:** making it private, and when.

## Out of scope

- **Features that change what the player sees.** They wait until after the switch (group ii of the plan, section 5). The first of them are streaming the Narration and two Games in two tabs.
- **Moving tickets into the Go repo.** A group (ii) ticket stays in this tracker and gets a new Go brief when its work starts.
