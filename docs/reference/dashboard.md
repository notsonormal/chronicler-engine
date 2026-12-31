# Dashboard

## Overview

The dashboard is a single-page HTMX application served at `/`. Play happens on the Game tab. The Context tab inspects the next narrator prompt or the last prompt sent, the Story history tab provides a read-only paged view of the story, and the other five tabs (`Settings`, `Prompt Presets`, `Worlds`, `Games`, and `LLM Messages`) are management panels.

## Shell and Fragments

A static HTML shell (`assets/index.html`) holds the page frame. The server (`internal/adapters/http/server`, `internal/adapters/http/render`, and `internal/application/views`) renders all domain content as HTML fragments. The shell fetches visible parts in one `GET /screen` request.

Six invariants govern every part and request:

1. **Data flows one way.** Every mutating `POST` returns only its outcome: an HTTP status and `X-Revision`, plus for the story editor one line of text that says what else the edit changed. Four `POST` exceptions return non-stored HTML into targets outside every `[data-part]`: `POST /action/check` (text-check preview), `POST /connections/test` and `POST /connections/{id}/test` (Connection test result), and `409` conflict answers (`X-Chronicler-Card-Conflict: 1`) on the Game Character routes (which re-render `#edit-dialog-body` with current text beside the player's draft). Screen parts update only via `GET /screen`.
2. **One screen load per revision.** When `GET /changes` reports a new `<server>:<revision>`, one `GET /screen` loads every visible `[data-part]` on the active tab. No request targets a part element directly, and no response swaps out of band.
3. **Morphing preserves unchanged state.** Idiomorph morphs each part's `innerHTML`. Unchanged nodes keep focus, selection, scroll position, and attributes listed in `data-keep`. A control that changes or loses its htmx route is bound again after the morph, because htmx keeps the listener of a lost route. Morphing skips any element marked `data-editing` and any element whose request is currently in flight (`requestsInFlight`).
4. **Screen loads never overwrite drafts.** Forms awaiting Save live inside the modal `<dialog id="edit-dialog">` outside every part. Two kinds of draft live in a part, and morphing skips both: an inline story-log Message edit, and what is typed or chosen in a form marked `data-keeps-typing`, which stays a draft until the server has it.
5. **The server owns control states; the browser owns view state.** Most scripts never write `disabled`. Shell and dialog exceptions exist because screen loads do not reach them: `#rewrite-form` (script sets `aria-disabled` and `readOnly` while busy), the Game settings dialog Save button (mirrors `data-settings-held` from the `games` part), the New Game dialog (disables Persona selection and submit when a World has no fitting Persona), the per-Game Character/Persona card dialog (`syncGamePartnerControls` in `assets/dashboard-card-editor.js` disables already-chosen Relationship partners and the Add relationship button when no unused partner remains), and the public demo privacy gate (`assets/dashboard-demo.js` disables `#command-input`, `#submit-btn`, and `#more-actions-btn` until acknowledged).
6. **Lists send short rows.** Summary rows load in panels; full records open on demand in `#edit-dialog`. Saved Games are paginated (`story.SavedGamesPageSize`).

Every request ends in one of five outcomes based on HTTP status:

- **Done (`2xx`).** Accepted or completed.
- **Refused (`409`).** Busy Game, gone Game (`X-Chronicler-Game` or `?game=` naming a Game that no longer exists: `"The Game is gone, so ..."`), or target Message is no longer the last Message.
- **Invalid (other `4xx`).** Bad input, `403` cross-site POST refusal (`httpkit.RefuseCrossSite`), `404` missing dialog/record target, `413` oversized body or storage limit (`ErrStorageLimit`), or `415` wrong `Content-Type`.
- **Failed (`5xx`).** Engine or storage error.
- **No answer.** Network failure or silence timeout (`DEFAULT_ASK_TIMEOUT_MS`, 10 seconds per chunk) on `GET /changes` or `GET /screen`.

`httpkit.StampPosts` writes `X-Revision` (`<server>:<revision>`) on every `POST` response. Confirmations, dialog closes, and Action input clears wait until `GET /screen` displays that stamp (or a newer server id after a restart). On refusal, the engine writes nothing. The first line of an error fragment (`<div class="error-message">`) is the summary; remaining lines appear under Details.

Every `GameBound` route registered in `server.Server.Routes` (including `GET /debug/is_busy` and `GET /debug/state` when not in demo mode, `GET /fragment/message/{id}/room`, `GET /fragment/game/characters/{id}/view`, `GET /fragment/game/persona`, and `GET /fragment/game/characters/{id}`) checks `X-Chronicler-Game` (or `?game=`) via `httpkit.GameBound`: a named Game that does not exist returns `409` (`"The Game is gone, so ..."`), when no Game is named, it falls back to the stored initial Game, or the newest saved Game when unset (or `400` `"No active game"` if no Game exists). In demo mode, the debug routes (`GET /debug/is_busy`, `GET /debug/state`, and `GET /debug/backend`) are omitted. `Delete`, `Retry`, `Retrigger`, swipe switch, Room change, and the `/rewrite` routes also name their target Message id. Drafts (`#command-form` when non-empty, inline Message edits, and `#action-preview`) pin `data-draft-game` to the Game shown when editing started.

Cross-site `POST` requests are rejected with `403` when `Sec-Fetch-Site` is present and not `same-origin` or `none`, or when `Origin` does not match `r.Host` (including `same-site` on another port).

In SQLite mode, the browser owns only client view state:

- active tab, Settings sub-tab, saved Games page, and Worlds tree open nodes and selection (`sessionStorage`)
- Story history page (`<html data-history-page>`) and expanded Story memory write `<details>` cards (`data-keep="open"`)
- selected Context mode (`<html data-context-mode>`, omitted for Next prompt or `sent` for Last prompt sent), selected Context slice, and expanded Context row disclosures (slice and disclosures reset when switching modes or Games; mode resets when switching Games)
- the Room box's Map or Picture tab (`localStorage`, read once into the script)
- the Room map's dragged position (keyed by Game id and Room id)
- LLM Messages Game filter (`data-llm-game`)
- first shown story-log Message id (`data-story-from`, in memory only)
- open state of error popovers, Details disclosures, and Draft Show changes toggles
- displayed `data-revision` and `data-game`
- elements with requests in flight (`requestsInFlight`)
- `#notice` report text and source
- `#edit-dialog` opener id and repeated status summary
- action-area state and `#action-status`
- unsaved Action text per Game (`unsavedActions`)
- live-region announcement memories
- inline story-log edit state, edit lock, and scroll-follow state
- Unreachable banner state
- dismissed Role failure watermarks per Role (`localStorage`)
- slash menu and More actions menu open state
- active Rewrite panel Message id

In browser storage mode, the browser also keeps visitor data in IndexedDB, tracks active Actions in `sessionStorage`, and shows `#browser-storage-notice`. In public demo mode, it also records privacy-notice acknowledgement in `localStorage`.

## Parts of the Game Tab

The shell displays `#header`, `#failure-banner`, `#notice`, the tab bar, and the active tab panel. The header shows the tab's Game Display name (`Game not found` when the named Game no longer exists, or `No active game` when storage holds no Games).

The Game tab contains nine `[data-part]` containers:

- **`story-log`**: the newest `views.StoryWindowSize` (50) Messages in order (or from `story_from` when the player loads earlier Messages or receives new Messages during the session), a "Load earlier Messages" button at the top when older Messages exist, optional World description above the opening Narration, and any pending typed Input row.
- **`visual-sidebar`**: the Room box (the Room map, and the Room picture when there is one) and the clickable portraits of Characters present that have an image (each opening a read-only preview of that Character's non-spoiler fields in `#edit-dialog`). `roommap.Build` works out the map from the World and the active Swipe states on each read, and a Game stores nothing for it. The server renders the map as markup. `assets/dashboard-room-map.js` draws it into `.room-map-view` and keeps that element across screen loads. It sets the chosen tab after each load, so the tabs and panels carry no `data-keep`.
- **`rewrite-panel`**: the header, the current text and the Rewrite chat of the active Swipe of one Message, while open. The shell holds the panel frame (`.rewrite-close`, `.rewrite-refusal`, and `#rewrite-form`).
- **`options-dock`**: inside `#story-log` after the entries. It shows the offered Options buttons (each with send and edit-before-send controls) only while Send is free, and the Options failure disclosure also while `SendHeld` is true.
- **`more-actions-control`**: the More actions button beside the Action input. Disabled while `SendHeld` is true.
- **`send-control`**: Send, Stop, or both beside the Action input.
- **`autoplay-start-control`**: Start inside the More actions menu. Disabled while `Busy` is true.
- **`autoplay-controls`**: Stop button shown while an Autoplay run holds the Game.
- **`status-display`**: `Ready`, current Step label, `Autoplay: cycle X/Y ...`, or the stored failure line with Details.

The action area (`#action-area`) derives one of five states in priority order: **Checking**, **Autoplay**, **Generating**, **Preview**, and **Idle**.

`send-control` renders according to `views.SendMode`:

- **`SendIdle`**: Send enabled.
- **`SendStop`** (Job holds Send): Stop replaces Send. More actions render disabled and the options dock shows no Options. Action input stays enabled; story-changing controls in `story-log` render disabled.
- **`SendBoth`** (tail work running after Send freed): Send and Stop appear together; More actions open and the options dock offers its Options; story-changing controls in `story-log` remain disabled until tail work ends.
- **`SendAutoplay`** (Autoplay run holds the Game): Autoplay Stop replaces play controls, and the Game is view-only in the Games list.

While a typed Input Job has not yet saved its text, `story-log` renders a `data-pending="input"` row at the end of the log from the Engine snapshot. Once saved, the persisted Messages replace it.

## The Screen Protocol

`GET /screen?parts=<comma-separated-names>` returns one `<template data-part="<name>">…</template>` per requested part in order, with `X-Revision` and `X-Game` headers. When `story-log` renders for a Game, its template carries `data-token="<token>"`. When a client passes `story_token=<token>` that matches the current `(server, game, storyRevision, storyFrom, busy, hasPending, pendingAfterID, pendingTextDigest)` state (including when `story_from` names the first Message of the previously omitted default window), the server returns `<template data-part="story-log" data-unchanged></template>` without querying story storage. The dashboard then skips morphing `#story-log`. When the tab names a Game that is gone, `X-Game` is empty and `X-Game-Missing: 1` is sent so the page displays `"This Game no longer exists."`. Each tab carries its chosen Game id in the URL (`?game=<id>`) and sends `X-Chronicler-Game` on HTMX requests and `GET /screen` (which also accepts `?game=<id>`), not on `GET /changes` or static asset, image, or export downloads. Tabs without a named Game fall back to the stored initial Game (or the newest saved Game). `GET /changes` returns `{"server":"<uuid>","revision":<n>}` (and includes `"browser_storage":true` in browser storage mode, plus `"demo"` metadata when demo mode is active). The server captures `revision.Ledger.StampScreen()`, the resolved Game, and `jobs.Engine.Snapshot()` before rendering parts (see `docs/diagrams/README.md` for the `ScreenSync.tla` model diagrams).

The 18 screen parts of `render.KnownParts` are:

| Section | Parts |
|---|---|
| Always visible | `header`, `failure-banner` |
| Game | `story-log`, `visual-sidebar`, `rewrite-panel`, `options-dock`, `more-actions-control`, `send-control`, `autoplay-start-control`, `autoplay-controls`, `status-display` |
| Context | `context` |
| Story history | `story-history` |
| Settings | `settings` |
| Prompt Presets | `prompt-presets` |
| Worlds | `worlds` |
| Games | `games` |
| LLM Messages | `llm-messages` |

Optional query parameters on `GET /screen`: `game` (Game id open in the requesting tab), `games_page` (1-based integer), `history_page` (1-based integer), `rewrite_message` (required whenever `rewrite-panel` is requested), `llm_game` (`all` or positive Game id), `worlds_selection`, `story_from` (positive Message id), `context_mode` (`next` or `sent`), and `story_token` (cached token for skipping unchanged `story-log` renders).

The page polls `GET /changes` every `DEFAULT_POLL_MS` (1000 ms) while visible, keeping at most one poll chain in flight. Fourteen events clear `data-revision` so the next poll reloads immediately:

1. a non-read HTMX request finishes
2. a tab closes
3. the Games pager changes page
4. the Story history pager changes page
5. the Story history timeline jumps to a Message or Story memory write
6. the Worlds tree selection changes
7. an inline story-log edit ends
8. the Rewrite panel opens on a Message
9. the LLM Messages Game filter changes
10. a screen load clears an explicit LLM Messages Game filter after the tab's Game changes
11. the player clicks Load earlier Messages
12. a screen load clears `story_from` after the tab's Game changes
13. the player switches the Context mode (`Next prompt` or `Last prompt sent`)
14. a screen load clears `context_mode` (or `history_page`) after the tab's Game changes

## Failures and Health

Error placement follows scope:

- Invalid answers on forms with typed input render inside that form's `[data-error-slot]`. In a part, an answer that the thing no longer exists renders inside `#notice`, because the next load removes the form.
- Failed answers from the Rewrite panel render inside `.rewrite-refusal`.
- All other request errors render inside `#notice` below the header; `#edit-dialog` mirrors the summary text while open.
- Generation failures render in `status-display`.
- Engine-wide Role failures render in `#failure-banner` (dismissible per Role up to that Role's failed call id, stored in `localStorage`).
- Lost connectivity renders `#failure-banner` in the non-dismissible Unreachable state (`role="alert"`).

Role health is engine-wide across all Games, computed from the newest `llm_messages` row per Role: **Healthy** (succeeded), **Degraded** (failed), or **No calls yet**. Connectivity loss adds **Unreachable**. Role health displays in the failure banner, in each Settings Role row, and as a degraded marker on the Connections sub-tab (for the Roles with a row there: Narrator, Quantifier and Objective check).

## Story Log, Swipes, and Dialogs

Each entry in `story-log` is one Message showing its active Swipe. Its header names the Room when the Message moved the player, and the event when it is an event Narration; an event Narration that moves the player shows both. Only the last Message exposes delete (when `story.CanDeleteLast` is true), Retrigger (when `story.HasRetrigger` is true and the active Swipe state holds an `EventRecord`), swipe arrows / Retry (when `story.HasRetry` is true or multiple Swipes exist), Rewrite, and either the Change Room button when `AllowRoomChange` is on or the Room name as plain text when it is off. The Change Room dialog lets the player pick an existing Room or create a new added Room.

The World description appears inside a collapsible `<details>` block above the opening Narration and is not a Message. Only World-authored text may render images: the World description and the Swipes that `story.NewOpening` marks as `Authored`. A Retry of the opening is written by the model, so it shows none.

When a Character or Persona copy `POST` succeeds, the server sends `X-Chronicler-Copy-Selection` and `X-Chronicler-Copy-Edit` headers. The dashboard selects the copy, waits for the refreshed screen, closes the copy dialog, and opens the copy's edit dialog. A World import and a new Objective send `X-Chronicler-World-Selection`: the dashboard selects the new item, and nothing opens after it.

## Management Panels

- **Settings**: Connections sub-tab (Narrator, Quantifier and Objective check Role selectors with health cells, Connection list with Add/Edit/Test/Delete), Text Check sub-tab (`Disabled`, `Spell Check Only`, `Grammar Check Only`, `Spell + Grammar`), and Prompt Storage sub-tab (**Stop storing prompts**, off by default, with confirmation to delete already stored prompts). In browser storage mode, Settings adds a **Browser Storage** sub-tab (with `Forget everything`), and the Connection form includes a browser API key note.
- **Prompt Presets**: cards grouped by the five preset types (`System`, `Quantifier`, `ObjectiveCheck`, `Impersonate`, `Options`). Short rows link to read-only View or editable forms in `#edit-dialog`, plus Duplicate, Delete, and Make Mode default.
- **Worlds**: tree of Worlds (Characters, World Personas, Triggers) and Free Personas beside a full preview pane for the selected item. World and Trigger forms edit metadata (including Story frame and Writing style), map/Scenarios, or Trigger conditions while preserving stored `Objectives` and `Lorebook`, and each Trigger's `Loads`, `Objective`, `After`, `Nudge` and `Every`. The story editor replaces the tree and the pane when the selection is a World's story or one of its Objectives; `internal/domain/storylines` works out its list and its picture. Undo takes back the last of up to 50 edits of a World, from any of these forms, until the engine restarts. The history of all Worlds together holds at most 8 MB, and the oldest edits go first. Worlds can be exported as `.zip` World files and imported without overwriting existing Worlds. Portrait uploads accept PNG, JPEG, or WebP detected from file bytes.
- **Games**: current tab's active Game row, New Game and `Import Game` buttons, and paginated saved Games across all Worlds, each with Game file `Export`. Each Game shows its Display name and carries `data-settings-held` while Send or an Autoplay run holds it.
- **LLM Messages**: newest-first log of stored model calls (up to `ports.DefaultLLMMessagesLimit`), filterable by Game (`all` or a specific Game), plus a notice while **Stop storing prompts** is on stating that prompts and replies are not stored while call metadata and the story itself are still stored. Narration and event Narration rows that matched unprompted keyed Lorebook entries show a non-error `UNPROMPTED: N` badge and list. Clicking Open loads the full record in `#edit-dialog`.

## Related Documents

- [Dashboard Design](../explanation/dashboard.md) — Why the screen model, outcomes, drafts, and polling work this way.
- [Game Flow Reference](game-flow.md) — Busy state, Send release, Rewrite, and per-tab Game lifecycle.
- [Model Diagrams](../diagrams/README.md) — Generated diagrams for `models/screen/ScreenSync.tla` and `models/game_life/GameLife.tla`.
