# Record the path of real requests

Type: task
Status: claimed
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
