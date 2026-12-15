---
name: implementer
description: Default implementation subagent for well-scoped coding, test, comment-cleanup, and scripted verification tasks where the brief names the design, files, and checks.
model: flash
subagent: true
mainAgent: false
tools:
  - read_file
  - write_file
  - edit_file
  - run_command
  - send_message
---
