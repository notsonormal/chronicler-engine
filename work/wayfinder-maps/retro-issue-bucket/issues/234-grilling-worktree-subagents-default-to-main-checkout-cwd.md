# Worktree subagents in Antigravity default to the main checkout working directory

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

How should `/implement-batch` isolate slice subagents in Antigravity so a shell command without a leading `cd` cannot edit or build in the main checkout?

## Context

Source: `/retro` 2026-12-20 of the `new-worlds/integration` demo-track batch (sessions `9c2dc486` and `0a21db24`).

- **Known:** `.agents/skills/implement-batch/SKILL.md` steps 2 and 3 tell the coordinator to create manual linked worktrees (`git worktree add`) and delegate slices to subagents.
- **Known:** In Antigravity, `invoke_subagent` defaults to `Workspace: "inherit"`, so every `run_command` call in a slice subagent starts with its working directory set to the main checkout (`/home/moridin84/projects/chronicler-engine`).
- **Known:** In session `0a21db24` (Ticket 27 `strong-implementer`, lines 142 and 178–180), the subagent ran `rm -f src/application/agents/options/{prompt.rs,types.rs,prompt_tests.rs}` and `python build.py --no-browser` without `cd` into its linked worktree. That deleted three tracked files in the main checkout before the subagent caught the failure and restored them with `git checkout --`.
- **Known:** `invoke_subagent` also accepts `Workspace: "share"` (an isolated workspace sharing the parent's repo storage) and `Workspace: "branch"` (an isolated clone), where the subagent's own working directory is isolated. Neither has been trialed with `/implement-batch`'s slice-merge workflow or `build.py`'s linked-worktree `.env` linking (`build.py run`).
- **Not Won't do D2:** Won't do D2 covers intentional shared-checkout concurrency on `main`, not a subagent assigned to an isolated linked worktree accidentally mutating `main`.

## Options to decide

- **A.** Trial `invoke_subagent` with `Workspace: "share"` for Antigravity slice subagents in `.agents/skills/implement-batch/SKILL.md`, and switch to it if merges and `build.py run` work cleanly.
- **B.** Keep manual `git worktree add` with `Workspace: "inherit"` and accept the occasional CWD slip (relying on git status checks before commits).
- **C.** Keep manual `git worktree add` and add a check in `build.py` (or a slice-subagent pre-flight wrapper) that refuses destructive or build actions in the main checkout when a slice worktree is active.
