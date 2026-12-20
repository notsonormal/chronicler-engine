#!/bin/bash
# run.sh <seat> <model> [extra pi flags]
# One walled D2 design run: no tools, no context files, no skills, no extensions.
cd "$(dirname "$0")" || exit 1
seat=$1
model=$2
shift 2
mkdir -p "designs/$seat"
cd "designs/$seat" || exit 1
cp ../../prompt-full.md task.md
start=$(date +%s)
pi --session-dir "$PWD/sessions" --no-context-files --no-skills --no-extensions \
  --no-prompt-templates --no-mcp --no-approve --no-tools \
  --model "$model" "$@" -p @task.md "Do the task in task.md." > design.md 2> stderr.txt
echo "exit=$? seconds=$(( $(date +%s) - start ))" > done.txt
