# Ambition audit — shared rules for every agent

## What this audit is

The owner asked for an "ambition audit" of Chronicler Engine. Each track starts from an absurd target:

1. **01-faster** — make this 100x faster: both the development loop (`build.py` gate, tests, compile) and the request path that does not wait for the model.
2. **02-delete-half** — delete half the codebase without breaking anything.
3. **03-bugs-to-properties** — turn every bug we have ever fixed into a property test.
4. **04-invariants** — find all implicit invariants; formally prove them or find counterexamples.

The targets are absurd on purpose. Nobody expects them to be reached. The value is in finding the
structural causes that block the target. **A target that is not reached is a valid result. A target
reached by cheating is a failed result.** The final output is reports. Code is written only for
experiments that prove or disprove a finding.

## Where things are

- Base commit: `d0c84fc1` (branch `long-term-memory-2`).
- Main checkout: `/workspace/chronicler-engine`. **Do not edit anything there**, except your own
  files under `/home/node/.local/share/chronicler-evidence/issues/40/ambition-audit/<track>/`. Other agents work in the
  main checkout; its files can change under you.
- One locked worktree per track, all at the base commit, detached HEAD:
  - `/workspace/chronicler-engine/tmp/ambition-wt/faster`
  - `/workspace/chronicler-engine/tmp/ambition-wt/delete-half`
  - `/workspace/chronicler-engine/tmp/ambition-wt/properties`
  - `/workspace/chronicler-engine/tmp/ambition-wt/invariants`
  Read the code from your track's worktree, not from the main checkout. Experiments change only
  your track's worktree.
- Reports go to `/home/node/.local/share/chronicler-evidence/issues/40/ambition-audit/<track>/`.

## Git rules

- Never commit, push, rebase, reset, stash, checkout another branch, or change any branch.
- Never run `git worktree remove`, `git worktree unlock`, `git worktree prune`, or `git clean`.
- Leave experiment changes uncommitted in your worktree. Save each experiment as a patch:
  `git -C <worktree> diff > /home/node/.local/share/chronicler-evidence/issues/40/ambition-audit/<track>/<name>.patch`
  (add `git add -N` for new files first so the diff shows them).
- To undo an experiment, use `git -C <worktree> checkout -- <paths>` on your own worktree only, or
  `git apply -R <patch>`.

## Build rules

- Every build goes through `build.py`, run from inside your worktree, in the foreground, with the
  bash tool timeout set to 1200. Send the output to a file of your own and read the log it names:
  ```bash
  cd /workspace/chronicler-engine/tmp/ambition-wt/<track>
  python build.py clippy > /home/node/.local/share/chronicler-evidence/issues/40/ambition-audit/<track>/build-<tag>.out 2>&1
  tail -n 15 "$(sed -n 's/^Full build log: //p' /home/node/.local/share/chronicler-evidence/issues/40/ambition-audit/<track>/build-<tag>.out | head -1)"
  ```
- One build slot serves the whole machine (4 cores, 13 GB RAM). Other agents build too. A wait for
  the slot is normal. Prefer narrow commands (`test-pattern ... --test-target <name>`, `clippy`,
  `integration`, `guardrails`) and run the full gate (`python build.py`) only when a claim needs it.
- The first build in a fresh worktree seeds its target dir from a warm sibling; expect several minutes.
- Never run raw `cargo build`/`cargo test` in the worktree (it fights the `build.py` fingerprints),
  except a measurement that needs a cargo flag `build.py` lacks (for example `--timings`). If you do,
  say so in the report and put that target dir under `CARGO_TARGET_DIR=<worktree>/target-raw`.

## Anti-gaming rules (the core of this audit)

- Never delete, weaken, `#[ignore]`, or skip a test to make a gate pass. A test may go only together
  with the code it covers, and only when no scenario in `docs/specs/` loses its covering test.
- A speed claim needs a measured number before and after, on this machine, with the command used.
  Note other load on the machine (the build slot wait shows it).
- A property test that "covers a fixed bug" must be shown to **fail** when that fix is reverted in the
  worktree, and pass again with the fix. Record both runs.
- A "proof" names its method and its bounds. TLC checks a model up to bounds; proptest searches for
  counterexamples; neither is a full proof. Say so.
- A counterexample comes with a test or a script that reproduces it.

## Writing rules

- Label each claim: **known** (you ran or read it, cite the file:line, command, or log), **inferred**,
  or **guessed**. If you do not know, write "I don't know".
- Use the words of `CONTEXT.md` (Game, Message, Swipe, Job, Narration, Persona, Room, ...).
- Plain English, short sentences, one idea per sentence, active voice. Tables for lists of items.
- Write for an owner who has not seen your work: put the conclusion first.
