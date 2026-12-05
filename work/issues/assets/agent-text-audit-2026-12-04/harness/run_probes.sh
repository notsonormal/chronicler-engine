#!/usr/bin/env bash
# Usage: run_probes.sh <tree> <t1|t2> <outfile>. Adds the probe module, runs it, removes it again.
set -u
tree=$1; task=$2; out=$3
probes=/workspace/worktrees/chronicler-engine/agent-text-audit/tmp/agent-text-audit/probes
cp "$probes/probe_$task.rs" "$tree/tests/http/probe_$task.rs"
grep -q "^mod probe_$task;" "$tree/tests/http/mod.rs" || echo "mod probe_$task;" >> "$tree/tests/http/mod.rs"
cd "$tree" && NEXTEST_STATUS_LEVEL=pass NEXTEST_FINAL_STATUS_LEVEL=fail python build.py test-pattern "probe_$task" --test-target http --no-fail-fast > "$out" 2>&1
code=$?
log=$(sed -n 's/^Full build log: //p' "$out" | head -1)
grep -E '^\s+(PASS|FAIL|SIGABRT|TIMEOUT)|error\[|error:' "$log" "$out" 2>/dev/null | sed 's/^[^:]*://' | sort -u | head -40
rm -f "$tree/tests/http/probe_$task.rs"
sed -i "/^mod probe_$task;$/d" "$tree/tests/http/mod.rs"
echo "exit=$code log=$log"
