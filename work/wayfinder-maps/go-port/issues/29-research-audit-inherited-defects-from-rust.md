# Research: audit the known defects the Go version inherited from Rust

Type: research
Status: resolved
Blocked by: 21, 27

## Question

Which bugs and unresolved issues that are known in the Rust version also exist in the Go version, and which fixes must land before the switch?

## Context

- **Owner ruling (2026-12-21):** "There's obviously no point in keeping any unresolved issues in the new version of the application." The owner asked for this audit after reading the target architecture page: it is fine for Rust to carry unresolved bugs, but Go must not carry them forward without a ruling.
- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` at `dfdd654` (or later Go `main`); Rust tracker and archive at `/workspace/chronicler-engine`. Go toolchain is at `~/.local/go/bin`. Read-only in the Go repo: this ticket changes no Go code and runs no full gate.
- **Public-repo hygiene rule [K]:** A later build ticket's branch name, commit message, code comment, doc, and test name must pass `./scripts/public_check.sh` (0 findings). Never write Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `language-port`, `work/`, `/workspace`, or `/home/` in the Go repo.
- **What is already known [K]:**
  - The models' specs record no open question: `models/d1/spec.md` §6 says the owner answered every gap that the models and blind designs found (G1–G38).
  - `docs/fit-notes.md` has 2 rows marked "same as Rust". One is a real defect: the check for text naming no known Character matches Character ids as substrings, so "I cannot tell" matches `ann` (section 2, "failure_display 21").
  - The Rust tracker has 8 open bugs in `work/issues/pending/` and 1 in `work/issues/in-progress/` (counted 2026-12-21). Nobody has compared them with Go.
  - The Go code was ported from Rust up to the last shared-file sync (Rust `0ca44729`). Rust fixes merged after it are ticket 28's scope, not this ticket's, unless the bug was already in the code that Go copied.

## Plan

1. **List every known Rust defect.** Read the open Rust bug issues (`work/issues/pending/` and `work/issues/in-progress/`, all types that name a defect), the "same as Rust" rows of `docs/fit-notes.md`, and any known-defect note in `docs/specs/` and `docs/design.md` (a "known", "accepted", "won't fix" or "same in Rust" wording).
2. **Check each one in Go at the baseline commit.** For each defect, cite the Go file and line that carries it (known), or state that Go does not have it and give the evidence. Mark inferred claims as inferred.
3. **Search for the same class of defect in the Go code the port wrote.** Check the areas the target architecture page flags: two concurrent creates of one World key (`catalogue.Worlds.Create`), the per-Game World cache in `jobbridge`, the duplicated `jobspec` error text, and any other `Same as Rust` behaviour.
4. **Write the report** to `work/wayfinder-maps/go-port/assets/go-inherited-defects.md`:
   - A table: defect, Rust source, present in Go (yes/no/unknown), Go path and line, player-visible effect, proposed minimal fix, and whether ticket 22 (rewrite) or ticket 28 (catch-up) would also touch that file.
   - A ranked list of the fixes that must land before the switch, and the ones that can wait.
   - Open questions for the owner, if a fix changes player-visible behaviour or a spec.
5. **Hand back to the coordinator.** The coordinator files the build tickets from the table (fixes that overlap ticket 22's files go into ticket 22 before it starts, if it has not started; the rest become their own tickets). Update the map and the blockers of ticket 19 and ticket 28.

## Not in scope

- Do not change any Go file, spec, model or shared file.
- Do not fix defects in this ticket; fixes are build tickets.
- Do not audit new Rust features that arrived after the last sync (ticket 28).
- Do not run the full gate or Playwright.

## Answer

- **Go baseline [K]:** ``dfdd65437bd8049c2b3945a4f675c45e1a05aba6`` (`dfdd654`), clean; no Go, spec, model or shared file was changed.
- **Report:** [go-inherited-defects.md](../assets/go-inherited-defects.md) lists 14 rows: the 9 open Rust bug tickets, the 2 `fit-notes` "same as Rust" rows, and 3 target-architecture defect classes. **10 are present in Go** (`#101` Ollama window, `#103` scroll anchoring, `#107` Room dialog, `#108` starting knowledge partly mitigated, `#93` XML speaker tags, `failure_display` 21 substring match, `story_log` 23 raw Markdown, concurrent World create, per-Game World cache, duplicated failure-line text) and **4 are not** (`#109`, `#34`, `#94`, `#104`).
- **Where the fixes go:**
  - **Ticket 22:** concurrent World create (D12), per-Game World cache (D13), and the three copies of failure-line text (D14, added to A1).
  - **Ticket 28:** starting knowledge (#108, D4 — the knowledge-boundary rule and PK Girl data already exist in Rust `main` after the sync) and the scroll-anchoring shared CSS fix (#103, D2) if the Rust shared fix lands before the catch-up.
  - **Ticket 34:** the plain-text Character substring fix (`failure_display` 21, D10).
  - **Ticket 33:** the owner questions that need a ruling before build tickets can be filed (Ollama #101, Room dialog #107, XML speaker tags #93, display names, raw Markdown acceptance, Rust-only ticket closing, ticket 22 grouping, scroll-anchoring fix).
- **Done:** the report is committed and pushed; ticket 33 and ticket 34 are filed; ticket 19 and ticket 28 now wait for them.

## Done when

1. `work/wayfinder-maps/go-port/assets/go-inherited-defects.md` lists every known Rust defect, its status in Go with a path and line, the proposed fix, overlap with tickets 22 and 28, and the recommended order.
2. The report is committed and pushed to Rust `main`, and the coordinator has the list to turn into build tickets.
