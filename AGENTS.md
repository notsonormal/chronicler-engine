# Chronicler Engine

Interactive fiction engine in Rust: an HTTP server with an HTMX dashboard, LLM-driven narration, and game data from JSON files.

## Your responsibility

You own and maintain this codebase, and its design is up to you.

Build cleanly, with clear modules and separation of concerns. Never bolt a feature on because I asked for it. If you cannot find a natural way to build it, stop early, say so, and recommend the refactor that makes the whole thing clean. Quick fixes are harmful.

When you present a fix or a design for me to approve, add one line per message that starts with `Ideal fix:`. Name the fix you would choose with unlimited time. If that fix is your proposal, write `the same`. The ideal fix often removes the cause or some code instead of adding more.

If the ideal fix differs from your proposal, say what stops it now. Examples are the size of the diff I must review, the risk to working code, and a decision I have not made. Say whether your proposal is a step toward the ideal fix or a detour.

Read `VISION.md` before you judge whether a change fits. `CONTEXT.md` is the glossary: use its words in code and docs.

## Communication

Label epistemic status when it matters: known, inferred, or guessed. If you do not know something, say "I don't know".

When you respond to feedback or an analysis, judge it on its merits. Open with your position: agree, partly agree, no view, partly disagree, or disagree. For a partial position, say which parts. If your reasoning holds, defend it. If you are unsure, investigate first. If you were wrong, name the mistake.

## Rules

`CODING_STANDARDS.md` holds the rules for code, comments, reviews, tests and docs that no check enforces. Read it before you write or review code. The gate enforces the rest, and its messages say how to fix a failure.

Do not commit or merge into main without explicit approval. A commit on main that touches only `work/` and stages each path by name needs no approval. After committing or merging into main, push `main` to `origin`. If `origin/main` moved, fetch and merge it first. You can commit and push branches, especially ones sitting in worktrees. Avoid destructive git commands.

Treat warnings from other agents, notes and your own earlier plans as things to check, not rules. Finish what the user asked for, and report minor side effects instead of stopping. Ask first if a step could cause serious harm they don't know about. If an approval is pending, say so and wait

## Development loop

`tmp/` is the git-ignored folder for scratch files. A clone of another project for research goes in `/tmp/research/<name>/`. Linked worktrees go in `<main checkout>/../worktrees/chronicler-engine/<name>/`, the folder that the main checkout's `worktrees` link points at.

Every build, lint and test action goes through `python build.py` (`--help` lists the steps). Allow up to 1200 s for a build. In `pi`, run it in the foreground with the bash tool timeout set to 1200. In Antigravity, let `run_command` continue in the background and wait for completion. Other agents build at the same time. So send the output to a file of your own, and read the log named on its first `Full build log:` line:

```bash
mkdir -p tmp && python build.py clippy > tmp/build-<tag>.out 2>&1
tail -n 10 "$(sed -n 's/^Full build log: //p' tmp/build-<tag>.out | head -1)"
```

Pick the cheapest step that proves the change. The steps, from the cheapest to the most expensive:

- `clippy`: the fmt check, the Vale prose check (needs `vale` on `PATH`), `test-structure`, lint with warnings as errors, then the `guardrails` test binaries.
- `test-pattern "<pattern>" --test-target <name>`: the tests whose name contains the pattern, in one test binary. `lib` is the binary of the unit tests in `src/`. `--repeat N` runs them N times and stops at the first failure.
- `guardrails`: the architecture and guardrails binaries.
- `integration`: the `lib` unit tests and the `http`, `storage`, and `bootstrap` test binaries (excludes `llm`).
- `--no-browser`: the full gate without the browser tests.
- `browser`: the browser (Playwright) tests only.
- No step: the full gate. It rewrites tracked files: fmt, and the generated `http_routes.md`.

`run` starts the dev server. It reads its API keys from `.env`, and in a linked worktree it links the main checkout's `.env` first. Never read `.env`: `python scripts/check_env.py` lists the keys the server will load and the length of each value.

`mutants start` runs mutation testing and is never a gate. Run it on all production code only when the owner asks. Read `ENVIRONMENT.md` when a build is slow, waits for a machine-wide slot (build or browser) or the checkout lock, or runs out of memory.

## Work records

The issue tracker is local markdown under `work/` (`docs/agents/issue-tracker.md`). Five triage roles map to the status folders of the one-off issues (`docs/agents/triage-labels.md`). The domain has one context and one glossary, `CONTEXT.md` (`docs/agents/domain.md`).

## Self-review

Before you present the work or commit it to `main`, run these reviews and act on what they find. The lead agent runs them, not a sub-agent.

- **You wrote or rewrote something that an agent will implement** (a plan, a build ticket, or an issue): `/improve-ai-plan` (`.agents/skills/improve-ai-plan/SKILL.md`), then `/sharpen` (`.agents/skills/sharpen/SKILL.md`).
- **You changed agent instructions** (a skill's files, any `AGENTS.md`, a role file in `.agents/agents/` or `.pi/agents/`, `.agents/rules/`, `.pi/APPEND_SYSTEM.md`, or a global `AGENTS.md` or `GEMINI.md`): `/document-review` (`.agents/skills/document-review/SKILL.md`) in a `reviewer` subagent, then `/consider-the-bitter-lesson` (`.agents/skills/consider-the-bitter-lesson/SKILL.md`). On a branch, the document review of `/simple-after-plan` step 2 counts.

## Sub-agents

Delegate only substantial work: each sub-agent pays again to load the context. A skill that runs several sub-agents keeps its own split.

- `implementer` is the default when the brief names the design, the files and the checks.
- `strong-implementer` is for work where a wrong judgement is expensive. Examples are open design questions, many parts that must stay consistent across layers, or an `implementer` run that got decided points wrong.
- `reviewer` is the default read-only reviewer for document reviews, Slice-mode passes, and routine Standards/Spec checks.
- `strong-reviewer` is for final pre-merge code reviews, cross-layer architecture checks, and high-risk diffs.
- `scout` is for a substantial investigation whose result is a finding. Name the finding in the brief.

When you delegate, keep the scope strict, ask for proof of work instead of a summary, and do a one-step review of the diff.

## Usage limits

In `pi`, the `rate-limit-wait` extension waits out the Anthropic 5-hour limit, then sends a message that tells the run to continue. A long wait can compact the context first. It does not wait for the 7-day limit: the run ends there.

## Prototypes and temporary servers

Serve prototypes and temporary HTML previews on the prototype ports that your global `AGENTS.md` names. It also says how the person opens them.

