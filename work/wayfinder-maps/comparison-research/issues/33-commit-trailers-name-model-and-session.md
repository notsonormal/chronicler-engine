# Each agent commit names its model and its pi session

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 5 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Ids W-51 and W-54 (Willison's agent commits carry a `Co-Authored-By:` trailer that names the model, and link the agent session).

## The idea

A `prepare-commit-msg` hook, installed by `scripts/install_git_hooks.py`, adds two trailers to a commit made inside a pi session: the model (`PI_MODEL`, with `PI_PROVIDER`) and the session id (`PI_SESSION_ID`). Both variables are set by the harness (known, 2026-11-28). A commit made outside pi gets no trailer. A later retro can then find the session behind any commit.

At `aa715e6`, none of 949 commits names a model; two `Co-authored-by` lines name the harness "Sisyphus" ([research: the process ideas](04-willison-process-ideas.md)).

## Not yet decided

- The trailer names, and whether a delegate's commit names the delegate's session or the parent's.
- How the hook is installed. Commit `e5fdd1d0` (2026-12-13) deleted `scripts/install_git_hooks.py`. At `5791b16`, `core.hooksPath` is not set and `.git/hooks/` holds no active hook (known, 2026-12-18).

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the tickets of the verification-articles review). No retro failed to find the session behind a commit; `session_search` finds it. The hook installer is also gone (`e5fdd1d0`).
