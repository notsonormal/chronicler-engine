# Build the code index

Type: task
Status: claimed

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
