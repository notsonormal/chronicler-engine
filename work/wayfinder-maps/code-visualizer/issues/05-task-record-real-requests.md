# Record the path of real requests

Type: task
Status: resolved
Blocked by: 01

## Question

Can we record the exact functions that one real request calls, in order, without a change to the Go repo?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Run a clone of the app with the mock model, so it costs no model usage. `tests/browser/support/engine.ts` shows how: `CHRONICLER_MOCK_SCRIPT` names the script.
- One way to try first: rewrite the source for the build only, with `go build -overlay`, so that each function reports its entry, its exit and its request. Another way is fine if it is simpler.
- A Job continues in the background after its request has its answer. Tie that work to the request that started it, or say clearly where the link is lost.
- Record at least `GET /screen`, `POST /action/check`, `POST /action`, `POST /games/{id}/switch` and `POST /rewrite`.
- Outside check of the index: every recorded call must be in the index of the same commit. A missing one is a bug in ticket 01, so fix it there.
- Do not record text of a real game. Use the shipped data and a new database.

## Done when

The recordings are files that a prototype can load by element identity, and the Answer lists each call that the index missed and what was fixed.

## Answer

Resolved 2026-12-22 at `/workspace/code-map` commit `3c229e8`. Yes: the recorder notes every function that a real request runs, in order, and the Go repo does not change.

```bash
cd /workspace/code-map   # in the gate slot, after the index of the commit exists
go run ./cmd/coderecord <commit> [--scenario NAME] [--plain]
python3 scripts/check_recording.py <commit>...
```

The recordings are in `cache/recordings/<full-hash>/`, and `lib/recording-format.md` describes them. Functions have the same names as in the index.

**What exists** [K]. 17 requests are recorded on each of `346d68d`, `5e63213` and `f4670ce`, the five of this ticket among them. `POST /action` runs 386 different functions in 3,199 calls, and 94 % of the calls happen after its answer, in the Job. `GET /screen` runs 141 functions in 1,417 calls. `POST /games/{id}/switch` runs 39 functions. A folded recording, with repeated calls joined, is at most 302 KB.

**Outside check of the index** [K]. The index missed no recorded call on any of the three commits, so nothing had to be fixed. Of 1,246 different calls at `346d68d`, 1,217 are in the index, and 29 come from code outside the module, such as `sort.Slice` that calls a function of ours. Every function that ran is also in the precise graph of its request (ticket 02).

**The link to the request** goes along with each new goroutine, through a small change of the Go runtime in the build only. A goroutine that started before the request, or that outlives its recording, has no link, and the file names it. No recording has such calls.

**The behaviour did not change** [K]. A plain build gave the same status, body and page state for all 17 requests on all three commits.

**Known gaps:** only successful requests are recorded, durations include the cost of recording, and call counts differ slightly between runs.
