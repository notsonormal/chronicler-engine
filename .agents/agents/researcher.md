---
name: researcher
description: Read-only researcher for investigating questions against codebase files and external primary sources on the web.
model: flash
subagent: true
mainAgent: false
tools:
  - read_file
  - run_command
  - search_web
  - send_message
---
