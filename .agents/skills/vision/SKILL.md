---
name: vision
description: >
  Review and refine VISION.md with the owner of Chronicler Engine: find what he
  says again and again in his own messages, and ask which differences from
  SillyTavern and Marinara Engine he chose. Use on /vision, before a release, or
  when asked to refine the project vision.
user-invocable: true
---

# /vision

This skill started as a copy of `kunchenguid/vision` (commit `8d0b200e`).
A trial in November 2026 replaced most of it.
It is not in `skills-lock.json`, so `npx skills update` does not touch it.

## What the vision is for

An agent can learn what the engine does from the code and the docs.
It cannot learn which facts of today the owner chose, and which are accidents.
`VISION.md` holds that intent, in one short place.

It says that Chronicler is a character chat application in the family of SillyTavern and Marinara Engine.
It lists the differences from that family that the owner chose.
Any other difference is open, and a change may move it toward the family.

The vision is small, and it grows when a gap shows up.

## Rules

1. **The owner's own words are the evidence.** Read his messages to agents first. Commit titles and agent-written records are weak evidence, because agents wrote them. Check every quote against its source before it reaches the owner.
2. **The vision does not restrict.** It holds no bans, no refusals and no decisions of one day. A refusal written into the vision acts like a law after the owner changes his mind. Such decisions stay in the records where they were made.
3. **No feature lists, no descriptions of the code.** A line that only restates the code or the docs adds nothing.
4. **Product only.** How the repo is built and tested stays in `AGENTS.md` and `CODING_STANDARDS.md`.
5. **The owner owns every line.** You draft and ask. You never approve, and silence is not approval. Tell the owner which lines are your own wording.
6. **Style.** One sentence per line, plain hyphens, the names in `CONTEXT.md`, and the Vale limits (`python scripts/vale_lint.py VISION.md`).
7. **No answers file.** Session notes stay in `tmp/` and are never committed.

## Steps

### 1. Read the baseline

Read `VISION.md`, `PRODUCT.md` and `CONTEXT.md`.
Date the baseline from the last commit that touched `VISION.md`.

### 2. Find the repeated themes

Extract the owner's own messages from the session logs, newer than the baseline:

- **Pi:** `~/.pi/agent/sessions/`, in folders whose names contain `chronicler-engine`. Each line is a JSON entry; the owner's words are message entries with role `user`.
- **Antigravity:** `~/.gemini/antigravity-cli/brain/<conversation-id>/.system_generated/logs/transcript.jsonl` (filter to sessions for this machine's checkout, `ENVIRONMENT.md` § Machines). The owner's words are `USER_INPUT` entries with `source: "USER_EXPLICIT"` (inside `<USER_REQUEST>`).
- Drop subagent sessions, skill bodies, system reminders, summaries, delegate results, Inbox replies and long pasted text.
- Many messages are voice-transcribed, so names come out wrong ("Silly Devon" is SillyTavern, "Mariner Engine" is Marinara Engine).

Also read the lines the owner marked in the work records: `rg -n "\(owner" work/`.

Write the themes to `tmp/`.
For each theme, give one plain sentence, the number of sessions, the date range, and verbatim quotes with their source lines.
Note where the owner later changed his mind.
This step is large, so it can go to a subagent with a strict brief.

### 3. Ask in the chat

Show the themes, and ask the owner in rounds of at most 5 questions, in the format of the `grilling` skill.
The main question is: which of these is a chosen difference from the family?
A theme that is a feature, a plan or a rule for building does not go in the vision.

### 4. Write

Change `VISION.md` only where the owner said yes.
Run `python build.py validate-docs` and `python build.py vale`.
Show the owner the full text before anything is committed.
