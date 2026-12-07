# A screenshot of a native confirm dialog hangs, and the browser notes do not say so

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

A brief asked for a screenshot of the Reset confirmation, which is a native `window.confirm`. The `shot` call hung until the bash timeout. Must the browser notes of `chronicler-ui-investigator` say how to handle a native dialog?

## Context

Source: `/retro` 2026-12-07 of the chief-of-staff session `01a24b6a` (Game management ticket 09). Doc-review fixer `01a24dbb-6053`.

- **known** The fixer clicked Reset in the Game menu with `node scripts/cdp.mjs eval`, then ran `node scripts/cdp.mjs shot`. The shot did not return, and the bash call timed out after 40 s. An open native dialog blocks the page, so the screenshot never comes back.
- **known** The fixer closed the dialog with `node scripts/cdp.mjs evalraw <target> Page.handleJavaScriptDialog '{"accept":false}'`. Then it recorded the text: it replaced `window.confirm` for one click with a function that saves the message and returns false (`tmp/ticket09-shots/03-reset-confirmation-text.json`). It took a shot of the focused Reset item instead.
- **known** `.agents/skills/chronicler-ui-investigator/SKILL.md` and `ENVIRONMENT.md` say nothing about `confirm`, `alert` or `Page.handleJavaScriptDialog`.
- **inferred** The cost was one 40 s hang and three turns, and the agent found the way out alone. The dashboard asks a native confirmation for Reset and for deletes, so a later brief can ask for the same shot.

## Options to decide

- **A. One line in `ENVIRONMENT.md`.** Under "If the browser stops responding": a native `confirm` or `alert` blocks `shot`; close it with `Page.handleJavaScriptDialog`, and record its text by replacing `window.confirm` for one click.
- **B. A coordinator rule.** A brief asks for the text of a native dialog, not a screenshot of it.
- **C. Nothing.** The agent recovered in three turns.
