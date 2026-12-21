# Task: profile and cut the Go steps

Type: task
Status: claimed
Blocked by: 01

## Question

Which parts of the Go steps of the gate cost the most, and which can be cut with the same coverage?

## Context

- Read the map's [Notes](../map.md#notes) first. The Go steps, in order: the drift check, the public check, `gofmt` and `go vet`, `golangci-lint`, `go test -race ./...`, the rapid suites, the diagram check, and trace validation when a traced package changed (`scripts/gate.sh`). They took about 91–115 s warm with no browser at Go `346d68d` [K].
- Ideas to measure, each on its own: `go vet` runs again although `.golangci.yml` enables `govet` [K, Go `346d68d`] (check that the two run the same analyzers before you drop one); the drift check compiling the guardrails test binary a second time; `go test -ldflags=-w` (no debug info) to cut link time; the rapid suites rebuilding test binaries; `golangci-lint` cache use; `GOFLAGS` and `-p`; the slowest test binaries from the breakdown of [ticket 01](01-task-build-the-benchmark-and-measure-the-baseline.md).
- Measure with the scenario "full gate after a small edit" of ticket 01, not only a gate with no change.
- Coverage trades (`-race` on fewer packages, lint on changed packages only) are for a later ticket. List them with their measured cost, but do not keep them here.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with a row per idea and the list of coverage trades and their cost.
