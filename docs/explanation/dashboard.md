# Dashboard Design

## The SillyTavern lineage

The dashboard takes its interaction model from SillyTavern, a chat front end for LLM roleplay. A player who knows SillyTavern finds the chat layout, Swipes on the last Message, and inline Message editing where they expect them.

## How the dashboard keeps the screen current

The server renders all domain content, and the page displays what the server rendered. The page draws no screen from data of its own, so there is one place that decides what each control shows. In `browser` storage mode the browser also stores the visitor's data, so that a session survives a restart of the server.

### One revision, one screen load

The page polls for one revision of the engine, and a new one makes it load every part of the visible tab. A new part therefore needs only a view, a renderer, and a slot in the shell. The page converges after any change, because the load does not depend on which change happened. Polling holds no open stream, so a dropped answer costs one poll interval.

The costs:

- A revision change reloads the whole visible tab, also when no visible part changed. Morphing keeps unchanged nodes, so the player sees no flicker, and an unchanged story log is answered without reading the story.
- The parts of one answer are rendered in sequence. Under concurrent commits, a story log from before a Narration can briefly show beside a sidebar or a dock from after it, until the next poll.

### A request answers only its outcome

Only a screen load writes into a screen part, so every part has one writer and one shape. The page closes a dialog, shows a confirmation, or clears the Action box only after a screen load shows the revision of the request. Confirmation and screen then always agree. The cost is one extra round trip after each change.

A `POST` answers content only where the engine stores no record of it, or must show a form again: a text-check preview, a Connection test, a note on a story edit, or a card conflict. That content goes outside every part.

### Request outcomes

Each outcome of a request tells the player a different next step: proceed, wait and look again, correct the input, retry later, or wait for the engine. The screen poll gives up after a silence, so one hung answer cannot freeze the page, while a slow transfer that still sends data completes.

The server writes the summary sentence of every failed answer, because only the engine knows what it refused to do and which record it read. The sentence names the thing, so it makes sense also when it shows away from the control. The browser writes only the messages that the engine cannot send.

### A request names what its control showed

A control that acts on the last Message names that Message, and each request for a Game names the tab's Game. Unsaved input pins the Game that the tab showed when the player started it. A stale tab therefore cannot change a gone Game or fall back to another one. A refusal writes nothing and keeps the typed text.

The cost is an occasional refusal, when another tab, an Autoplay run, or a finished Job moved the story after the page rendered.

### A report shows where the player can act on it

A report of a bad form value shows beside the text to correct, and a report of the Rewrite panel shows inside the panel. Every other report shows in one notice below the header, and an open dialog repeats it, because the dialog covers the page. The latest report wins.

The costs: a refusal can show away from the clicked control, which is why its sentence names the refused action. A failing screen poll retries and replaces the notice, so it can overwrite the report of a request soon after it shows.

One script reads every answer and places every report, so a new route needs no parser of its own. The forms whose typed text must survive every poll and tab switch sit in the shell, outside every part.

### Control states come from the server

The server renders `disabled` for what the engine knows, so every screen load restores the true state and no failed request strands a control. Some states exist only in the browser, such as an open inline edit or a request in flight, and the page marks those itself. The Action box stays enabled during a request, so the focus stays in place.

The cost is that the busy mark of an ordinary control in flight is visual only, and assistive technology gets no signal for it.

### The write of Story memory shows beside the story

The write ahead runs after the new Narration already shows. The player is not waiting for prose, so the status display reports the write without interrupting the reading, and Send is free so that the player can type at once. The story controls stay disabled until the write ends, so that a click does not meet a refusal that the page can predict.

### Unsaved input lives outside the screen

A form that waits for Save opens in one modal dialog outside every part. A screen load then never collides with typed fields, and the page needs no tracking of changed fields. The cost is that the dialog shows the state from when it opened, and the last Save wins.

The editor of a World has no Save button: a text saves when the person leaves its field. The editor of a World sends its edits through one queue of the page, because htmx drops a queued request whose form has left the document.

The inline Message edit stays beside the story text that it changes, inside a part. The price is a small set of rules of its own, so that no screen load and no other control changes the story under the unsaved text.

### The author's map and the player's map are one drawing

The Map of a World shows every Room, and the sidebar of a Game only what the player knows. Both come from `internal/domain/roommap` and are drawn by one script, so the author sees the Rooms where the player will see them. The server alone decides what the player knows: the Map at a moment of the story asks for the sidebar's map of a Game that starts there. A Room has no stored position, so the author moves a Room only by changing its exits.

### View state and tabs

The player owns the view state, such as open disclosures, the open tab, the screen and the selected part of the Worlds tab and "Show spoilers", so the engine stores none of it. A page of a World without spoilers is sent without them, because hiding them in the browser would still put them in the HTML. A closed tab keeps its parts empty, so it cannot go stale and needs no rule for a background refresh. The cost is that leaving the Game tab drops the scroll position of the story log and any open inline edit.

### A list sends short rows

Lists send short rows, and a full record opens on demand. The raw requests and answers of the models are the largest data in the engine and never change after they are stored, so sending them only on open keeps each poll small. The cost is one more request to open an item.

## Document References

- [Dashboard Reference](../reference/dashboard.md): the shell invariants and the wire contract.
