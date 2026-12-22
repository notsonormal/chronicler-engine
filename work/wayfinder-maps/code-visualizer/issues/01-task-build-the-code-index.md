# Build the code index

Type: task
Status: resolved

## Question

Can one command turn a commit of the Go app into a complete and correct index that every prototype can read?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Create the repository `/workspace/code-map`. The indexer is a Go program in it. Start from the [first script](../assets/call-graph-spike/main.go.txt).
- The index of a commit holds: packages, types with their fields and methods, functions, calls, type uses, routes with their handler, and UI controls with the request they send. Each item has a stable identity that survives a line move, its file and lines, and its source text.
- Each call says whether it is direct, through an interface, or through a function value, and whether it is certain or only possible. A call site with several targets is possible.
- Mark tests, generated wrappers, error text and response writing, so that a view can hide them. Do not drop them.
- Read the routes from the code, not from a copied list. Include the two `fetch` calls in `assets/dashboard-screen.js`.
- Failure to handle: a commit that does not compile gives a clear error and no partial index.
- Outside check: compare the callers of 20 functions with `gopls` (install it in the repository's own folder), chosen at random and with at least 5 interface methods. Compare the routes with the app's own route tests. Explain every difference.

## Done when

One command writes the index of any of these Go commits: `346d68d`, `f4670ce`, `5e63213`, `8c91fa9` and their first parents. The Answer describes the format, the index time and size, and the result of the outside check.

## Answer

Resolved 2026-12-22 at `/workspace/code-map` commit `2e6a74f`. Yes: one command turns a commit into one JSON file.

```bash
export PATH=$HOME/.local/share/mise/installs/go/1.27.5/bin:$PATH
cd /workspace/code-map
python3 /workspace/chronicler-engine-go/scripts/gate_slot.py --label code-map -- go run ./cmd/codemap index <commit>
```

The file is `cache/index/<full-hash>.json`. The format is in `/workspace/code-map/lib/index-format.md`. A second run for the same commit returns the file at once. A commit that does not compile gives an error and no file.

**Size and time** [K]. All ten required revisions index in 28 to 50 s and give 12 to 15 MB each. Peak memory is about 2.1 GB. `346d68d` has 82 packages, 761 types, 5,435 functions, 18,228 calls (13,801 certain, 4,427 possible, with tests), 84 routes and 68 controls. Every control has its request. The only unresolved control is the Autoplay button at `8c91fa9` and its parent, where the app has no such route.

**Outside check** [K, `scripts/check_index.py`]. It ends without a failure on all ten revisions.

- The callers of 180 functions agree with `gopls`, or the difference is explained. The main reason: `gopls` goes by type, and the index goes by the values that really arrive.
- The routes, scopes and reasons are the same as in the app's own `Routes()`. One handler differs by design: the index names `dataImagesHandler` and not the wrapper around it.
- 66 `hx-*` attributes and 2 `fetch` calls give the 68 controls.
- `POST /action`, `GET /screen` and `POST /games/{id}/switch` each have a path to SQLite, and each step was read in the source.

**The main weakness, found by the coordinator** [K]. `POST /action` can reach 811 functions. Only 48 call sites of the production code have several targets, and nearly all of them call a function that came in as a parameter, such as `database.run(fn)` and `storeAdapter.Update(fn)`. The index lists every function that any caller passes there. A walk that remembers what was passed can fix most of this, and [ticket 02](02-task-compare-two-indexes.md) needs it, so it is the first step of that ticket.

**Not checked:** the index against a real run. [Ticket 05](05-task-record-real-requests.md) does that.
