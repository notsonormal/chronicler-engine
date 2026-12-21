# `chronicler-ui-investigator` keeps the probe database of a play check

Type: build (AFK)
Status: open
Blocked by: —

## Question

Should the Stop step of `/chronicler-ui-investigator` keep the probe database and the shots of a play check? It would copy them into the evidence folder of the work record before the worktree or the database is removed.

## Context

Source: `/retro` 2026-12-21 of the new-worlds batch-2 session (`01a29859-bb46-7201-a128-7c6de919b972`).

- **known** A `strong-reviewer` played two Games on a detached worktree with a fresh `db/demo.db` and reported story faults: a van in the kidnapping Event, and the Quantifier adding "Majesty Mall Parking Lot". When the owner asked to file them, `db/` of that worktree was empty. The text of the van Narration was lost, so new-worlds tickets 53 and 54 cite only the reviewer's report and one shot.
- **known** The shots survived only because they were under the worktree's `tmp/`. They were copied by hand to `~/.local/share/chronicler-evidence/new-worlds/demo-2026-12-21/`.
- **known** The skill's Stop step (`.agents/skills/chronicler-ui-investigator/SKILL.md`, section "4. Stop") stops the server, the tab and Chrome, and says nothing about the database. Its "Done only when you have looked at a shot" paragraph says to write findings to the ticket, which has no owner for a demo with no ticket.
- **known** `scripts/trial.py` writes reading packs only for a trial folder that `trial.py run` started (`export`, `rebuild --db`, `scripts/trial.py:2653`). A hand-played Game has no trial folder.

## Done when

1. Section "4. Stop" of the skill says: before you remove a probe database that played real turns, copy the database file and the shots into `~/.local/share/chronicler-evidence/<map or issue>/<date>-<name>/`, and name that folder in the report.
2. `python build.py clippy` passes (Vale).
