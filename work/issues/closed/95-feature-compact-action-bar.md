# Compact action bar: a "More actions" menu and icon buttons

Source: owner, 2026-12-16, while planning [issue 89](../closed/89-feature-options-button-and-guided-options.md). An outlined Options button beside Send was mocked first. The owner rejected it, because Send, Continue and Autoplay are already too large and take width from the input, and each new action would make this worse. All decisions below were accepted in one planning session (lplan, 2026-12-16).

## Problem

Today the action bar holds the input, a wide Send/Continue button (150 px), Stop beside it during a Job, a Cycles field, and a wide Autoplay button (120 px) (`assets/index.html` near `#action-area`, `assets/styles.css` from `#submit-btn`). On a 375 px screen each control takes a full-width row. There is no place for a new action, such as the Options button of issue 89, without one more large button.

## Prior art (read 2026-12-16)

- **SillyTavern** (`public/index.html`, `scripts/power-user.js`): a ☰ menu on the **left** of the input holds Regenerate, Impersonate, Continue, Author's Note and more. Extensions add a 🪄 menu next to it. On the right there is only Send by default; Stop shows during a generation. Quick Impersonate and Continue buttons on the right exist but are off by default (`quick_impersonate: false`, `quick_continue: false`).
- **Marinara Engine** (`packages/client/src/components/chat/ChatInput.tsx`, `QuickReplyMenu.tsx`): small round icon buttons inside the input frame. Stop takes Send's place during a generation. Quick replies (Post only, Guide reply, Impersonate, custom) open from a ⋯ menu beside Send. One enabled action shows as a direct icon. Each entry has a name and a description. A disabled entry shows its reason in the tooltip.

## Decisions (owner, 2026-12-16)

1. **Layout.** ⋯ "More actions" on the left, then the input, then Send as an icon button on the right. Every action other than Send goes into the menu. (SillyTavern's place: a slip near one control cannot trigger the other.)
2. **Stop replaces Send** while a Job runs, as a red square icon in the same place. ⋯ is disabled during a Job. During Autoplay the bar shows its progress and Stop, as today.
3. **Menu entries**, each with an icon, a name, a one-line description, and its slash command:
   - **New Options** (`/options`): runs at once, without a direction.
   - **Impersonate** (`/impersonate`): runs at once, without a direction.
   - **Guide…** (`/guide`): puts `/guide ` into the input and focuses it.
   - **Autoplay…**: opens a Cycles field (default 10) and a Start button inside the menu. It posts the same `/autoplay` form as today.

   A direction is always typed as a slash command; no menu entry reads the input. This matches issue 89's choice for the Options button.
4. **Tooltips** say what will happen, and a disabled control says why: for example "Continue — the narrator writes what happens next (Enter)", "Send your action (Enter)", "Stop the generation", "More actions — unavailable while the narrator is writing". The same text is the `aria-label`. Native `title` tooltips; no drawn tooltips.
5. **Send's icon changes** with the input: a paper plane for Send, ≫ for Continue when the input is empty. The existing CSS rule `.action-area:has(#command-input:placeholder-shown)` switches it, as it switches the label today.
6. **The Options dock keeps its refresh icon**, the one-click way to get new Options while Options are shown.
7. **Keyboard:** `<button aria-haspopup="menu">`; arrow keys, Home/End, Enter and Esc. Reuse what fits from the slash menu (`assets/dashboard-slash-menu.js`).
8. **Phone width:** one row: ⋯, input, Send. The menu opens upward from ⋯ and fits 375 px.

The static mock is in [`assets/95-compact-action-bar-mock/`](../assets/95-compact-action-bar-mock/index.html). It loads `/assets/styles.css`, so serve it from the repo root (`python -m http.server 19450 --bind 0.0.0.0`, then open `/work/issues/assets/95-compact-action-bar-mock/index.html`). The versions "Menu on the left" are the decided layout. The other versions show the menu beside Send, which was not chosen.

### Amendment (owner, 2026-12-16, prototype review)

In Decision 3, the owner unified **Options** (`/options`), **Impersonate** (`/impersonate`), and **Guide** (`/guide`) to **prefix-and-focus**: each item closes the menu, prepends its slash command at the front of `#command-input` (preserving typed text, or cleanly replacing an existing leading slash command), focuses `#command-input`, and syncs the Send/Continue button. **Autoplay…** stays inline inside the menu.

## What already exists

- `send_control_answer` and `autoplay_controls_answer` (`src/adapters/driving/http/layout/handlers/action_controls.rs`) render Send/Stop and Autoplay/Stop from the busy state (`Busy::is_send_free`, `Busy::is_autoplay`).
- The action-area state machine `moveActionArea` (`assets/dashboard-action-area.js`) and `.action-area[data-state="autoplay"]` rules hide controls during Autoplay.
- `SLASH_COMMANDS` (`assets/dashboard-slash-menu.js`) lists the three slash commands; the slash menu already has roving focus.

## Blast radius

- About 15 browser test files refer to `#submit-btn`, `#autoplay-btn`, `#autoplay-cycles` or `#stop-btn` (`tests/browser/`). Keeping these ids on the new controls limits the change.
- `docs/specs/browser_dashboard.md`, `browser_autoplay.md`, `browser_slash_menu.md`, `dashboard.md`, `autoplay.md`, and the frontend reference `docs/diataxis/reference/frontend/dashboard.md`.
- Phone and tablet rules in `assets/styles.css` (`@media (max-width: 480px)` and `(min-width: 481px) and (max-width: 900px)`).

## Not in scope

- The Options direction itself (issue 89).
- Pinning chosen actions beside the input, or showing a single enabled action as a direct icon (Marinara's quick-reply rules). Revisit when the menu holds many entries.
- Player-saved quick replies.
- Autoplay picking an Option ([prompt-evals-2 ticket 03](../../wayfinder-maps/prompt-evals-2/issues/03-options-presets-in-a-whole-game.md)).

## Done when

- The bar matches the decisions at 1280, 768 and 375 px, and the old wide Send/Autoplay buttons are gone.
- Spec scenarios cover the menu entries, Stop in Send's place, the disabled ⋯ during a Job, the Send/Continue icon, and the keyboard, with tests per `tests/STRATEGY.md` (tier 1 for the server-rendered controls, stub browser tests for the menu script).
- The frontend reference docs describe the new bar.
