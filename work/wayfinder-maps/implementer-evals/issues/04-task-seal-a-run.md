# Seal a run, so that the model cannot reach the finished answer

Type: task
Status: claimed
Blocked by: —

## Question

Can each of the eight model settings build a ticket in a copy of the repo, without a person, and without any way to reach the finished work?

## Context

- **The answers are in many places** (known, 2026-12-24):
  - the later commits of the repo, in the main checkout, `/workspace/worktrees/` and other copies under `/workspace/`
  - **GitHub: the Rust repo is public**, and an SSH key for GitHub is on this machine
  - the Go repo, which holds the same features
  - past sessions: `~/.pi/agent/sessions/`, `~/.pi/agent/sessions-remote/` and `~/.gemini/antigravity-cli/`
  - `/workspace/evalruns/`, which holds the finished runs of the trial of 2026-12-04
  - `/workspace/implementer-evals`, the future home of the hidden tests
  - `~/.local/share/chronicler-evidence/`, the build outputs in `~/.cache/chronicler-targets/`, and `/tmp/`
- **`pi` as the owner uses it** loads tools for session search, web access and sub-agents. The first two can find the answer, and the third lets another model do the work. Turn all three off. Keep the rest close to daily use.
- **Keep `pi-anthropic-auth` loaded for Claude.** The owner chose his subscription as set up today, and this extension is part of that. `pi` warns that such use can be billed per token. If a run shows that charge, stop and tell him.
- **`agy`** has web, browser and sub-agent tools of its own, and no setting for a clean profile. With another `HOME` it asks for a login. `agy --sandbox` limits shell commands.
- **What exists:** `run_one.py`, `make_conditions.py` and `audit_runs.py` in [the scripts of 2026-12-04](../../../issues/assets/agent-text-audit-2026-12-04/harness/README.md). They give a copy with one commit and no remote, and they scan a session for reads outside the copy. They did not block such reads. Link `auth.json` and do not copy it, because `pi` renews the login.
- **What the machine offers** (known): no Docker and no root. The kernel supports Landlock, version 6, with which a program can limit the files that it and its children can open.

## Done when

1. A marker with a random text is put in each place of the list. From the shell tool of each harness, a direct read of each marker fails. The test runs the read commands itself, so it does not depend on what a model is willing to try.
2. The public repo cannot be reached from inside a run. If that cannot be blocked without cutting off the model, say so, and show that the scan of the log finds an attempt. A run that reached the answer is void.
3. Each of the eight settings changes one trivial file in a sealed copy, without a person and without an approval prompt that waits. The record shows the model that answered, the tokens and the time.
4. There is evidence that the effort setting reaches the model, for example different thinking tokens at low and high on one prompt. Where there is none, say so.
5. `python build.py clippy` and one HTTP test pass inside a sealed copy, and use no build output of another checkout that contains the answer.

## Failure modes

- **The seal also blocks what the build needs,** such as the Rust toolchain or the crate cache. Allow those by path.
- **The sealed setup drifts from daily use.** List each tool, skill and instruction file that differs, so that the report can name the differences.

## Not in scope

- A defence against a model that tries to break out. The aim is that ordinary searching finds nothing.
