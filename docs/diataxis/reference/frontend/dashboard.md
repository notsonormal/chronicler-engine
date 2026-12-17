---
diataxis: reference
title: Dashboard
---

## Overview

The dashboard is the player's single-page view of the engine, served at `/`. Play happens on the Game tab. The other tabs are management panels.

## Shell and Fragments

A static shell holds the page frame. The server owns all domain content. It renders each part of the screen as an HTML fragment from the current game state. The shell loads the parts with one request.

Six statements hold for every part and every request:

1. **Data flows one way.** A `POST` saves data and answers only its outcome: a status code and the revision after its commit. Three `POST` routes also answer a result that no stored data holds, into a place outside every part: `/action/check` (the preview), `/connections/:id/test` and `/connections/test` (the Test result). The data reaches the screen only through a screen load.
2. **The page shows one screen, loaded in one request.** Any change moves the revision, and the visible screen loads. No request targets a part element, and no answer writes out of band.
3. **A screen load keeps what it does not change.** The page morphs each part into place. A kept node keeps its focus, selection, scroll position and view state. A load skips two kinds of element: the story-log entry in edit and a control whose request is in flight.
4. **A load never writes into a draft.** A form that waits for a Save is in the edit dialog, outside every part. The one draft in a part is the story-log message in edit, which a load skips.
5. **The server renders data and control states. The browser owns view state.** No script writes `disabled`, with the edit dialog as the one exception. The Save of the open Game settings form follows its Game's hold marker (`data-settings-held`). The New Game form follows whether the chosen World has a Persona. Both conditions hold because the edit dialog sits outside every part. The Rewrite request form sits outside its part too. A script sets `aria-disabled` and `readOnly` on its controls while the panel reports busy.
6. **A list sends short rows.** The full item loads when the player opens it. A list with no natural limit has pages.

Every request ends in one of five outcomes. The status chooses the outcome:

- **Done**: a `2xx`.
- **Refused**: a `409`. It means a busy Game. It also means a request that names a Game that is no longer active, or a Message that is no longer the last one.
- **Invalid**: any other `4xx`, such as a `400` for a bad value and a `413` for a card form over its size limit. A dialog opener, or an editor write whose path names a gone record (create included), answers `404`.
- **Failed**: a `5xx`.
- **No answer**: a network error, or an ask or a load that stays silent for its time limit.

Every `POST` answer carries `X-Revision`, the stamp `<server>:<revision>` of the engine after the request. A confirmation shows only when the screen shows that stamp. When the engine refuses, it takes nothing and writes nothing. The first line of a failed answer is the summary of its report.

A request names what its control showed. Delete, Retry, Retrigger, a swipe switch and the Room control name the Message that their page rendered them on. The four Rewrite routes name the Message of the open panel. Every request that is not a read names a Game in `X-Chronicler-Game`. A draft names the Game that it was written for. The engine refuses a request for a Game that is not active, or for a Message that is not the last one.

The shell owns only client state:

- the active tab, the active Settings sub-tab, the page of the saved Games, and the open nodes and selected item of the Worlds tree, which `sessionStorage` keeps for a reload
- the Game filter of the LLM Messages panel
- the open state of an error popover, a Details disclosure or a Draft's Show changes toggle, which a load keeps
- the stamp and the Game of the screen that the page shows
- the controls whose requests are in flight
- the report that the notice place shows, and its source
- the edit dialog's opener control and its repeated notice text
- the action-area state and the action area's own status element `#action-status`
- the unsaved Action of each Game
- the live-region announcement memories
- the story-log entry in edit, its edit lock, and the scroll-follow state of the story log
- the Unreachable health state
- the dismissed Role failure watermarks, which `localStorage` keeps per Role
- the slash palette and the More actions menu
- the Message of the open Rewrite panel

## Parts of the Game Tab

The page has a header, a failure banner, a tab bar, and the body of the active tab. The header shows the Display name of the active Game.

The screen table below lists the parts of the Game tab. The action area holds five parts: `more-actions-control`, `send-control`, `autoplay-start-control`, `autoplay-controls`, and `status-display`. It also holds shell controls: the Action input, the More actions menu, and the cycle budget.

- **Story log**: the story window of the Game, its newest Messages in order.
- **Visual sidebar**: the image of the current room and the portraits of the Characters in it.
- **Rewrite panel**: the Rewrite chat of one Message, beside the story log.
- **Options dock**: the Options that the player can pick from, or the Options failure of the Game.
- **Action area**: the More actions button and menu, the Action input, the send control, and the cycle budget. It also holds the autoplay start and stop controls, the text-check preview, and the status display.

The action area is in one of five states, chosen in this order: **Checking**, **Autoplay**, **Generating**, **Preview**, and **Idle**. The status display shows the step of the running Job, or the failure line of the last Job. The action area reads the status display and the server-rendered controls and writes nothing into the status display.

The More actions button sits on the left of the Action input.

The send control sits on the right of the Action input. Before Send frees during a single Job (including Draft Jobs), Stop replaces Send in the same slot, and More actions and the options dock controls render disabled. During a single Job the Action input stays usable, and story-changing controls stay disabled. Once the Quantifier and any fired event finish cleanly, Send, More actions, and the options dock open while tail work finishes.

The autoplay start control renders Start inside the More actions menu. While an Autoplay run holds the Game, the autoplay controls render Stop, and the action area is in the Autoplay state. Stop then replaces More actions, the Action input, and Send.

While an Autoplay run holds the Game, the Game is view-only and the Games list marks it. Game settings Save stays disabled during Autoplay runs, Draft Jobs, and single Jobs before Send frees. Reading, scrolling and the Game switch stay open.

While a running Job has not saved its typed Action, that Input shows at the end of the story log as a pending Input row. The server renders it from the busy state, and the saved Messages replace it whole.

The Rewrite panel `#rewrite-panel` takes the place of the visual sidebar. The shell holds the panel frame: the close control, the refusal slot `.rewrite-refusal` and the request form. The `rewrite-panel` part renders the current text and the Rewrite chat while the panel is open.

During a story memory write, the status display names its step. The story memory line shows under the newest story-log entry, after any pending Input row.

## The Screen

The screen is the header, the failure banner and the parts of the visible tab. Each part is an element with `data-part`. The server holds one renderer for each part name. The server reads the revision, the active Game, and the busy state once before rendering. `GET /screen?parts=<names>` answers one fragment for each name, with the headers `X-Revision` and `X-Game`.

| Section | Parts |
|---|---|
| none | `header`, `failure-banner` |
| Game | `story-log`, `visual-sidebar`, `rewrite-panel`, `options-dock`, `more-actions-control`, `send-control`, `autoplay-start-control`, `autoplay-controls`, `status-display` |
| Settings | `settings` |
| Prompt Presets | `prompt-presets` |
| Worlds | `worlds` |
| Games | `games` |
| LLM Messages | `llm-messages` |

The page asks `GET /changes` for the revision. When the revision moves, one load fetches the screen of the visible tab. One load is in flight at a time. A tab's parts exist only while the tab is open.

The page records the stamp (`data-revision`) of each load. Eight events clear that stamp until the next load:

- a non-read request ends
- a tab closes
- the Games pager moves
- the Worlds tree selection changes
- a story-log edit ends
- the Rewrite panel opens on a Message
- the LLM Messages Game filter changes
- a load clears an explicit LLM Messages Game filter after the active Game changed

The edit dialog is one modal dialog of the shell, outside every part. It holds every form that waits for a Save.

A copy form answers the copy's selection and editor URL in `X-Chronicler-Copy-Selection` and `X-Chronicler-Copy-Edit`. The shell selects the copy, waits for the Worlds part to show it, and opens its editor after the copy dialog closes.

## Failures and Health

A failure shows where its scope is. An invalid answer to a form with typed input shows in the slot of that form. A failed answer to a control of the Rewrite panel shows in `.rewrite-refusal`. Every other report shows in the notice place `#notice` under the header, on every tab.

A generation failure shows in the status display. A failure that affects the whole engine shows in the failure banner. A request that gets no answer shows the Unreachable banner, which is the failure banner in the Unreachable state.

Four health states describe the engine's roles and the engine itself:

- **Healthy**: the role's newest LLM call succeeded.
- **Degraded**: the role's newest LLM call failed.
- **No calls yet**: the role has no recorded LLM call.
- **Unreachable**: the client got no usable answer from the engine.

The server owns the three role states. It reads them from the LLM Messages record. Role health is engine-wide: the newest call of a role covers all Games.

Role health shows in three places: the failure banner, the Settings role rows, and the Connections sub-tab marker. The failure banner lists one dismissible line per degraded Role with its story effect, keeping each Role hidden through its dismissed call id. Unreachable keeps its live alert banner with no dismiss control.

Each Settings role row reports Healthy, No calls yet, or Degraded. A degraded row shows the failed call time, backend and model, with the raw error behind Details.

## Story Log and Swipes

Each story-log entry is one Message. A swipe switch makes the target Swipe active, so every part shows the Swipe state of that Swipe. Only the last Message shows swipe controls, the Rewrite control, and the Room control. The Room control shows the active Swipe's Room name and opens the Room form in the edit dialog.

The World description shows above the opening Narration and is not a Message. Only author text shows an image: the World description and the opening Narration that the World made. The text of a model or a player never shows an image.

## Management Panels

The management panels are Settings, Prompt Presets, Worlds, Games, and LLM Messages.

- **Settings**: the LLM connections and the Connection slots on the Connections sub-tab, and the text-check settings on the Text Check sub-tab.
- **Prompt Presets**: the prompt presets of each type. A card shows a short preview, and the full preset opens in the edit dialog.
- **Worlds**: a tree of the Worlds (with each World's Characters, World Personas, and Triggers) and the Free Personas beside a preview pane for the selected item. The World editor and Trigger editor open in the edit dialog. The tabbed Character editor, Character copy dialog, Character delete confirmation, tabbed Persona editor, and Persona copy dialog also open there. The Character and Persona editors save as `multipart/form-data`. Each portrait slot takes a PNG, JPEG or WebP file of up to 10 MB. The editor previews the file until Save, and a slot can also pick a seed image or an earlier upload. The type comes from the bytes. `GET /images/<hash>` serves an upload.
- **Games**: the active Game, the New Game control, and the saved Games of every World, in pages. A Game has a stable generated name and a Display name.
- **LLM Messages**: the record of each LLM call that a role makes, failed calls included. A row shows the header of the call. A Narration or event Narration can name keyed entries that its prompt did not hold. Its row then also shows a non-error unprompted badge and the list of those entries. The full record opens in the edit dialog.

## Supported Viewports

The dashboard is desktop-first. Desktop, tablet, and phone widths are supported.

## Document References

- [`../../explanation/dashboard_design.md`](../../explanation/dashboard_design.md): why the dashboard is built this way.
