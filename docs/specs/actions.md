# Feature Spec: Actions

Endpoints:
- `POST /action`
- `POST /action/check`
- `GET /screen?parts=llm-messages` (the LLM call records)

## Scenarios

### Normal flow

#### Scenario 1: Successful action produces exactly one narration and returns to Idle

```gherkin
Given a Game whose story log holds only its opening Narration
And an LLM backend that returns "You see a small wooden room." for any narration prompt
When the client POST /action with command="look"
Then the response is 200 with an empty body
And the Game is no longer busy (status not generating)
And the story log gained exactly 2 messages:
  - one player-input message whose text is "look"
  - one Narration message whose text is "You see a small wooden room."
And the generation status is Idle
```

#### Scenario 2: User input is persisted in history before the narration message

```gherkin
Given a Game whose story log holds only its opening Narration
And an LLM backend that returns "It is a small wooden room." for the narration prompt
When the client POST /action with command="examine the room"
And the Game is no longer busy
Then the story log gained 2 messages
And the player-input message appears in the story log before the Narration message
And the player-input message's text is "examine the room"
And the Narration message's text is "It is a small wooden room."
And the generation status is Idle
```

#### Scenario 3: Action whose quantifier detects a Character fires the trigger

```gherkin
Given a game state whose World holds a Trigger for Character "character_1" on the first meeting
And the current room's Characters include "character_1"
And a quantifier backend that responds with {"characters_present": ["character_1"]} for the quantifier prompt
And a narrator backend that returns valid narration for both main and trigger prompts
When the client POST /action with command="enter the shop"
And the Game is no longer busy
Then the story log holds at least one Narration message carrying an event header (the trigger fired)
And the story log holds at least 2 Narration messages in total (main + trigger continuation)
And the generation status is Idle
```

#### Scenario 4: Empty input produces a continuation narration without adding a player-input message

```gherkin
Given a Game whose story log holds only its opening Narration
And a narrator backend that returns "The scene continues." for the continuation prompt
When the client POST /action with command="" (empty)
And the Game is no longer busy
Then the story log gained exactly one Narration message (a continuation, with no player-input message)
And that Narration message's text is "The scene continues."
And the generation status is Idle
```

#### Scenario 5: Action trigger continuation re-runs the quantifier and detects newly-present Characters

```gherkin
Given a game state with a Character "gabriella" present in the current room
And a quantifier backend that returns [] for the first quantifier call then ["gabriella"] for the second
And a narrator backend that returns valid narration for both main and trigger prompts
When the client POST /action with command="enter shop"
And the Game is no longer busy
Then the Characters present include "gabriella"
And the player has met "gabriella" once
And the player is currently meeting "gabriella"
```

#### Scenario 6: A World without triggers produces narration with no event header

```gherkin
Given a game state with a Character "bartender" in the current room
And the World has no triggers
And a quantifier backend that returns {"characters_present": ["bartender"]} for the quantifier prompt
And a narrator backend that returns "The bartender nods." for the main narration prompt
When the client POST /action with command="talk to bartender"
And the Game is no longer busy
Then the story log holds at least one Narration message
And no Narration message carries an event header (no trigger fired)
And the generation status is Idle
```

#### Scenario 7: Repeat action against a one-shot trigger does not refire

```gherkin
Given a game state whose World holds a Trigger for Character "shopkeeper" on the first meeting
And the current room's Characters include "shopkeeper"
And a quantifier backend that returns {"characters_present": ["shopkeeper"]} for every quantifier call
And a narrator backend that returns valid narration for both main and trigger prompts
When the client POST /action with command="talk to shopkeeper"
And the Game is no longer busy
And the client POST /action with command="talk to shopkeeper"
And the Game is no longer busy
Then at most one Narration message carries an event header (the trigger fires at most once)
And the generation status is Idle
```

#### Scenario 8: A Region-scoped Trigger fires in any authored or added Room of its Region and not outside it

```gherkin
Given a Game whose World has two Regions and a Trigger scoped to the second Region
And the Persona starts in the first Region
When the client POST /action with a Quantifier move to a Room in the second Region
Then the Trigger fires and adds its event Narration
When the client POST /action with a Quantifier move to a new unknown place that names no Region, while in the second Region
Then the new added Room inherits the second Region and a second Trigger scoped to that Region fires
When the client POST /action with a Quantifier move back to the first Region
Then a Trigger scoped to the second Region does not fire
```

#### Scenario 9: A load-only Trigger fires without an event Narration and only the first matching event Trigger writes one

```gherkin
Given a Game whose World holds a one-shot load-only Trigger and two one-shot event Triggers that all match on the next Action
When the client POST /action with command="look"
And the Game is no longer busy
Then the story log holds only one event Narration, for the first event Trigger
And the fired Triggers hold the load-only Trigger and the first event Trigger, and not the second event Trigger
When the client POST /action with command="look again"
And the Game is no longer busy
Then the second event Trigger writes its event Narration
```

#### Scenario 10: Keyed Lorebook entries anchor at real SQLite Message ids, load into Impersonate, and roll back across Swipes

```gherkin
Given a Game whose World holds a keyed Character and two keyed Lore entries, and whose story had a deleted Message before an Action
When the client sends POST /action naming the keyed Character while the Narration names the first Lore entry
And the Game is no longer busy
Then GET /debug/state anchors the keyed Character at the saved Input Message id above the gap, and the Lore entry at the Narration Message id
When the client retries that Narration without naming the first Lore entry and switches Swipes back and forth
Then the active Swipe's Narration determines whether that Lore entry stays loaded in GET /debug/state
When the client sends POST /action with command="/impersonate"
And the Game is no longer busy
Then the Impersonate call reads both loaded entries, the loaded Character secrets header, and the dramatic-irony closing line
```

#### Scenario 11: Trigger loads enter the event Narration prompt and hold across Retrigger

```gherkin
Given a Game whose World holds a Trigger that loads a keyed Lore entry and writes an event Narration
When the client sends POST /action that fires that Trigger
And the Game is no longer busy
Then the event Narration prompt holds the Trigger-loaded Lore entry inside <LoadedLore>
When the client sends POST /retrigger for that Action's Narration
Then the Retrigger event Narration prompt still holds the Trigger-loaded Lore entry
```

#### Scenario 12: A Narration that moves the player shows the room it arrives in

```gherkin
Given a game state whose player stands in "room_1"
And a map whose rooms are "room_1" and "room2"
And a quantifier backend that moves the player to "room2" for the first Action and reports no movement for the second
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="walk north"
And the Game is no longer busy
Then the story log shows the room "Room room2" on the Action's Narration message
And the story log shows no room on the player-input message
When the client POST /action with command="look"
And the Game is no longer busy
Then the story log shows no room on the second Action's Narration message
And the story log shows no room on that Action's player-input message
```

#### Scenario 13: A Narration that names the room the player is in shows no room

```gherkin
Given a game state whose player stands in "room_1"
And a map whose rooms are "room_1" and "room2"
And a quantifier backend that names the destination "room_1" for the Action
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="look around"
And the Game is no longer busy
Then the player still stands in "room_1"
And the story log shows no room on the Action's Narration message
```

#### Scenario 14: A move between two map rooms with the same name shows no room

```gherkin
Given a game state whose player stands in "room_1"
And a map whose rooms "room_1" and "room2" have the same name
And a quantifier backend that moves the player to "room2" for the Action
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="walk north"
And the Game is no longer busy
Then the player stands in "room2"
And the story log shows no room on the Action's Narration message
```

#### Scenario 15: A destination that no Room has adds a Room with its own description

```gherkin
Given a game state whose player stands in "room_1"
And a quantifier backend that names the destination "Salt Lane Chandlery" with the description "A cramped shop that smells of tar and rope." for the Action
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="go to the chandlery"
And the Game is no longer busy
Then the player stands in a new added Room named "Salt Lane Chandlery"
And that Room has the description "A cramped shop that smells of tar and rope."
And the story log shows "Salt Lane Chandlery" on the Action's Narration message
```

#### Scenario 16: A destination that spells the name of an added Room moves the player into it

```gherkin
Given a game state whose player stands in "room_1"
And the Game has an added Room named "Misty Glade"
And a quantifier backend that names the destination "the misty glade!" for the Action
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="walk back"
And the Game is no longer busy
Then the player stands in the added Room "Misty Glade"
And the Game still has one added Room
And the story log shows "Misty Glade" on the Action's Narration message
```

#### Scenario 17: The Narrator's next request shows the added Room the player stands in

```gherkin
Given a game state whose player stands in "room_1"
And a quantifier backend that names the destination "Salt Lane Chandlery" with the description "A cramped shop that smells of tar and rope." for the first Action
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="go to the chandlery"
And the Game is no longer busy
And the client POST /action with command="look around"
And the Game is no longer busy
Then the Narrator's request for the second Action shows the current Room "Salt Lane Chandlery"
And it shows the description "A cramped shop that smells of tar and rope."
```

#### Scenario 18: A free-text Action replaces `{{user}}` with the Persona's name on entry and leaves other template variables unexpanded

```gherkin
Given a Game whose Persona is "Julian" with a non-empty background
And a narrator call held at the model
When the client POST /action with command="{{user}} checks {{persona_background}}."
Then GET /screen?parts=story-log renders a pending .log-entry.input row with "Julian checks {{persona_background}}."
When the narrator call answers and the Game is no longer busy
Then the saved typed Input's text is "Julian checks {{persona_background}}."
And the narrator prompt's history holds "Julian checks {{persona_background}}."
And neither the saved typed Input nor the prompt expands {{persona_background}}
```

#### Scenario 44: An event Narration that moves the player records the move on itself

```gherkin
Given a Game whose World holds a Trigger that fires on the first Action
And a map whose rooms are "room_1" and "room2", and the player stands in "room_1"
And a Quantifier backend that reports no movement after the Action's Narration and the destination "room2" after the event Narration
When the client POST /action with command="wait"
And the Game is no longer busy
Then the player stands in "room2"
And the story log shows no room on the Action's Narration
And the story log shows the room "Room room2" on the event Narration
When the client POST /action with command="look" and the Quantifier reports no movement
And the Game is no longer busy
Then the story log shows no room on that Narration
```

#### Scenario 45: An added Room takes the Region that the Quantifier names

```gherkin
Given a Game whose map has the Regions "mall" and "valley", and the player stands in a Room of "mall"
And a Quantifier backend that names the destination "Guard Shack" with the Region "valley" for the first Action
And then names the destination "Fish Market" with no Region for the second Action
And then names the destination "Harbour Quay" with a null Region for the third Action
When the client POST /action three times and the Game is no longer busy after each
Then the added Room "Guard Shack" is in the Region "valley"
And the added Room "Fish Market" is in the Region "valley", the Region of the Room the player left
And the added Room "Harbour Quay" has no Region
Given a Quantifier answer that names a Region that the map lacks, also when only the letter case differs
Then the added Room is in the Region of the Room the player left
Given a Quantifier answer whose Region is neither a text nor null
Then the Characters and the movement of that answer still apply, and the added Room is in the Region of the Room the player left
Given a Quantifier answer that names a Region beside a destination that matches an existing Room
Then the player moves there and no Room changes its Region
```

#### Scenario 47: An added Room joins the Room that the Quantifier names, or stands on its own

```gherkin
Given a Game whose map has the Regions "mall" and "valley", and the player stands in a Room of "mall"
And a Quantifier backend that names the destination "Pier" with a null Region and no joined Room for the first Action
And then names the destination "Boat Shed" joined to the Room "Pier", in the direction "past the nets", for the second Action
And then names the destination "Cinema" joined to the map Room "fountain", in the direction "up", for the third Action
When the client POST /action three times and the Game is no longer busy after each
Then the added Room "Pier" stands on its own
And the added Room "Boat Shed" joins "Pier" in the direction "past the nets"
And the added Room "Cinema" joins "fountain" in the direction "up"
Given a Quantifier answer that joins the new place to a Room that does not exist
Then the Room is added and stands on its own, and the log warns once
Given a Quantifier answer whose joined Room or direction is not a text
Then the Room is added without it, and the Characters and the movement of that answer still apply
```

#### Scenario 48: A player who is still travelling is "On the Road", outside every Region

```gherkin
Given a Game whose map has the Regions "mall" and "valley", a Trigger scoped to "mall", and a player who stands in a Room of "mall"
And a Quantifier backend that names the destination "On the Road" for the first Action, with the Region, the joined Room and the description of another place
When the client POST /action
And the Game is no longer busy
Then the player stands in the added Room "On the Road", which has no Region and joins no Room
And its description is "The way between two places."
And the Trigger scoped to "mall" does not fire
When the Quantifier names a Room of "valley" for the second Action and "on the road" for the third Action
Then the player stands in the same added Room "On the Road", and the Game has one added Room
Given a Quantifier answer that names "On the Road" and leaves the Region out
Then the Room "On the Road" still has no Region
Given a map that has a Room named "On the Road"
Then that destination is the map Room, and the Game adds no Room
```

### Error recovery

#### Scenario 19: Action in a non-existent room reports an error

```gherkin
Given a game state where the player stands in a room that does not exist
And the story log holds only its opening Narration
When the client POST /action with command="look"
And the Game is no longer busy
Then the generation status is an error whose text indicates the room is invalid
And the story log gained no Narration message
```

#### Scenario 20: LLM transport failure reports an error

```gherkin
Given a Game whose story log holds only its opening Narration
And an LLM backend configured to fail (returns an error for the narration request)
When the client POST /action with command="look"
And the Game is no longer busy
Then the generation status is an error whose text is non-empty
```

#### Scenario 21: Trigger narration failure preserves the main narration and reports an error

```gherkin
Given a game state whose World holds a Trigger for Character "character_1" on the first meeting
And a quantifier backend that returns {"characters_present": ["character_1"]}
And a narrator backend that succeeds for the main prompt but fails for the trigger prompt
When the client POST /action with command="examine the character"
And the Game is no longer busy
Then the generation status is an error whose text is "The event narration failed."
And the status error's disclosure holds the failure line of the narrator call
And the story log gained no entry for the failure and still ends in the main Narration
And the story-log fragment still offers the `.retrigger-btn` control on that Narration
```

#### Scenario 22: A failed, cut, or unparseable quantifier answer still completes the action with the prior Character set

```gherkin
Given a game state with a Character "character_1" in the current room
And a narrator backend that returns a non-empty narration for any prompt
And a quantifier backend that fails every call, hits the output token limit before finishing, or answers on both attempts with text that is not a room report, such as plain text that names a Character or JSON without a list of Characters
When the client POST /action with command="look"
And the Game is no longer busy
Then the generation status is Idle
And the Characters present still include "character_1"
And the failure banner names the Quantifier
```

#### Scenario 23: An Action whose needed data is missing answers 500 with the missing-data line

```gherkin
Given a Game whose Persona record cannot be read
When the client POST /action with command="look"
Then the response is 500 Internal Server Error
And the response carries the line "The data for this request is missing: the persona."
And the story log gains no Message
When the client GET /screen?parts=status-display
Then the status response carries the same line
And the raw error text is reachable only inside that response's disclosure
```

#### Scenario 24: An Action with no Quantifier Agent completes with the prior Character set

```gherkin
Given a game state with a Character "character_1" in the current room
And a narrator backend that returns a non-empty narration for any prompt
And no Quantifier Agent is configured
When the client POST /action with command="look"
And the Game is no longer busy
Then the generation status is Idle
And the Characters present still include "character_1"
```

### Concurrency

#### Scenario 25: A delayed LLM response does not leave the Game busy

```gherkin
Given a fresh game state
And an LLM backend that takes 200 ms to respond
When the client POST /action with command="look around"
Then the response is not 500 INTERNAL_SERVER_ERROR
And within 2 s, the generation status is no longer Generating
```

#### Scenario 26: Two clients POST the same Action at the same moment and one Action is accepted

```gherkin
Given a Game that is idle
When two clients POST /action with command="look" at the same moment
Then one Action is accepted and the other is refused with 409 and the "Still thinking..." line
And the story log holds exactly one player-input message for "look"
And the story log holds the opening Narration and exactly one Narration of that Action
```

### Sequencing

#### Scenario 27: Three actions in sequence produce three player-input and three Narration messages

```gherkin
Given a Game whose story log holds only its opening Narration
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="examine room"
And the Game is no longer busy
And the client POST /action with command="look around"
And the Game is no longer busy
And the client POST /action with command="check inventory"
And the Game is no longer busy
Then the story log gained exactly 3 player-input messages
And the story log holds at least 3 Narration messages (one per action)
And each player-input message's text matches its submitted command, in order
```

#### Scenario 28: Execute → retry → execute produces two inputs and at least two narrations

```gherkin
Given a Game whose story log holds only its opening Narration
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="examine room"
And the Game is no longer busy
And the client POST /swipe/new (retry)
And the Game is no longer busy
And the client POST /action with command="look around"
And the Game is no longer busy
Then the story log gained exactly 2 player-input messages
And the story log holds at least 2 Narration messages
```

#### Scenario 29: Async action sequence then retry completes with two inputs persisted

```gherkin
Given a Game whose story log holds only its opening Narration
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="hello"
And the Game is no longer busy
And the client POST /action with command="examine room"
And the Game is no longer busy
And the client POST /swipe/new (retry)
And the Game is no longer busy
Then the story log gained exactly 2 player-input messages
```

#### Scenario 30: A Save of the Game settings is refused before Send frees, and accepted once Send is released

```gherkin
Given a Game whose analysis fires a Trigger, so the Job narrates an event after its Narration
And the Job's narrator call is held
When the client requests GET /fragment/games/{game_id}/settings and GET /screen?parts=games
Then Save renders disabled with "A generation or an Autoplay run holds this Game. Stop it to save."
And the Game row carries `data-settings-held` with no `.run-badge` and no `data-run-held`
When the client sets the Game's system preset to a second preset
Then the response status is 409 carrying "Still thinking..."
When the Job's narrator, analysis, and event narrator calls answer and the Job enters its post-Quantifier tail while the end-of-Job Options call is held
Then GET /fragment/games/{game_id}/settings renders Save enabled and GET /screen?parts=games omits `data-settings-held`
And setting the Game's system preset to the second preset answers "200 OK"
And the LLM call record of the event Narration shows the system prompt of the preset that was active when the Job started
```

### Slash commands

#### Scenario 31: `/impersonate` dispatches as impersonate and produces a player-input message

```gherkin
Given a Game whose story log holds only its opening Narration
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="/impersonate hello"
And the Game is no longer busy
Then the story log gained exactly one player-input message
And no player-input message's text is "/impersonate hello"
And the generation status is Idle
```

#### Scenario 32: A bare `/impersonate` writes an Impersonate Input

```gherkin
Given a Game whose story log holds only its opening Narration
And a narrator backend that returns a non-empty text for any prompt
When the client POST /action with command="/impersonate"
And the Game is no longer busy
Then the story log gained exactly one player-input message
And that message is an impersonation with no impersonate direction
And the generation status is Idle
```

#### Scenario 33: `/guide` dispatches as guided generation and does not persist a player-input message

```gherkin
Given a Game whose story log holds only its opening Narration
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="/guide look around"
And the Game is no longer busy
Then the story log gained at least one Narration message
And the story log gained no player-input message
And the generation status is Idle
```

#### Scenario 34: A blank `/guide` answers 400 and starts no generation

```gherkin
Given a Game whose story log holds only its opening Narration
When the client POST /action or POST /action/check with command="/guide" or command="/guide   "
Then every response is 400 Bad Request carrying "Enter a direction after /guide"
And the Game starts no Job, makes no model call, and the story log gains no Message
```

#### Scenario 35: `/guide` and `/impersonate` replace `{{user}}` with the Persona's name, and `/impersonate` filters other template variables

```gherkin
Given a Game whose Persona is "Julian"
When the client POST /action with command="/guide {{user}} notices the door."
And the Game is no longer busy
Then the saved Narration stores the guide direction "Julian notices the door."
And the narrator prompt holds a <Guide> block with "Julian notices the door." and no "{{user}}"
When the client POST /action with command="/impersonate {{user}} asks {{system}} to open."
And the Game is no longer busy
Then the saved Impersonate Input stores the impersonate direction "Julian asks {{system}} to open."
And the narrator prompt holds a <PlayerInput> block with "Julian asks [FILTERED] to open." and no "{{user}}"
```

#### Scenario 36: Recognized engine commands bypass the player-input text check

```gherkin
Given a Game whose story log holds only its opening Narration
And text check mode is Spell
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action/check with command="/guide look at the casle" (a deliberate misspelling the spell check would flag)
Then the response is 200 with an empty body, and it contains no text-check preview
And the guide action is dispatched directly
And the Game is no longer busy
And a narration message has created scene history
When the client POST /action/check with command="/options" and again with command="/options look at the casle" (engine commands the dispatch layer handles)
Then each response is 200 with an empty body and no text-check preview
And each options action is dispatched directly
And the Game is no longer busy
When the client POST /action/check with command="look at the casle" (same words, plain input)
Then the response contains a text-check preview
```

Engine commands are the slash commands that the dispatch layer itself handles:
`/guide`, `/impersonate` and `/options`. An unknown slash command stays free
text and is checked like ordinary player input.

#### Scenario 37: The text-check preview lists each issue with its kind

```gherkin
Given a Game
And text check mode is Spell
When the client POST /action/check with command="look at the casle"
Then the response contains a text-check preview
And the preview lists the spelling issue as an issue tag of the kind "spell", with its message
```

#### Scenario 38: The text check ignores the names of the active Game's World, Persona, Characters and Rooms

```gherkin
Given a Game whose World is "Vexmoor Reach" and whose Persona is "Thrandil"
And the World has a Character "Qorvath Ilsen" and a Room "Brindlemark Hall" on its map
And the Persona stands in an added Room named "Glimmerfell Hollow"
And a narrator backend that returns a non-empty narration for any prompt
When the text check mode is Spell, and again when it is SpellGrammar
And the client POST /action/check with a command that holds each of those names
Then the response is 200 with an empty body, and it contains no text-check preview
When the client POST /action/check with command="Ask Qorvath about the casle."
Then the response contains a text-check preview that lists one issue, for "casle"
```

The text check ignores each word of the World, Persona, Character, and Room names, including added Rooms.

### Text check

#### Scenario 39: The text check replaces `{{user}}` with the Persona's name before checking

```gherkin
Given a Game whose Persona is "Thrandil"
And text check mode is Spell
When the client POST /action/check with command="{{user}} looks at the casle."
Then the response holds a text-check preview whose Original and Suggested text start with "Thrandil " and carry no "{{user}}"
And the preview lists one issue, for "casle"
When the client POST /action/check with command="{{user}} looks around."
Then the response is 200 with an empty body and dispatches the Action
And once the Game is no longer busy, the saved typed Input's text is "Thrandil looks around."
```

#### Scenario 40: A checked Action is sent as typed, so a Persona name cannot turn it into an engine command

```gherkin
Given a Game whose Persona is "/guide"
And text check mode is Spell
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action/check with command="{{user}} waves."
Then the response is 200 with an empty body and dispatches the Action
And once the Game is no longer busy, the saved typed Input's text is "/guide waves."
```

The text check reads the copy with the Persona's name. The engine sends the text as the player typed it, so the dispatch layer reads it as free text.

#### Scenario 41: With text check mode Disabled, `POST /action/check` sends the Action at once and shows no check result

```gherkin
Given a Game
And text check mode is Disabled
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action/check with command="look at the casle"
Then the response is 200 with an empty body, and it contains no text-check preview
And once the Game is no longer busy, the saved typed Input's text is "look at the casle"
```

#### Scenario 42: When the settings read fails, `POST /action/check` sends the Action without a check

```gherkin
Given a Game
And text check mode is Spell
And POST /action/check with command="look at the casle" answers a text-check preview
When the settings read fails
And the client POST /action/check with command="look at the casle"
Then the response is 200 with an empty body, and it contains no text-check preview
And once the Game is no longer busy, the status display shows a failed Job whose detail names the settings read failure
```

The check only advises, so a failed read does not hold the Action back. The Job reads the settings too, so here it fails on the same read. Its failure in the status display shows that the engine sent the Action.

#### Scenario 46: When the text check fails, `POST /action/check` refuses the Action and says how to go on

```gherkin
Given a Game
And text check mode is Spell
And the text checker fails
When the client POST /action/check with command="look at the casle"
Then the response is 500 whose body says "The Action was not sent.", the checker's error, and "turn off Text Check in Settings"
And the Game is not busy and no typed Input was saved
```

A failed settings read goes away by itself, so it does not hold the Action back. A broken helper stays broken, so the engine refuses the Action until the player turns Text Check off or repairs the helper.

### Confirm

#### Scenario 43: Confirming a preview dispatches the command and answers nothing

```gherkin
Given a game state with a command held in the text-check preview
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with that command
Then the response is 200 with an empty body
And the response carries no HX-Retarget, HX-Reswap or HX-Refresh header
And the Game is no longer busy
```

The confirm path is the preview's send: it dispatches the checked command.
The running generation shows in the status display, which loads when the
busy state changes. A confirm that the engine refuses answers the refusal
and writes no part of the screen.

## Properties

These properties hold across every `POST /action` and are observable
through HTTP. Drift indicates a regression even if all scenarios pass.

- **I.1** A Job always ends: the generation status then reads Idle or an
  error, never a step.
- **I.2** A player-input message always appears in the story log
  before its associated Narration message (the input is persisted first).
- **I.3** No scenario produces more than one main Narration message
  per `POST /action` call. Trigger continuations are separate
  Narration messages. Streaming, retry, and retrigger produce no
  duplicates.
- **I.4** Failed narration never adds a Narration message to history
  (no empty/broken narrations persisted).
