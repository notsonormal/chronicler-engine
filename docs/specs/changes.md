# Feature Spec: Change revision

Endpoints:
- `GET /changes` (engine-wide; ignores `?game=` and `X-Chronicler-Game`)

The server keeps one **revision** for the whole engine. It goes up once a write is committed, so a client that reads a new revision then reads the new data. A change of the busy state of any Game also raises it. A read and a rolled-back transaction leave it as it was. A failed save leaves it as it was, unless the engine saves a failure line for the Game. That save raises it.

`GET /changes` answers one JSON object with no HTML:

| Field | Meaning |
|---|---|
| `server` | The id of this server process. It is the same in every answer of one process. |
| `revision` | One number for the whole engine. It only goes up. |
| `browser_storage` | Present and `true` only when browser storage mode is active. |
| `demo` | Present only when demo mode is active (`enabled`, `provider_label`, `terms_url`, `privacy_url`, and `locked_connection_id`). |

A new server process starts the revision again. So a client compares the `revision` together with the `server` id.

## Scenarios

#### Scenario 1: The answer holds the server id and the revision

```gherkin
Given a SQLite non-demo server
When the client GET /changes
Then the response status is 200
And the response body is a JSON object with exactly the fields `server` and `revision`
And its `server` is a non-empty string
And its `revision` is a whole number
```

#### Scenario 2: The server id is the same in every answer of one server, and differs between two servers

```gherkin
Given a server
When the client GET /changes twice, with a save between the two requests
Then the `server` of both answers is the same

Given a second server
When the client GET /changes on each server
Then the two `server` values differ
```

#### Scenario 3: A read leaves the revision

```gherkin
Given an active Game with a story, a World, a prompt preset and an LLM message
When the client reads, one after the other:
  GET /changes, GET /screen?parts=header, GET /screen?parts=failure-banner, GET /screen?parts=story-log, GET /screen?parts=visual-sidebar,
  GET /screen?parts=options-dock, GET /screen?parts=games, GET /screen?parts=worlds, GET /screen?parts=settings,
  GET /screen?parts=prompt-presets, GET /screen?parts=llm-messages, GET /screen?parts=status-display,
  GET /screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls and GET /debug/state
Then each response status is 200
And the `revision` of GET /changes stayed the same after each of them
```

#### Scenario 4: A committed save raises the revision

```gherkin
Given two Games, the first one active, and a World that no Game uses
When the client saves one of these, each on a fresh server:
| Save                                         |
| POST /games                                  |
| POST /games/:id/settings of the second Game  |
| POST /games/:id/switch to the second Game    |
| POST /games/:id/delete of the second Game    |
| POST /reset                                  |
| POST /connections/add                        |
| POST /settings/text-check                    |
| POST /prompt-presets                         |
| POST /prompt-presets/:id/mode-default        |
| POST /worlds/:key                            |
| POST /worlds/:key/delete                     |
| POST /history/:id with a new text            |
Then the response status is 200
And the `revision` after the save is greater than the `revision` before it
```

#### Scenario 5: A save that fails leaves the revision

```gherkin
Given an active Game
When the client sends one of these saves, and the write behind it fails:
| Save                              |
| POST /games/:id/settings          |
| POST /settings/text-check         |
| POST /prompt-presets              |
| POST /prompt-presets/:id/mode-default |
| POST /worlds                      |
| POST /worlds/:key/delete          |
Then the response status is 500
And the `revision` of GET /changes stayed the same
```

#### Scenario 6: A change of the busy state raises the revision

```gherkin
Given an active Game
When the client POST /autoplay with cycles=2
And the run is between the start and its first Job, so the run wrote nothing yet
Then the `revision` went up

When the client POST /status/reset-busy
And the run has ended
Then the `revision` went up again
```

#### Scenario 7: A Job raises the revision when it starts and again when it ends

```gherkin
Given an active Game, and a model that holds the narrator call
When the client POST /action with command="look"
And the Job reaches its narrator call
Then the `revision` went up

When the Job's model answer arrives
And the Job ends
Then the `revision` went up again
```

#### Scenario 8: A Job in any Game raises the revision so every tab can refresh its own Game

```gherkin
Given a Job that is held at its narrator call in the first Game
And the client created a second Game
When the Job's model answer arrives
And the Job ends
Then the `revision` went up since the creation of the second Game
And GET /changes returns the new revision
```
