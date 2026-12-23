# Task: check the trace logs with fewer Java starts

Type: task
Status: claimed
Blocked by: 17

## Question

How much time does trace validation take when no log is checked twice and logs share a Java start?

## Context

- Trace validation takes 58 to 59 s in three quiet gates (`~/.local/share/chronicler-evidence/go-gate-speed/split-current/final-gate/`) [K]. It runs only when a change touches `models/`, a trace script or a traced package.
- `traces()` in `scripts/gate.sh` checks each of the 10 logs under `models/*/logs/` with a Java start of its own: about 15 s [K, the same logs].
- Go tests that the same step then runs check some of these logs again: `TestGameLifeModelLogs` (3 logs), `TestScreenModelLogs` (1) and `TestTLCAcceptsTheAllowedLogAndRefusesTheOneThatGoesDown` (1) [K, read in the code].
- `tlc.Batch` in `internal/testkit/tlc/tlc.go` already checks many `d1` logs in one Java process [K].
- Java's own start options were never tried for these short runs [K].

## Done when

Every committed log is still checked against its model, a planted bad log still fails for each model, and the Answer gives the time before and after. Drop it if it saves under 5 s.
