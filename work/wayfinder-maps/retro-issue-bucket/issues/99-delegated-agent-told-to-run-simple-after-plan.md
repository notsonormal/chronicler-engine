# A delegated agent is told to run `/simple-after-plan`, which it cannot run

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

A ticket said "End with `/simple-after-plan`". The coordinator put this line in the implementer brief. A delegated agent gets no `delegate` tool, so it cannot start the subagents of steps 2 to 4 of the skill. Where must the rule "the top session runs `/simple-after-plan`" live?

## Context

Source: `/retro` 2026-11-01, the coordinator session of layout-trials ticket 09 (`work/wayfinder-maps/layout-trials/issues/09-move-changing-blocks-after-history.md`), implementer session `f6c26d0f-a623-4a5e-87e2-6596387b6f7a`.

- **known** `.pi/extensions/delegate/index.ts` (the header comment): "Child (PI_DELEGATE_JOB set by the parent): registers no tools." This is by design.
- **known** The implementer ran the comment pass and a doc re-read by itself. It skipped the comment-fixer and document-review subagents, `/code-review` and `/retro`, and said so in its report.
- **known** The implementer also ran the full `python build.py` (about 5 minutes). The fixes of the later reviews made that run out of date, so the coordinator ran the full gate again. Decision 03 of this map says "the bare full gate runs once, at the end".
- **known** The layout-trials map Note "Decide, then build" says a kept candidate's task ticket "ends with `/simple-after-plan`". It does not say which agent runs it.
- **known** `/simple-after-plan` has a "Slice mode" for a slice built by an implementer subagent. The default mode does not say who runs it.
- This is not [The delegate tool is missing, so the subagent steps of the after-plan skills cannot run](93-delegate-tool-missing-from-the-session.md). In that issue the top session had no `delegate` tool. Here the top session had the tool, and the brief gave the work to a child.

## Options to decide

- **A.** One line at the top of `.agents/skills/simple-after-plan/SKILL.md`: "Run this skill in the top session. A delegated agent gets no `delegate` tool, so it cannot run steps 2 to 4. An implementer brief ends at `python build.py --no-browser`."
- **B.** A as well as a line in the "Decide, then build" Note of each map that names `/simple-after-plan`.
- **C.** A line in the `AGENTS.md` section "Subagents and delegation extra rules": a brief never names a skill that starts subagents.
- **D.** The `delegate` extension adds a note to each child's task: "You cannot start subagents."

## More evidence (2026-11-28)

Source: `/retro` 2026-11-28, chief-of-staff session of the unclebob-quality-tools map. The coordinator's briefs for tasks 08, 09 and 10 asked the child to run `/code-review` (two reviewer subagents).
- **known** The `implementer` child of task 10 (session `b93a244b-…`) said: "I have no sub-agent tool in this session", and reviewed its own diff. The coordinator then ran `/code-review` itself.
- **known** The `strong-implementer` children of tasks 08 and 09 did produce two-axis reports (`~/.local/share/chronicler-evidence/retro-issue-bucket/review/dup09/spec.out`). How they ran reviewers without `delegate` is not checked (guessed: one pass that wrote both axes). Either way the review was not independent of the author.
- **inferred** The rule belongs with option C or D, and covers every skill that starts subagents, not only `/simple-after-plan`.

## More evidence (2026-12-06)

Source: `/retro` 2026-12-06 of the chief-of-staff session `01a24b6a` (Game management map).

- **known** The delegation tool is now `pi-inline-subagents` (`.pi/settings.json`, `agent-extensions@v0.1.6`), not `.pi/extensions/delegate/`. Its README says: "It cannot start sub-agents: the `subagent` tool is excluded and this extension is not loaded in the child." The `reviewer` role also limits its tools to `read`, `ls`, `find`, `grep` and `bash` (`.pi/agents/reviewer.md`).
- **known** The coordinator gave `/code-review` to a `reviewer` sub-agent (`01a24bc4`, 14:31). Its brief already said "if you cannot start sub-agents, run both axes yourself in sequence and say so". The reviewer did that. So the coordinator knew, and chose a review that is not independent of one context, where it could have started the two axis reviewers itself.
- **known** The Game tab critique (`01a24b6c`) ran the Impeccable critique, whose steps call for two separate assessments, in one context. Its report starts "DEGRADED: single-context", and the coordinator told the owner that its 21/40 score "can't be compared with the earlier critique's 23/40".
- **inferred** The Game management map's outside check is a new `/impeccable critique` of the Game tab. If a sub-agent runs it, that check is also single-context.
- **inferred** Option C or D still fits. A third shape: each skill that starts sub-agents (`code-review`, `simple-after-plan`, the Impeccable critique) says at its top that it runs in a session that can start sub-agents, and that a coordinator runs it itself instead of delegating it.
