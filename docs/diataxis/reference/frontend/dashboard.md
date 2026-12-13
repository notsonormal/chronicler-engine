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
3. **A screen load keeps what it does not change.** The page morphs each part into place. A kept node keeps its focus, selection, scroll position and view state. A load skips an element that holds unsaved input.
4. **A load never writes into a draft.** A form that waits for a Save is in the edit dialog, outside every part. The one draft in a part is the story-log message in edit, which a load skips.
5. **The server renders data and control states. The browser owns view state.** No script writes `disabled`, with one exception. The Save of the open Game settings form follows the run state of its Game, because the edit dialog is outside every part.
6. **A list sends short rows.** The full item loads when the player opens it. A list with no natural limit has pages.

Every request ends in one of five outcomes. The status chooses the outcome:

- **Done**: a `2xx`.
- **Refused**: a `409`. It means a busy Game. It also means a request that names a Game that is no longer active, or a Message that is no longer the last one.
- **Invalid**: any other `4xx`, such as a `400` for a bad value or a `404` for a dialog that opens a record that is gone.
- **Failed**: a `5xx`.
- **No answer**: a network error, or an ask or a load that stays silent for its time limit.

Every `POST` answer carries `X-Revision`, the stamp `<server>:<revision>` of the engine after the request. A confirmation shows only when the screen shows that stamp. When the engine refuses, it takes nothing and writes nothing. The first line of a failed answer is the summary of its report.

A request names what its control showed. Delete, Retry, Retrigger and a swipe switch name the Message that their page rendered them on. Every request that is not a read names a Game in `X-Chronicler-Game`. A draft names the Game that it was written for. The engine refuses a request for a Game that is not active, or for a Message that is not the last one.

The shell owns only client state:

- the active tab, the active Settings sub-tab and the page of the saved Games, which `sessionStorage` keeps for a reload
- the open state of an error popover or a Details disclosure, which a load keeps
- the stamp and the Game of the screen that the page shows
- the report that the notice place shows, and its source
- the control that opened the edit dialog
- the action-area state, and the action area's own status element `#action-status`
- the Unreachable health state
- the slash palette

## Parts of the Game Tab

The page has a header, a failure banner, a tab bar, and the body of the active tab. The header shows the Display name of the active Game.

The Game tab has six parts of the screen. They are the story log, the visual sidebar, the options dock, the send control, the autoplay controls, and the status display. The action area holds the last three and the controls that are no part: the Action input and the cycle budget.

- **Story log**: the story window of the Game, its newest Messages in order.
- **Visual sidebar**: the image of the current room and the portraits of the Characters in it.
- **Options dock**: the Options that the player can pick from, or the Options failure of the Game.
- **Action area**: the Action input, the send control, the cycle budget, the autoplay controls, the text-check preview, and the status display.

The action area is in one of five states: **Idle**, **Checking**, **Generating**, **Autoplay**, and **Preview**. The status display shows the step of the running Job, or the failure line of the last Job. The action area reads the status display and writes nothing into it.

The send control holds Send, and Stop while a single Job runs. Send reads "Continue" while the Action input is empty, since an empty Send narrates on from the story, and "Send" once the input holds text. A stylesheet rule on the empty input picks the word, so no script writes the label. During a single Job the Action input stays usable.

The autoplay controls hold Autoplay, and Stop while an Autoplay run holds the Game. The action area is then in the Autoplay state (`data-state="autoplay"`), and Stop shows in place of the Action input, Send and the Autoplay form.

The engine saves a typed Action with its Narration, so a Job that fails or stops before that save stores nothing. The action area then puts the Action back into the Action input, unless the player typed new text during the Job. It knows the Job is over when the screen shows no Job and no pending row. It gives the Action back only when the status display shows a failure line or the engine accepted the Stop of this page. The story log must also have gained no entry since the send.

The page keeps the unsaved Action of each Game apart, keyed by the Game that the send named. So a switch neither drops it nor gives it back on another Game.

While an Autoplay run holds the Game, the Game is view-only. The controls that change the story and the Game's settings are disabled, and the Games list marks the Game. Reading, scrolling and the Game switch stay open.

While a running Job has not saved its text, the pending row `#pending-turn` shows after the newest story-log entry. The server renders it from the busy state, with the typed Action and a neutral placeholder, and the saved Messages replace it whole.

During a story memory write, the status display names its step. The story memory line shows under the newest story-log entry, after the pending row.

## The Screen

The screen is the header, the failure banner and the parts of the visible tab. Each part is an element with `data-part`. The server holds one renderer for each part name. `GET /screen?parts=<names>` answers one fragment for each name, with the headers `X-Revision` and `X-Game`.

| Section | Parts |
|---|---|
| none | `header`, `failure-banner` |
| Game | `story-log`, `visual-sidebar`, `options-dock`, `send-control`, `autoplay-controls`, `status-display` |
| Settings | `settings` |
| Prompt Presets | `prompt-presets` |
| Worlds | `worlds` |
| Games | `games` |
| LLM Messages | `llm-messages` |

The page asks `GET /changes` for the revision. When the revision moves, one load fetches the screen of the visible tab. One load is in flight at a time. A tab's parts exist only while the tab is open.

The edit dialog is one modal dialog of the shell, outside every part. It holds every form that waits for a Save.

## Failures and Health

A failure shows where its scope is. An invalid answer to a form with typed input shows in the slot of that form. Every other report shows in the notice place `#notice` under the header, on every tab. A generation failure shows in the status display. A failure that affects the whole engine shows in the failure banner. A request that gets no answer shows the Unreachable banner, which is the failure banner in the Unreachable state.

Four health states describe the engine's roles and the engine itself:

- **Healthy**: the role's newest LLM call succeeded.
- **Degraded**: the role's newest LLM call failed.
- **No calls yet**: the role has no recorded LLM call.
- **Unreachable**: the client got no usable answer from the engine.

The server owns the three role states. It reads them from the LLM Messages record. Role health is engine-wide: the newest call of a role covers all Games. Degraded and Unreachable raise the failure banner. Role health shows in three places: the failure banner, the Settings role rows, and the Connections sub-tab marker.

## Story Log and Swipes

Each story-log entry is one Message. A swipe switch makes the target Swipe active, so every part shows the Swipe state of that Swipe. Only the last Message shows swipe controls.

The World description shows above the opening Narration and is not a Message. Only author text shows an image: the World description and the opening Narration that the World made. The text of a model or a player never shows an image.

## Management Panels

The management panels are Settings, Prompt Presets, Worlds, Games, and LLM Messages.

- **Settings**: the LLM connections and the Connection slots on the Connections sub-tab, and the text-check settings on the Text Check sub-tab.
- **Prompt Presets**: the prompt presets of each type. A card shows a short preview, and the full preset opens in the edit dialog.
- **Worlds**: the Worlds with a shortened description. The full World opens in the edit dialog.
- **Games**: the active Game, the New Game control, and the saved Games of every World, in pages. A Game has a stable generated name and a Display name.
- **LLM Messages**: the record of each LLM call that a role makes, failed calls included. A row shows the header of the call, and the full record opens in the edit dialog.

## Supported Viewports

The dashboard is desktop-first. Desktop widths are fully supported, and tablet widths are best effort.

## Document References

- [`../../explanation/dashboard_design.md`](../../explanation/dashboard_design.md): why the dashboard is built this way.
