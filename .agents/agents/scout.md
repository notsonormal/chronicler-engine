---
name: scout
description: Read-only codebase scout for substantial investigations whose deliverable is a concrete finding with exact file and line citations.
model: flash
subagent: true
mainAgent: false
tools:
  - read_file
  - run_command
  - send_message
---
