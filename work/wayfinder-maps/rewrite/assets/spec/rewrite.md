# Feature Spec: Rewrite

Endpoints:
- `POST /rewrite`, with the form fields `message`: the id of the Message that the panel is about, and `request`: the text that the player typed
- `POST /rewrite/new-draft`, with the form field `message`
- `POST /rewrite/show`, with the form fields `message` and `draft`: the id of a Draft in the chat of that Message
- `POST /rewrite/use`, with the form fields `message` and `draft`
- `GET /screen?parts=rewrite-panel&rewrite_message=<id>`
- `GET /changes`
- The routes that change the last Message or the Game while a chat exists: `POST /action`, `POST /swipe/new`, `POST /message/:id/swipe/:index`, `POST /history/:id`, `POST /history/delete`, `POST /reset`, `POST /games/:id/switch`, `POST /games/:id/delete` and `POST /status/reset-busy`

The words Rewrite and Draft are defined in the Notes of [the map](../../map.md). This spec waits in the map until ticket 02 moves it to `docs/specs/rewrite.md`.

Each Message can have one chat. The chat holds the requests of the player and the Drafts that answer them, in order. A request has zero or more Drafts, and one of them is the shown Draft. The chat so far is each request with its shown Draft.

`POST /rewrite` adds a request to the chat and starts a Draft Job. `POST /rewrite/new-draft` starts a Draft Job for the last request again. That is the arrow of the last Draft. `POST /rewrite/show` makes another Draft of the last request the shown one. `POST /rewrite/use` starts the Job that makes a Draft a Swipe.

The panel part renders the chat of the Message that `rewrite_message` names. It has no other state for a Message that is no longer the last one. The four routes refuse that Message, and the chat stays on screen. A Message that the story of the active Game does not hold is gone, with its chat. The panel part then renders `.rewrite-gone` and nothing else, with the one line "This Message is no longer in the story."

The four routes are Game-bound, so the Game header check of `docs/specs/screen.md` I.4 applies to each. A refusal starts with the words of its route:

| Route | Words of the route |
|---|---|
| `POST /rewrite` | the Draft was not started |
| `POST /rewrite/new-draft` | the Draft was not started |
| `POST /rewrite/show` | the Draft was not shown |
| `POST /rewrite/use` | the Draft was not used |

## Decisions inside the engine

These points are decided here. The reason of each rests on the code at the commit of the map. A short path names a file under `src/`: `job.rs` is `src/application/pipeline/job.rs`, `generation.rs` is `src/domain/model/generation.rs`, and `gate.rs` is `src/application/generation/gate.rs`.

- **A Draft Job is a Retry with no save.** It reads the history, the story memory and the state as a Retry of the Message does. The reason: the map asks for the story as a Narration call shows it. A Retry already loads that view for the last Message (`job.rs:327-357` and `generation.rs:345-366`).
- **A Draft Job ends after its Draft is saved.** It runs no Quantifier, no Options and no write ahead. The reason: those steps follow a saved Message or Swipe, and a Draft is neither (`job.rs:237-246`, `:193` and `:204`).
- **The use of a Draft is a Retry whose text is given.** Its order is the order of a Retry. It has the same kind and the copied direction. It adds a new Swipe on the last Message from the start state before it. The reason: `JobPlan::redo` already copies the `/guide` direction and the Impersonate direction (`generation.rs:345-366`). The Quantifier, the Game rules, the event and the Options then run as `generate` and `run` order them (`job.rs:177-246`).
- **A Draft used on an Input runs no Options and leaves the dock.** The reason: a Retry of an Input saves no Narration, and only a saved Narration empties the dock and starts the Options run (`src/domain/model/agent.rs:80-82` and `job.rs:193`). So the map's sentence on new Options applies to a used Draft of a Narration only.
- **The request is saved when the engine accepts it.** A failed or stopped Draft Job then keeps its request. The reason: a Job's late writes land nowhere after a stop (`gate.rs:520-530` and `:784-795`), and the player must still see what he asked.
- **The busy refusal comes first, on every route.** The reason: the gate checks the busy state before any other check (`gate.rs:358-364`), and Scenario 36.8 of `docs/specs/swipe_switch.md` pins that order.
- **A chat write moves a new change number, `rewrite`.** The reason: the `story` number counts the Messages and Swipes (`docs/specs/changes.md`), and a Draft is neither. A move of `story` would load the story log for no change.
- **The chat rows hang on the Message, and a delete of the Message deletes them.** The reason: `memory_entries` is the model of a table that hangs on a story record (`src/adapters/driven/storage/utils/plumbing.rs:971-991`). A Game delete and a reset delete the Messages of the old Game (`gate.rs:607-623`), so their chats go too.
- **The memory entries of a Swipe made from a Draft are copies.** `story_memory-changes.md` holds the reason and the changed rule.

## Decisions of the owner

The owner decided these points on 2026-12-12.

- **The preset follows the kind of the Message.** A Draft of a Narration uses the Game's System preset. A Draft of an Input uses the Impersonate preset, as the Retry of an Impersonate Input does. The reason: the default System preset forbids the narrator to write the actions of the player. A Draft of an Input is written as the player.
- **The closing block.** The Draft prompt ends with the block below. It takes the place of `<PlayerInput>` and of the `<Guide>` block of the Message. For another Draft from the same point, `<Chat>` ends with the last request, with no Draft of that request.

  ```
  <Rewrite>
  Write a new text of the last Message of the story. That Message is {a Narration | an Input of {{user}}, written as {{user}}}. Keep what happens in it. Change only what the request asks for, and keep the rest word for word. A request about the whole text, such as a new tone or style, may change every sentence.
  <CurrentText>
  {the text of the active Swipe}
  </CurrentText>
  <Chat>
  <Request>{a request}</Request>
  <Draft>{its shown Draft}</Draft>
  <Request>{the last request}</Request>
  </Chat>
  Follow the last Request. If a Draft comes before it, revise that Draft. Answer with the new text only, with no title and no comment.
  </Rewrite>
  ```

- **Options after a used Draft.** A used Draft of a Narration makes new Options when Options are on. A used Draft of an Input makes no new Options, and the Options already shown stay.
- **The panel while a Draft is written.** The request shows in the chat at once, with `.rewrite-pending` "Writing a Draft…" under it. The request field, the Draft arrows and the Use controls are disabled. The status display says "Writing a Draft…", and Stop ends the Job.
- **The panel after a failed or stopped Draft Job.** The request stays, with `.rewrite-failed` "No Draft was written." under it, and the Try again control `.rewrite-try-again`. That control sends `POST /rewrite/new-draft`.
- **The story changes under the panel.** Only the last Message can get a Draft. Each route refuses a Message that is no longer the last one with 409, as Scenario 36.6 of `docs/specs/swipe_switch.md` does. A Retry, a Swipe switch or an edit of the Message is not a change for this check. The next Draft starts from the active text. A Message that is gone renders the gone line. The panel never closes by itself.

## Scenarios

### Writing a Draft

#### Scenario 47.1: A request writes a Draft, and the story stays as it was

```gherkin
Given a Game whose last Message is a Narration "The door creaks open." that answers the Input "open the door"
And a narrator backend that returns "The old door opens with a long, slow creak." for the Draft prompt
When the client POST /rewrite with message set to the id of the Narration and request="Make it longer"
Then the response is 200 with an empty body
And the Game is no longer busy
And GET /screen?parts=rewrite-panel&rewrite_message=<the id> shows the current text "The door creaks open."
And it shows the request "Make it longer" with the Draft "The old door opens with a long, slow creak." under it
And the Narration still has 1 Swipe, whose text is "The door creaks open."
And the generation status is Idle
And the dock shows the Options it showed before
```

#### Scenario 47.2: The Draft prompt shows the story as a Retry of the Message shows it, and ends with the closing block

```gherkin
Given a Game whose last Message is a Narration that answers the Input "open the door"
And the Game has an Author's Note "Write in the present tense."
When the client POST /rewrite for that Narration with request="Make it longer"
Then the Draft call's prompt holds the Game's System preset, the Characters and the Author's Note
And its history ends with the Input "open the door", and it does not hold the Narration as a history entry
And its last block is <Rewrite>
And the <Rewrite> block holds the text of the active Swipe of the Narration in <CurrentText>
And it holds the request "Make it longer" in <Chat>
And the prompt holds no <PlayerInput> block and no <Guide> block
```

#### Scenario 47.3: A comment writes a Draft that revises the shown Draft

```gherkin
Given a Game whose last Narration has a chat with the request "Make it longer" and its Draft "Draft one."
And a narrator backend that returns "Draft two." for the next Draft prompt
When the client POST /rewrite for that Narration with request="Less dialogue"
Then the <Chat> of the Draft prompt holds "Make it longer", "Draft one." and "Less dialogue", in that order
And the panel shows the request "Make it longer" with "Draft one."
And the panel shows the request "Less dialogue" with "Draft two."
And the Narration still has 1 Swipe
```

#### Scenario 47.4: Another Draft from the same point leaves the Drafts of the last request out of the prompt

```gherkin
Given a Game whose last Narration has a chat with the request "Make it longer" and its Draft "Draft one."
And a narrator backend that returns "Draft two." for the next Draft prompt
When the client POST /rewrite/new-draft for that Narration
Then the response is 200 with an empty body
And the <Chat> of the Draft prompt ends with the request "Make it longer"
And it does not hold "Draft one."
And the panel shows the request "Make it longer" with two Drafts, and "Draft two." is the shown Draft
And the Draft counter of the panel reads "2 / 2"
```

#### Scenario 47.5: A show makes another Draft of the last request the shown one, and the next comment revises it

```gherkin
Given a Game whose last Narration has a chat with the request "Make it longer" and its Drafts "Draft one." and "Draft two."
And "Draft two." is the shown Draft
When the client POST /rewrite/show for that Narration with draft set to the id of "Draft one."
Then the response is 200 with an empty body
And the panel shows "Draft one." with the Draft counter "1 / 2"
When the client POST /rewrite for that Narration with request="Shorter"
Then the <Chat> of the Draft prompt holds "Make it longer", "Draft one." and "Shorter"
And it does not hold "Draft two."
```

#### Scenario 47.6: Only the last request offers the Draft arrows, and every Draft offers its use

```gherkin
Given a Game whose last Narration has a chat with two requests, and each request has two Drafts
When the client GET /screen?parts=rewrite-panel&rewrite_message=<the id of the Narration>
Then the first request shows only its shown Draft, with no Draft arrows
And the second request shows its shown Draft with the Draft arrows and the Draft counter "2 / 2"
And each Draft that the panel shows carries a Use control
```

#### Scenario 47.7: A Draft of a Narration uses the System preset, and a Draft of an Input uses the Impersonate slot and preset

```gherkin
Given the Narration slot names Connection "A" and the Impersonate slot names Connection "B"
And the System preset holds "Agency Rule" and the Impersonate preset holds "Write as the player"
And a Game whose last Message is the Narration of an Action
When the client POST /rewrite for that Narration with request="Shorter"
Then the Draft call goes to Connection "A"
And its prompt holds the System preset and not the Impersonate preset
And the <Rewrite> block names the Message as a Narration
Given a Game whose last Message is the Input "I walk north.", in each row of the Examples table
When the client POST /rewrite for that Input with request="Say it with more fear"
Then the Draft call goes to Connection "B"
And its prompt holds the Impersonate preset and not the System preset
And the <Rewrite> block names the Message as an Input of the Persona, written as the Persona

Examples:
| Input |
| a typed Input |
| an Impersonate Input |
```

#### Scenario 47.8: A Draft of the opening Narration reads the new Author's Note and shows the opening's text once

```gherkin
Given a Game whose story holds only its opening Narration, which is the text of its World
And a Save of the Game settings that changed the Author's Note to "A cold, grey style."
When the client POST /rewrite for the opening Narration with request="Fit the new style"
Then the Draft call's prompt holds the Author's Note "A cold, grey style."
And the text of the opening Narration shows once in the prompt, inside <CurrentText>
And the prompt holds no <StoryMemory> block and no history entry
And the opening Narration still has 1 Swipe, with the text of its World
```

### Using a Draft

#### Scenario 47.10: A used Draft is the active Swipe at once, and the original text stays as a Swipe

```gherkin
Given a Game whose last Narration has 1 Swipe "The door creaks open."
And a chat on it whose shown Draft is "The old door opens with a long, slow creak."
And a Quantifier backend held at its call
When the client POST /rewrite/use for that Narration with draft set to the id of that Draft
Then the response is 200 with an empty body
And while the Quantifier call is held, the Narration has 2 Swipes
And its active Swipe's text is "The old door opens with a long, slow creak."
And the status display answers "Quantifying…"
And a POST /action is refused with 409 "Still thinking..."
When the Quantifier answers
Then the Game is idle
And the first Swipe's text is still "The door creaks open."
And the panel marks that Draft as used
```

#### Scenario 47.11: The Quantifier reads the used Draft and can move the player

```gherkin
Given a Game whose player stands in "room_1", and whose last Narration has a chat with a Draft
And a Quantifier backend that moves the player to "room2" for the text of that Draft
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the player stands in "room2"
And the story log shows the room "Room room2" on the Narration
When the client switches the Narration to its first Swipe
Then the player stands where the first Swipe left the player
```

#### Scenario 47.12: A Draft used on a Narration makes new Options when Options are on

```gherkin
Given a Game whose "Generate options after each narration" is on, and the dock shows set A
And an options agent whose next response yields set B
And a last Narration with a chat that holds a Draft
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the dock renders set B
```

#### Scenario 47.13: A Draft used on a Narration empties the dock when Options are off

```gherkin
Given a Game whose "Generate options after each narration" is off, and the dock shows set A
And a last Narration with a chat that holds a Draft
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the dock renders no options strip
And the model received no Options call
```

#### Scenario 47.14: A Draft used on a typed Input skips the Quantifier and leaves the dock

```gherkin
Given a Game whose last Message is a typed Input "I walk north.", and the dock shows set A
And a chat on that Input whose shown Draft is "I stride north, fast."
And a Quantifier backend that would move the player to "room2"
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the Input has 2 Swipes, and its active Swipe's text is "I stride north, fast."
And the model received no Quantifier call and no Options call
And the player has not moved
And the dock still renders set A
```

#### Scenario 47.15: A Draft used on an Impersonate Input runs the Quantifier and keeps the Impersonate direction

```gherkin
Given a Game whose last Message is an Impersonate Input with the impersonate direction "Sneak past the guard."
And a chat on that Input whose shown Draft is "I slip past the guard."
And a Quantifier backend that moves the player to "room2" for that text
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the Input has 2 Swipes, and its active Swipe is an impersonation with the impersonate direction "Sneak past the guard."
And the player stands in "room2"
```

#### Scenario 47.16: A Draft used on an event Narration keeps its event header and moves nobody

```gherkin
Given a Game whose last Message is an event Narration, and the Action that fired its Trigger moved the player into "room2"
And a chat on that event Narration that holds a Draft
And a Quantifier backend that names "room_1" as the destination for that Draft
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the event Narration has 2 Swipes, and the active Swipe carries the event header of the first
And the player is still in "room2"
```

#### Scenario 47.17: The Swipe made from a Draft copies the /guide direction, and a Retry then re-applies it

```gherkin
Given a Game whose last Narration answers POST /action with command="/guide look for the key"
And a chat on that Narration with the request "Shorter" and its Draft "Draft one."
When the client POST /rewrite/use with "Draft one."
And the Game is no longer busy
And the client POST /swipe/new for that Narration
Then the narrator's prompt holds a <Guide> block with "look for the key"
And the narrator's prompt holds no "Shorter"
And the Narration has 3 Swipes
```

#### Scenario 47.18: A Trigger that fires after a used Draft adds an event Narration, and a request on the used Narration is refused

```gherkin
Given a Game with a Character whose Trigger fires when that Character is present
And a last Narration whose chat holds a Draft
And a Quantifier backend that finds the Character present in that Draft
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the story log ends with an event Narration after the Narration of the Draft
When the client POST /rewrite for the Narration of the Draft with request="Shorter"
Then the response is 409
And the first line of the body is "The last Message changed, so the Draft was not started."
And the second line of the body is "The page showed a Message that is no longer the last one."
And the chat of that Narration holds no new request
```

#### Scenario 47.19: After a use, a comment revises from the used Draft

```gherkin
Given a Game whose last Narration has a chat with the Draft "Draft one.", and the client used it
When the client POST /rewrite for that Narration with request="Shorter"
Then the <CurrentText> of the Draft prompt is "Draft one."
And the panel still marks "Draft one." as used
```

#### Scenario 47.20: A Draft that is already a Swipe is refused

```gherkin
Given a Game whose last Narration has 2 Swipes, the second made from the Draft "Draft one."
When the client POST /rewrite/use with "Draft one."
Then the response is 400
And the body is one line, "The Draft was not used: The Draft is already a Swipe of the Message."
And the Narration still has 2 Swipes
```

### Refusals

#### Scenario 47.30: An empty request is refused, and nothing is written

```gherkin
Given a Game whose last Narration has no chat
When the client POST /rewrite for that Narration with request set to "" and then to "   "
Then each response is 400
And each body is one line, "The Draft was not started: The request is empty."
And the Game is idle
And the panel of that Narration shows no request
```

#### Scenario 47.31: A request on a Message that is not the last one is refused on each route

```gherkin
Given a Game whose story holds an Input and the Narration that answers it
And a chat on the Input with a request and its Draft
When the client sends the route of a row of the Examples table, with message set to the id of the Input
Then the response is 409
And the first line of the body is "The last Message changed, so <the words of the route>."
And the second line of the body is "The page showed a Message that is no longer the last one."
And the chat of the Input is as it was
And no Swipe is added
When the client sends the same route with message set to the id of a Message that POST /history/delete deleted
Then the response is the same 409, with the same two lines

Examples:
| Route | First line |
| POST /rewrite with request="Shorter" | The last Message changed, so the Draft was not started. |
| POST /rewrite/new-draft | The last Message changed, so the Draft was not started. |
| POST /rewrite/show with the Draft | The last Message changed, so the Draft was not shown. |
| POST /rewrite/use with the Draft | The last Message changed, so the Draft was not used. |
```

#### Scenario 47.32: Each route is refused while the Game is busy, before its other checks

```gherkin
Given a Game whose Job is held at its narrator call
And a chat on its last Message with a request and its Draft
When the client sends POST /rewrite, POST /rewrite/new-draft, POST /rewrite/show and POST /rewrite/use for that Message
And the client sends the same four routes with message set to the id of a Message that is not the last one
Then each response is 409
And the first line of each body is "The Game is busy, so <the words of the route>."
And the second line of each body is "Still thinking..."
And the chat is as it was
```

#### Scenario 47.33: A request that names no Message, or a Message that is not a number, is refused

```gherkin
Given a Game whose last Message is a Narration
When the client sends the four routes with no field message
Then each response is 400
And the bodies are "The Draft was not started: The request names no Message." for POST /rewrite and POST /rewrite/new-draft
And "The Draft was not shown: The request names no Message." for POST /rewrite/show
And "The Draft was not used: The request names no Message." for POST /rewrite/use
When the client sends the four routes with message set to "latest"
Then each response is 422
And the first line of each body is the sentence of its route
```

#### Scenario 47.34: Another Draft with no request in the chat is refused

```gherkin
Given a Game whose last Narration has no chat
When the client POST /rewrite/new-draft for that Narration
Then the response is 400
And the body is one line, "The Draft was not started: The chat has no request yet."
And the Game is idle
```

#### Scenario 47.35: A show or a use of a Draft that the chat of the Message does not hold is refused

```gherkin
Given a Game whose last Narration has a chat with one request and its Draft
When the client POST /rewrite/show and POST /rewrite/use with draft set to an id that no Draft of that chat has
Then each response is 400
And the bodies are "The Draft was not shown: Draft not found." and "The Draft was not used: Draft not found."
When the client sends the same two routes with no field draft
Then each response is 400
And each body ends with "The request names no Draft."
```

#### Scenario 47.36: A show of a Draft of an earlier request is refused

```gherkin
Given a Game whose last Narration has a chat with two requests, and the first request has two Drafts
When the client POST /rewrite/show with the Draft of the first request that is not shown
Then the response is 400
And the body is one line, "The Draft was not shown: Only a Draft of the last request can be shown."
And the first request keeps its shown Draft
```

#### Scenario 47.37: A request with no active Game answers 400

```gherkin
Given no Game exists in storage
When the client sends POST /rewrite, POST /rewrite/new-draft, POST /rewrite/show and POST /rewrite/use
Then each response is 400
And each body mentions "No active game"
```

#### Scenario 47.38: A request whose start state is missing answers 500 and shows the failure line

```gherkin
Given a Game whose last Narration names a start state that storage does not hold
When the client POST /rewrite for that Narration with request="Shorter"
Then the response is 500
And the second line of the body is "The data for this request is missing: the start state."
And the status display shows the same failure line
And the Game is idle
And the chat of that Narration holds no request
```

#### Scenario 47.39: A request with a stale Game header is refused on each route

```gherkin
Given an active Game and a second saved Game
When the client sends the four routes with the header X-Chronicler-Game set to the id of the second Game
Then each response is 409
And the first line of each body is "The active Game changed, so <the words of the route>."
And the second line of each body is "The request named a Game that is no longer active."
```

### Failures and Stop

#### Scenario 47.40: A failed Draft call writes no Draft, keeps the request and shows the failure line

```gherkin
Given a Game whose last Narration has no chat
And a narrator backend that fails the Draft call
When the client POST /rewrite for that Narration with request="Shorter"
And the Game is no longer busy
Then the generation status is Failed
And the panel shows the request "Shorter" with no Draft under it
And the Narration still has 1 Swipe
```

#### Scenario 47.41: An empty Draft answer writes no Draft

```gherkin
Given a Game whose last Narration has a chat with the request "Shorter" and no Draft
And a narrator backend that returns an empty string for the Draft prompt
When the client POST /rewrite/new-draft for that Narration
And the Game is no longer busy
Then the generation status is Failed, with a failure that contains "empty"
And the panel shows the request "Shorter" with no Draft under it
```

#### Scenario 47.42: A Stop during a Draft Job keeps the request, and the late answer writes no Draft

```gherkin
Given a Game whose Draft Job for the request "Shorter" is held at its Draft call
And the status display answers "Writing a Draft…"
When the client POST /status/reset-busy
Then the stop answers "reset"
And the Game is idle
And the status display answers with no failure line
When the held Draft answer arrives after the stop
Then the panel shows the request "Shorter" with no Draft under it
```

#### Scenario 47.43: A Stop during the Quantifier of a used Draft keeps the new Swipe

```gherkin
Given a Game whose Job that uses a Draft is held at its Quantifier call
When the client POST /status/reset-busy
And the Quantifier answer arrives after the stop
Then the last Message's active Swipe is the Swipe made from the Draft
And the story log shows no room on that Message
And the panel marks the Draft as used
```

#### Scenario 47.44: A use that fails before its save adds no Swipe and leaves the Draft unused

```gherkin
Given a Game whose state before its last Narration names a room that is not on the map
And a chat on that Narration that holds a Draft
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the generation status is Failed, with a failure that names the invalid room
And the Narration's Swipes are unchanged
And the panel does not mark the Draft as used
```

### The chat and the story around it

#### Scenario 47.50: The chat is stored, so a new server shows it again

```gherkin
Given a Game whose last Narration has a chat with two requests and their Drafts
When the server stops and a new server starts on the same storage
And the client GET /screen?parts=rewrite-panel&rewrite_message=<the id of the Narration>
Then the panel shows the same requests, the same Drafts and the same shown Drafts
```

#### Scenario 47.51: A delete of the Message deletes its chat, and the Message before it gives its own chat back

```gherkin
Given a Game whose Narration N1 has a chat with the request "Shorter"
And a later Action whose Narration N2 has a chat with the request "Longer"
When the client deletes N2 and then the Input before it with POST /history/delete
Then the panel of N2 renders only .rewrite-gone, "This Message is no longer in the story."
And N1 is the last Message
And the panel of N1 shows the request "Shorter"
And a POST /rewrite for N1 with request="Darker" starts a Draft Job
```

#### Scenario 47.52: A Retry, a Swipe switch or an edit keeps the Message last, and the next Draft starts from its new text

```gherkin
Given a Game whose last Narration has 2 Swipes and a chat with the request "Shorter" and its Draft
When the client changes that Narration in one of the ways of the Examples table
And the client POST /rewrite for that Narration with request="Darker"
Then the response is 200
And the panel still shows the request "Shorter" with its Draft
And the <CurrentText> of the Draft prompt is the text of the row

Examples:
| Change | Text in <CurrentText> |
| POST /swipe/new, whose Retry writes "Retry text." | Retry text. |
| POST /message/:id/swipe/0 | the text of the first Swipe |
| POST /history/:id with text="Edited text." | Edited text. |
```

#### Scenario 47.53: After an Action the panel part still shows the chat of the old Message, and its routes are refused

```gherkin
Given a Game whose last Narration has a chat with the request "Shorter" and its Draft
When the client POST /action with command="look"
And the Game is no longer busy
Then the panel part of that Narration renders the same chat as before the Action, with the same controls
When the client POST /rewrite/use for that Narration with its Draft
Then the response is 409
And the first line of the body is "The last Message changed, so the Draft was not used."
And the Narration still has 1 Swipe
And the panel part of that Narration still shows the request "Shorter" with its Draft
```

#### Scenario 47.54: A reset deletes the chats of the old Game

```gherkin
Given a Game whose last Narration has a chat with a request
When the client POST /reset
Then the panel of that Narration renders only .rewrite-gone, "This Message is no longer in the story."
And the panel of the opening Narration of the new Game shows no request
```

#### Scenario 47.55: A Game switch shows the chat of each Game only while that Game is active

```gherkin
Given a Game A whose last Narration has a chat with the request "Shorter"
And a second saved Game B
When the client POST /games/{B}/switch
Then the panel of A's Narration renders only .rewrite-gone, "This Message is no longer in the story."
When the client POST /games/{A}/switch
Then the panel of A's Narration shows the request "Shorter"
```

#### Scenario 47.56: A delete of a saved Game leaves the chat of the active Game

```gherkin
Given a saved Game B whose last Narration has a chat
And an active Game A whose last Narration has a chat with the request "Shorter"
When the client POST /games/{B}/delete
Then the response status is "200 OK"
And the panel of A's Narration shows the request "Shorter"
```

### The panel part

#### Scenario 47.60: The panel part renders the chat of the last Message

```gherkin
Given a Game whose last Narration has a chat with one request and its Draft
When the client GET /screen?parts=rewrite-panel&rewrite_message=<the id of the Narration>
Then the response status is 200
And the template of rewrite-panel is #rewrite-panel
And it holds .rewrite-current with the text of the active Swipe of the Narration
And it holds one .rewrite-request and one .rewrite-draft
And it holds the request field #rewrite-request
```

#### Scenario 47.61: A panel part with no rewrite_message answers 400 and renders nothing

```gherkin
Given an active Game
When the client GET /screen?parts=rewrite-panel with no rewrite_message, and then with rewrite_message set to "two"
Then each response status is "400 BAD_REQUEST"
And each body is an error fragment that names rewrite_message
```

#### Scenario 47.62: With no active Game the panel part renders empty

```gherkin
Given an engine with no active Game
When the client GET /screen?parts=rewrite-panel&rewrite_message=1
Then the response status is 200
And the template of rewrite-panel is empty
```

#### Scenario 47.63: While a Draft Job runs, the panel shows the request with a pending line and offers no control

```gherkin
Given a Game whose Draft Job for the request "Shorter" is held at its Draft call
When the client GET /screen?parts=rewrite-panel,status-display&rewrite_message=<the id of the Message>
Then the panel shows the request "Shorter" with .rewrite-pending under it, which says "Writing a Draft…"
And #rewrite-request, the Draft arrows and every Use control carry the `disabled` attribute
And the status display answers "Writing a Draft…"
When the Draft answer arrives
Then the panel holds no .rewrite-pending
And no control of the panel carries the `disabled` attribute
```

#### Scenario 47.64: After a failed or stopped Draft Job, the panel says that no Draft was written and offers to try again

```gherkin
Given a Game whose last Narration has a chat with the request "Shorter"
And the Draft Job of that request failed, or the client stopped it
When the client GET /screen?parts=rewrite-panel&rewrite_message=<the id of the Narration>
Then the panel shows .rewrite-failed under the request, which says "No Draft was written."
And .rewrite-try-again sends POST /rewrite/new-draft for that Narration
```

### Change numbers

#### Scenario 47.70: A chat write moves the rewrite number, and a Draft leaves the story number

```gherkin
Given an active Game whose last Narration has a chat with one request and two Drafts
When the client sends one of these, each on a fresh server, and waits until the Game is no longer busy:
| Request                                   | Numbers that move              |
| POST /rewrite with a request              | rewrite, busy                  |
| POST /rewrite/new-draft                   | rewrite, busy                  |
| POST /rewrite/show                        | rewrite                        |
| POST /rewrite/use, with Options off       | story, rewrite, options, busy  |
Then the response status is 200
And exactly the numbers of its row moved
```

## Properties

These properties hold across every request of the four routes, and are observable through HTTP.

- **I.1** A Draft Job always ends: the generation status then reads Idle or an error, never a step.
- **I.2** A Draft Job writes no Message, no Swipe, no Swipe state and no dock record. Its only write to the story is the memory entries of Scenario 46.28 in `story_memory-changes.md`.
- **I.3** Only `POST /rewrite/use` adds a Swipe. It adds exactly one, to the last Message, and makes it active. It changes the text of no Swipe.
- **I.4** The requests of a chat never reach a prompt other than a Draft prompt.
- **I.5** A refused request writes no chat row and starts no Job.
