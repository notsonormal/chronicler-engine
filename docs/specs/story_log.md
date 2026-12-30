# Feature Spec: Story Log

Endpoints:
- `POST /history/delete`, with the form field `message`: the id of the Message that the page rendered the control on
- `POST /history/:id`
- `GET /screen?parts=story-log` and `GET /screen?parts=story-log&story_from=<messageID>`

## Scenarios

#### Scenario 1: Delete-last between actions — deleted narration stays absent

```gherkin
Given a Game whose story log holds only its opening Narration
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="examine room"
And the Game is no longer busy (narration A is in the story log)
And the client POST /history/delete (deletes the last message — narration A)
And the client POST /action with command="look around"
And the Game is no longer busy (narration B is in the story log)
Then the story log holds 2 Input entries
And no Narration entry's text equals narration A's text
And the story log holds narration B
```

#### Scenario 2: Delete mid-sequence removes the targeted narration

```gherkin
Given a Game whose story log holds only its opening Narration
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="examine room"
And the Game is no longer busy (narration A is in the story log)
And the client POST /action with command="look around"
And the Game is no longer busy (narration B is in the story log)
And the client POST /history/delete (deletes narration B — the last message)
And the client POST /action with command="check door"
And the Game is no longer busy (narration C is in the story log)
Then the story log holds exactly 3 Input entries
And no Narration entry's text equals narration B's text
```

#### Scenario 3: Deleting the Narration leaves a typed Input that refuses a Retry

```gherkin
Given a Game whose story log holds only its opening Narration
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="examine room"
And the Game is no longer busy (the Input and its Narration are in the story log)
And the client POST /history/delete (deletes the last message — the narration)
And the client POST /swipe/new (retry of the typed Input that is now the last message)
Then the response is 400, since a typed Input has no Retry
And within 1 s, the Game is no longer busy
```

#### Scenario 4: Delete-last removes the rendered log entry

```gherkin
Given a Game whose story log holds only its opening Narration
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="examine room"
And the Game is no longer busy
And the client GET /screen?parts=story-log (at least 2 .log-entry rendered)
And the client POST /history/delete
Then the response is 200 with an empty body
And the client GET /screen?parts=story-log renders exactly one fewer .log-entry
```

#### Scenario 5: Story-log fragment declares no log container

```gherkin
Given a game state with at least one message entry
When the client GET /screen?parts=story-log
Then the response body contains .log-entry markup
And the response body contains no id="story-log" declaration
And the response body contains no class="story-log" declaration
```

#### Scenario 6: Every icon-only control in the story log has an accessible name

```gherkin
Given a game with at least 2 Messages and a stored trigger
And the last Message is a Narration with one Swipe
When the client GET /screen?parts=story-log
Then the response shows the Edit, Delete, Retrigger and Swipe controls
And every button that shows no text has an accessible name
And a button that has a tooltip is named by the same words
And every icon in the response is hidden from assistive technology
```

#### Scenario 7: The story log shows the text while the analysis holds the Job

```gherkin
Given a Game whose Job is held at the analysis call of a Narration
When the client GET /screen?parts=story-log
Then the rendered log holds the Narration's text
And the client GET /screen?parts=status-display answers the status "thinking" with the label "Quantifying…"
```

#### Scenario 8: An edit of a Message that does not exist answers 400

```gherkin
Given a Game whose story log holds its opening Narration
When the client POST /history/999999 with a new text
Then the response is 400 Bad Request carrying "Message not found"
And the story log holds every Message it held before
```

#### Scenario 9: A delete on the opening alone answers 400

```gherkin
Given a Game whose story log holds only its opening Narration
When the client POST /history/delete
Then the response is 400 Bad Request carrying "The story keeps its last message"
And the story log still holds the opening Narration
```

#### Scenario 10: The story log of a long story ends at the last Message

```gherkin
Given a Game whose story holds 53 Messages
When the client GET /screen?parts=story-log
Then the response renders exactly 50 .log-entry
And the last .log-entry is the last stored Message
And the first .log-entry is the fourth stored Message
And the response renders .load-earlier-btn above the first .log-entry with data-earlier-from equal to the opening Message's id
And the Delete and Retry controls sit on the last .log-entry
```

#### Scenario 11: Delete-last in a long story removes the entry the player sees

```gherkin
Given a Game whose story holds 53 Messages
And the client GET /screen?parts=story-log
When the client POST /history/delete
Then the response status is "200 OK"
And the client GET /screen?parts=story-log renders exactly 50 .log-entry
And the last .log-entry is the stored Message before the deleted one
And no .log-entry holds the deleted Message
And the first .log-entry is the third stored Message
When the client passes story_from equal to the fourth stored Message's id before and after POST /history/delete
Then the response renders 49 .log-entry starting at the fourth stored Message and ending at the fifty-second stored Message
```

#### Scenario 12: In a long story the oldest entry of the story log shows its room

```gherkin
Given a Game whose story holds 53 Messages
And every Message holds the state of the same room "Test Room"
When the client GET /screen?parts=story-log
Then the response renders exactly 50 .log-entry
And the first .log-entry shows the room "Test Room"
And no other .log-entry shows a room
When the client GET /screen?parts=story-log&story_from=<opening> with the opening Message's id
Then the response renders all 53 .log-entry
And only the first .log-entry shows the room "Test Room", with no duplicate room header at the fourth Message
```

#### Scenario 13: The story log offers Retrigger on an Impersonate Input

```gherkin
Given a Game whose last Message is an Impersonate Input
And the state of that Input's Swipe holds an event record
When the client GET /screen?parts=story-log
Then the last .log-entry carries the `.retrigger-btn` control
And no other .log-entry carries it
```

#### Scenario 14: An edit answers nothing and the story log shows the new text

```gherkin
Given a Game whose last Message is a Narration
When the client POST /history/:id with the id of that Message and a new text
Then the response is 200 with an empty body
And the client GET /screen?parts=story-log shows the new text on that Message
```

#### Scenario 15: The story log sends its requests through htmx and renders the controls of an edit

```gherkin
Given a Game whose story ends on an Impersonate Input that offers Retrigger
When the client GET /screen?parts=story-log
Then each .log-entry renders .edit-actions with a .save-btn, a .cancel-btn and one error slot
And each .save-btn sends the edit of its Message with the text of #edit-textarea
And the last .log-entry renders .delete-btn, .retrigger-btn and the Retry control as htmx requests
And .delete-btn asks the player to confirm before it sends
And .delete-btn, .retrigger-btn and the Retry control name the last Message in the field message
When the last Message has two Swipes
Then the Previous swipe control and the Next swipe control are htmx requests that name the switch
And no button of the log calls a script that sends a request
```

#### Scenario 16: Editing a Message replaces `{{user}}` with the Persona's name

```gherkin
Given a Game whose Persona is "Julian" and whose last Message is a Narration
When the client POST /history/:id with text="{{user}} steps past {{persona_background}}."
Then the response is 200 with an empty body
And the saved Swipe text of that Message is "Julian steps past {{persona_background}}."
And GET /screen?parts=story-log renders "Julian steps past {{persona_background}}." on that Message
```

### The World description and the images

The World description shows above the opening Narration. It is no Message. An image shows only in the text that the World's author wrote: the World description and the opening Narration that the World made. An image line is a line that holds only a Markdown image.

#### Scenario 17: A new Game shows the World description above the opening Narration, and the prompt does not change

```gherkin
Given a World whose description is Markdown that holds "{{user}}" and a list
And a new Game of that World
When the client GET /screen?parts=story-log
Then the response holds an open .world-description block before the first .log-entry
And the block shows the description as Markdown, with the Persona name in place of "{{user}}"
And the story holds only the opening Narration
When the client POST /action with command="look"
Then the narrator's prompt holds the description once, in <WorldLore>
And the history of the narrator's prompt holds the opening Narration and the Input only
```

#### Scenario 18: A World with an empty description shows no description block

```gherkin
Given a World whose description is empty
And a new Game of that World
When the client GET /screen?parts=story-log
Then the response holds the opening Narration
And the response holds no .world-description block
```

#### Scenario 19: The World description leaves the story log with the opening Narration

```gherkin
Given a Game whose story holds 53 Messages and a non-empty World description
When the client GET /screen?parts=story-log
Then the response renders exactly 50 .log-entry
And the response holds no .world-description block
When the client GET /screen?parts=story-log&story_from=<opening> with the opening Message's id
Then the response renders all 53 .log-entry with no .load-earlier-btn
And the response holds the .world-description block
```

#### Scenario 20: The opening Narration and the World description show every image, local or remote

```gherkin
Given a World whose Scenario text holds an image line with a local path and an image line with a remote address
And whose description holds an image line with a local path and an image line with a remote address
And a new Game of that World
When the client GET /screen?parts=story-log
Then the opening .log-entry shows the local image and the remote image, each with its alt text
And the .world-description block shows its local image and its remote image
```

#### Scenario 21: A Narration, an Input and a Retry of the opening show no image

```gherkin
Given a Game whose story holds only its opening Narration
And a model whose Narration of the Retry holds an image line with a local path and an image line with a remote address
When the client POST /swipe/new on the opening Narration
Then the story log shows no image
When the client adds a Scenario to the World of the Game
Then the story log still shows no image
Given a model whose Narration holds an image line with a local path and an image line with a remote address
When the client POST /action with a command that holds an image line with a local path and an image line with a remote address
Then the story log shows no image in the Input and none in the Narration
And the story log shows no empty paragraph where an image line stood
```

#### Scenario 22: No image line of the opening Narration or the World description reaches a prompt

```gherkin
Given a World whose description and Scenario text hold image lines
And a new Game of that World
When the client POST /action with command="look"
Then the narrator's prompt holds the text of the description in <WorldLore> and no image line
And its history holds the text of the opening Narration and no image line
And the Quantifier's prompt holds no image line
When the client POST /action with command="/options"
Then the Options prompt holds the text of the opening Narration and no image line
And the record of each LLM message holds no image line
```

#### Scenario 23: A Narration shows a link only to a web address

A link in story text shows only when its address starts with `http://` or `https://`. Another link shows only its words.

```gherkin
Given a model whose Narration holds a link with the address "javascript:alert(document.domain)" and a link with the address "https://example.com/notice"
When the client POST /action with command="look"
Then the shown text of the Narration holds the words of the first link, with no link and no "javascript:"
And the shown text holds the second link with its address
And the `data-raw-text` of the Message, which fills the edit form, holds the raw Markdown of both links
```

#### Scenario 24: The Rewrite control shows on the last Message only

```gherkin
Given a story log with an Input and the Narration that answers it
When the client GET /screen?parts=story-log
Then the last .log-entry carries .rewrite-btn
And no other .log-entry carries .rewrite-btn
When the last Message is an Input
Then that Input's .log-entry carries .rewrite-btn
```

#### Scenario 26: A Narration paragraph that starts with spaces shows as plain story text, not as a code block

```gherkin
Given a model whose Narration has a paragraph after a blank line that starts with four spaces
When the client POST /action with command="look"
Then the story log shows that paragraph as plain story text
And the Narration entry holds no code block
```

#### Scenario 27: A delete of the last Message clears the failure line, the Options failure and the offered set

```gherkin
Given a Game whose status display carries a failure line, and whose dock shows set A
When the client POST /history/delete
Then the response is 200 with an empty body
And the status display answers Ready with no failure line
And the dock renders no options strip

Given a Game whose dock shows an Options failure
When the client POST /history/delete
Then the dock shows no Options failure and renders no options strip
```

#### Scenario 28: An event Narration that changes the room shows both the room and the event

```gherkin
Given a Game whose World holds a Trigger that fires on the first Action
And a Quantifier backend that reports the destination "room2" after the event Narration
When the client POST /action with command="wait"
And the Game is no longer busy
And the client GET /screen?parts=story-log
Then the event Narration entry renders a .location-header with the room "Room room2"
And that entry renders an .event-header
```

#### Scenario 29: Loading earlier Messages via story_from steps back 50 Messages at a time using stored Message IDs

```gherkin
Given a Game whose story holds 120 Messages with non-contiguous Message IDs
When the client GET /screen?parts=story-log
Then the response renders the newest 50 .log-entry
And .load-earlier-btn carries data-earlier-from equal to the stored id 50 Messages before the first shown entry
When the client GET /screen?parts=story-log&story_from=<earlier> using that id
Then the response renders the newest 100 .log-entry
And .load-earlier-btn carries data-earlier-from equal to the opening Message's id
When the client GET /screen?parts=story-log&story_from=<opening> using the opening Message's id
Then the response renders all 120 .log-entry with no .load-earlier-btn
```

#### Scenario 30: Invalid story_from answers 400 and deleted or past-end story_from clamps cleanly

```gherkin
Given a Game whose story holds 53 Messages
When the client GET /screen?parts=story-log&story_from=<value> for each of "0", "-1", "abc" and ""
Then each response status is 400 naming story_from
When the client deletes the last Message after requesting story_from equal to that Message's id, or requests story_from newer than the last Message
Then GET /screen?parts=story-log&story_from=<id> falls back to the newest 50 .log-entry
When story_from names an id inside a gap between existing Message IDs
Then GET /screen?parts=story-log&story_from=<id> starts at the first existing Message with id >= story_from
```

#### Scenario 31: story_token tracks story_from and matches when story_from names the default window's first Message

```gherkin
Given a Game whose story holds 120 Messages
When the client GET /screen?parts=story-log
Then the story-log template carries a non-empty data-token
When the client GET /screen?parts=story-log&story_from=<first>&story_token=<token> where <first> is the first shown entry's id
Then the story-log template is <template data-part="story-log" data-unchanged></template>
When the client GET /screen?parts=story-log&story_from=<earlier>&story_token=<token> where <earlier> differs from the current slice
Then the response renders the wider slice with a new data-token
When the client GET /screen?parts=story-log&story_from=<earlier>&story_token=<new_token>
Then the story-log template is <template data-part="story-log" data-unchanged></template>
```
