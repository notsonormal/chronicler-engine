# `scripts/trial.py` cannot continue a Game that a provider failure stopped, and a rerun overwrites the pack

Type: build (AFK)
Status: resolved
Resolution: built on branch issue-221, commit 6eb9f7da.
Blocked by: —

## Question

A provider error ends a `trial.py run` Game early, and the only way on is a new run that overwrites the first pack. How should `trial.py` continue a stopped Game?

## Context

Source: `/retro` 2026-12-17 of the `prompt-evals-2` ticket 03 session.

- **Known:** the engine has no retry for a provider HTTP error, and `scripts/trial.py` restarts only on a `content_filter` finish. Ticket 11 of the closed prompt-evals map lost one 100-Cycle run at Cycle 55 to one HTTP 500. Ticket 03 lost both runs to one HTTP 503 outage, at Cycle 66 and Cycle 98.
- **Known:** `play_trial` always creates a new Game and writes into `out/trial-{repeat}`. Running the same setup again started new Games and overwrote both `trial-1` packs. The packs were rebuilt from the databases with `trial.py rebuild`.
- **Known:** the session continued each Game with an evidence-only script, `~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-03/scripts/resume_game.py`. It switches to the Game (`POST /games/:id/switch`), skips `apply_setup`, runs `play_trial`, rebuilds the pack and records `resumed_after` in `run.json`.
- **Won't do 162** (a dying client leaves Autoplay playing) is a different failure: here the server stops the run.

## Options

- **A.** Add `trial.py resume <pack> --base --db`, built from `resume_game.py`, and make `run` refuse to write into an existing `trial-{repeat}` folder.
- **B.** Only make `run` refuse an existing `trial-{repeat}` folder; a stopped Game is replaced by a new run.
- **C.** Retry a failed provider call inside `trial.py` before it stops the run.
