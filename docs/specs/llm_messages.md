# Feature Spec: LLM Messages

Endpoints:
- `POST /action`
- `GET /screen?parts=llm-messages`
- `GET /screen?parts=llm-messages&llm_game=<id|all>`
- `GET /fragment/llm-messages/:id`
- `POST /games/:id/delete` (it removes the attempts of the Game)
- `POST /reset` (it keeps the attempts of the Game)

`GET /screen?parts=llm-messages` answers the Game filter dropdown and a header for each of the 50 newest attempts of the selected Game. When `llm_game` is absent or names no existing Game, the filter selects the tab's named Game (or the initial Game when none is named), or `All Games` when no Game is selected or the named Game is gone. `llm_game=all` selects every retained attempt across all Games, including rows whose Game was deleted.
A header holds the Role, the call kind when known, the backend and model, and the time. A header of a failed
attempt also holds the error mark with a short line of its failure text. A Narration or event Narration header shows a non-error unprompted badge when its text names unprompted keyed entries. The badge holds the count, and a list under the header names the keyed entries absent from the prompt. A header
holds no prompt, no response and no Raw JSON.

The Open control of a header loads the record of the attempt into the edit
dialog (`#edit-dialog-body`) through `GET /fragment/llm-messages/:id`. The record is
read-only. Its root (`data-dialog-form`) carries the dialog title (which includes the call kind when known) and any recorded unprompted badge and entry list.

When **Stop storing prompts** is on in Settings, new LLM message records keep the
timestamp, Role, call kind, Connection, provider, model, duration, and unprompted
entry keys, and omit the raw request, raw response, and parsed text. On a failed call
while Stop storing prompts is on, the stored `error_text` may hold only a safe summary
naming the failure kind (and HTTP status code, timeout seconds, or expected format
name when known) and must omit raw provider response bodies, transport error details,
and parsed-answer excerpts that could echo prompt or reply text. While Stop storing
prompts is on (and only then), `GET /screen?parts=llm-messages` displays a notice
stating that prompts and replies are not stored while call metadata and the story
itself are still stored.

## Scenarios

### Recording every attempt

#### Scenario 1: A failed narration attempt is recorded with its failure text and shown in the LLM Messages panel

```gherkin
Given an active Game whose narrator backend fails every narration request
When the client POST /action with command="look"
And the Game is no longer busy
Then GET /screen?parts=llm-messages shows one entry for the narrator that names the backend/model the attempt was made against
And that entry carries the backend's failure text
And the record of that entry carries the failure text and the Raw Request JSON, and no response
```

#### Scenario 2: A later successful attempt does not overwrite an earlier failed attempt

```gherkin
Given an active Game whose narrator backend fails the first narration request and succeeds the second
When the client POST /action with command="look"
And the Game is no longer busy
And the client POST /action with command="listen"
And the Game is no longer busy
Then GET /screen?parts=llm-messages shows two entries for the narrator
And the first entry carries the backend's failure text
And the record of the second entry carries the second narration
```

#### Scenario 3: The LLM Messages list sends a header for each attempt

```gherkin
Given an active Game with a recorded LLM attempt that holds every field
And a recorded LLM attempt that failed
When the client GET /screen?parts=llm-messages
Then the response status is "200 OK"
And the body does not hold an element with the class "llm-messages-panel"
And each attempt's card has the id "llm-msg-{id}"
And each card's Open control loads `/fragment/llm-messages/{id}` into `#edit-dialog-body`
And each header names the Role by its glossary name ("Narrator", "Quantifier", "Options", "Trigger" or "Story memory") and the backend/model
And the header and the Open control's label of an attempt that the engine stored under the name "memory" say "Story memory"
And the failed attempt's header carries the error mark
And the body holds no sent messages, no response, no Raw JSON and no `details` element
```

#### Scenario 4: The record route answers the full record as a read-only dialog

```gherkin
Given an active Game with a recorded LLM attempt that holds every field
And a recorded LLM attempt that failed
When the client GET /fragment/llm-messages/{id} of the first attempt
Then the response status is "200 OK"
And the body is a dialog fragment: its root carries `data-dialog-form`, and it holds the title with the id "edit-dialog-title" (naming the Role by its glossary name, the call kind when known, and the time; "Story memory" for an attempt stored under the name "memory")
And the body carries the sent messages, the response, the Raw Request JSON and the Raw Response JSON
And the body names the backend/model
And the body holds no form control
And the body holds a Close control with `data-close-dialog`
When the client GET /fragment/llm-messages/{id} of the failed attempt
Then the body carries the failure text and no response
```

#### Scenario 5: The record route shows the messages of the request payload, each with its role

```gherkin
Given an active Game with a recorded LLM attempt whose request payload holds a system message, a user message, an assistant message and a user message
When the client GET /fragment/llm-messages/{id}
Then the body shows the four messages in order, each under its role label
And the body carries the Raw Request JSON
```

### The Game of an attempt

#### Scenario 6: A delete of a Game removes its attempts and keeps the attempts of the other Games

```gherkin
Given an active Game and a second saved Game
And a recorded LLM attempt of each Game
When the client POST /games/{id}/delete for the second Game
Then GET /screen?parts=llm-messages&llm_game=all shows the attempt of the active Game
And it does not show the attempt of the deleted Game
```

#### Scenario 7: A reset keeps the attempts of the old Game and gives them to the new Game

```gherkin
Given an active Game whose narrator backend answers every request
When the client POST /action with command="look"
And the Game is no longer busy
And the client POST /reset
Then GET /screen?parts=llm-messages shows the same attempts
```

#### Scenario 8: The LLM Messages list shows only the 50 newest attempts

```gherkin
Given an active Game with 60 recorded LLM attempts
When the client GET /screen?parts=llm-messages
Then the body holds a header for each of the 50 newest attempts
And it holds no header for the 10 oldest attempts
```

#### Scenario 9: Every model call records its call kind and shows it on its row

```gherkin
Given an active Game whose World holds a Trigger that fires for a Character after a Narration, Options enabled, and a short history window that triggers a story memory write
When the client runs an Action, an Impersonate Input, an event Narration, a Rewrite, a Quantifier call, an Options call and a story memory call
Then each recorded attempt carries its call kind: Narration, Impersonate, Event, Quantifier, Options, Story memory or Rewrite
And GET /screen?parts=llm-messages shows the call kind on each attempt's row
```

#### Scenario 10: The LLM Messages list defaults to the tab's or initial Game and filters by Game or "All Games"

```gherkin
Given an initial Game, a second saved Game, and an attempt whose Game was deleted
And a recorded attempt of the initial Game and of the second Game
When the client GET /screen?parts=llm-messages
Then the Game filter selects the initial Game
And the list shows only the attempt of the initial Game
When the client GET /screen?parts=llm-messages&llm_game={second}
Then the Game filter selects the second Game
And the list shows only the attempt of the second Game
When the client GET /screen?parts=llm-messages&llm_game=all
Then the Game filter selects "All Games"
And the list shows the attempts of both saved Games and the attempt whose Game was deleted
When the client GET /screen?parts=llm-messages&llm_game=999999
Then the Game filter selects the initial Game
And the list shows only the attempt of the initial Game

Given an engine with no Games and an attempt whose Game was deleted
When the client GET /screen?parts=llm-messages
Then the Game filter selects "All Games"
And the list shows the attempt whose Game was deleted
```

#### Scenario 11: An invalid llm_game query answers 400 and renders nothing

```gherkin
Given an engine with an active Game
When the client GET /screen?parts=llm-messages&llm_game=<value> for each of "0", "-1", "two" and ""
Then each response status is "400 BAD_REQUEST"
And each body is an error fragment that names llm_game
And no body holds a template
```

### Unprompted keyed entries

#### Scenario 12: A Narration or event Narration that names unprompted keyed entries records them and shows a non-error badge with the entry list

```gherkin
Given an active Game whose World holds an always-on Character, a keyed Character loaded by the Action, an unloaded keyed Character, a Trigger that loads a keyed Lore entry, and an unloaded keyed Lore entry
When the client sends POST /action whose Narration names the always-on Character, the loaded keyed Character, and the unloaded keyed Character, and fires the Trigger whose event Narration names the Trigger-loaded Lore entry and the unloaded keyed Lore entry
And the Game is no longer busy
Then the Narration LLM message records only the unloaded keyed Character and the event Narration LLM message records only the unloaded keyed Lore entry
And GET /screen?parts=llm-messages shows the non-error unprompted badge with its count and entry list on both rows, with no error mark
And GET /fragment/llm-messages/{id} for each row shows the non-error unprompted badge and entry list with no failure block
And GET /screen?parts=failure-banner and GET /screen?parts=settings keep Narrator and Trigger Role health healthy
```

#### Scenario 13: Non-narration calls record no unprompted entries

```gherkin
Given an active Game whose World holds an unloaded keyed Character and an unloaded keyed Lore entry, and a short history window that triggers a story memory write
When the client runs an Impersonate Input, a Rewrite, a Quantifier call, an Options call and a story memory call whose answers name the unloaded keyed entries
Then none of the Impersonate, Rewrite, Quantifier, Options or Story memory LLM messages record unprompted entries
And GET /screen?parts=llm-messages and GET /fragment/llm-messages/{id} show no unprompted badge or entry list on those rows
```

### Stop storing prompts

#### Scenario 14: When Stop storing prompts is on, every kind of model call omits request, response, and parsed text while keeping metadata

```gherkin
Given an active Game with Stop storing prompts on, a World holding a Trigger that fires after a Narration, Options enabled, and a short history window that triggers a story memory write
When the client runs an Action, an Impersonate Input, an event Narration, a Rewrite, a Quantifier call, an Objective check call, an Options call, and a story memory call
Then every recorded LLM message keeps its timestamp, Role, call kind, Connection, provider, and model
And every recorded LLM message has no raw request, no raw response, and no parsed text
And no text from any prompt or reply appears in any stored LLM message
And GET /fragment/llm-messages/{id} for those rows shows no sent messages, no response, no Raw Request JSON, and no Raw Response JSON
```

#### Scenario 15: When Stop storing prompts is on, a failed call stores only a safe error summary and keeps the failure banner working

```gherkin
Given an active Game with Stop storing prompts on
And a narrator or agent call that fails with an HTTP error whose provider body echoes a sentinel string from the prompt, a parse error whose raw answer echoes a sentinel string, or a network error whose detail echoes a sentinel string
When the call runs and settles
Then the recorded LLM message has no raw request, no raw response, and no parsed text
And its error text holds only the safe summary naming the failure kind (with HTTP status code or expected format name when known) and does not contain the echoed sentinel string
And GET /screen?parts=failure-banner and GET /screen?parts=settings report the failed Role as degraded with that safe summary
When a later call for that Role succeeds
Then the failure banner clears
```

#### Scenario 16: The LLM Messages panel shows the non-storage notice when and only when Stop storing prompts is on

```gherkin
Given an active Game with Stop storing prompts off
When the client GET /screen?parts=llm-messages
Then the body holds no non-storage notice
When Stop storing prompts is turned on
And the client GET /screen?parts=llm-messages
Then the body holds a notice stating that prompts and replies are not stored and that call metadata and the story itself are still stored
And the notice does not claim that nothing is stored
When Stop storing prompts is turned off again
And the client GET /screen?parts=llm-messages
Then the body holds no non-storage notice
```

#### Scenario 17: When the Instance file sets store_prompts to false, calls omit prompts and replies, redact errors, and show the non-storage notice

```gherkin
Given an active Game started from an Instance file with store_prompts set to false while the stored Stop storing prompts setting is off
When the client GET /screen?parts=llm-messages
Then the body holds the non-storage notice
When a narration succeeds and another narration fails with an HTTP error whose provider body echoes a sentinel string from the prompt
Then every new recorded LLM message keeps its metadata and has no raw request, no raw response, and no parsed text
And the failed LLM message holds only the safe error summary without the echoed sentinel string
```
