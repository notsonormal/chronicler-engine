# Polish keyless Settings visibility and move test images into tests/data

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Finish two small UX and layout leftovers from [simplify ticket 07](07-task-fix-keyless-first-run-ux-and-seed-defaults.md). Make the active keyless Connection obvious immediately, and move the three test images out of `data/images/`.

## Context

- On a keyless first run, the active Narration Connection sits 6th in the 8-connection list on the Settings tab. The failed-send banner also hides the Connection name and `export <ENV_VAR>` hint inside collapsed `Details`.
- [Simplify ticket 07](07-task-fix-keyless-first-run-ux-and-seed-defaults.md) moved Test Realm JSON files to `tests/data/` via `--seed-dir`, but left `data/images/test_room.jpg`, `data/images/test_headshot_1.png`, and `data/images/test_headshot_2.png` in `data/images/` because the server only serves images from `data/`.

## Scope

1. **Keyless UX polish:**
   - Surface active Narration and Quantifier Connections at the top of the Settings connections list. A first-time user then sees the active keyless Connection without scrolling past inactive defaults.
   - Include the missing Connection name or actionable hint clearly in the keyless failure banner without losing the structured details disclosure. Update affected HTTP/browser specs and tests cleanly.
2. **Test images cleanup:**
   - Move `test_room.jpg`, `test_headshot_1.png`, and `test_headshot_2.png` from `data/images/` to `tests/data/images/`.
   - Update `tests/data/worlds/test/map.json` and `tests/data/characters/test/*.json` image paths, and let the image route serve from configured `--seed-dir` image folders (with path-traversal guards matching `data/images/`).

## Done when

- `data/images/` holds only shipped World art, with zero test images.
- A keyless first run makes the active Connection and fix obvious in both the failure banner and Settings.
- `python build.py --no-browser` passes cleanly.

## Answer

Resolved 2026-12-13. Ordered active Narration and Quantifier Connections first in `SettingsTemplate` (Scenario 20.79), surfaced the missing Connection name and actionable fix (`export <ENV_VAR>` or Settings) inside the two-line `MissingApiKey` banner while keeping the full `Details` disclosure (Scenario 38.21), moved the three test images from `data/images/` to `tests/data/images/` with updated test data paths, and served configured `--seed-dir` image folders safely with path-traversal and symlink-escape guards (Scenarios 32.3–32.4). Verified with `python build.py --no-browser` and browser `failure_display` tests.
