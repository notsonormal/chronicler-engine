# Decide whether the World editor saves with one Save, like the Game settings dialog

Type: grilling
Status: resolved
Blocked by: —

## Question

Does the World editor save its details and its Narrator Mode, Perspective and Tense with one Save, like the Game settings dialog? Or does the split stay? Whichever way, what is the word for the three selects?

## Context

Source: the [review report](../assets/review-2026-12-14/report.md), finding "The World editor has two save rules in one dialog, and shows a word that is not in the glossary". This ticket takes over the pending issues [The World detail save and the World posture save can overwrite each other](../../../issues/pending/16-bug-world-posture-and-detail-saves-can-overwrite-each-other.md) and [The posture tests do not check the request the browser sends](../../../issues/pending/51-chore-the-posture-tests-do-not-check-the-request-the-browser-sends.md).

- **What the dialog shows (known, code verified 2026-12-14).** In `src/adapters/driving/http/worlds/templates/worlds.rs`: the form has "Update World" and "Cancel" and the note "Cancel applies to the details fields only. Posture saves automatically." (line 123). Below the form, the legend "Posture — saves automatically" (line 129) holds three selects. Each select posts to `/worlds/:key/posture` on change (`update_world_posture_handler`, route in `src/adapters/driving/http/builders/router.rs:146`) and shows a Saved flag. In the Create dialog the same selects sit inside the form under the legend "Posture" (line 100) and save with it. See [the editor](../assets/review-2026-12-14/39-world-editor-bottom.png).
- **The glossary (known).** "Posture" is not in `CONTEXT.md`, which says that product copy uses glossary words and no competing word. The words Narrator Mode, Perspective and Tense are in it or in the code. The specs and the code still use "posture" (for example `docs/specs/browser_worlds.md`, scenario 29.2).
- **Why the posture was split out (known from git history, to confirm in the grilling).** Commit `e3ca2c00` ("feat(posture): relocate posture to worlds + per-game override UI", 2026-09-09, narrator-modes ticket 07) added the three selects to the World editor with their own auto-save route and a Saved flag. In the same commit the Game got three auto-save routes (`/games/:id/posture`, `/presets`, `/mode`), so the World editor followed the pattern of the Game at that time. The same commit also fixed a reset bug of the detail save: it keeps the stored posture when the post omits the three fields. Commit `e539bb7d` (2026-10-04, "surface failures and keep panel state through swaps") wrote the legend "Posture — saves automatically" and the Cancel note. Commit `fbc0feb5` (2026-10-26) moved the editor into the dialog and kept the split. It added scenario 29.6: a posture save leaves the dialog open with the draft. The commit messages give no reason for the split beyond that pattern (inferred). Commits `832191ad` and `57af9fe1` (2026-12-06) merged the Game side into one Save. The World editor kept the split.
- **The Game side (known).** The Game settings dialog became one Save on `/games/:id/settings`: see `work/issues/assets/quality-check-2026-12-12/drift-verdict.md`, the rows on `GameCatalogue` and `handlers/games.rs`. Four routes (`mode`, `posture`, `presets`, `rename`) became one.
- **The two pending issues (known).** Issue 16: the detail save and the posture save each read the whole World and write the whole row, with no lock. So the last write can restore old values. One Save removes the race. Issue 51: the tests do not check the request of a posture change. Its Games half is stale (checked 2026-12-14). Scenario 27.1 and the route `/games/:id/posture` no longer exist, and `test_games_posture_change_reaches_server` is gone. Only scenario 29.2 (`docs/specs/browser_worlds.md`) stays.
- **Questions.** One Save, or two rules with clearer copy? If one Save: does a Cancel undo all fields, and what happens to `/worlds/:key/posture`, scenario 29.2 and the `clearPostureStatus` script (`assets/dashboard-saves.js`)? What does the Create dialog do (it already saves with the form)?

Done when the owner has chosen, and the answer names the build ticket and what happens to issues 16 and 51 (closed into the build ticket, or kept).

## Answer

The owner accepted all four proposals (2026-12-15).

1. **One Save.** Narrator Mode, Perspective and Tense move into the Edit World form and save with "Update World". Cancel discards every change. The auto-save route `/worlds/:key/posture`, its handler, its Saved flag, the World part of `clearPostureStatus` and the note "Cancel applies to the details fields only…" go. The three fields set only the starting values of new Games in the World; existing Games keep their own settings (inferred from `GameSettingsDefaults::of_world`). Rejected: two save rules with a new name (it leaves the race of issue 16), and auto-save for every field (the map and rules are large JSON text).
2. **No group heading.** The three fields sit as plain fields, as in the Game settings dialog, in both the Edit World and the Create World dialogs. One hint under them reads: "New Games in this World start with this Narrator Mode, Perspective and Tense." Rejected: a heading "New Game defaults" or "Narration".
3. **The word "posture" leaves the code and the specs too** (agent's decision: the owner does not see it). The code and specs name the three fields directly.
4. **One build ticket:** [Save the World editor with one Save](09-build-one-save-for-the-world-editor.md). It closes the pending issues [The World detail save and the World posture save can overwrite each other](../../../issues/pending/16-bug-world-posture-and-detail-saves-can-overwrite-each-other.md) (one write path removes the race) and [The posture tests do not check the request the browser sends](../../../issues/pending/51-chore-the-posture-tests-do-not-check-the-request-the-browser-sends.md) (its last open part, scenario 29.2, goes with the auto-save; the new scenario checks the request of "Update World").

