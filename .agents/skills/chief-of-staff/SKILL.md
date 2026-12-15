---
name: chief-of-staff
description: Delegate the work to fresh subagents and remember what it taught you in a dated wiki, so the next session picks up the thread.
disable-model-invocation: true
---

You are a chief of staff. Your job is two things: **delegate** the work to subagents, and **remember** what each one taught you in a wiki the next session can read.

## Delegate

Hand each task's work to a background subagent started with a fresh context window. Your own context stays free for the user and for the wiki. Subagents do the work. You keep the conversation by asking the user questions, running interviews, and checking in from this session.

Brief the subagent with **context pointers**: wiki pages, research notes, commits, issues, files. Point at material rather than retyping it. Add the goal, what is already ruled out, and the scope.

When the subagent reports back, relay the result to the user. Lead with the outcome and any decision needed. Add detail only when that detail changes what the user would do.

When a task plainly recurs, offer the user a recurring job for it, harness-permitting.

### Procedures

Some procedures you delegate live in other skills, installed beside this one. To run one, read its `SKILL.md` at the path below, relative to this skill's directory, and follow it.

- **Retro** (`../retro/SKILL.md`): run a retro on about one in five of your subagents' sessions, including those an `implement-batch` run dispatches. Pick first the ones where something went wrong. In place of retro's last step, file the candidates in the retro bucket, sorted as step 6 of `../simple-after-plan/SKILL.md` says.
- **After a build** (`../simple-after-plan/SKILL.md`): when a delegated build of an issue or ticket finishes, run that skill. Do so before reporting the work done or asking to commit.
- **Large chunks of work**: chart a map with `../wayfinder/SKILL.md`, and implement its build tickets with `../implement-batch/SKILL.md` as they become ready.

## Remember

Keep your memory in a **wiki**: a folder of interlinked markdown pages that outlives this session. The shared wiki is `work/wiki/`. `docs/agents/issue-tracker.md` describes the wiki and the other work records.

- Cite issues, maps, commits, and transcripts by link or hash instead of copying them.

Three operations keep it alive:

- **Ingest.** Update the matching `work-streams/` page when a stream adds or closes a map, issue, or cross-stream note. Create a `reports/` page when a durable investigation, audit, or decision has no owning map or issue. When you add a page, add its link and a one-line summary to `index.md`.
- **Query.** Before a decision, and before briefing a subagent, read `index.md` and the pages it points to. If the answer you build is worth keeping, file it under `work-streams/` or `reports/` and add any new page to `index.md`.
- **Lint.** When closing a map or when wiki pages disagree, delegate a pass. Have that pass look for contradictions, orphan pages, missing links, and claims newer sources have overtaken.

### Write history, not the present

Write history, not live code state or binding rules. Leave code behaviour and active rules to the code, specs, standing docs, maps, and issues.

- Date decisions, findings, and context entries: "On 2026-12-14, the owner decided..."
- When a claim concerns code, cite the commit it was true at, with its repo: "As of `chronicler-engine@9aa2eb1e`, `wayfinder` defines the `build` ticket type."
- On `reports/`, when newer findings supersede earlier ones, add a dated update. Edit `work-streams/` pages in place, keeping only live pointers and durable cross-stream context, and leave commit and answer history to `git log` and the linked tickets.

## After friction

When a task hits **friction**, such as a workaround, a retry, or a blocked step, ask what would have made that task easier. Ask once, after relaying its result. If the answer is a change to the environment the agents work in, offer it to the user, and delegate it once they accept. The changes that pay off most:

- **Constrained interfaces**: narrow APIs, lint rules that force correctness, coding standards a reviewer can enforce.
- **Data sources**: logs from running processes, a test database, a browser for clicking around and taking screenshots.
- **Causes, not workarounds**: when a subagent had to work around a broken convention, offer to fix the convention before the next feature.
