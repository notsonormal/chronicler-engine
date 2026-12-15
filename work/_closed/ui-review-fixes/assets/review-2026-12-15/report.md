# Dashboard UI review — `ui-review-fixes/integration` at `e1b02a01` (2026-12-15)

- **Date:** 2026-12-15
- **Branch / Commit:** `ui-review-fixes/integration` (`e1b02a01`)
- **Probe:** Detached worktree `/workspace/worktrees/chronicler-engine/ui-review-1215-probe`, server on port `3003`, DB `db/chronicler_3003.db`, World `redmist_estate`, real `opencode-go-deepseek-v4.1-flash` and `openrouter-gpt-4o-mini` Connections (plus intentional `ollama-gemma-4-26B` failure test).
- **Viewports:** `1280×800` primary throughout; `768×1024` and `375×812` checked for regressions only.
- **Activity:** ~12 real model turns across Novel mode and a newly created Interactive Fiction Game: plain Actions, Stop, Retry, Swipe switching, Delete, Retrigger Event, Edit + Save, Rewrite (2 Drafts, Show changes, Use this, close), slash menu `/options` (Edit and Use), `/impersonate`, Autoplay (2-cycle budget, stopped mid-cycle 2), Ollama failure + recovery, Settings Role and Connection management, Prompt Presets duplication / Mode default / active Game switch, and World Create / Edit dialogs.

**Verdict:** **Clean pass.** Every in-scope finding from [the 2026-12-14 review report](../review-2026-12-14/report.md) is **Fixed**. No new P1, P2, or P3 findings and no narrow-viewport regressions were found.

Severity scale: P1 = broken or loses data, P2 = the player misses something or gets misled, P3 = polish.

## Checklist against `review-2026-12-14/report.md`

### In-scope findings

| Finding (2026-12-14) | Status | Verification notes | Shot |
|---|---|---|---|
| **P2 — The Rewrite panel does not show the Draft when it arrives** | **Fixed** | Sending a request scrolls `.rewrite-pending` (`Writing a Draft…`) into view (`scrollTop: 144`, `scrollHeight: 675`, `clientHeight: 531`). When the Draft arrives, `.rewrite-part` scrolls the request (`reqRect.top: 143`, +16 px from container top) and start of the Draft (`draftRect.top: 205`) to the top of view. Unrelated screen reloads keep `.rewrite-part.scrollTop` unchanged (`420` -> `420`). Clicking `›` generates Draft `2 / 2` and scrolls the new Draft into view (`reqTopDelta: 16`, `draftTopDelta: 78`). `Show changes` highlights inline `<ins>`/`<del>` diffs, and `Use this` marks `✓ Used` and applies Swipe `2 / 2` in the story log. | [05-rewrite-pending.png](05-rewrite-pending.png), [06-rewrite-draft.png](06-rewrite-draft.png), [07-rewrite-diff.png](07-rewrite-diff.png), [08-rewrite-used.png](08-rewrite-used.png) |
| **P2 — The Prompt Presets tab says "Active" for a preset that the Game does not use** | **Fixed** | Built-in defaults show `Built-in` plus `Novel default` / `Interactive Fiction default` badges with tooltips (`"New Novel Games, and Games switched to Novel, start with this preset."` / `"New Interactive Fiction Games, and Games switched to Interactive Fiction, start with this preset."`). Custom presets show `Make Novel default` / `Make Interactive Fiction default` buttons (tested toggling `Novel default` to `Default (Copy)` and back). Active Game presets carry `Used by this Game`; switching the active Game's System preset to `Default (Copy)` moves `Used by this Game` onto the copy while `Default` keeps `Built-in` and `Novel default`. Creating and switching Games updates `Used by this Game` live without reload. | [15-prompt-presets-initial.png](15-prompt-presets-initial.png), [16-presets-used-by-game.png](16-presets-used-by-game.png) |
| **P3 — The status reads "Generating narration…" while `/impersonate` writes the player's Input** | **Fixed** | During `/impersonate`, `#status-display` reads `"Writing an Impersonate Input…"`. During Autoplay's impersonate step, `#status-display` reads `"Autoplay: cycle 2/2 Writing an Impersonate Input…"`. | [10-impersonate-status.png](10-impersonate-status.png), [11-autoplay-impersonate.png](11-autoplay-impersonate.png) |
| **P3 — The World editor has two save rules in one dialog, and shows a word that is not in the glossary** | **Fixed** | Edit World dialog has one Save button (`Update World`) and `Cancel`, no `"Posture"` heading, no fieldset/legend, and no split-save note. Under Narrator Mode, Perspective, and Tense it shows `"New Games in this World start with this Narrator Mode, Perspective and Tense."`. `Cancel` sent 0 requests and discarded select edits; `Update World` persisted `interactive_fiction` / `third` / `present` across reload (restored afterwards). Create New World also omits `"Posture"` and shows the same hint. | [17-world-editor-top.png](17-world-editor-top.png), [19-world-create.png](19-world-create.png) |
| **P3 — Settings: weak feedback on Role changes and refused deletes** | **Fixed** | Changing Quantifier to `openrouter-gpt-4o-mini` shows `Saved` on `#role-saved-quantifier` while `#role-saved-narrator` stays blank. In-use Connections disable `Delete` with the server's refusal sentence in `title` (e.g., `"Quantifier uses this connection. Change the Quantifier role above before deleting it."`). Deleting down to one Connection leaves its `Delete` button disabled with `title="Cannot delete the last connection"`. | [03-settings-role-saved.png](03-settings-role-saved.png), [25-settings-last-connection.png](25-settings-last-connection.png) |
| **P3 — Small (a): Options show raw Markdown from the model (`*Mrs. R.*`)** | **Fixed** | Option 2 returned `"Tell me, *Gabriella* — ..."` and rendered `*Gabriella*` inline as `<em>Gabriella</em>` inside the button alongside curly `<q>` quotes. Clicking Edit populated `#command-form input[name="command"]` with the raw `*Gabriella*` text without submitting; clicking Use posted `/action/check` with the raw `*Gabriella*` text. | [09-options-dock.png](09-options-dock.png) |
| **P3 — Small (b): The Options label starts in lower case** | **Fixed** | `#options-dock` header reads `"Options — pick one, or type your own"`. | [09-options-dock.png](09-options-dock.png) |
| **P3 — Small (e): LLM Messages labels the Story memory Role "MEMORY"** | **Fixed** | Rows in LLM Messages display Role by glossary name `"Story memory"` (styled uppercase as `STORY MEMORY` in `.llm-message-agent`) alongside the `Story memory` badge. | [14-llm-messages-story-memory.png](14-llm-messages-story-memory.png) |

### Out-of-scope findings (tracked in other maps per `map.md`)

Recorded for completeness; none are part of `ui-review-fixes`:

- **Story log scroll follow after Retry/Retrigger, Options dock hiding end of Narration, and focus jump after Delete (Small c/d)** — handed to `work/wayfinder-maps/story-log/map.md` and `work/wayfinder-maps/dashboard-design/map.md`. Still observable during play (Retry left `scrollTop: 0, max: 2`; Delete + Retrigger left `scrollTop: 892, max: 1382`; Options dock covered the tail of `Gabriella Introduction` in [09-options-dock.png](09-options-dock.png)), and Delete still uses native `window.confirm()`.
- **Third Character portrait clipped at 1280 px** — tested layout choice handed to `work/wayfinder-maps/dashboard-design/issues/08-the-visual-sidebar.md`; observed in [04-entrance-hall.png](04-entrance-hall.png) with `Gabriella`, `Lisette`, and `Louise`.
- **World editor labels ending in colons (`Key:`, `Name:`)** and **Settings refused-delete notice styling** — handed to `work/wayfinder-maps/dashboard-design/map.md`.
- **Phone (`375×812`) compact heights / tab bar overflow** — handed to `work/wayfinder-maps/dashboard-design/map.md` (not planned).
- **LLM Messages record title repeating the Role (`Story memory (Story memory) · 20:56:30`)** — already tracked in `map.md` under *Not yet specified*.

## Gameplay flow coverage (`1280×800`)

- **Initial dashboard & screen parts:** Opened `Redmist Estate — 15 Dec 2026 (1)` cleanly ([01-initial.png](01-initial.png)).
- **Send & Stop:** Submitted an Action (`Generating narration…`), clicked `#stop-btn`; status returned to `Ready`, Input/Send restored, and no late Narration entered `#story-log`.
- **Turn flow, Retry, Swipes, Delete, Retrigger Event, Edit:** Played turns from `Front Gates` into `Main Courtyard` and `Entrance Hall`, firing the `Gabriella Introduction` Trigger ([04-entrance-hall.png](04-entrance-hall.png)). Verified Retry (`2 / 2`), Previous/Next swipe switching (`1 / 2` <-> `2 / 2`), Delete of the Event Narration restoring `.retrigger-btn` on the Entrance Hall Narration, Retrigger appending a fresh `Gabriella Introduction` Event Narration, and inline Edit + Save.
- **Rewrite:** Tested full lifecycle across two Drafts, `Show changes`, `Use this`, unrelated revision reload scroll stability, and closing the panel back to `.visual-sidebar` ([05-rewrite-pending.png](05-rewrite-pending.png), [06-rewrite-draft.png](06-rewrite-draft.png), [07-rewrite-diff.png](07-rewrite-diff.png), [08-rewrite-used.png](08-rewrite-used.png)).
- **Slash menu, `/options`, `/impersonate`, Autoplay:** Selected `/options` and `/impersonate` via `#slash-menu` click; verified Options label, inline markdown, Edit/Use raw text ([09-options-dock.png](09-options-dock.png)); verified `/impersonate` status ([10-impersonate-status.png](10-impersonate-status.png)); started 2-cycle Autoplay, verified `"Autoplay: cycle 2/2 Writing an Impersonate Input…"`, and stopped via `#stop-btn` back to `Ready` ([11-autoplay-impersonate.png](11-autoplay-impersonate.png)).
- **Failure & recovery:** Switched Narrator to `ollama-gemma-4-26B`, triggered a turn; status showed `"The language model could not be reached."` with `Details`, `#failure-banner` raised `Narrator failed` and `Story memory failed` (`Details` + dismiss `×`), Action input kept typed text and stayed enabled, and Settings showed `Degraded` with timestamp ([12-failure-state.png](12-failure-state.png)). Restored `opencode-go-deepseek-v4.1-flash` and sent a turn; Narrator recovered to `Healthy` and status returned to `Ready`.
- **Interactive Fiction New Game:** Created `IF Smoke Game` in Interactive Fiction mode (`second` person), verified `Prompt Presets` updated `Used by this Game` to the IF defaults, played a turn (`look at Carla` saved as Input + Narration), and switched back to Game 1 while staying on `Prompt Presets` (panel reloaded and updated `Used by this Game`).

## Narrow viewport regression check (`768×1024` and `375×812`)

- **`768×1024`:** Checked Game ([20-game-768.png](20-game-768.png)), Prompt Presets, and Settings. Same stacked layout and `97px` visual sidebar strip as 2026-12-14; Prompt Presets badges/buttons and Settings Role/Connection rows wrap and fit without clipping or horizontal overflow.
- **`375×812`:** Checked Game ([21-game-375.png](21-game-375.png)) and Rewrite panel ([22-rewrite-375.png](22-rewrite-375.png)). No new regressions vs 2026-12-14; `CURRENT TEXT` in the Rewrite panel is visible without clipping when Options is closed. Cleared `Emulation.clearDeviceMetricsOverride` back to `1280×800`.

## New findings

None (0 P1, 0 P2, 0 P3).

## Endpoint, console, and log checks

- **All 10 `/screen?parts=<name>` endpoints returned HTTP `200`:** `header` (152 B), `story-log` (3909 B), `visual-sidebar` (483 B), `options-dock` (46 B), `status-display` (106 B), `settings` (13781 B), `prompt-presets` (9739 B), `games` (1729 B), `worlds` (1648 B), `llm-messages` (546 B).
- **Browser console / uncaught errors:** `0` (`window.__probeConsoleErrors` empty).
- **Server log (`logs/chronicler_20261215.2026-12-15.log`):** Only the expected `localhost:11434` Ollama network failures during the intentional failure test (job 17: 2 Story memory retries + 1 Narrator attempt) and the expected `job 1: the entry moved on; the Job ends` warning when Stop was clicked. Zero panics or unexpected errors.
