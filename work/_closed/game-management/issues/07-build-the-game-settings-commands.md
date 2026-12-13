# Build the Game settings commands

Type: task
Status: resolved
Blocked by: —

## Question

Build the server side of the settings dialog: a create that takes a Display name and Game settings, and one Save that writes the Display name and the Game settings of a Game together.

## Context

- Design: the `## Answer` of [Find the server changes](01-find-the-server-changes.md) (one `ConfigChange` for the whole form, one Save route that replaces the mode, posture, presets and rename routes, the validation order) and the `## Answer` of [Decide the contents of the Game settings form](03-decide-the-game-settings-form.md) (edit rules).
- Reuse `GameSettings` from [Reset keeps the name and the Game settings](02-reset-keeps-name-and-settings.md). `create_game` keeps a form with no settings for `src/bootstrap/init_game.rs`.
- Rename the code words "config" to "Game settings" where they mean Game settings (`ConfigChange`, `save_config`), because `CONTEXT.md` lists "Game config" under _Avoid_.
- The old routes and their specs go when the dialog lands in [Build the Game settings dialog](08-build-the-game-settings-dialog.md); this ticket may keep them until then.
- Test first. For each value a test says is kept or written, the test must fail if the code takes that value from the other path (the World or the registry). Ends with `/simple-after-plan`.
