# Research: the friction points of today's design

Type: research
Status: resolved
Blocked by: —

## Question

What problems kept coming back in the Rust repo, and which of them would a straight port carry into Go? The owner does not want to rebuild the bad parts of today's design in Go (owner, 2026-12-19). The answer feeds [the Go-native design and test strategy](07-grilling-decide-the-go-native-design-and-test-strategy.md).

## Context

- Four researchers each read one source, and each writes one file in `assets/friction/`:
  - `01-retros-and-workflow.md`: the retro bucket, the weekly retro, agent-workflow friction, the wiki, `ENVIRONMENT.md`, `logs/build_history.txt`.
  - `02-audits.md`: the uncomplect, invariant, fable, comment and nuance audits, conceptual integrity, the reframe, and the closed audit maps.
  - `03-issues-and-design-maps.md`: the one-off issues, the design maps, the test architecture.
  - `04-session-history.md`: past sessions, with the owner's own words.
- Each entry names its category: R (the Rust language or toolchain), D (Chronicler's design), T (tests), P (agent process), or U (product). It also says whether a port to Go removes the problem or carries it over, and what a design from scratch would do.
- The coordinator merges the four files into `assets/friction/summary.md` and removes duplicates.

## Done when

- The four files and the summary exist, and every entry cites evidence.
- The summary groups the entries that a port would carry over. Ticket 07 decides each of these groups.

## Answer

Resolved on 2026-12-19. Four researchers wrote 147 entries ([retros and workflow](../assets/friction/01-retros-and-workflow.md), [audits](../assets/friction/02-audits.md), [issues and design maps](../assets/friction/03-issues-and-design-maps.md), [session history](../assets/friction/04-session-history.md)). [The summary](../assets/friction/summary.md) merges them into 88 friction points in 18 themes (the count is inferred). 12 points go away with Go by itself, mostly the build loop and its slot. 63 carry over unless the port redesigns them, and about 20 of these are agent process that would follow the owner to any language. 13 get worse in Go, mostly the lost compiler guarantees and the concurrency of the Job and busy state. The summary gives each theme a recommended disposition, a Keep list, the ideas held back, and 8 questions for [ticket 07](07-grilling-decide-the-go-native-design-and-test-strategy.md).
