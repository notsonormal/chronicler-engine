# Task: clean-room design of the storage shape (D2)

Type: task
Status: open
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

## Open question for the owner (asked 2026-12-20)

The coordinator proposed that D2 handles gaps as D1 did: a gap takes Rust's behaviour, and only a case where Rust looks like a bug or clashes with an owner rule goes to the owner. The owner would then see D2 once, to approve the target design. The owner has not answered yet. Until he does, the stops of plan section 3.6 apply.

## Done when

The done-when of block D2 holds. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.
