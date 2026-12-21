---
name: second-opinion
description: Cheap read-only advisor for the second-opinion skill; looks at a problem through one thinking lens.
model: flash
subagent: true
mainAgent: false
tools:
  - read_file
  - run_command
  - invoke_subagent
  - send_message
---
