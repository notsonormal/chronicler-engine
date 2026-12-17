# Prune and re-tier the browser test suite

Type: build (AFK)
Status: resolved
Blocked by: 11

## Question

Carry all 8 owner decisions of [Decide which browser scenarios to cut or re-tier](11-grilling-browser-suite-pruning.md) into `docs/specs/`, `tests/STRATEGY.md`, `tests/http/`, `tests/browser/stub/`, and `tests/browser/`.

## Scope

Follow every rule in `tests/STRATEGY.md` (especially never reusing a deleted scenario number, updating `docs/specs/` and test tags in the same commit, and naming the spec file on every `Scenario N.N` reference).

1. **`reportAnswer` sweep, shared failure rules, and `tests/STRATEGY.md` (Decision 1):**
   - Add the answer-3 client failure-reporting rule to `tests/STRATEGY.md`: `reportAnswer` routing is stated once and swept once (`browser_dashboard.md` `16.73`); a control keeps its own failure scenario only for an effect beyond the report and shared dialog/no-swap mechanisms.
   - Grow `browser_dashboard.md` `16.73` (re-merging `16.99`) into one sweep in `tests/browser/stub/reports.rs` covering all five branches of `assets/dashboard-errors.js`:
     - status `0` -> Unreachable banner (`#failure-banner`), `#notice` and form slots empty;
     - `[data-report-slot]` ancestor (`#rewrite-panel`) -> panel error slot (`.rewrite-refusal`) for `409`, `4xx`, and `5xx`;
     - `400`/`422` inside a form or `.edit-actions` with `[data-error-slot]` -> that form's slot, `#notice` empty;
     - other `409`/`4xx`/`5xx` -> `#notice` (`data-source="request"`), form slots empty;
     - line-1 summary vs line-2+ Details, and one-line answer with no Details control.
   - Move `16.19`'s `#notice` toggle-size check (`read_inline_error_sizes`) untagged into `tests/browser/stub/layout.rs`.
   - Delete the 14 pure routing/formatting scenarios and tests: `browser_dashboard.md` `16.99`, `16.19`, `16.83`, `16.79`, `16.20`, `16.25`, `16.71`, `16.58`, `16.59`; `browser_autoplay.md` `42.12`, `42.13`; `browser_story_log.md` `30.18`, `30.26`, `30.19`.
   - Keep `browser_screen.md` `44.17` as the one shared dialog-stays-open-on-error scenario (dialog open, `#edit-dialog-status` repeats summary, draft kept) and delete the 4 repeats (`browser_dashboard.md` `16.29`, `16.35`, `16.30`, `16.31`).
   - Keep `browser_dashboard.md` `16.34` as the one shared htmx `4xx`/`5xx` no-swap scenario (clicked row/card and button focus stay in place, covering both `4xx` and `5xx`) and delete the 4 repeats (`browser_dashboard.md` `16.32`, `browser_worlds.md` `29.5`, `browser_prompt_presets.md` `28.5`, `browser_llm_messages.md` `35.6`).
2. **Re-tier and prune `tests/browser/rewrite.rs` (Decision 2):**
   - Move `browser_rewrite.md` `48.1` (`.rewrite-btn` renders on the last Message only, Narration or Input) to `docs/specs/story_log.md` (with the next free scenario number in `story_log.md`, deleting `48.1`) and test it in `tests/http/story_log.rs` alongside `8.11`.
   - Add Rewrite stub fixture support in `tests/test_utils/stub_server/` as needed and create `tests/browser/stub/rewrite.rs` (registered in `tests/browser/stub/mod.rs` and `tests/browser/stub/runners.rs`) with 6 checks:
     - `48.2` (open panel replaces `.visual-sidebar`, focuses `#rewrite-request`);
     - `48.4` (close panel restores `.visual-sidebar`);
     - `48.11` (blank request blocked client-side, `aria-disabled="true"`, 0 `/rewrite` XHRs);
     - `48.15` (stale refusal keeps `#rewrite-request` text and chat — `.rewrite-refusal` routing also covered in `16.73`);
     - `48.16` (`.rewrite-diff-toggle` switches plain text vs `<del>`/`<ins>`);
     - `48.10` repurposed as a Tier-2 check for the client Rewrite scroll-position (`scrollPendingEntryIntoView`, `scrollDraftIntoView`, `updateRewriteScrollOnLoad`, long Draft scroll-to-top, prev-Draft and unrelated-screen-load `scrollTop` preservation) and in-flight `aria-disabled`/input-clear rules extracted from `48.10`/`48.12`/`48.14`.
   - Delete `browser_rewrite.md` `48.33` and `48.21` and their Tier-3 tests.
   - Slim `48.32` in `tests/browser/rewrite.rs` (and `docs/specs/browser_rewrite.md`) from 3 sub-runs (Delete, Reset, Switch) to 1 live trigger (Delete), keeping `.rewrite-gone`, hidden `#rewrite-form`, and `.rewrite-close` restoring `.visual-sidebar`.
   - Keep **8** Tier-3 checks in `tests/browser/rewrite.rs`: `48.12` (slimmed of moved scroll checks), `48.13`, `48.14` (slimmed of moved scroll checks), `48.20`, `48.30`, `48.31`, `48.32` (slimmed), `48.34`.
3. **Prune and merge non-Rewrite Tier-3 tests (Decision 3):**
   - Delete 6 scenarios and Tier-3 tests already covered at Tier 1 or Tier 2: `browser_prompt_presets.md` `28.2`, `browser_dashboard.md` `16.5`, `browser_worlds.md` `29.3`, `browser_games.md` `27.17`, `browser_options.md` `26.2`, `browser_settings.md` `40.9` (delete empty `tests/browser/settings.rs` module if no Tier-3 checks remain).
   - Fold `browser_prompt_presets.md` `28.8`'s `response_length` edit/reload assertion into `28.1` (`tests/browser/prompt_presets.rs`) and delete `28.8`.
   - Replace `browser_games.md` `27.23`, `27.24`, and `27.25` in `tests/browser/games.rs` with **1** Tier-2 `[data-shows-game-tab]` scenario (keeping `27.23` and deleting `27.24`/`27.25`) in `tests/browser/stub/games.rs` checking that Switch, Reset, and New Game from the Games tab all switch to the Game tab on `done`.
   - Merge `browser_autoplay.md` `42.1`, `42.3`, and `42.4` in `tests/browser/autoplay.rs` into **1** Tier-3 Autoplay lifecycle scenario (keeping `42.3`, deleting `42.1` and `42.4`): verify `#autoplay-cycles` default `"10"`, start held run, assert cycle-1 status within 3 s, disabled story controls, `.run-badge` on Games tab without reload, disabled Game settings Save with held reason, stop via `#stop-btn`, and verify Ready + re-enabled controls + `.run-badge` gone.
   - Keep the remaining **10** Tier-3 journeys untouched in scope: `16.6`, `16.12`, `27.12`, `27.13`, `26.4`, `26.8`, `28.1`, `28.7`, `29.7`, `50.2`.
4. **Collapse `#edit-dialog` load-survival checks (Decision 4):**
   - Keep `browser_screen.md` `44.20` in `tests/browser/stub/dialog.rs` and delete the other 6 load-survival scenarios and tests: `browser_screen.md` `44.21`, `44.22`; `browser_games.md` `27.4`, `27.6`; `browser_settings.md` `40.5`; `browser_llm_messages.md` `35.5`. Keep `16.49`, `42.8`, and `42.9` untouched.
5. **Merge slow-image scroll-pinning checks (Decision 5):**
   - Consolidate `browser_story_log.md` `30.29`–`30.34` in `tests/browser/stub/story_log.rs` into **2** scenarios (keeping `30.29` for pinned-follows covering `30.29`+`30.32`, and keeping `30.30` for unpinned-stays covering `30.30`+`30.31`+`30.33`+`30.34`; deleting `30.31`–`30.34`).
6. **Cut duplicate control-specific failure-recovery checks in Tier 2 (Decision 6):**
   - Merge `browser_dashboard.md` `16.40` (status 0), `16.98` (500), and `16.44` (409) into `16.40` (testing status 0, 500, and 409 in one check) and delete `16.98` and `16.44`.
   - Extend `browser_dashboard.md` `16.70` (`endPendingAfterRequest`) to cover both `409` and `500` on Retry/Retrigger/New Options, and delete `browser_autoplay.md` `42.7` and `browser_story_log.md` `30.5`, `30.10`.
   - Fold `browser_story_log.md` `30.16` (500 unlocks other rows) into `30.4` and delete `30.16`.
   - Delete `browser_dashboard.md` `16.55` (covered by `16.82`), `16.54` (strict subset of `16.81`), and `16.37` (strict subset of `16.38`).
7. **Cut non-failure duplicate-rule checks in Tier 2 (Decision 7):**
   - Delete `browser_screen.md` `44.11`, `browser_llm_messages.md` `35.3`, and `browser_dashboard.md` `16.27` (all covered by `44.13`'s 8-part engaged-state sweep).
   - Delete `browser_worlds.md` `29.4`, `browser_prompt_presets.md` `28.3`, and `browser_games.md` `27.3` (repeat `44.12`'s generic `applyFocusPlan` focus survival).
   - Fold `28.4`'s no-intermediate-focus assertion into `browser_dashboard.md` `16.46` and delete `browser_prompt_presets.md` `28.4`, `28.6`; `browser_settings.md` `40.3`; `browser_llm_messages.md` `35.1`, `35.2`.
   - Delete `browser_settings.md` `40.6` (repeats `40.4` + `40.8`).
8. **Move `30.24` to `layout.rs` and rebalance runner batches (Decision 8):**
   - Move `browser_story_log.md` `30.24` (pure CSS `opacity`, `cursor`, `::after` on busy edit Save) untagged into `tests/browser/stub/layout.rs` and delete scenario `30.24` from `docs/specs/browser_story_log.md`.
   - Rebalance `tests/browser/stub/runners.rs` and `tests/browser/runners.rs` (aiming for balanced wall times across batches; remove unused helper code/imports).
   - Check `docs/diataxis/reference/coding_standards/integration_test_standards.md` only if it cites any deleted scenario number or restates an updated rule.

## Done when

- `python scripts/validate_feature_spec.py` passes with zero missing/extra tags or broken references.
- `python build.py clippy`, `python build.py --no-browser`, and `python build.py browser` all pass (or full `python build.py`).
- `/simple-after-plan` has run and passed on the branch before proposing merge to `main`.


## Answer

Built on branch `test-suite-lean/14-browser-pruning` (`c3d0e7a9`, `651bc74d`, `2987ffc6`, `c3458cad`, 2026-12-16) and merged into `main` as `bc5e6583` (`52 files changed, +2,628 / -5,787` = `-3,159` net lines).

- **Counts before -> after:**
  - Declared browser scenarios (`docs/specs/browser_*.md`): `267 -> 199` (`-68`)
  - Tier-2 stub tagged (`tests/browser/stub/`): `227 -> 180` (`-47`); untagged: `34 -> 36` (`+2` in `layout.rs` for `16.19` toggle-size and `30.24` busy edit Save look)
  - Tier-3 full-stack (`tests/browser/`): `40 -> 19` (`-21` cold server+browser boots; `rewrite.rs` `17 -> 8`, new `tests/browser/stub/rewrite.rs` with 6 checks, `tests/browser/settings.rs` and 3 emptied stub modules deleted)
  - Tier-1 HTTP: `+1` (`Scenario 8.27` in `docs/specs/story_log.md` and `tests/http/story_log.rs`, moved from `browser_rewrite.md` `48.1`)
  - Runner batches: 8 stub batches (`24–33` checks each) and 4 full-stack batches (`4–6` checks each), `13` nextest tests in `browser`
- **Verification:**
  - `python3 scripts/validate_feature_spec.py`: `711 declared, 711 covered, 0 gap(s), 0 orphan(s), 0 untagged, 0 unwired, 0 surface mismatch(es)`
  - Full gate (`python3 build.py` on `2987ffc6`, log `logs/build_20261216_210250_457622.log` in worktree): passed in **`69.68 s`** (`guardrails` 262 passed in `1.79 s`, `integration` 1,013 passed in `13.33 s`, `browser` 13 passed in `48.20 s`), followed by `validate-docs` + `clippy` on `c3458cad` (`.agents/skills/verify-gate/SKILL.md` scenario ref update).
  - `/simple-after-plan` completed: document review, Standards + Spec reviews, `/chronicler-comment-fixer` (`-45` comment lines), full gate, and `/retro` (amended retro tickets 131 and 184; filed tickets 214 and 215 on `main` in `e091578c`).
- Unblocks [Run final wall-time benchmark and targeted mutation check](15-task-final-benchmark-and-mutation-check.md).
