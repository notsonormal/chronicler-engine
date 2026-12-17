---
name: reviewer
description: Default read-only reviewer for document reviews, Slice-mode checks, and routine Standards/Spec reviews against a fixed diff or review bundle.
model: flash
subagent: true
mainAgent: false
tools:
  - read_file
  - run_command
  - invoke_subagent
  - send_message
---
