# Save the World editor with one Save

Type: build
Status: claimed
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
- **Pending issues.** In the same commit, close [16](../../../issues/pending/16-bug-world-posture-and-detail-saves-can-overwrite-each-other.md) and [51](../../../issues/pending/51-chore-the-posture-tests-do-not-check-the-request-the-browser-sends.md) as the tracker says (`docs/agents/issue-tracker.md`), each with a line that points to this ticket.

Done when the dialog has one Save, the specs and tests match, the two pending issues are closed, and `python build.py` passes, including `browser`.
