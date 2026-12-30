# Feature Spec: The screen load, request answers and the Game header

Endpoints:
- `GET /` (the dashboard shell)
- `GET /screen?parts=<names>`, `GET /screen?parts=<names>&game=<id>`, `GET /screen?parts=<names>&games_page=<n>`, `GET /screen?parts=<names>&history_page=<n>`, `GET /screen?parts=<names>&llm_game=<id|all>`, `GET /screen?parts=<names>&worlds_selection=<selection>`, `GET /screen?parts=<names>&story_from=<messageID>`, `GET /screen?parts=<names>&context_mode=<next|sent>`, and `GET /screen?parts=rewrite-panel&rewrite_message=<id>`
- every `POST` route
- the `GET` routes that open a dialog: `GET /fragment/games/new`, `GET /fragment/games/:id/settings`, `GET /fragment/worlds/new`, `GET /worlds/:key/edit`, `GET /fragment/worlds/:key/triggers/new`, `GET /fragment/worlds/:key/triggers/:trigger_key/edit`, `GET /fragment/worlds/:world_key/characters/new`, `GET /fragment/worlds/:world_key/characters/:key/edit`, `GET /fragment/worlds/:world_key/characters/:key/delete`, `GET /fragment/worlds/:world_key/characters/:key/copy`, `GET /fragment/worlds/:world_key/personas/new`, `GET /fragment/worlds/:world_key/personas/:key/edit`, `GET /fragment/worlds/:world_key/personas/:key/copy`, `GET /fragment/personas/new`, `GET /fragment/personas/:key/edit`, `GET /fragment/personas/:key/copy`, `GET /fragment/connections/new`, `GET /fragment/connections/:id/edit`, `GET /fragment/prompt-presets/new`, `GET /fragment/prompt-presets/:id/edit`, `GET /fragment/prompt-presets/:id/view`, `GET /fragment/llm-messages/:id`, `GET /fragment/message/:id/room`, `GET /fragment/game/characters/:id/view`, `GET /fragment/game/persona` and `GET /fragment/game/characters/:id`
- the Game-bound `POST` routes: `POST /action`, `POST /action/check`, `POST /autoplay`, `POST /swipe/new`, `POST /retrigger`, `POST /reset`, `POST /message/:id/swipe/:index`, `POST /message/:id/room`, `POST /history/:id`, `POST /history/delete`, `POST /rewrite`, `POST /rewrite/new-draft`, `POST /rewrite/show`, `POST /rewrite/use`, `POST /rewrite/remove`, `POST /game/characters/save`, `POST /game/characters/reset`, `POST /game/characters/card-change` and `POST /status/reset-busy`
- the Game-bound `GET` routes: `GET /debug/is_busy`, `GET /debug/state`, `GET /fragment/message/:id/room`, `GET /fragment/game/characters/:id/view`, `GET /fragment/game/persona` and `GET /fragment/game/characters/:id`

The screen is the header, the failure banner and the parts of the visible tab. The `rewrite-panel` part renders the Rewrite chat of the active Swipe of the Message that `rewrite_message` names (`docs/specs/rewrite.md`). The `context` part renders the read-only next-prompt forecast (`docs/specs/context.md`), or the last prompt sent (`docs/specs/context_sent.md`) when `context_mode=sent`. `GET /screen` renders the parts that the page names, in one answer. The part names are `header`, `failure-banner`, `story-log`, `visual-sidebar`, `rewrite-panel`, `options-dock`, `more-actions-control`, `send-control`, `autoplay-start-control`, `autoplay-controls`, `status-display`, `context`, `story-history`, `settings`, `prompt-presets`, `worlds`, `games` and `llm-messages`.

A request that a control sends is a `POST` request, or a `GET` that opens a dialog. A `POST` answers its outcome: a status code and the headers below. An edit of a story also answers one line that says what else changed (`docs/specs/story_editor.md`). The client reads the data of a request from the screen, not from the answer.

## Scenarios

#### Scenario 1: Every POST route answers with the revision stamp

```gherkin
Given an engine with an active Game and a second saved Game
When the client sends each POST route of the router, each with the body of its form
Then each answer carries X-Revision
And the stamp of the answer has the form `<server>:<revision>`

Given a Game whose Job is held at its narrator call
When the client sends each write that starts a Job
Then the first answer, the accepted Action, carries X-Revision
And each later answer, a refusal with 409, carries X-Revision
```

#### Scenario 2: The stamp of an answer is the stamp after its write

```gherkin
Given an active Game and a second saved Game
When the client POST /games/:id/settings for the active Game with a new Display name
Then the X-Revision of the answer equals the `server:revision` that GET /changes answers right after

When the client POST /games/99999999/delete (an idempotent delete of an unknown Game)
Then the response status is 200
And the X-Revision of the answer equals the `server:revision` that GET /changes answered before the request

When the client POST /games/:id/settings with an empty Display name
Then the response is a 400
And the X-Revision of the answer equals the `server:revision` that GET /changes answers right after
```

#### Scenario 3: A busy refusal answers 409 with the wait line and writes nothing

```gherkin
Given a Game whose opening holds no scene text
When the client sends each write route (other than /autoplay and /games/:id/settings) while idle with a body that fails a later check (/options on /action and /action/check, an unknown Message on /swipe/new, /history/:id and /history/delete, an out-of-range index on /message/:id/swipe/:index, an unknown Room on /message/:id/room, an empty request on /rewrite, no request in the chat on /rewrite/new-draft, an unknown Draft on /rewrite/show and /rewrite/use, an unknown request on /rewrite/remove, and the opening Message on /retrigger)
Then each request fails with no wait line

Given a Game whose Job is running, held inside its narrator call
When the client sends each Job-refused write route (/action, /action/check, /autoplay with cycles=1, /swipe/new, /retrigger, /history/:id, /history/delete, /message/:id/swipe/:index, /message/:id/room, /rewrite, /rewrite/new-draft, /rewrite/show, /rewrite/use and /rewrite/remove) with those same bodies
Then each response status is 409
And the first line of each body is "The Game is busy, so <the words of the route>."
And the second line of each body is "Still thinking..."
And no response holds status markup
And each answer carries X-Revision equal to GET /changes, and the `server:revision` of GET /changes is the same before and after
And the story log keeps only the opening and the held Job's own record

Given an Autoplay run holds the Game
When the client POST /autoplay with cycles=1 and POST /games/:id/settings for that Game
Then each response status is 409
And the first line of each body is "The Game is busy, so <the words of the route>."
And the second line of each body is "Still thinking..."
And each writes nothing and holds no status markup
```

#### Scenario 4: A Game header naming a gone Game is refused on each Game-bound route, while another existing Game is accepted

```gherkin
Given an initial Game and a second saved Game that is later deleted
When the client sends each Game-bound POST route, GET /debug/is_busy, GET /debug/state and GET /fragment/message/:id/room with the header X-Chronicler-Game set to the id of the deleted Game
Then each response status is 409
And the first line of each response body begins "The Game is gone, so "
And the second line of each response body is "The request named a Game that does not exist."
And each answer carries X-Revision
And the `server:revision` of GET /changes is the same before and after each request
And the story log of the initial Game holds the Messages it held before
```

#### Scenario 5: A Stop naming a gone Game does not stop the Job of another Game

```gherkin
Given a Game whose Job is running, held inside its narrator call
When the client POST /status/reset-busy with the header X-Chronicler-Game set to an id that no Game has
Then the response status is 409
When the model answer arrives
Then the Job ends with its Narration
And the story log holds the opening Narration and the Narration of the Action
```

#### Scenario 6: A request without the header acts on the initial Game, and a request naming another existing Game acts on that Game

```gherkin
Given an initial Game and a second saved Game
When the client POST /history/:id with a new text and no X-Chronicler-Game header
Then the response status is 200
And the initial Game's Message holds the new text
When the client POST /history/:id with another new text and the header X-Chronicler-Game set to the id of the second Game
Then the response status is 200
And the second Game's Message holds the other new text
```

#### Scenario 7: A header that names no Game is refused on Game-bound routes, and a screen read naming a gone Game renders empty with Game not found

```gherkin
Given an initial Game
When the client POST /history/:id with the header X-Chronicler-Game set to "not-a-game"
Then the response status is 409
And the `server:revision` of GET /changes did not move

When the client GET /screen?parts=header,story-log,games with the header X-Chronicler-Game or query game set to an id that is no Game
Then the response status is 200
And the header X-Game is empty
And the template of header holds "Game not found"
And the template of story-log is empty

Given no saved Game in storage
When the client POST /history/delete with the header X-Chronicler-Game set to "1"
Then the response status is 409
```

#### Scenario 8: A screen load answers one template for each named part, in the order asked

```gherkin
Given an engine with an active Game
When the client GET /screen?parts=status-display,header,story-log
Then the response status is 200
And the body holds one template with data-part="status-display", then one with data-part="header", then one with data-part="story-log"
And the header X-Revision has the form `<server>:<revision>`
And the header X-Game is the id of the active Game
```

#### Scenario 9: A missing, unknown or repeated part name answers 400 and renders nothing

```gherkin
Given an engine with an active Game
When the client GET /screen with no parts query, with an empty one, with a part name that no part has, or with one name twice
Then each response status is 400
And each body holds no template
And the `server:revision` of GET /changes is the same before and after each request
```

#### Scenario 10: One part that fails to render fails the whole screen

```gherkin
Given an engine with an active Game
When the client GET /screen?parts=header,settings while the settings read fails
Then the response status is 500
And the response carries no HX-Reswap
And the body names the failure and holds no template
When the client GET /screen?parts=header
Then the response status is 200
When the client requests each panel load (visual-sidebar, settings, prompt-presets, worlds, and games) while its read fails or the record that it reads is broken
Then each response status is 500
And each response carries no HX-Reswap
And each body is an error fragment naming the failure and rendering no panel markup
```

#### Scenario 11: A screen carries the revision of the changes route, and a write moves it

```gherkin
Given an active Game
When the client GET /screen?parts=header
Then the X-Revision of the answer equals the `server:revision` that GET /changes answers right after
When the client POST /games/:id/settings for the active Game with a new Display name
And the client GET /screen?parts=header
Then the revision of the new X-Revision is higher than the earlier one
And the template of the header shows the new name as a plain line, with no control
```

#### Scenario 12: With no active Game the Game parts render empty and the other parts render

```gherkin
Given an engine with no active Game
When the client GET /screen?parts=header,story-log,visual-sidebar,options-dock,status-display,games
Then the response status is 200
And the header X-Game is empty
And the template of the header shows "No active game" as a plain line, with no control
And the templates of story-log, visual-sidebar and options-dock are empty
And the template of status-display shows Ready
And the template of games holds the New Game control
```

#### Scenario 13: The Worlds part fails when the Games that it counts cannot be read

```gherkin
Given an engine with an active Game
And the read of the Games fails
When the client GET /screen?parts=worlds
Then the response status is 500
And the body names the failure
And the body holds no template
```

#### Scenario 30: The parts of one screen load agree on the busy state while a Job ends

One `GET /screen` renders all its parts from one reading of the active Game: its busy state, pending Input, status display and failure line.

```gherkin
Given a Game with a busy Job that holds a pending typed Input
When the client GET /screen?parts=story-log,status-display,send-control and the Job ends or fails after the story log has read the story
Then the story log holds the pending row
And the status display holds the progress of the Job
And the send control offers Stop
When the client GET the same parts again
Then the story log holds no pending row
And the send control offers Send

Given a Game with a busy Job that holds a pending typed Input
When the client GET /screen?parts=story-log,status-display,send-control and the Job saves the typed Input before the story log renders
Then the story log holds the Input once
```

---

## Properties

- **S.1** The screen reads the revision before it renders, so it holds at least that revision.

These properties hold across every `POST` route and are observable through HTTP.
Drift indicates a regression even if all scenarios pass.

- **I.1** The answer carries `X-Revision: <server>:<revision>`. `<server>` and `<revision>` are the `server` and the `revision` of `GET /changes` (`docs/specs/changes.md`), read after the handler has ended. A success, a refusal and a failure all carry it. A request that wrote nothing carries the current stamp.
- **I.2** A write that the busy state of a Game refuses answers `409`. Story-changing writes (`/swipe/new`, `/retrigger`, `/history/:id`, `/history/delete`, `/message/:id/swipe/:index`, `/message/:id/room`, `/rewrite`, `/rewrite/new-draft`, `/rewrite/show`, `/rewrite/use`, `/rewrite/remove`), `/game/characters/save`, `/game/characters/reset`, `/game/characters/card-change`, and `/autoplay` refuse while any Job or Autoplay run holds the Game. `POST /action` and `POST /action/check` refuse while an Autoplay run, a Draft Job, or a Job before Send frees holds the Game. `POST /games/:id/settings` refuses while an Autoplay run, a Draft Job, or a Job before Send frees holds the Game. All other `POST` routes do not check busy. Once the form parses, the busy refusal runs before the handler's own checks, with four exceptions. `POST /action/check` runs Text Check first when the command is not an engine command (`/guide`, `/impersonate`, or `/options`) and returns a `200` preview when Text Check finds an issue. `POST /swipe/new`, `POST /retrigger`, `POST /history/delete`, `POST /rewrite`, `POST /rewrite/new-draft`, `POST /rewrite/show`, `POST /rewrite/use` and `POST /rewrite/remove` check that the form names `message` (and `draft` on `/rewrite/show` and `/rewrite/use`, and `request` on `/rewrite/remove`) before checking busy. `POST /autoplay` validates the cycle count before checking busy (Scenario 10, `docs/specs/autoplay.md`). `POST /games/:id/settings` reads the other settings fields before the busy check, and refuses one that it cannot read with `400` when the Display name is not empty. It checks the Display name, that the Game exists and the presets after the busy check (Scenario 32 of `docs/specs/autoplay.md` and Scenario 49 of `docs/specs/games.md`). Line 1 of the body is "The Game is busy, so <the words of the route>." and line 2 is "Still thinking...". The refusal writes nothing and holds no status markup.
- **I.7** A `POST` is refused with `403` before any other check when its `Origin` header is not `http://` or `https://` followed by its `Host` header. It is also refused when `Sec-Fetch-Site` is not `same-origin` or `none`. A request with neither header passes. The refusal reads and writes nothing.

These properties hold across every Game-bound route (the endpoints above) and are observable through HTTP.

- **I.3** A request without the `X-Chronicler-Game` header or `game` query acts on the stored initial Game, or the newest saved Game when unset (the choice of the first Game when a tab names none).
- **I.4** A request naming a Game (via `X-Chronicler-Game` or `game` query) that does not exist (deleted, reset, or unknown) is refused with `409`. The first line of the body is "The Game is gone, so <the words of the route>." and the second line is "The request named a Game that does not exist.". The refusal writes nothing, and it comes before the handler runs. A request naming any existing Game acts on that Game, even when another Game is the stored initial Game.
- **I.5** `GET /screen`, `GET /fragment/games/new`, `GET /debug/state`, `GET /debug/is_busy`, `GET /fragment/message/:id/room`, `GET /fragment/game/characters/:id/view`, `GET /fragment/game/persona`, and `GET /fragment/game/characters/:id` read the Game named by `X-Chronicler-Game` or `game` query. `GET /screen` answers `200` with an empty `X-Game` and `"Game not found"` in `header` when the named Game is gone.
- **I.6** A request acts on the Game it named (or the initial Game resolved when it arrived). This holds even when another request creates, switches, or deletes another Game.
- **I.8** When no Game is named and storage holds no Game, every Game-bound route answers `400` naming `No active game` before its handler runs. I.7 and I.4 refuse first when they apply.

These properties hold across every route that acts on the last Message (`/history/delete`, `/swipe/new`, `/retrigger`, `/message/:id/swipe/:index`, `/message/:id/room`, `/rewrite`, `/rewrite/new-draft`, `/rewrite/show`, `/rewrite/use`, `/rewrite/remove`) and are observable through HTTP.

- **I.9** A request whose Message is an older or deleted Message is refused with `409` before writing anything. The first line of the body is "The last Message changed, so <the words of the route>." and the second line is "The page showed a Message that is no longer the last one.".

## Scenarios of the properties

#### Scenario 14: A games_page that is not a whole number of at least 1 answers 400 and renders nothing

```gherkin
Given an engine with an active Game
When the client GET /screen?parts=games&games_page=<value> for each of "0", "-1", "two" and ""
Then each response status is "400 BAD_REQUEST"
And each body is an error fragment that names games_page
And no body holds a template
```

#### Scenario 15: A part whose read fails answers the failure of that read, not a configuration error

```gherkin
Given an engine with an active Game
And the read of the LLM messages fails
When the client GET /screen?parts=failure-banner, /screen?parts=settings and /screen?parts=llm-messages
Then each response status is 500
And each body names the failure of the read
And no body calls the failure a configuration error
```

#### Scenario 16: Each kind of failed request answers its status and one body

```gherkin
Given an engine with an active Game and a second saved Game
When the client POST /games/:id/settings with an empty Display name
Then the response is a 400

When the client sends a POST for a record that does not exist to /history/:id, /worlds/:key, /connections/:id/edit, /connections/:id/delete, /prompt-presets/:id, /prompt-presets/:id/delete, /prompt-presets/:id/duplicate, and /prompt-presets/:id/mode-default
Then each response is a 400

When the client GET /fragment/games/:id/settings, GET /fragment/prompt-presets/:id/edit, GET /fragment/prompt-presets/:id/view, GET /worlds/:key/edit, GET /fragment/connections/:id/edit and GET /fragment/llm-messages/:id for a record that does not exist
Then each response is a 404
And no body holds a form

When the client POST /reset with the header X-Chronicler-Game set to an id that no Game has
Then the response is a 409

When the client POST /worlds/:key/delete for a World that still has Games
Then the response is a 400 that holds the text "Cannot delete world with 1 game"

When the client POST /prompt-presets and the storage fails on save
Then the response is a 500 that holds the text of the failure

And each response carries no HX-Reswap
And each body is one `error-message` element
And no body starts with "Error: "
```

#### Scenario 17: A refusal names what was not done

```gherkin
Given an initial Game and a second saved Game that was deleted
When the client sends each Game-bound POST route, GET /debug/is_busy, GET /debug/state and GET /fragment/message/:id/room with the header X-Chronicler-Game set to the id of the deleted Game
Then each response status is 409
And the first line of each body is "The Game is gone, so <the words of the route>."
And the second line of each body is "The request named a Game that does not exist."

Given a Job holds the Game, inside its narrator call
When the client POST /action, /action/check, /autoplay, /swipe/new, /retrigger, /history/:id, /history/delete, /message/:id/swipe/:index, /message/:id/room, /rewrite, /rewrite/new-draft, /rewrite/show, /rewrite/use and /rewrite/remove
Then each response status is 409
And the first line of each body is "The Game is busy, so <the words of the route>."
And the second line of each body is "Still thinking..."

Given an Autoplay run holds the Game
When the client POST /autoplay and POST /games/:id/settings for that Game
Then each response status is 409
And the first line of each body is "The Game is busy, so <the words of the route>."
And the second line of each body is "Still thinking..."
```

#### Scenario 18: The first line of a failed answer says what was not done

```gherkin
Given an engine with an active Game and a second saved Game
When the client POST /games/:id/settings with an empty Display name
Then the response is a 400
And the body is one line, "The Game settings were not saved: The Display name cannot be empty."

When the client POST /games/:id/delete with the header X-Chronicler-Game set to that Game's id
Then the response is a 400
And the first line of the body is "The Game "<its Display name>" was not deleted: Cannot delete the active game."

When the client POST /history/:id for a Message that does not exist
Then the first line of the body is "The edit was not saved: Message not found."
And the sentence names no item

When the client sends a missing-target POST to /worlds/:key, /connections/:id/edit, /connections/:id/delete, /prompt-presets/:id, /prompt-presets/:id/delete, /prompt-presets/:id/duplicate and /prompt-presets/:id/mode-default
Then the first line of each body says what was not done and names the missing record

When the client sends GET for a missing record to /fragment/games/:id/settings, /fragment/prompt-presets/:id/edit, /fragment/prompt-presets/:id/view, /worlds/:key/edit, /fragment/connections/:id/edit and /fragment/llm-messages/:id
Then each response is a 404
And the first line of each body starts with "The form was not opened:" and names the missing record

When a create or edit fails across POST /prompt-presets, POST /prompt-presets/:id, POST /worlds, POST /worlds/:key, POST /connections/add and POST /connections/:id/edit with a typed name holding "<b>"
Then each failed create or edit puts the escaped typed name in line 1, and never the old stored name

When the client POST /games/abc/settings
Then the response is a 400
And the first line of the body is "The Game settings were not saved."
And the second line of the body holds the text of the rejection
```

#### Scenario 19: A request that names no last Message is invalid on each route that needs one

```gherkin
Given an engine with an active Game whose story holds an Input and its Narration
When the client POST /history/delete, /swipe/new, /retrigger, /rewrite, /rewrite/new-draft, /rewrite/show, /rewrite/use and /rewrite/remove with no field message
Then each response is a 400
And each body is one line ending in ": The request names no Message." with the words of its route
And the story log still holds every Message
```

#### Scenario 20: Each row of the words table words its route

```gherkin
Given an engine with an active Game
When the client sends each route of the words table a request that the route does not take: GET to each POST route, and POST to each GET opener and to GET /debug/is_busy
Then each response is a 405
And the body is one line, the sentence of that route: for example "The Game settings were not saved." for /games/{id}/settings, "The Action was not sent." for /action and "The form was not opened." for /fragment/games/new
```

#### Scenario 21: The second line of a failed answer holds only the engine's text

```gherkin
Given an engine whose storage fails one call at a time
When the client sends the text-check save, the LLM record opener, the Preset view opener, the Preset edit, the Preset delete, the Preset duplicate, the Preset Mode default, the reset, the Game settings opener (reading the Game and reading the presets), the New Game opener (reading the Worlds and reading the presets), the World create, the World edit opener, the World update, the World delete and the Connection delete, each with the call that it needs failing
Then each response is a 500
And each response carries no HX-Reswap
And the second line of each body is the text of the engine error and nothing more
And a failed preset edit, preset delete or text-check save keeps the stored record and renders no swapped card
```

#### Scenario 22: A message that is not a number answers 422 with the words of its route

```gherkin
Given an engine with an active Game
When the client POST /history/delete, /swipe/new, /retrigger, /rewrite, /rewrite/new-draft, /rewrite/show, /rewrite/use and /rewrite/remove with the field message set to "latest"
Then each response is a 422
And the first line of each body is the sentence of its route
And the second line holds the text of the form rejection
And the story log still holds every Message
```

#### Scenario 23: A form POST with no Content-Type answers 415 with the words of its route

```gherkin
Given an engine with an active Game
When the client POST /history/delete and /games/{id}/settings with a body and no Content-Type header
Then each response is a 415
And the first line of each body is the sentence of its route
And the second line holds the text of the rejection, which names Content-Type
And the story log still holds every Message
```

#### Scenario 24: The second line holds the whole text of a long rejection

```gherkin
Given an engine with an active Game
When the client POST /history/{id} with an id that is 2000 letters and no number
Then the response is a 400
And the first line of the body is the sentence of its route
And the second line holds the text of the rejection, which names the 2000 letters whole
```

#### Scenario 25: A form test from another site is refused and calls no provider

```gherkin
Given a saved mock connection
When the client tests the Add/Edit form with an Origin of another site, an Origin of another port of the same host, or the Origin "null"
Then the response is 403
And the response carries X-Revision
When the client tests the Add/Edit form with a Sec-Fetch-Site of "cross-site" or "same-site"
Then the response is 403
And no provider runs a test
When the client tests the Add/Edit form with an Origin that names its Host, with a Sec-Fetch-Site of "none", or with neither header
Then the response is 200
And a provider runs each of the three tests
```

#### Scenario 26: A request that names an older or deleted Message is refused on each last-Message route

```gherkin
Given a Game whose story has an earlier Narration with a Draft, a later Action and Narration, and a deleted newest Message
When the client sends each last-Message route (/history/delete, /swipe/new, /retrigger, /message/:id/swipe/:index, /message/:id/room, /rewrite, /rewrite/new-draft, /rewrite/show, /rewrite/use and /rewrite/remove) with the earlier Message id and with the deleted Message id
Then each response status is 409
And the first line of each body is "The last Message changed, so <the words of the route>."
And the second line of each body is "The page showed a Message that is no longer the last one."
And no story Message, Swipe or Rewrite request changes
```

#### Scenario 27: With no active Game, every Game-bound route answers 400 naming No active game

```gherkin
Given an engine whose storage holds no active Game
When the client sends each Game-bound POST route, GET /debug/is_busy, GET /debug/state and GET /fragment/message/:id/room
Then each response status is 400
And each body holds "No active game"
```

#### Scenario 28: Each form with its own slot or report-slot panel renders one slot, and no other element holds a slot

```gherkin
Given an engine with an active Game, story entries, saved Connections, built-in and custom presets, Worlds, saved Games and an LLM message
When the client requests GET /, every part of GET /screen?parts=<name>, and each dialog opener
Then every form of the edit dialog and of the story editor, #command-form and #autoplay-form holds one error slot as a direct child
And every panel with data-report-slot holds, as a direct child, the one error slot that it names
And every error slot is a direct child of such a form or panel, #notice (with data-report), or an .edit-actions group of a story-log entry
And every .edit-actions group of a story-log entry holds one error slot as a direct child
And no other element holds an error slot
```

#### Scenario 29: Each control that opens the dialog renders a unique id

```gherkin
Given an engine with saved Connections, built-in and custom presets, Worlds, saved Games and LLM messages
When the client requests each part of GET /screen?parts=<name>
Then each control that targets #edit-dialog-body in a tab part has a non-empty id
And no two such controls share an id
```

#### Scenario 31: Two tabs play two Games independently through named requests and screen loads

```gherkin
Given two saved Games G1 and G2 with distinct stories and Display names
When Tab 1 sends GET /screen?parts=header,story-log,games&game={G1} and Tab 2 sends GET /screen?parts=header,story-log,games&game={G2}
Then Tab 1 receives X-Game {G1}, G1's Display name in header, and G2 in Saved Games
And Tab 2 receives X-Game {G2}, G2's Display name in header, and G1 in Saved Games
When Tab 1 sends POST /action and Tab 2 sends POST /action concurrently, each carrying its own X-Chronicler-Game
Then each Game saves only its own Narration
And GET /debug/state?game={G1} and GET /debug/state?game={G2} each return their own Game's state
And GET /fragment/message/{id}/room with X-Chronicler-Game {G2} opens the Room dialog for G2
```

#### Scenario 32: A matching story_token skips rendering story-log and returns data-unchanged

```gherkin
Given an engine with an active Game
When the client requests GET /screen?parts=story-log,status-display without story_token
Then the story-log template carries a non-empty data-token attribute and the rendered log entries
When the client requests GET /screen?parts=story-log,status-display&story_token=<token> while no story content, busy state, pending row, or server id changed
Then the story-log template is <template data-part="story-log" data-unchanged></template>
And GET /screen performs zero story reads
And status-display still renders and the answer carries X-Revision and X-Game
```

#### Scenario 33: story_token misses on story changes, state transitions, Game switches, restarts, or unknown tokens

```gherkin
Given an engine with an active Game and its current story_token
When a story-changing write commits (SaveText, AddSwipe, AddEvent, SaveSwipeState, EditMessage, SwitchSwipe, DeleteLast, UseDraft, UpdateGameSettings, UpdateWorld, SavePersona), or the busy state, pending Input row, active Game, or server id changes, or the client passes an unknown or omitted story_token
Then GET /screen?parts=story-log&story_token=<token> returns status 200 with full story-log markup and an updated data-token
```

#### Scenario 34: Status steps and non-story writes keep story_token unchanged

```gherkin
Given an engine with an active Game and its current story_token
When status-only transitions, LLM call log writes, Options dock updates, failure line updates, Memory entry writes, Card change writes, Rewrite chat writes, or Settings, Preset, and Connection writes commit
Then GET /screen?parts=story-log&story_token=<old> returns <template data-part="story-log" data-unchanged></template> when busy and pending flags did not change
```

#### Scenario 35: A history_page that is not a whole number of at least 1 answers 400 and renders nothing

```gherkin
Given an engine with an active Game
When the client GET /screen?parts=story-history&history_page=<value> for each of "0", "-1", "two" and ""
Then each response status is "400 BAD_REQUEST"
And each body is an error fragment that names history_page
And no body holds a template
```

#### Scenario 36: A context_mode other than empty, next, or sent answers 400 and renders nothing

```gherkin
Given an engine with an active Game
When the client GET /screen?parts=context&context_mode=<value> for invalid values such as "previous" or "raw"
Then each response status is "400 BAD_REQUEST"
And each body is an error fragment that names context_mode
And no body holds a template
```
