#!/usr/bin/env bash
# Ticket 11 full mutation run. Started detached by setsid nohup; see tmp/mut-run/run.log.
set -u
RUN=/workspace/chronicler-engine/tmp/mut-run
cd /workspace/chronicler-engine/tmp/mut-wt
export PATH=$RUN/bin:$PATH
export CARGO_TARGET_X86_64_UNKNOWN_LINUX_GNU_LINKER=/home/node/.cache/chronicler-engine/lld-linker.sh
export NEXTEST_STATUS_LEVEL=leak
export CHRONICLER_BUILD_SLOT_WAIT=7200
exec cargo-mutants mutants --in-place --test-tool nextest --no-shuffle \
  --exclude '**/*_tests.rs' --exclude 'src/test_support/**' \
  -C --lib -C --test=storage -C --test=bootstrap -C --test=http -C --test=llm \
  --timeout 600 \
  --output "$RUN" \
  -- --fail-fast
