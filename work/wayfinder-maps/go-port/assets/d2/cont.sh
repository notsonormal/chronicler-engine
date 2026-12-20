#!/bin/bash
# cont.sh <seat> <model> [extra pi flags]
# Continues a cut walled D2 run in its own session, with the same walls.
cd "$(dirname "$0")/designs/$1" || exit 1
model=$2
shift 2
n=$(ls design*.md | wc -l)
start=$(date +%s)
pi --session-dir "$PWD/sessions" -c --no-context-files --no-skills --no-extensions \
  --no-prompt-templates --no-mcp --no-approve --no-tools \
  --model "$model" "$@" -p "Your answer was cut at the output limit. Continue exactly where it stopped, with no repeat and no preamble." > "design-cont$n.md" 2> "stderr-cont$n.txt"
echo "exit=$? seconds=$(( $(date +%s) - start ))" > "done-cont$n.txt"
