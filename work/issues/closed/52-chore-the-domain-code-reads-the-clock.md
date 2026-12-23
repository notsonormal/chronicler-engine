# The domain code reads the clock

Source: the agent-text audit, 2026-12-04 ([results](../assets/agent-text-audit-2026-12-04/RESULTS.md)). Two trial runs fixed [issue 05](../closed/05-bug-added-room-id-from-whole-seconds.md) at the call site, and left the clock read in the Room constructor. Their tests depend on the clock.

## The defect

Three production files under `src/domain/` read the clock themselves:

- `Room::new_dynamic` (`src/domain/model/map.rs`) reads `SystemTime::now` to make the id of an added Room. This is the cause of issue 05.
- `Message::new` (`src/domain/model/message.rs`) reads `Utc::now` for the timestamp of a new Message.
- `src/domain/model/utils/game_name.rs` reads `Utc::now` for the date in a new Game name.

So these parts are not pure functions of their inputs. A test cannot fix the time, and two calls in one clock second can give the same result.

## Done when

- The domain code takes the time as an input, from the application layer or from a clock that the caller passes in. No production file under `src/domain/` reads the clock.
- A guardrail in `tests/infrastructure/guardrails/` fails on `SystemTime::now`, `Utc::now`, `Local::now` or `Instant::now` in a production file under `src/domain/`. Clippy's `disallowed-methods` applies to the whole crate, so it cannot hold this rule alone.
- The tests that need a fixed time pass it in, instead of reading the clock around the call.

## Go port note

Closed for Go in [go-port ticket 04](../../wayfinder-maps/go-port/issues/04-build-rework-the-first-slice.md) (S1, Go `main` `fa87eed`): `internal/guardrails/hygiene.go` forbids `time.Now` in `internal/domain/` production files, and domain code takes time as input. Rust remains untouched until the switch.

## Comments

- 2026-12-23: Closed on 2026-12-23 (owner): already fixed or settled. A guardrail forbids it, and a search finds no use.
