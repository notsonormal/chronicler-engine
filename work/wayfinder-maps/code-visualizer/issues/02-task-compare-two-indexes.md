# Compare two commits in the index

Type: task
Status: claimed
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
