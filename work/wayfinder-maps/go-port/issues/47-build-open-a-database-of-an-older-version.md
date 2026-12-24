# Build: open a database of an older version

Type: build
Status: open
Blocked by: 43

## Question

Does each new version of the Go program open the databases of the older versions, with every Game intact?

## Context

- **The rule (owner, 2026-12-24).** The program must not refuse an older Go database: "That makes things more annoying." So each change of the stored shape converts what is stored.
- **What exists [K].** Go `main` at `ad4735d` has schema version 6. A migration is SQL plus, when it needs one, a Go function in `internal/adapters/storage/sqlite/convert.go`. Both run in one transaction, and the function may read the shipped data. `markAuthoredSwipes` is the first one. When a migration fails, the file stays as it was and the program names the reason.
- **What is missing.** Each test makes its old database from today's code. No test opens a file that an older version wrote. The slices [48](48-build-story-frame-and-writing-style.md) to [51](51-build-settings-and-storage-of-the-objective-check.md) change the stored shape four times.
- A Rust database is another question. The owner has not decided it, and until he does it is not needed.

## Plan

1. Play with the program at `ad4735d`, with the mock model, and keep the database as a SQL dump in `testdata`. It must hold:
   - a Game of The PK Girl whose current Objective is `the_cafe`, with a Retry of the opening and an event Narration;
   - a Game that has ended its last Objective;
   - an edited copy of The PK Girl with a Game, and a World that the player made with a Game;
   - a custom prompt preset that a Game and a Mode default use, changed Settings, and LLM messages.
2. Write one test that opens the dump with the product's own wiring, loads the screen of each Game, and plays one Action in each. Today it passes with no conversion.
3. Each slice then adds its own checks to this test: what the converted values must be.
4. Write the rule in `CODING_STANDARDS.md` of the Go repo. Its line 7 says to keep no backward compatibility unless the user asks. He did, for stored data.

## Not in scope

A copy of the file before a conversion, and a way back to an older version.

## Done when

The test passes on Go `main`, and it fails when a conversion is left out: prove it with `markAuthoredSwipes` and a dump of version 5. This ticket can merge into Go `main` on its own.
