# Task: check the trace logs with fewer Java starts

Type: task
Status: resolved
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

## Answer

**Verdict: keep.** Branch `speed/trace-starts`, commit `d71dabd` on `a1c17af`, pushed. Merged into `speed/integration` as `21fa4d2` with the coordinator's follow-up `99899ff` (see the end).

**What changed.**
- One Go test, `TestTheCommittedModelLogs`, checks `logs/` and `refused/` of every model. The loop in `traces()` and the three older tests that repeated it are gone, and three copies of the TLC runner are one.
- The allowed logs of a model share one `tlc.Batch`, also for `game_life` and `screen` (their `Trace.tla` starts again at `Start`; `models/` is unchanged).
- TLC compiles with the first compiler only (`-XX:TieredStopAtLevel=1`).
- Java starts of the step: 39 → 31 [39 counted in the code].

**The step alone**, `CHRONICLER_GATE_REUSE=0`, each pair under one hold of the gate slot, order alternated. Seconds. CPU is user + sys. No quiet pair: load1 was 4–8. Raw data: `~/.local/share/chronicler-evidence/go-gate-speed/trace-starts/`.

| round | wall before | wall after | wall diff | CPU before | CPU after | CPU diff |
|---|---|---|---|---|---|---|
| 1 | 101.0 | 42.1 | −58.8 | 169.1 | 76.3 | −92.7 |
| 2 | 78.2 | 41.5 | −36.7 | 146.5 | 76.0 | −70.5 |
| 3 | 119.2 | 51.1 | −68.1 | 151.6 | 77.1 | −74.5 |
| 4 | 67.0 | 39.6 | −27.4 | 136.6 | 74.5 | −62.1 |

Mean difference: wall **−48 ± 9 s**, CPU **−75 ± 6 s** (standard error). The full gate with `CHRONICLER_FORCE_TRACES=1 CHRONICLER_GATE_REUSE=0` passed in 288 s, with trace validation at 37 s and 219 browser tests passed.

**Java options, one start** (table in `java-options.txt`). First compiler only: 25–30 % less wall and about half the CPU, also on the longest log (4606 steps). Kept. Serial collector and a smaller heap: no clear gain. Class data sharing: the JDK's own archive is already on. An extra archive for TLC gained 0.1–0.4 s per start; not kept, because parallel starts would share a file that is written when Java exits [I: flake risk]. The full model check of `tla_verify.sh` has its own `java` command and is unchanged.

**Planted faults** (each fault set ran the whole step; each failed with the file named):

| fault | result |
|---|---|
| a refused run copied into `logs/` of each of the 4 models | 4 failures |
| a log without its `Start` line (`d1`, `game_life`, `screen`); an allowed run in `toy/refused` | 4 failures |
| deleted `d1/two-games` and `toy/allowed` (named by tests) | fails |
| deleted all of `game_life/logs`, `screen/logs`, `screen/refused`, `d1/refused`, `toy/refused`, `game_life/refused` | "no log under …" for each |
| new folder: logs without `Trace.tla`; a model with a bad allowed log | both fail |
| new folder with Markdown only | passes (not a model) |

**Found: a hole in the old check.** TLC reported "accepted" for any log whose first line `TraceInit` refuses, also an empty log: it then has no state to check. A batch would have passed all its logs on one bad first line. `tlc_check.sh` now refuses such a log, and a test holds that.

**The rest of the step's time** (about 40 s; the Java intervals cover nearly all of the test run):
- 31 Java starts. One start with a 3-step log takes about 1.2 CPU-s (start of Java and reading of the model): about 37 of 75 CPU-s [I].
- State search above that: the four long logs (1289–4606 steps) take 0.5–2.4 CPU-s more each.
- Script around Java (`lib.sh`, `mise`, `trace_to_tla.py`): about 0.3–0.5 s per start.
- `go run scripts/gated_tests.go`: 0.7 s. Build, link and start of the test binaries with a warm cache: 2.5 s.
- The three packages run one after another (`-p 1`): jobs 9 s, scenarios 8 s, `tlc` 16 s.

**Reuse key:** it covers all that the step reads (every file of `models/`, the scripts, the Go code, `mise.toml`, the JDK and the TLC JAR). It names files, not folders, so the new test finds models by their files.

**Changes beyond the question.**
- `d1/refused` (2 logs) is now checked by the step; before, only `tla_verify.sh` checked it.
- `game_life` and `screen` checks lost their 512 MB heap limit and use the default 2 GB. Measured use stays near 240 MB or less.

**Left as they are.**
- Without `-p 1` the three packages could run at once. Why it is there I don't know.

**Size:** 13 files, +228 −277. Public check: no finding.

**Coordinator's check and follow-up (`99899ff`)** [K]:
- The old script accepted an empty log (`d1`) and a log without its `Start` line (`screen`); the new one refuses both.
- A refused log placed between good ones in `logs/` fails the batch and is named, in `d1`, `game_life` and `screen`.
- `tla_verify.sh` lost its two steps that repeated the new test (−64 +8 lines). Its TLC step fails on a planted bad log and passes without it. Its model-check step did not change and was not run again.
- A change to only `mise.toml` or `scripts/lib.sh` now runs trace validation in the gate.
- On a quiet machine the saving is likely 20–30 s and not 48 s [I]: the step was 58–75 s before, and 37–51 s after under load.
