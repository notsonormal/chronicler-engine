# The permission message says how to start a long command in the background

Type: task (HITL)
Status: open
Blocked by: —

## Question

Will the owner add two rules to `.pi/extensions/pi-permission-system/config.json`, so that a refused `nohup` tells the agent what to use? Agents cannot edit that file.

## Context

Source: `/retro` 2026-12-25 of [the Rust catch-up](../../go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md), coordinator session `01a299f5-da2b-77a4-aa3b-9ea1088fc873`.

- **known** Five of the 26 sub-agents tried `nohup` or `setsid nohup` for a long command, 8 times in all. Each got "requires approval, but no interactive UI is available". The message names no other way.
- **known** A plain `command > file 2>&1 &` is allowed and keeps running after the call. The coordinator used it in the same effort. `/chronicler-ui-investigator` says so, but a builder of a Go ticket does not read that skill.
- **known** The agents then waited in the foreground. One builder (`01a2a7c6`) ran the full model check twice: the first call was cut off at 1,800 s, the second took 1,651 s.
- **known** The same change worked before: the `pkill -f *` rule carries a reason that names the right form (2026-12-16, ticket 90 in the map).

## The change

Add these after the `pkill -f *` rule:

```json
"nohup *": {
  "action": "deny",
  "reason": "Do not use nohup. Start the command alone in its own bash call: command > file 2>&1 &  It keeps running after the call. Then poll the file."
},
"setsid *": {
  "action": "deny",
  "reason": "Do not use setsid. Start the command alone in its own bash call: command > file 2>&1 &  It keeps running after the call. Then poll the file."
}
```

## Done when

1. `setsid nohup sleep 1 &` in a sub-agent gives the reason, not the approval message. The check for indirect commands may answer first. If it does, the fix belongs in the extension.
