#!/usr/bin/env bash
# Ticket 20 kill-matrix run: every viable mutant against every test (nextest --no-fail-fast).
# Usage: run.sh OUTDIR [--list | extra cargo-mutants selection args, e.g. --file GLOB ...]
# Start detached:  setsid nohup flock -n /workspace/worktrees/chronicler-engine/mutants-matrix.lock \
#                    ~/.local/state/chronicler-mutants/matrix-20/run.sh OUTDIR > OUTDIR.log 2>&1 &
set -u
STATE=/home/node/.local/state/chronicler-mutants/matrix-20
WT=/workspace/worktrees/chronicler-engine/mutants-matrix
OUT=${1:?output dir}; shift
mkdir -p "$OUT"
cd "$WT"
export PATH=$STATE/bin:$PATH
export MATRIX_SHIM_LOG=$OUT/shim.log
export CARGO_TARGET_DIR=/home/node/.cache/chronicler-targets/mutants-matrix-d381edbc
export CARGO_TARGET_X86_64_UNKNOWN_LINUX_GNU_LINKER=/home/node/.cache/chronicler-engine/lld-linker.sh
# Each failing test prints one FAIL/TIMEOUT/SIG... line to the per-mutant log; its output is dropped.
export NEXTEST_STATUS_LEVEL=fail NEXTEST_FINAL_STATUS_LEVEL=fail NEXTEST_FAILURE_OUTPUT=never
export CHRONICLER_BUILD_SLOT_WAIT=7200
mapfile -d '' EXCL < <(python "$STATE/exclusions.py")
MODE=(--in-place --test-tool nextest --no-shuffle
  --cargo-arg --lib --cargo-arg --test=storage --cargo-arg --test=bootstrap --cargo-arg --test=http --cargo-arg --test=llm
  --timeout 600 --build-timeout 1800 --output "$OUT")
if [ "${1:-}" = "--list" ]; then
  shift
  exec cargo-mutants mutants --no-config "${EXCL[@]}" "$@" --list
fi
echo "$(date '+%F %T') commit $(git rev-parse HEAD) in $WT"
if [ -n "$(git status --porcelain)" ]; then echo "ABORT: the worktree is not clean"; git status --short | head; exit 3; fi
git rev-parse HEAD > "$OUT/COMMIT"
# Every test of the run, from the unmutated tree (the tree is clean here, before the first mutant).
cargo nextest list --message-format json --lib --test=storage --test=bootstrap --test=http --test=llm \
  > "$OUT/tests.json" 2> "$OUT/tests-list.err" || { echo "ABORT: nextest list failed"; exit 4; }
echo "tests.json: $(python -c "import json,sys; d=json.load(open('$OUT/tests.json')); print(sum(len(s['testcases']) for s in d['rust-suites'].values()))") test cases"
set -x
exec cargo-mutants mutants --no-config "${EXCL[@]}" "$@" "${MODE[@]}" -- --no-fail-fast
