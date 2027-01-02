# Dashboard

## Overview

The dashboard is a single-page HTMX application served at `/`. A static shell (`assets/index.html`) holds the page frame, and the server renders all domain content as HTML fragments.

## Shell invariants

- **Data flows one way.** A mutating `POST` answers its outcome: an HTTP status and `X-Revision`. Only `GET /screen` writes into a screen part (`[data-part]`). Content that a `POST` also answers, such as a text-check preview, a Connection test result, the note that answers an edit of a World, or a card conflict, goes outside every part.
- **One screen load per revision.** A revision is `<server>:<revision>`. When `GET /changes` reports a new one, one `GET /screen` loads every visible part of the active tab. One answer renders all its parts for one Game, from one revision stamp and one Engine snapshot. The stamp is never newer than the data.
- **Morphing preserves unchanged state.** A screen load morphs each part. An unchanged node keeps its focus, selection, scroll position, and the attributes that `data-keep` lists. The morph skips an element marked `data-editing`, a World editor form with unsaved text that the server still renders, and an element whose request is in flight.
- **Screen loads keep unsaved input.** A form that waits for Save opens in the one modal dialog, outside every part. An inline Message edit is marked `data-editing`. In the World editor, what a person types in a form marked `data-keeps-typing` is held in one record until the server has it (`dashboard-unsaved.js`): screen loads, Undo, navigation and notices read that record.
- **One queue for the edits of a World.** `dashboard-save-queue.js` takes the URL and the values of each edit in the editor at the moment of the edit, and htmx sends them in order from `#save-queue`, outside the parts. No screen load or navigation can drop one. A save that fails shows at its field, or, when the person has left the page, in the notice, which leads back to the page with the typed text.
- **The server owns control states.** The server renders `disabled` from engine state. A script sets a control state only outside every part, or to gate model-calling controls before a public demo visitor acknowledges the privacy notice.
- **The browser owns view state.** The open tab, open disclosures, and scroll positions live in the browser. The server holds the engine data. In `browser` storage mode the browser also holds the durable copy of the visitor's data, and restores it when the server's memory has lost it.
- **Lists send short rows.** A list holds summary rows. A full record opens on demand in the modal dialog.
- **Only World-authored text renders images.** The World description and the Swipes that `story.NewOpening` marks as `Authored` show images. Text that a model or an Input wrote shows none.

## Requests and outcomes

The HTTP status gives each request its outcome:

- **Done (`2xx`).** The request was accepted or completed.
- **Refused (`409`).** The Game is busy or gone, the target Message is no longer the last one, or a Character card changed in the meantime. The engine writes nothing.
- **Invalid (other `4xx`).** The request cannot be accepted as sent.
- **Failed (`5xx`).** An engine or storage error.
- **No answer.** A network error, or a silence timeout on `GET /changes` or `GET /screen`.

The first line of an error body (`<div class="error-message">`) is its summary, and the rest is its Details.

## Wire contract

- **Revision.** `httpkit.StampPosts` writes `X-Revision` on every `POST` answer. The page treats a change as shown only when `GET /screen` reaches that stamp, or a newer server id after a restart.
- **One Game per tab.** A tab names its Game in its URL (`?game=<id>`) and sends `X-Chronicler-Game` with each request for that Game, `GET /screen` included. `GET /changes` and file downloads name none.
- **Game-bound routes.** `httpkit.GameBound` answers `409` for a named Game that does not exist, and never acts on another Game in its place. With no name it takes the Initial Game, or else the newest saved Game, and answers `400` when there is none.
- **Answered Game.** `GET /screen` answers `X-Game` with the Game it rendered. When the named Game does not exist, `X-Game` is empty and `X-Game-Missing: 1` is set. A `POST` that moves the tab to another Game answers `X-Game` with the new id.
- **Named targets.** A request that acts on one Message names that Message. Unsaved input pins the Game that the tab showed when the player started it.
- **Cross-site requests.** `httpkit.RefuseCrossSite` answers `403` to a `POST` that sends a `Sec-Fetch-Site` other than `same-origin` or `none`, or an `Origin` that names another host or port.

`models/screen/ScreenSync.tla` models the revision and the screen load, and `models/game_life/GameLife.tla` models the Game of a tab.

## The address of a Worlds screen

The fragment of the dashboard's URL holds the screen of the Worlds tab, so that Back and a reload work. `GET /screen` takes it as `world_address` and names the screen that it rendered in `data-world-address`.

| Address | Screen |
|---|---|
| `worlds` | the list of Worlds and the Free Personas |
| `quick-setup` | Create New World |
| `world/<key>` | the page of a World |
| `world/<key>/edit` | the editor of a World, with the World settings selected |
| `world/<key>/edit/<kind>/<part>` | the editor, with one part selected. `<kind>` is `scenario`, `objective`, `trigger`, `region`, `room`, `character`, `persona` or `lore` |
| `world/<key>/lines[/objective/<part>]` | Story lines of a World, with an Objective selected |
| `world/<key>/map` | the Map of a World: every Room, one drawing for each set of Rooms that exits connect |
| `world/<key>/check` | Check this World: what cannot happen or can surprise a player |
| `world/<key>/try[/<kind>/<part>]` | Try it: a run of the World without a model. `<kind>` is `scenario` or `objective`, the start of the run |
| `world/<key>/map/<kind>/<part>` | the Map with a `room` or a `region` selected, or as the player sees it at an `objective` or at a `trigger` that has a place |

Each segment is path-escaped. An address that names no screen, or a World that is gone, gives the nearest screen that exists. The selections that the former tree stored (`world:<key>…`) still open the page or the part. A `POST` that makes or changes a World can answer `X-Chronicler-World-Address`, and the tab then shows that screen.

## Failures and health

The place of a report follows the scope of the failure:

- An invalid answer to a form with typed input shows inside that form. When the form is in a part and the answer says that the thing no longer exists, the report shows in the notice below the header, because the next load removes the form.
- A failed answer from the Rewrite panel shows inside the panel.
- Each other request error shows in the notice below the header, and an open dialog repeats its summary.
- A generation failure shows in the status display.
- An engine-wide Role failure shows in the failure banner. The player can dismiss it per Role.
- Lost contact with the server shows the Unreachable banner, which the player cannot dismiss.

Role health is engine-wide across all Games and comes from the newest recorded model call of each Role: **Healthy**, **Degraded**, or **No calls yet**. The page adds **Unreachable** when it loses the server.

## Document References

- [Dashboard Design](../explanation/dashboard.md): the reasons and tradeoffs of this design.
- [Model Diagrams](../diagrams/README.md): generated diagrams of the two models named above.
