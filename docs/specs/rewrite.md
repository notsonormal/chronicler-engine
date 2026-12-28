# Feature Spec: Rewrite

Endpoints:
- `POST /rewrite`, with the form fields `message`: the id of the Message that the panel is about, and `request`: the text that the player typed
- `POST /rewrite/new-draft`, with the form field `message`
- `POST /rewrite/show`, with the form fields `message` and `draft`: the id of a Draft in the Rewrite chat of the active Swipe of that Message
- `POST /rewrite/use`, with the form fields `message` and `draft`
- `POST /rewrite/remove`, with the form fields `message` and `request`: the id of a Request in the Rewrite chat of the active Swipe of that Message
- `POST /rewrite/clear`, with the form field `message`
- `GET /screen?parts=rewrite-panel&rewrite_message=<id>`
- `GET /changes`
- The routes that change the last Message or the Game while a chat exists: `POST /action`, `POST /swipe/new`, `POST /message/:id/swipe/:index`, `POST /history/:id`, `POST /history/delete`, `POST /reset`, `POST /games/:id/switch`, `POST /games/:id/delete` and `POST /status/reset-busy`

Each Swipe of each Message can have one Rewrite chat. A Rewrite chat holds the requests of the player for that Swipe and the Drafts that answer them, in order. A request has zero or more Drafts, and one of them is the shown Draft. The chat so far is each request with its shown Draft. A new Swipe starts with no Rewrite chat: a Retry, a use of a Draft and a Swipe switch show the chat of the active Swipe, and the chat of each earlier Swipe stays on the Swipe it came from. An edit of a Swipe's text keeps its chat. A delete of a Message deletes the chats of every Swipe of that Message.

`POST /rewrite` adds a request to the Rewrite chat of the active Swipe of the last Message and starts a Draft Job for that Swipe. `POST /rewrite/new-draft` starts a Draft Job for the last request of the active Swipe again. The arrow after the last Draft sends it. `POST /rewrite/show` makes another Draft of the last request of the active Swipe the shown one. `POST /rewrite/use` starts the Job that makes a Draft a Swipe: the new Swipe becomes active with an empty chat, and the old chat, marked with its Used Draft, stays on the Swipe it came from. `POST /rewrite/remove` removes the named request and every later request of the active Swipe's chat. `POST /rewrite/clear` removes every request of the active Swipe's chat through the same removal from its first request. Neither removal changes a Swipe, the text of a Swipe or the failure line, and neither starts a Job. A request or Draft of another Swipe is not in the active Swipe's chat.

The panel part renders the header, the Rewrite chat of the active Swipe of the Message that `rewrite_message` names, and the Swipe number and count of that Message. The header holds Clear chat while the chat holds a request, and each request holds a remove control; both are disabled while the Game is busy. When the story of the active Game does not hold that Message, the panel part renders the last Message of that story instead, and names that Message in `data-message`. With no active Game the panel part renders empty. The six routes refuse a Message that is no longer the last one, and the Rewrite chat stays on screen.

The six routes are Game-bound, so the Game header check of `docs/specs/screen.md` I.4 applies to each. A refusal starts with the words of its route:

| Route | Words of the route |
|---|---|
| `POST /rewrite` | the Draft was not started |
| `POST /rewrite/new-draft` | the Draft was not started |
| `POST /rewrite/show` | the Draft was not shown |
| `POST /rewrite/use` | the Draft was not used |
| `POST /rewrite/remove` | the request was not removed |
| `POST /rewrite/clear` | the chat was not cleared |

## Scenarios

### Writing a Draft

#### Scenario 1: A request writes a Draft, and the story stays as it was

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

#### Scenario 2: The Draft prompt shows the story as a Retry of the Message shows it, and ends with the closing block

```gherkin
Given a Game whose last Message is a Narration that answers the Input "open the door"
And the Game has an Author's Note "Write in the present tense."
When the client POST /rewrite for that Narration with request="Make it longer"
Then the Draft call's prompt holds the Game's System preset, <CharacterCards>, <CharactersPresent> and the Author's Note
And its history ends with the Input "open the door", and it does not hold the Narration as a history entry
And its last block is <Rewrite>
And the <Rewrite> block holds the text of the active Swipe of the Narration in <CurrentText>
And it holds the request "Make it longer" in <Chat>
And the prompt holds no <PlayerInput> block and no <Guide> block
```

#### Scenario 3: A second request writes a Draft that revises the shown Draft

```gherkin
Given a Game whose last Narration has a chat with the request "Make it longer" and its Draft "Draft one."
And a narrator backend that returns "Draft two." for the next Draft prompt
When the client POST /rewrite for that Narration with request="Less dialogue"
Then the <Chat> of the Draft prompt holds "Make it longer", "Draft one." and "Less dialogue", in that order
And the panel shows the request "Make it longer" with "Draft one."
And the panel shows the request "Less dialogue" with "Draft two."
And the Narration still has 1 Swipe
```

#### Scenario 4: Another Draft from the same point leaves the Drafts of the last request out of the prompt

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

#### Scenario 5: A show makes another Draft of the last request the shown one, and the next comment revises it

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

#### Scenario 6: Only the last request offers the Draft arrows, and every Draft offers its use

```gherkin
Given a Game whose last Narration has a chat with two requests, and each request has two Drafts
When the client GET /screen?parts=rewrite-panel&rewrite_message=<the id of the Narration>
Then the first request shows only its shown Draft, with no Draft arrows
And the second request shows its shown Draft with the Draft arrows and the Draft counter "2 / 2"
And each Draft that the panel shows carries a Use control
```

#### Scenario 7: A Draft of a Narration uses the System preset, and a Draft of an Input uses the Impersonate slot and preset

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
And the Draft call holds the loaded Character cards and the dramatic-irony closing line

Examples:
| Input |
| a typed Input |
| an Impersonate Input |
```

#### Scenario 8: A Draft of the opening Narration reads the new Author's Note and shows the opening's text once

```gherkin
Given a Game whose story holds only its opening Narration, which is the text of its World
And a Save of the Game settings that changed the Author's Note to "A cold, grey style."
When the client POST /rewrite for the opening Narration with request="Fit the new style"
Then the Draft call's prompt holds the Author's Note "A cold, grey style."
And the text of the opening Narration shows once in the prompt, inside <CurrentText>
And the prompt holds no <StoryMemory> block and no history entry
And the opening Narration still has 1 Swipe, with the text of its World
```

#### Scenario 9: A Rewrite request replaces `{{user}}` with the Persona's name while other template variables stay filtered

```gherkin
Given a Game whose Persona is "Julian" and whose last Message is a Narration
When the client POST /rewrite for that Narration with request="Have {{user}} speak like {{system}}"
And the Game is no longer busy
Then the panel shows the request "Have Julian speak like {{system}}"
And the Draft prompt's <Request> holds "Have Julian speak like [FILTERED]" with no "{{user}}"
```

### Using a Draft

#### Scenario 10: A used Draft is the active Swipe at once, and the original text stays as a Swipe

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
And the new active Swipe has an empty Rewrite chat
When the client switches the Narration to its first Swipe
Then the panel marks that Draft as used on the Swipe it came from
```

#### Scenario 11: The Quantifier reads the used Draft and can move the player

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

#### Scenario 12: A Draft used on a Narration makes new Options when Options are on

```gherkin
Given a Game whose "Generate options after each narration" is on, and the dock shows set A
And an options agent whose next response yields set B
And a last Narration with a chat that holds a Draft
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the dock renders set B
```

#### Scenario 13: A Draft used on a Narration empties the dock when Options are off

```gherkin
Given a Game whose "Generate options after each narration" is off, and the dock shows set A
And a last Narration with a chat that holds a Draft
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the dock renders no options strip
And the model received no Options call
```

#### Scenario 14: A Draft used on a typed Input skips the Quantifier and leaves the dock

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

#### Scenario 15: A Draft used on an Impersonate Input runs the Quantifier and keeps the Impersonate direction

```gherkin
Given a Game whose last Message is an Impersonate Input with the impersonate direction "Sneak past the guard."
And a chat on that Input whose shown Draft is "I slip past the guard."
And a Quantifier backend that moves the player to "room2" for that text
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the Input has 2 Swipes, and its active Swipe is an impersonation with the impersonate direction "Sneak past the guard."
And the player stands in "room2"
```

#### Scenario 16: A Draft used on an event Narration keeps its event header and moves the player as the Draft says

```gherkin
Given a Game whose last Message is an event Narration, and the Action that fired its Trigger moved the player into "room2"
And a chat on that event Narration that holds a Draft
And a Quantifier backend that names "room_1" as the destination for that Draft
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the event Narration has 2 Swipes, and the active Swipe carries the event header of the first
And the player stands in "room_1"
```

#### Scenario 17: The Swipe made from a Draft copies the /guide direction, and a Retry then re-applies it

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

#### Scenario 18: A Trigger that fires after a used Draft adds an event Narration, and a request on the used Narration is refused

```gherkin
Given a Game whose World has a Trigger for a Character in "room2", and the player stands in "room_1"
And a last Narration whose chat holds a Draft
And a Quantifier backend that moves the player to "room2" for that Draft
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the story log ends with an event Narration after the Narration of the Draft
When the client POST /rewrite for the Narration of the Draft with request="Shorter"
Then the response is 409
And the first line of the body is "The last Message changed, so the Draft was not started."
And the second line of the body is "The page showed a Message that is no longer the last one."
And the Rewrite chat of the active Swipe of that Narration holds no new request
```

#### Scenario 19: After a use, a new request on the new Swipe revises from the used Draft

```gherkin
Given a Game whose last Narration has a chat on its first Swipe with the Draft "Draft one.", and the client used it
When the client POST /rewrite for that Narration with request="Shorter"
Then the <CurrentText> of the Draft prompt is "Draft one."
And the panel shows the request "Shorter" on the new active Swipe, with no Used mark
When the client switches the Narration to its first Swipe
Then the panel still marks "Draft one." as used
```

#### Scenario 20: A Draft that is already a Swipe is refused

```gherkin
Given a Game whose last Narration has 2 Swipes, the second made from the Draft "Draft one." and active
When the client POST /rewrite/use with "Draft one."
Then the response is 400
And the body is one line, "The Draft was not used: Draft not found."
And the Narration still has 2 Swipes
When the client switches the Narration to its first Swipe and POST /rewrite/use with "Draft one."
Then the response is 400
And the body is one line, "The Draft was not used: The Draft is already a Swipe of the Message."
And the Narration still has 2 Swipes
```

#### Scenario 21: Using a Draft on the opening Narration saves it as the active Swipe and feeds Continue and Impersonate

```gherkin
Given a Game whose story holds only its opening Narration
And a Rewrite chat on the opening Narration with a Draft that replaces the scene
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the opening Narration has 2 Swipes and its active Swipe holds the Draft text
When the client sends Continue via POST /action with an empty command
Then the narrator call's prompt holds the Draft text inside <LatestMessage> and not the original opening text
When the client sends Impersonate via POST /action with command="/impersonate"
Then the Impersonate call's prompt holds the Draft text in the story history and not the original opening text
```

### Refusals

#### Scenario 22: An empty request is refused, and nothing is written

```gherkin
Given a Game whose last Narration has no chat
When the client POST /rewrite for that Narration with request set to "" and then to "   "
Then each response is 400
And each body is one line, "The Draft was not started: The request is empty."
And the Game is idle
And the panel of that Narration shows no request
```

#### Scenario 23: Another Draft with no request in the chat is refused

```gherkin
Given a Game whose last Narration has no chat
When the client POST /rewrite/new-draft for that Narration
Then the response is 400
And the body is one line, "The Draft was not started: The chat has no request yet."
And the Game is idle
```

#### Scenario 24: A show or a use of a Draft that the active Swipe's chat does not hold is refused

```gherkin
Given a Game whose last Narration has an active Swipe whose chat has one request and its Draft
When the client POST /rewrite/show and POST /rewrite/use with draft set to an id that no Draft of that chat has
Then each response is 400
And the bodies are "The Draft was not shown: Draft not found." and "The Draft was not used: Draft not found."
When the client sends the same two routes with no field draft
Then each response is 400
And each body ends with "The request names no Draft."
When the client POST /rewrite/remove for that Narration with no field request
Then the response is 400
And the body is one line, "The request was not removed: No request id was given."
```

#### Scenario 25: A show of a Draft of an earlier request is refused

```gherkin
Given a Game whose last Narration has a chat with two requests, and the first request has two Drafts
When the client POST /rewrite/show with the Draft of the first request that is not shown
Then the response is 400
And the body is one line, "The Draft was not shown: Only a Draft of the last request can be shown."
And the first request keeps its shown Draft
```

#### Scenario 26: A request whose start state is missing answers 500 and shows the failure line

```gherkin
Given a Game whose last Narration names a start state that storage does not hold
When the client POST /rewrite for that Narration with request="Shorter"
Then the response is 500
And the second line of the body is "The data for this request is missing: the start state."
And the status display shows the same failure line
And the Game is idle
And the chat of that Narration holds no request
```

### Failures and Stop

#### Scenario 27: A failed Draft call writes no Draft, keeps the request and shows the failure line

```gherkin
Given a Game whose last Narration has no chat
And a narrator backend that fails the Draft call
When the client POST /rewrite for that Narration with request="Shorter"
And the Game is no longer busy
Then the generation status is Failed
And the panel shows the request "Shorter" with no Draft under it
And the Narration still has 1 Swipe
```

#### Scenario 28: An empty Draft answer writes no Draft

```gherkin
Given a Game whose last Narration has a chat with the request "Shorter" and no Draft
And a narrator backend that returns an empty string for the Draft prompt
When the client POST /rewrite/new-draft for that Narration
And the Game is no longer busy
Then the generation status is Failed, with a failure that contains "empty"
And the panel shows the request "Shorter" with no Draft under it
```

#### Scenario 29: A Stop during a Draft Job keeps the request, and the late answer writes no Draft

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

#### Scenario 30: A Stop during the Quantifier of a used Draft keeps the new Swipe

```gherkin
Given a Game whose Job that uses a Draft is held at its Quantifier call
When the client POST /status/reset-busy
And the Quantifier answer arrives after the stop
Then the last Message's active Swipe is the Swipe made from the Draft
And the story log shows no room on that Message
When the client switches the Message to its first Swipe
Then the panel marks the Draft as used on the Swipe it came from
```

#### Scenario 31: A use that fails before its save adds no Swipe and leaves the Draft unused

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

#### Scenario 32: The chat is stored, so a new server shows it again

```gherkin
Given a Game whose last Narration has a chat with two requests and their Drafts
When the server stops and a new server starts on the same storage
And the client GET /screen?parts=rewrite-panel&rewrite_message=<the id of the Narration>
Then the panel shows the same requests, the same Drafts and the same shown Drafts
```

#### Scenario 33: A delete of the Message deletes its chat, and the Message before it gives its own chat back

```gherkin
Given a Game whose Narration N1 has a chat with the request "Shorter"
And a later Action whose Narration N2 has a chat with the request "Longer"
When the client deletes N2 and then the Input before it with POST /history/delete
Then N1 is the last Message
And the panel of N2 renders the chat of N1
And the panel shows the request "Shorter"
And a POST /rewrite for N1 with request="Darker" starts a Draft Job
```

#### Scenario 34: A Retry, a Swipe switch or an edit keeps the Message last, and the next Draft starts from its new text

```gherkin
Given a Game whose last Narration has 2 Swipes: the first "Swipe zero text." and the active second "Swipe one text." with a chat holding the request "Shorter" and its Draft "Draft one."
When the client changes that Narration in one of the ways of the Examples table
And the client POST /rewrite for that Narration with request="Darker"
Then the response is 200
And the <CurrentText> of the Draft prompt is the text of the row
And the active Swipe after the change shows the request "Darker" with its Draft
And the chat holding "Shorter" and "Draft one." is on the Swipe of the row

Examples:
| Change | Text in <CurrentText> | Active Swipe that shows Darker | Swipe that holds the Shorter chat |
| POST /swipe/new, whose Retry writes "Retry text." | Retry text. | the new third Swipe | the second Swipe |
| POST /message/:id/swipe/0 | Swipe zero text. | the first Swipe | the second Swipe |
| POST /history/:id with text="Edited text." | Edited text. | the second Swipe, which keeps its chat | the second Swipe |
```

#### Scenario 35: After an Action the panel part still shows the chat of the old Message, and its routes are refused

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

#### Scenario 36: A reset deletes the chats of the old Game

```gherkin
Given a Game whose last Narration has a chat with a request
When the client POST /reset
Then the panel of that Narration renders the opening Narration of the new Game
And the panel shows no request and names the opening Narration in its data-message
```

#### Scenario 37: A Game switch shows the chat of each Game only while that Game is active

```gherkin
Given a Game A whose last Narration has a chat with the request "Shorter"
And a second saved Game B
When the client POST /games/{B}/switch
Then the panel of A's Narration renders the last Message of B
And the panel shows no request
When the client POST /games/{A}/switch
Then the panel of A's Narration shows the request "Shorter"
```

#### Scenario 38: A delete of a saved Game leaves the chat of the active Game

```gherkin
Given a saved Game B whose last Narration has a chat
And an active Game A whose last Narration has a chat with the request "Shorter"
When the client POST /games/{B}/delete
Then the response is 200
And the panel of A's Narration shows the request "Shorter"
```

### The panel part

#### Scenario 39: The panel part renders the chat of the last Message

```gherkin
Given a Game whose last Narration has a chat with one request and its Draft
When the client GET /screen?parts=rewrite-panel&rewrite_message=<the id of the Narration>
Then the response status is 200
And the template of rewrite-panel is .rewrite-body
And it holds .rewrite-current with the text of the active Swipe of the Narration
And it holds one .rewrite-request and one .rewrite-draft
And it holds no request field #rewrite-request and no textarea
```

#### Scenario 40: A panel part with no rewrite_message answers 400 and renders nothing

```gherkin
Given an active Game
When the client GET /screen?parts=rewrite-panel with no rewrite_message, and then with rewrite_message set to "two"
Then each response is 400
And each body is an error fragment that names rewrite_message
```

#### Scenario 41: With no active Game the panel part renders empty

```gherkin
Given an engine with no active Game
When the client GET /screen?parts=rewrite-panel&rewrite_message=1
Then the response status is 200
And the template of rewrite-panel is empty
```

#### Scenario 42: While a Draft Job runs, the panel shows the request with a pending line and disables its controls

```gherkin
Given a Game whose Draft Job for the request "Shorter" is held at its Draft call
When the client GET /screen?parts=rewrite-panel,status-display&rewrite_message=<the id of the Message>
Then the panel shows the request "Shorter" with .rewrite-pending under it, which says "Writing a Draft…"
And the Draft arrows and every Use control carry the `disabled` attribute
And the status display answers "Writing a Draft…"
When the Draft answer arrives
Then the panel holds no .rewrite-pending
And no control of the panel carries the `disabled` attribute
```

#### Scenario 43: After a failed or stopped Draft Job, the panel says that no Draft was written and offers to try again

```gherkin
Given a Game whose last Narration has a chat with the request "Shorter"
And the Draft Job of that request failed, or the client stopped it
When the client GET /screen?parts=rewrite-panel&rewrite_message=<the id of the Narration>
Then the panel shows .rewrite-failed under the request, which says "No Draft was written."
And .rewrite-try-again sends POST /rewrite/new-draft for that Narration
```

### Change numbers

#### Scenario 44: A Rewrite chat write raises the revision

```gherkin
Given an active Game whose last Narration has a Rewrite chat with one request and two Drafts
When the client sends one of these, each on a fresh server, and waits until the Game is no longer busy:
| Request                             |
| POST /rewrite with a request        |
| POST /rewrite/new-draft             |
| POST /rewrite/show                  |
| POST /rewrite/use, with Options off |
| POST /rewrite/remove                |
| POST /rewrite/clear                 |
Then the response status is 200
And the `revision` of GET /changes went up
```

#### Scenario 45: Using a Draft on the opening Narration runs the Quantifier and the game rules, then the Options Step when the toggle is on

```gherkin
Given a Game whose story holds only its opening Narration, and the player stands in "room_1"
And a Rewrite chat on the opening Narration with a Draft that moves the scene
And a Trigger in its World that fires when the player stands in "room2"
And a Quantifier backend that moves the player to "room2" for the Draft text
And "Generate options after each narration" is on, with an options agent whose response yields set B
When the client POST /rewrite/use with that Draft
And the Game is no longer busy
Then the opening Narration has 2 Swipes and its active Swipe holds the Draft text
And the model received a Quantifier call that read the Draft text
And the player stands in "room2"
And the story log holds an event Narration after the opening Narration
And the dock renders set B
```

#### Scenario 46: A Draft used on a typed Input holds the Game for its write ahead, runs no generation and keeps the failure line

A used Draft on a typed Input saves its text as a Swipe. The Job holds the Game until it ends, because its write ahead may run. No Narrator, Quantifier or Options call runs. The write ahead may call the story memory writer, and it is the only call the Job may make. The Job does not clear the failure line, and a successful write ahead does not clear it.

```gherkin
Given a Game whose last Message is a typed Input "I walk north.", and a chat on that Input whose shown Draft is D
And a later request for another Draft on that chat whose Draft call failed, so the status display carries the failure line of that failure
When the client POST /rewrite/use with the shown Draft
Then the Game is busy until the Job ends
And the model received no Narrator call
And the status display still carries that failure line

Given the same, where D is short, so the next cut needs no entry
Then the model received no call at all

Given the same, where D fills the history space, so the next cut needs an entry
Then the status display answers "Writing the story memory…" while the story memory writer call is held
And the model received one story memory writer call
```

#### Scenario 47: A use accepts any unused Draft of the chat, not only a Draft of the last request

```gherkin
Given a Game whose last Narration has a chat with two requests, and the first request has two Drafts
And the shown Draft of the first request is the newer one
When the client POST /rewrite/use with the Draft of the first request that is not shown
Then the use is accepted
And the Message holds that Draft as its active Swipe
And the original text stays as the first Swipe
And the new active Swipe has an empty chat
When the client switches the Message to its first Swipe
Then the chat marks that Draft as used
```

#### Scenario 48: A Retry gives a new Swipe with an empty chat, and the next Draft prompt holds nothing of the earlier Swipe

```gherkin
Given a Game whose last Narration has a chat on its first Swipe with the request "Shorter" and its Draft "Earlier draft."
When the client POST /swipe/new for that Narration and the Retry writes "Retry narration."
Then the Narration has 2 Swipes, the second is active, and its Rewrite chat is empty
When the client POST /rewrite for that Narration with request="Darker"
Then the <Chat> of the Draft prompt holds "<Request>Darker</Request>" and no "Shorter" and no "Earlier draft."
And the <CurrentText> of the Draft prompt is "Retry narration."
And the panel shows the request "Darker" with its Draft and no "Earlier draft."
When the client switches the Narration to its first Swipe
Then the panel shows the request "Shorter" and "Earlier draft."
```

#### Scenario 49: Removing a request removes it and every later request of the active Swipe's chat

```gherkin
Given a Game whose last Narration has a chat on its active Swipe with the requests "One", "Two" and "Three", each with a Draft, and a failure line
When the client POST /rewrite/remove with request set to the id of "Two"
Then the response is 200 with an empty body
And the revision went up
And the panel shows only "One" and its Draft
And the Narration's Swipes and the failure line are unchanged
And no model call ran
When the client sends the same POST /rewrite/remove again
Then the response is 400 with one line, "The request was not removed: Request not found."
When the client POST /rewrite/remove on another Swipe of that Narration with the id of "One"
Then the response is 400 with one line, "The request was not removed: Request not found."
And the first Swipe still shows "One"
```

#### Scenario 50: Clearing the chat removes every request of the active Swipe and keeps other Swipes, failure line and Swipes

```gherkin
Given a Game whose last Narration has two Swipes, the second active with the request "Third" and its Draft, and the first with two requests
And a failure line
When the client POST /rewrite/clear for that Narration
Then the response is 200 with an empty body
And the revision went up
And the active Swipe's Rewrite chat is empty
And both Swipes keep their texts and the second stays active
And the failure line is unchanged
And no model call ran
When the client POST /rewrite/clear again for the empty chat
Then the response is 400 with one line, "The chat was not cleared: The chat has no request yet."
When the client switches the Narration to its first Swipe
Then the first Swipe shows its two requests
```

#### Scenario 51: A late Draft after a Stop and a removed request writes nothing and shows no failure line

```gherkin
Given a Game whose Draft Job for the request "Shorter" is held at its Draft call
When the client POST /status/reset-busy
And the client POST /rewrite/remove with the id of the request "Shorter"
And the held Draft answer arrives after the stop
Then the revision is the one after the removal
And the Game is idle with no failure line
And the panel shows no request and no Draft
```

#### Scenario 52: A Swipe switch during a Draft Job is refused, and the Draft lands on the Swipe active at its request

```gherkin
Given a Game whose last Narration has 2 Swipes and the second is active
And its Draft Job for the request "Shorter" is held at its Draft call
When the client POST /message/:id/swipe/0
Then the response is 409
And the first line of the body is "The Game is busy, so the swipe was not switched."
And the second line of the body is "Still thinking..."
When the Draft answer arrives
Then the Draft and its request are in the Rewrite chat of the second Swipe
And the first Swipe's Rewrite chat is empty
```

## Properties

These properties hold across every request of the six routes, and are observable through HTTP.

- **I.1** A Draft Job always ends: the generation status then reads Idle or an error, never a step.
- **I.2** A Draft Job writes no Message, no Swipe, no Swipe state and no dock record. Its only write to the story is the memory entries of Scenario 29 of `docs/specs/story_memory.md`.
- **I.3** Of the six routes, only `POST /rewrite/use` adds a Swipe. It adds exactly one, to the last Message, and makes it active. It changes the text of no Swipe. `POST /rewrite/remove` and `POST /rewrite/clear` change no Swipe.
- **I.4** The requests of a Rewrite chat never reach a prompt other than a Draft prompt.
- **I.5** A refused request adds nothing to the Rewrite chat and starts no Job. A request or Draft that belongs to another Swipe is treated as not found.
