# Go `scripts/gate.sh` `gofmt -l .` fails on untracked files in git-ignored `tmp/`

Type: build (AFK)
Status: open
Blocked by: —

## Question

Should Go's `scripts/gate.sh` run `gofmt -l` only on tracked `.go` files (or skip `/tmp/` and `node_modules`) so git-ignored scratch files under `tmp/` cannot fail the gate?

## Context

Source: `/retro` 2026-12-20 of the `go-port` ticket 03 (D2 storage shape) session (`f3253787-5746-4457-9f85-ce41e0c72d69`).

- **known** `/workspace/chronicler-engine-go/scripts/gate.sh:43` runs `unformatted=$(gofmt -l .)`.
- **known** `/workspace/chronicler-engine-go/.gitignore:2` ignores `/tmp/`.
- **known** After merging `go-port/03-d2-interface` into `/workspace/chronicler-engine-go` `main` (`233ab09`), running `./scripts/gate.sh` in the main Go checkout failed at step `gofmt and go vet` on an untracked scratch file `tmp/harper-spike/a/main.go`.

## Done when

1. `/workspace/chronicler-engine-go/scripts/gate.sh` checks formatting only on tracked Go files (for example via `git ls-files '*.go'`) or excludes `tmp/` and `node_modules`, so untracked `.go` files in git-ignored `tmp/` do not fail the gate.
2. `./scripts/gate.sh` passes in `/workspace/chronicler-engine-go` even when an unformatted `.go` file sits under `tmp/`.
