# Show that a Role change saved, and explain an in-use Connection's Delete before the click

Type: build
Status: resolved
Blocked by: —

## Question

Can Settings show a "Saved" sign when a Role's Connection changes, and disable Delete on a Connection that a Role uses, with the reason in its title?

## Context

Source: the [review report](../assets/review-2026-12-14/report.md), finding "Settings: weak feedback on Role changes and refused deletes". The look of the refusal notice (warning colour, the 32 px push) is out of scope: see the map.

- **Role selects (known, code verified 2026-12-14).** `#role-select-narrator` and `#role-select-quantifier` (`src/adapters/driving/http/settings/templates/settings.rs:44`) post to `/connections/set-narrator` and `/connections/set-quantifier` on change with `hx-swap="none"`. They show no "Saved" sign. The rows come from `role_rows` (same file, line 142), which lists two Roles only.
- **The mechanism to reuse (known).** The Text Check form has `data-saved-flag="text-check-status"` and a `<span class="text-check-status saved-flag" id="text-check-status" data-keep="data-saved">` (`settings.rs:351` and `:356`). `assets/dashboard-saves.js` (`flagSaved`, `settleSave`, line 45 onward) sets `data-saved` on the flag after a done answer. The World posture selects use it too. It needs a flag element that `data-keep` protects from the screen morph. Check that it works for a `select` that sits outside a form.
- **Delete (known).** The button (`settings.rs:67`) posts `/connections/:id/delete` with `hx-confirm`. `delete_connection_handler` (`src/adapters/driving/http/settings/handlers/settings.rs:348`) refuses with HTTP 400 through `remove_refusal` (line 32): "<Role> uses this connection. Change the <Role> role above before deleting it." ([the refusal](../assets/review-2026-12-14/22-settings-delete-refused.png)). The same code refuses the last Connection ("Cannot delete the last connection").
- **The badges (known).** Each Connection row already shows a "Narrator" or "Quantifier" badge when a Role uses it (`settings.rs:60` and `:61`).
- **Change.** A "Saved" sign like the Text Check's for each Role row. The Delete button of an in-use Connection is disabled, with a `title` that names the Roles. The server refusal stays as the guard. Decide in the build whether the last Connection gets the same treatment (inferred: yes, with the title "The last Connection cannot be deleted"). Say what you chose in the ticket answer.
- **Specs.** `docs/specs/browser_settings.md`. Add scenarios for the sign and the disabled button, and keep the scenario that checks the refusal. Test first. Run `python build.py browser`. End with `/simple-after-plan`.

Done when:

- A Role change shows "Saved" after the server accepts it, and the sign clears on the next change.
- The Delete of an in-use Connection is disabled, with a title that names its Roles.
- The refusal still works through a direct request.
- The specs and tests match.

## Answer

Built on 2026-12-15 in branch `ui-review-fixes/05-settings-feedback`:

- **Role Saved sign:** each Role select now carries `data-saved-flag` for its row's `role-saved-<role>` flag, reusing the Text Check `saved-flag` mechanism (`assets/dashboard-saves.js`). It shows "Saved" after the server accepts the change and clears when the next change starts.
- **Delete disabled before the click:** the Settings panel disables Delete on a Connection that a Role uses, with a `title` carrying the same refusal sentence as the server, using the Role names shown on the screen. The server refusal stays as the guard. The disabled state comes from the domain's delete-refusal check, and both the title and the server refusal take their sentence from `SettingsTemplate::connection_delete_refusal_text`, so the button and the direct request cannot disagree.
- **Last Connection choice:** yes, the last Connection gets the same treatment. Its Delete is disabled with the title "Cannot delete the last connection", matching the server refusal, which stays as the guard. The last-Connection check has the same precedence as the deletion itself.
- **Specs & tests:** added Scenario 20.80 in `docs/specs/settings.md`, extended Scenario 40.6 in `docs/specs/browser_settings.md` to cover both the Text Check and Role controls, and added Scenarios 40.8 and 40.10 in `docs/specs/browser_settings.md`, with HTTP and browser tests written first. `python build.py --no-browser`, the Settings browser batch and the full `python build.py` gate passed.
