# Go `scripts/gate.sh` `gofmt -l .` fails on untracked files in git-ignored `tmp/`

Type: build (AFK)
Status: resolved
Blocked by: —

## Answer

Done on 2026-12-20 in Go `main` commit `7426675` (commit `5ceacff`):

- `scripts/gate.sh` now runs `gofmt -l` only on files returned by `git ls-files -z --cached --others --exclude-standard -- '*.go'`, skipping git-ignored paths.
- `go.mod` adds `ignore ./tmp` (Go 1.27), so `go list ./...`, `go vet ./...`, `go test -race ./...`, and `golangci-lint run ./...` also skip git-ignored `tmp/` scratch files.
- Verified by running full `./scripts/gate.sh` in a fresh linked worktree with an unformatted `.go` file under `tmp/dirty/bad.go` (passed in 75 s, 0 issues).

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
