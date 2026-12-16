# Dashboard UI review — main at 88427bbc (2026-12-14)

Probe: detached worktree `/workspace/worktrees/chronicler-engine/ui-review-1214`, own server on port 3001, own DB `db/chronicler_3001.db`, World `redmist_estate`, real OpenCode Go connections. About 25 real turns: plain Actions, Stop, Retry, Swipes, Retrigger, edit, delete, Rewrite, `/options`, `/impersonate`, `/guide`, Autoplay (2 cycles), a Narrator failure (Narrator switched to the Ollama Connection), recovery, a new Game in Interactive Fiction mode, and an opening-Swipe Retry. Shots are in this folder. No console errors all session. The engine log holds only the expected failures.

Severity: P1 = broken or loses data, P2 = the player misses something or gets misled, P3 = polish.

## New findings

### P2 — The story log stops following its bottom after a change that grows an entry without adding one

After Retry on the last Narration, the Quantifier fired an Event and appended a new Narration. The log was left 299 px above its bottom, so the new Narration was out of view (`05-after-retry.png`, `06-event-narration.png`). Retrigger Event did the same, with a 380 px gap (`13-retrigger-below-fold.png`).

Cause (known, from the code): `assets/dashboard-story-log.js:283` follows the bottom only when a load adds an entry (`addsSavedEntry || addsMemoryLine || addsPendingEntry`). A Swipe that only grows the last entry skips the follow, and line 290 then stores "not pinned". Spec scenarios 30.20, 30.21 and 30.33 cover grow-without-add only for a log the player had scrolled away from.

### P2 — Opening the Options dock hides the end of the last Narration

The dock shrinks `#story-log`, but the log keeps its old scroll offset. 197 px of the Narration that the Options belong to went behind the dock (`15-options-dock.png`). Same family as the finding above.

### P2 — The Rewrite panel does not show the Draft when it arrives

After the Draft arrives, `.rewrite-part` stays at scrollTop 0 with 281 px below. The Draft, its "Show changes" toggle, its counter and "Use this" are below the fold (`08-rewrite-draft.png`, `09-rewrite-draft-scrolled.png`). Opening the panel also narrows the story log, so the Message under rewrite is partly out of view.

### P2 — The Prompt Presets tab says "Active" for a preset that the Game does not use

"Active · Novel" and "Set Active (Novel)" set the engine-wide default for each Narrator Mode (`activate_preset_handler` writes `settings.set_active_preset`). Each Game now picks its own presets in Game settings. I set this Game's System preset to "Default (Copy)". The tab still marked "Default" as "Active · Novel", and it offered "Set Active (Novel)" on the copy that the Game was using (`40-presets.png`).

### P3 — The status reads "Generating narration…" while `/impersonate` writes the player's Input

`src/domain/model/agent.rs:67` maps `Impersonate` to `Step::Narrating`. Autoplay's impersonate step shows the same label (`16-impersonate.png`, `17-autoplay.png`).

### P3 — The World editor has two save rules in one dialog, and shows a word that is not in the glossary

"Update World" and "Cancel" sit in the middle of the dialog. Below them, a box headed "Posture — saves automatically" saves Narrator Mode, Perspective and Tense on change, with the note "Cancel applies to the details fields only." (`39-world-editor-bottom.png`). The Game settings dialog was merged into one Save in the recent simplify work. The World editor was not. "Posture" is not in `CONTEXT.md`, which says product copy uses glossary words and no competing word (`src/adapters/driving/http/worlds/templates/worlds.rs:129`). The World editor's labels also end in colons ("Key:", "Name:"), and the Game settings labels do not.

### P3 — The third Character portrait is clipped at 1280 px

With three Characters present, `.character-portraits` (`assets/styles.css:555`, `flex-wrap: nowrap`, `overflow-x: auto`) is 249 px wide and its content is 268 px. The third portrait loses about 19 px, and a sideways scrollbar appears while the space below is empty. Dashboard-design ticket 08 does not mention this desktop case.

### P3 — Settings: weak feedback on Role changes and refused deletes

- Changing a Role's Connection shows no "Saved" sign. The Text Check form has one.
- Delete on a Connection that a Role uses is refused with a clear sentence (`22-settings-delete-refused.png`). But the button is not disabled up front, the notice has no warning colour or icon, and it pushes the tabs down about 32 px.

### P3 — Small polish

- Options show raw Markdown from the model (`*Mrs. R.*`), because the dock renders plain text. The story log renders the same mark as italics (`50-game-768.png`).
- The Options label starts in lower case: "options — pick one, or type your own".
- Delete on a story entry uses the browser's own `confirm()` box, not an app dialog. After the delete, focus lands at the top of the previous entry, which scrolls the log away from its bottom.
- LLM Messages labels the Story memory Role "MEMORY". The banner, the badge and the glossary say "Story memory" (`34-llm-messages-bottom.png`).

### Phone (adds to the tracked note in `work/wayfinder-maps/dashboard-design/map.md`)

At 375×812 with Options open, the story log gets 137 px. The opened Rewrite panel gets 68 px, and its "Current text" heading is clipped (`51-game-375.png`, `52-rewrite-375.png`).

## Already tracked (not reported again)

- The story column sits left-aligned with a wide right gap at 1280 px (dashboard-design ticket 03).
- At 768 px the sidebar becomes a 97 px strip with `overflow: hidden`, so the Room image is cropped and the portraits are hidden (`50-game-768.png`). At phone width the tab bar overflows. Both are in the dashboard-design map, marked not a current priority.
- An empty Options dock after a turn is expected unless "Generate options after each narration" is on (options spec 24.6, 24.29, 24.30).

## Verified working

- Turn flow: pending Input row within about 150 ms, story controls locked during the Job, Send freed once the Narration is saved (it was free while Options were still generating), "Continue" label on an empty input.
- Stop: ends the Job within about 100 ms, gives the Action back, and keeps the late answer out of the story.
- Retry, Swipe switching, opening-Swipe Retry on a new Game, Retrigger Event.
- Edit with Ctrl+Enter, and delete of the last Message.
- Rewrite: Draft, change view (pressed style on the toggle), "Use this" makes the Draft the active Swipe, close.
- Slash menu, `/options`, choosing an Option, `/impersonate`, `/guide`, Autoplay (2 cycles in 46 s, log stayed pinned).
- Narrator failure: status line "The language model could not be reached." with a Details popover, the dismissible per-Role banner (dismissal survives a reload), the Action given back, the Settings Role row "Degraded" with a timestamp, and recovery to "Healthy" after the next good call.
- Game settings: the Author's Note saves and reaches the last prompt message as `<AuthorsNote>`, with `{{user}}` replaced by "Julian". "Generate options after each narration" works.
- LLM Messages: the Game filter, ERROR rows, and the record view.
- New Game: World change updates Perspective, Mode change updates presets, and the new Game opens in Interactive Fiction mode in second person.

## Update (2026-12-14, charting)

The finding "The third Character portrait is clipped at 1280 px" is a tested layout choice, not a bug. `check_character_portraits_horizontal_layout` in `tests/browser/stub/layout.rs` asserts `flex-wrap: nowrap` and a sideways scroll (`overflow-x: auto`) for `.character-portraits`. Dashboard design ticket 08 keeps a rule that the sidebar must fit a compact row on a phone. So the finding went to the Dashboard design map.
