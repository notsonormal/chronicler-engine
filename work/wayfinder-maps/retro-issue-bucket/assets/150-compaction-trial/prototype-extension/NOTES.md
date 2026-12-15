# proto-pin-brief (throwaway)

Prototype for issue 150 (`work/wayfinder-maps/retro-issue-bucket/issues/150-compaction-keeps-only-the-start-of-a-brief.md`).
It tests one idea: after a compaction, put the full brief back in front of the model. If the idea works, the real
fix belongs in `pi-inline-subagents` (`extensionFactories` in `child.ts`), not here. Delete this folder when the trial is done.

## What it does

- Acts only in a session whose first user message holds `[compaction-150-trial:<arm>:<run>]`, with `arm` one of
  `control`, `pin`, `front`. In every other session each handler returns `undefined`: the message list is untouched.
- Arm `pin`: the `context` handler inserts a user message right after the last `compactionSummary`:
  "Your original task brief, repeated in full because the conversation was compacted. The summary above may hold only its start." + blank line + the brief.
  It inserts nothing when a user message already holds the brief. The brief is the text of the first user message
  of the session (`ctx.sessionManager.getBranch()`). Nothing is persisted: the message exists only in the request.
- Arms `control` and `front`: log only, never change messages.
- All arms append JSON lines to `tmp/compaction-150/trial/<run>/pin.log` (relative to `ctx.cwd`):
  `loaded`, `compaction-seen` (once per compaction entry, with `tokensBefore`), `inserted` (once per compaction entry, `briefChars`, arm `pin` only).

## Files

- `index.ts`: the handlers and the log. `pin.ts`: pure helpers (`parseMarker`, `messageText`, `insertBrief`).
- The test is `tmp/compaction-150/proto/pin.test.ts` (outside `.pi/extensions/`, because `build.py pi-tests` globs
  `.pi/extensions/**/*.test.ts`). Run: `node --test tmp/compaction-150/proto/pin.test.ts`.

## Things to know

- A fresh child has no user message when `session_start` fires (pi sends the brief afterwards). So `loaded` is written
  at the first moment the arm is known: `session_start` for a resumed session, else `before_agent_start`. The `reason` field says which.
- `compaction-seen` and `inserted` skip entry ids already in `pin.log`, so a resumed session does not log twice.
- The inserted message is identical on every request after the compaction, so the prompt cache only misses once.
- A second compaction moves the summary: the old pinned message is not stored, so the next `context` call pins again after the new summary.
