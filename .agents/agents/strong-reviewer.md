---
name: strong-reviewer
description: High-judgement read-only reviewer for final pre-merge code reviews (Standards and Spec axes), cross-layer architecture checks, and high-risk diffs.
model: pro
subagent: true
mainAgent: false
tools:
  - read_file
  - run_command
  - invoke_subagent
  - send_message
---
