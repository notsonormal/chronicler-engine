# Build: give each rule that both stores copy one home

Type: build
Status: resolved
Blocked by: 40

## Question

Is each product rule of the Go version written once, so that the product store and the test store cannot hold the same fault?

## Context

- **Why.** [Ticket 40](40-build-start-a-game-with-the-lore-its-opening-names.md) was a fault that sat in both stores, so every test passed. The pattern remained in 12 repeats of 15 lines or more.
- **Why there are two stores.** The owner chose the in-memory store on 2026-12-20. On 2026-12-23 the same tests took 43 s on it and 408 s on SQLite only, so it stays. The two reasons given then, link time and `testing/synctest`, no longer hold. Evidence: `~/.local/share/chronicler-evidence/go-port/one-store/README.md`.
- **The decision of 2026-12-23.** The owner agreed to move the rules out of the stores instead of adding a duplicate-code tool for other languages (`jscpd`).

## Done when

The Settings check, the record checks, the Game export and the copying of records each exist once, both stores call them, the export of a Game is unchanged, and the docs say that a store holds no product rule.

## Comments

- **2026-12-23, built on Go branch `rules-out-of-stores` (`f9bfa7f`), not merged yet.** The gate passed, and an independent review found no blocker. All of its findings are fixed.
  - The Settings check existed three times and is now `settings.Settings.Check`. Images, Card changes and model-call records are checked in `domain`, and World, Character, Persona and preset copy themselves there.
  - A store now returns the records of a Game (`GameRecords`), and the new package `internal/application/export` builds the JSON. The exports of 4 Games were byte-identical between the old and the new program.
  - One repeat between the stores is left: the check that a preset fits its slot and the Narrator Mode. It needs a stored record in the same transaction.
  - A `settings.json` that is not valid no longer stops an existing database from opening. This is the owner's ruling of 2026-12-20 (check the default Settings only for a new database).

## Answer

Merged to Go `main` as `022fb62` on 2026-12-23, after the owner approved it. The merge equals the commit `97f7df9` that passed the full gate with 219 browser tests. Each rule that both stores copied has one home, except the check that a preset fits its slot and the Narrator Mode. The comment above has the details.
