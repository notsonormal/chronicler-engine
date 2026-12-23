# Compare two commits in the index

Type: task
Status: resolved
Blocked by: 01

## Question

Can the index say exactly which types, functions, calls, routes and controls a branch added, removed or changed?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Input: two commits. Output: each added, removed and changed item, each added and removed connection, and the routes from which each changed function can be reached.
- A function that only moved to other lines is unchanged. Show a rename or a move to another package as such where the evidence is strong, and otherwise as removed plus added.
- Separate a change of signature, a change of body, and a change of connections.
- A route that reaches a change only through possible calls says so. Otherwise almost every route looks affected.
- Outside check: every changed function that `git diff` shows is in the output, and nothing else is.

- **First step: a precise graph per request.** Most possible calls are calls of a function that came in as a parameter. Follow which function each caller passes, so that a request shows only the functions that it can really reach (see the Answer of [ticket 01](01-task-build-the-code-index.md)).

## Done when

One command writes the comparison for the first parent and the merge of `f4670ce`, `5e63213`, `8c91fa9` and `dfdd654`, and the outside check passes on all four.

## Answer

Resolved 2026-12-22 at `/workspace/code-map` commit `c835596`. Yes: one command writes the comparison, and the outside check passes on all four pairs.

```bash
cd /workspace/code-map   # in the gate slot
go run ./cmd/codemap diff <old> <new>          # writes cache/diff/<old>..<new>.json
python3 scripts/check_diff.py <old> <new>      # the outside check
```

The formats are in `lib/index-format.md` (`routeGraphs`) and `lib/diff-format.md`.

**First step: a precise graph per request** [K, `346d68d`]. It follows which function each caller passes.

| Request | Functions reached, before | after |
| --- | --- | --- |
| `POST /action` | 822 | 696 |
| `GET /screen` | 375 | 361 |
| `POST /games/{id}/switch` | 385 | 49 |
| `POST /history/delete` | 412 | 133 |
| Median of all requests | 374 | 74.5 |

Nothing true was lost: every call of the 17 recorded requests is still in the graph of its request. 18 call sites in the whole app stay ambiguous, for example the choice between the real model and the mock.

**The four comparisons** [K, production code only]

| Merge | Functions added / removed / changed / moved | Requests affected for certain / possibly |
| --- | --- | --- |
| `f4670ce` | 49 / 91 / 280 / 180 | 73 / 11 |
| `5e63213` | 19 / 0 / 57 / 0 | 84 / 0 |
| `8c91fa9` | 238 / 2 / 8 / 0 | 53 / 26 |
| `dfdd654` | 0 / 0 / 0 / 0 (tests only) | 0 / 0 |

**Outside check** [K]. A separate script reads both versions with Go's own parser and `git diff`, without the code of the comparison. All changed functions, types and package variables match in both directions, and every changed line is accounted for.

**What a prototype must solve.** A change in code that every request runs, such as the logging of `5e63213`, marks all 84 requests as affected. That is true but useless. A view must separate a change that only a few requests run from a change that all of them run.

**Known gaps:** a changed template, script or data file does not mark a request as affected. Two unrelated functions with the same name in the same package count as one changed function. A renamed type whose definition also changed shows as removed plus added.
