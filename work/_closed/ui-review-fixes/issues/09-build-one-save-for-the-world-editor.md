# Save the World editor with one Save

Type: build
Status: resolved
Blocked by: 03

## Question

Can the Edit World dialog save Narrator Mode, Perspective and Tense with its other fields through "Update World", with no auto-save and no word "posture"?

## Context

The decision is in the answer of [Decide whether the World editor saves with one Save, like the Game settings dialog](03-grilling-one-save-for-the-world-editor.md). Source finding: the [review report](../assets/review-2026-12-14/report.md), "The World editor has two save rules in one dialog…", and [the editor](../assets/review-2026-12-14/39-world-editor-bottom.png).

- **The dialog (known, 2026-12-15).** `src/adapters/driving/http/worlds/templates/worlds.rs`: the Create form has a `posture-group` fieldset with the legend "Posture" inside the form. The Edit form has the note "Cancel applies to the details fields only. Posture saves automatically." and, below the form, the fieldset `#world-posture-group` with the legend "Posture — saves automatically" and `#world-posture-status`. Both render the selects with the macro `posture_selects`.
- **The save routes (known).** `update_world_handler` saves the details, and keeps the stored Narrator Mode, Perspective and Tense when the post omits them (`docs/specs/worlds.md` scenarios 25.1 and 25.2). `update_world_posture_handler` with `WorldPostureForm` serves `/worlds/:key/posture` (route in `src/adapters/driving/http/builders/router.rs`, also listed in `src/adapters/driving/http/utils/answer_words.rs`). The script part is `clearPostureStatus` in `assets/dashboard-saves.js`.
- **The new copy.** No legend. One hint under the three fields: "New Games in this World start with this Narrator Mode, Perspective and Tense." Same in the Create dialog. Use the hint style of the Game settings dialog (`game-settings-hint`, `src/adapters/driving/http/games/templates/game_settings.rs`) or a shared class.
- **Specs and tests to change.** Remove `docs/specs/worlds.md` scenario 25.5 and `docs/specs/browser_worlds.md` scenarios 29.2 and 29.6 with their tests. Check scenarios 25.1 to 25.3 and 25.6 for the word "posture" and for the omit-and-keep rule: decide whether the update still needs to keep stored values when a post omits them, now that the form always sends them, and record the choice. Add a browser scenario: changing the three selects and pressing "Update World" sends them, and the World shows them on the next open; Cancel discards them.
- **The word.** Remove "posture" from the product copy, the code names, the CSS classes and the specs. The generated `http_routes.md` changes with the route.
- **Pending issues.** In the same commit, close [16](../../../issues/closed/16-bug-world-posture-and-detail-saves-can-overwrite-each-other.md) and [51](../../../issues/closed/51-chore-the-posture-tests-do-not-check-the-request-the-browser-sends.md) as the tracker says (`docs/agents/issue-tracker.md`), each with a line that points to this ticket.

Done when the dialog has one Save, the specs and tests match, the two pending issues are closed, and `python build.py` passes, including `browser`.

## Answer

Resolved on branch `ui-review-fixes/09-world-one-save` (2026-12-15):

- **One Save and Cancel in the World editor.** Moved `narrator_mode`, `narrative_perspective`, and `narrative_tense` inside `<form>` in `src/adapters/driving/http/worlds/templates/worlds.rs` as plain `<label>` fields (no `<fieldset>`, no `<legend>`) with one shared-style hint (`class="form-field-hint"`, shared with `.game-settings-hint` in `assets/styles.css`): `"New Games in this World start with this Narrator Mode, Perspective and Tense."` Both Create World and Edit World forms save all fields through one submit and discard unsaved changes on Cancel.
- **Removed auto-save route and `"posture"`.** Removed `POST /worlds/:key/posture`, `update_world_posture_handler`, `WorldPostureForm`, its `ANSWER_WORDS` row, `#world-posture-status`, `"Cancel applies to the details fields only. Posture saves automatically."`, `clearPostureStatus()` (`assets/dashboard-saves.js`), `.posture-group` / `.form-scope-note` (`assets/worlds.css`), and all remaining `"posture"` identifiers, CSS classes, comments, and prose across `src/`, `assets/`, `docs/specs/`, `docs/diataxis/`, and `tests/`. Regenerated `docs/diataxis/reference/frontend/http_routes.md`.
- **Omit-and-keep decision (`docs/specs/worlds.md` 25.1–25.3, 25.6).** Now that both Create World and Edit World forms sit inside `<form>` and always submit `narrator_mode`, `narrative_perspective`, and `narrative_tense`, `WorldForm::parse_mode_perspective_tense` requires all three fields and parses them strictly via `FromStr` in both `create_world_handler` and `update_world_handler`, returning `400 Bad Request` and mutating nothing when any field is omitted or unknown. Keeping omit-and-keep would be dead backward compatibility for the removed split-save form, and falling back to defaults risks silently resetting an Interactive Fiction / Second-person / Present World on an incomplete POST; strict validation matches `GameSettingsFields::read` (`src/adapters/driving/http/games/forms.rs`). Retired scenarios `25.1`–`25.3`, `25.5`, `25.26`, and `25.27`, added `25.28` and `25.29`, and aligned `25.6` and `25.24`.
- **Browser coverage and closed issues.** Retired `docs/specs/browser_worlds.md` scenarios `29.2` and `29.6` and added `Scenario 29.7` (`check_world_update_saves_mode_perspective_and_tense_and_cancel_discards` in `tests/browser/worlds.rs`), verifying that Cancel sends no request and discards edits, changing the three selects alone sends no request, and `"Update World"` sends `POST /worlds/test` with `narrator_mode`, `narrative_perspective`, and `narrative_tense` and persists them across a reload. Appended resolution notes to issues [16](../../../issues/closed/16-bug-world-posture-and-detail-saves-can-overwrite-each-other.md) and [51](../../../issues/closed/51-chore-the-posture-tests-do-not-check-the-request-the-browser-sends.md) and closed both with `scripts/move_issue.py`.
