# Dashboard Design

## The SillyTavern lineage

The dashboard takes its interaction model from SillyTavern, a chat front end for LLM roleplay. A player who knows SillyTavern finds the chat layout, Swipes on the last Message, and inline Message editing where they expect them.

## How the dashboard keeps the screen current

In SQLite mode and in the rendered DOM, the browser keeps no copy of engine data (in browser storage mode, the browser keeps visitor data in IndexedDB so sessions survive restarts). The server renders all domain content, and the page displays what the server rendered. Each section below gives one rule of this design, its reason, and its cost. The [Dashboard Reference](../reference/dashboard.md) names the screen parts and states the exact contracts.

### One revision, one screen load

The engine keeps one monotonic revision counter in `revision.Ledger`, paired with a random server id generated at startup. The page polls `GET /changes`, and when `<server>:<revision>` changes, one `GET /screen` request fetches every part of the visible tab. A new part therefore needs only a view builder, a renderer, and a slot in the shell. The page converges after any change because the load does not depend on which mutation happened. Polling holds no open stream, so a dropped response costs one poll interval.

The costs:

- A revision change reloads the whole visible tab, even when no visible part changed. Idiomorph keeps unchanged nodes intact so the player sees no flicker, and when `story-log` matches the client's `story_token`, `GET /screen` answers an empty unchanged marker without reading story storage.
- The server reads the revision stamp, the tab's resolved Game (or stored initial Game), and the live Engine snapshot once before rendering the requested parts in sequence. Every part in one answer shares at least that revision, one resolved Game, and one busy/pending snapshot. Under concurrent commits, a story log from before a Narration can briefly appear beside a sidebar or dock from after it until the next poll.

### A request answers only its outcome

A `POST` request answers a status code and the `X-Revision` header after its commit. Only `GET /screen` writes into a screen part, so every part has one writer and one shape. The page closes a dialog, shows a confirmation, or clears the Action input only after `GET /screen` shows that revision stamp (or a newer server id after a restart). Confirmation and screen then always agree. The cost is one extra `GET /changes` and `GET /screen` round-trip after each mutation.

Four kinds of `POST` return content instead of an empty outcome because the engine stores no record of them or must re-render an in-progress form: `POST /action/check` (the text-check preview), the Connection test routes (`POST /connections/test` and `POST /connections/{id}/test`), `409` conflict answers (`X-Chronicler-Card-Conflict: 1`) on the Game Character routes (`POST /game/characters/save`, `POST /game/characters/reset`, `POST /game/characters/card-change`), and the edits of a story, which say what else they changed. The checks, the tests and the story edits write into targets outside every `[data-part]`, and card-conflict answers re-render `#edit-dialog-body` with the current text beside the player's draft.

### Five outcomes

Every request ends in Done, Refused, Invalid, Failed, or No answer. Each outcome tells the player a different next step:

- **Done (`2xx`).** Proceed.
- **Refused (`409`).** The Game is busy, the named Game is gone, or the target Message is no longer the last one. Wait or inspect the updated screen.
- **Invalid (other `4xx`).** Fix the input or read why it was rejected.
- **Failed (`5xx`).** An engine fault stopped the request. Retry later or inspect the details.
- **No answer.** A network error or a silence timeout occurred. Wait for the engine.

The screen poller applies a silence timeout (`DEFAULT_ASK_TIMEOUT_MS`, 10 seconds) that resets whenever a chunk arrives. One hung response cannot freeze polling, while a slow transfer that keeps streaming still completes. Form and action requests sent by player controls do not time out client-side; their controls stay marked busy while waiting.

The server writes the summary sentence of every failed answer because only the engine knows what it refused to do and which record it read. The sentence names the item so it makes sense even when shown away from the triggering control. Details hold only the engine lines after that sentence. The browser supplies only messages the engine cannot send: the Unreachable banner text, the summary of a failed screen load, and the fallback line for an empty error body.

### A request names what its control showed

A control that acts on the last Message names that Message. Each Game-scoped request names the tab's Game, and a draft (the Action input while non-empty, an inline Message edit, or the text-check preview) pins the Game that was shown when editing began. A stale tab or draft must never mutate a gone Game or silently fall back to another Game. When the engine refuses, it writes nothing and the player's typed text stays intact. After a refusal, the Action input rebinds to the Game that the refreshed screen shows, because the player sees that Game now.

The cost is an occasional refusal caused by another browser tab, an Autoplay run, or a finished Job moving the story after the page rendered.

### A report shows where the player can act on it

An invalid answer to a form with typed input renders inside that form's inline error slot, right beside the text to fix. A failed answer from the Rewrite panel renders inside `.rewrite-refusal`, keeping a stale-panel refusal next to the Rewrite chat that caused it. Every other report renders in the single `#notice` banner below the header, and an open modal dialog repeats the summary because the modal obscures the page behind it. The latest report wins.

The costs: non-form refusals appear away from the clicked control (which is why their sentences name the refused action), and a failing `GET /changes` or `GET /screen` poll retries every second and replaces `#notice`, which can overwrite a request refusal after roughly one second.

### One reader reports every answer

One shared script (`assets/dashboard-errors.js`) interprets every HTTP response and places every report. A new route needs no custom response parser.

The server renders all request-sending controls and report slots inside screen parts, except for controls that must survive screen loads and tab switches. The shell (`assets/index.html`) holds `#notice`, the Action command form, the Autoplay form, and the Rewrite panel frame (`.rewrite-close`, `.rewrite-refusal`, and `#rewrite-form`). Keeping the forms in the shell preserves typed text across polls.

### Cannot act has more than one source

The server renders `disabled` for conditions the engine knows: a busy Game, a view-only Game during Autoplay, or a boundary swipe arrow. The Games pager uses `aria-disabled` so keyboard focus survives morphs. CSS marks controls with in-flight requests as busy. The story-log edit lock and its capture-phase click guard block Edit and the last Message's control row while an inline edit is open, because only the browser knows that local draft exists.

Most scripts never write `disabled`, so every screen load restores the true server state and no failed request strands a button disabled. The Action input and Autoplay cycle budget stay enabled during requests so focus stays put. Shell and dialog exceptions update controls client-side because no screen load reaches them:

- The Rewrite request form sits outside its `[data-part]`; script sets `aria-disabled` and `readOnly` while the panel reports busy or a submit is in flight.
- An open Game settings dialog sits outside every part; script mirrors the `data-settings-held` marker from the `games` part onto the Save button.
- The New Game dialog disables Persona selection and submit when the chosen World has no compatible Persona.
- The per-Game Character/Persona card dialog updates Relationship controls via `syncGamePartnerControls` in `assets/dashboard-card-editor.js`, disabling already-chosen partner options and the Add relationship button when no unused partner remains.
- The public demo privacy gate (`assets/dashboard-demo.js`) disables `#command-input`, `#submit-btn`, and `#more-actions-btn` until acknowledged.

The cost is that CSS-only busy indication on ordinary in-flight controls sends no separate signal to assistive technology; duplicate submits on the same form are dropped by HTMX (`hx-sync="this:drop"`), the saves of the story editor wait for each other in a queue so that none is lost, and the engine refuses concurrent conflicting sends.

### The write of Story memory shows beside the story

Write ahead runs after new Narration text is already visible, keeping the Game busy until it finishes. Because the player is not waiting for prose, the status display shows `Writing the story memory…` beneath the Action box without interrupting reading. Once a Narration Job frees Send for Options or write ahead, Send stays enabled beside Stop so the player can type and send immediately, while story-changing controls in the story log remain disabled until all tail work finishes so clicks do not meet predictable busy refusals.

### A draft lives outside the screen

Forms awaiting Save open in one modal `<dialog>` (`#edit-dialog`) outside every screen part. Screen loads never collide with typed form fields, and the page needs no field-dirty tracking for them. The Action input, Autoplay form, and Rewrite request form sit in the shell for the same reason. The cost is that a modal dialog shows a snapshot from when it opened, and the last Save wins.

The story editor has no Save button: a text saves when the person leaves its field. Until the engine has it, the form (`data-keeps-typing`) carries `data-editing`, so a screen load leaves it alone.

The inline Message edit is the other draft inside a screen part, kept beside the story text it modifies. Its trade-off is a small set of dedicated rules:

- Idiomorph skips any node carrying `data-editing`.
- The edit lock and click guard block controls that could mutate the story under the draft.
- Its error slot sits in `.edit-actions` beside Save and Cancel.
- After a successful Save, the edit lock stays until `GET /screen` shows the saved revision stamp, preventing a second editor from opening on stale text.

### View state and tabs

The player owns view state such as open Details popovers, open Show changes toggles, the active tab, the Settings sub-tab, the saved Games page, and the Worlds tree's open nodes and selection (`sessionStorage`), plus dismissed Role failure watermarks and the Room box's Map or Picture tab (`localStorage`). Play happens on the Game tab, so creating, switching, or resetting a Game opens that tab automatically.

A tab's `[data-part]` containers stay empty while the tab is closed. A closed tab cannot go stale and needs no background-refresh rules. The cost is that switching away from the Game tab drops the story-log scroll position and any open inline Message edit.

### A list sends short rows

Lists such as Prompt Presets and LLM Messages send short summary rows, and full records open on demand in the modal dialog. Full raw LLM requests and responses are the largest data in the engine and never mutate after recording, so fetching them only on open keeps polls small. The cost is one extra `GET` request when opening an item.

The Worlds tab keeps short rows in its tree and renders the full preview only for the selected item inside the `worlds` part. Selection changes cost one screen load, which keeps one render path for both selection and post-edit updates.

## Related Documents

- [Dashboard Reference](../reference/dashboard.md) — Exact shell rules, screen parts, outcomes, health states, and management panels.
- [Game Flow Reference](../reference/game-flow.md) — Job lifecycle, Send release, and busy-state rules.
