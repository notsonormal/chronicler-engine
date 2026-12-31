# Feature Spec: Settings

Endpoints: 
 - `GET /screen?parts=settings`
 - `GET /fragment/connections/new`
 - `GET /fragment/connections/{id}/edit`
 - `GET /fragment/settings/prompt-storage/enable`
 - `GET /fragment/settings/prompt-storage/purge`
 - `POST /settings/text-check`
 - `POST /settings/prompt-storage`
 - `POST /settings/prompt-storage/purge`
 - `POST /connections/add`
 - `POST /connections/test`
 - `POST /connections/{id}/test`
 - `POST /connections/{id}/edit`
 - `POST /connections/{id}/delete`
 - `POST /connections/set-narrator`
 - `POST /connections/set-quantifier`
 - `POST /connections/set-objective-check`
 - `GET /debug/backend`

## Scenarios

### Settings panel

#### Scenario 1: Settings panel renders the Connections, Text Check, and Prompt Storage sub-tabs

```gherkin
Given a fresh app state with the default connections
When the client GET /screen?parts=settings
Then the response is 200
And the body holds a Connections sub-tab, a Text Check sub-tab, and a Prompt Storage sub-tab, and no root element of its own
And the body holds no editor slot and no slot for the result of a connection Test
And the Connections sub-tab is the selected one, and the sub-tab attributes are listed in data-keep
And the connection rows and the role rows carry stable ids
And the Connections panel holds a role row for Narrator and a role row for Quantifier, each with a connection select
And the Connections panel holds one connection row per connection with its name, provider and model, role tags, Edit, Test and Delete
And the Connections panel offers an Add Connection control
And the Text Check panel holds the check_mode select
And the Prompt Storage panel holds the Stop storing prompts switch
And the body contains no "Set as Narrator" or "Set as Quantifier" control
And the body contains no always-open Add Connection form
```

#### Scenario 2: A role row, a connection row and the text-check card hold no error slot

```gherkin
Given a fresh app state with the default connections
When the client GET /screen?parts=settings
Then the Narrator and Quantifier role rows and each connection row hold no error slot
And the text-check card holds no error slot
```

#### Scenario 3: The controls of the panel swap nothing into the panel

```gherkin
Given a fresh app state with the default connections
When the client GET /screen?parts=settings
Then each role select saves on change and swaps nothing
And the Add Connection, Edit and Test controls target the edit dialog
And no control targets the panel
```

#### Scenario 4: The role rows report each role's health

```gherkin
Given a fresh app state with no recorded LLM calls
When the client GET /screen?parts=settings
Then each role row reports "No calls yet"
When a role's newest recorded call failed
And the client GET /screen?parts=settings
Then that role row reports it as Degraded with the failed call timestamp, backend and model, its raw failure text behind a Details disclosure, no story effect, and no Clear button
And the Connections sub-tab shows a degraded marker whose tooltip names the engine-wide scope
When a later call for that role succeeds
And the client GET /screen?parts=settings
Then that role row reports Healthy and the degraded marker is gone
```

#### Scenario 5: The panel warns about a Connection that a slot names and that has no API key

```gherkin
Given an app state whose Narration slot names an OpenCode Go Connection "Keyless Go" with no API key, at another address than the default of its provider
And whose Quantifier slot names a Mock Connection
When the client GET /screen?parts=settings
Then the Connections panel holds one warning that names "Keyless Go" and says where to set its API key
And the row of "Keyless Go" carries a "No API key" badge
And the row of the Mock Connection carries no "No API key" badge
When the client saves an API key on "Keyless Go"
And the client GET /screen?parts=settings
Then the panel holds no API key warning and no "No API key" badge
```

#### Scenario 6: The Connections list places the Narration and Quantifier Connections first

```gherkin
Given an app state with four Connections in stored order Alpha, Beta, Gamma, Delta
And whose Narration slot names Delta and whose Quantifier slot names Beta
When the client GET /screen?parts=settings
Then the Connection rows appear in order Delta, Beta, Alpha, Gamma
When the client sets the Quantifier slot to Delta
And the client GET /screen?parts=settings
Then the Connection rows appear in order Delta, Alpha, Beta, Gamma
```

#### Scenario 7: The Settings panel disables a Connection's Delete control that cannot succeed and names why in its title

```gherkin
Given an app state whose Narrator role uses a first Connection and whose Quantifier role uses a second Connection, and a third Connection that no role uses
When the client GET /screen?parts=settings
Then the Delete control of the first Connection is disabled and its title names Narrator
And the Delete control of the second Connection is disabled and its title names Quantifier
And the Delete control of the third Connection is enabled and has no title
When the client sets the Quantifier role to the first Connection
And the client GET /screen?parts=settings
Then the Delete control of the first Connection is disabled and its title names Narrator and Quantifier
And the Delete control of the second Connection is enabled and has no title
Given an app state with one Connection that the Narrator and Quantifier roles use
When the client GET /screen?parts=settings
Then the Delete control of the only Connection is disabled and its title is "Cannot delete the last connection"
```

### POST /settings/text-check — auto-save

#### Scenario 8: The text-check auto-save stores the mode

```gherkin
Given a fresh app state
When the client POST /settings/text-check with check_mode="spell"
Then the response is a 200 with an empty body
And a following GET /screen?parts=settings renders "spell" selected
```

### Role rows

#### Scenario 9: Setting the Narrator from its role row takes effect on the next request

```gherkin
Given an app state whose Narrator role uses the mock connection with model mock-model-a
And a second mock connection with model mock-model-b
When the client sets the Narrator role to the second connection
Then the response is a 200 with an empty body
And a following GET /screen?parts=settings renders the second connection selected in the Narrator role row
And a following GET /debug/backend reports mock-model-b (settings resolve per request, so the switch needs no restart)
```

#### Scenario 10: Setting the Quantifier from its role row takes effect at once

```gherkin
Given an app state whose Quantifier role uses the mock connection with model mock-model-a
And a second mock connection with model mock-model-b
When the client sets the Quantifier role to the second connection
Then the response is a 200 with an empty body
And a following GET /screen?parts=settings renders the second connection selected in the Quantifier role row
And the Quantifier role now uses the second connection
```

#### Scenario 49: Setting Objective check from its role row stores or clears the Connection

```gherkin
Given an app state whose Quantifier role uses a first Connection and whose Objective check slot is empty, and a second Connection
When the client GET /screen?parts=settings
Then the Objective check role row renders "Same as Quantifier" selected
When the client POST /connections/set-objective-check with connection_id of the second Connection
Then the response is a 200 with an empty body
And a following GET /screen?parts=settings renders the second Connection selected in the Objective check role row
And the Objective check slot stores the second Connection
When the client POST /connections/set-objective-check with an empty connection_id
Then the response is a 200 with an empty body
And a following GET /screen?parts=settings renders "Same as Quantifier" selected in the Objective check role row
And the Objective check slot is empty
```

### POST /connections/{id}/delete — delete

#### Scenario 11: Deleting a connection a role uses answers 400

```gherkin
Given an app state whose Narrator role uses a connection and whose Quantifier role uses another
And a third connection that no role uses
When the client deletes the Narrator's connection
Then the response is a 400
And the body names Narrator and points at the role rows above
And the connection list still holds the Narrator's connection
When the client deletes the Quantifier's connection
Then the response is a 400 and the body names Quantifier
When the client deletes the connection no role uses
Then the response is a 200 with an empty body
And the connection list no longer holds it
```

#### Scenario 12: A refused delete keeps the optional Connection slots, and an accepted delete empties the slot that names the Connection

```gherkin
Given an app state whose Narrator and Quantifier roles use a first connection
And the Options slot names the first connection
And the Impersonate slot names a second connection
When the client deletes the first connection
Then the response is a 400
And the Options slot still names the first connection
When the client deletes the second connection
Then the response is a 200 with an empty body
And the Impersonate slot is empty, so Impersonate uses the Narration Connection
```

#### Scenario 13: The Options slot decides the model of the Options call

```gherkin
Given an app state whose Narrator and Quantifier slots name a first mock Connection with model mock-model-a
And a second mock Connection with model slot-model
And the Options slot names the second Connection
When the client POST /games creates a game
And the client POST /action with command="look"
And the Game is no longer busy
And the client POST /action with command="/options"
And the Game is no longer busy
Then the LLM message of the Options call names the model slot-model
```

#### Scenario 14: The Impersonate slot decides the model of the Impersonate call

```gherkin
Given an app state whose Narrator and Quantifier slots name a first mock Connection with model mock-model-a
And a second mock Connection with model slot-model
And the Impersonate slot names the second Connection
When the client POST /games creates a game
And the client POST /action with command="/impersonate hello"
And the Game is no longer busy
Then the LLM message of the Narrator call names the model slot-model
```

### POST /connections/add — create

#### Scenario 15: Adding a Connection whose name already exists answers 400

```gherkin
Given a fresh app state with a Connection named "Duplicate Probe"
When the client adds a second Connection named "Duplicate Probe" and then a Connection with a name differing only in case and surrounding space ("  duplicate probe  ")
Then each response is a 400
And each body names the duplicate and says a Connection with that name already exists
And the Connection list still holds exactly one Connection named "Duplicate Probe"
```

#### Scenario 16: A failed connection add answers non-2xx and carries the failure

```gherkin
Given a fresh app state with the default connections
When the client POST /connections/add with conn_provider="bogus_provider", a name and a model
Then the response is a 400
And the body carries the unknown-backend failure text naming "bogus_provider"
And a following GET /screen?parts=settings still lists the connection rows
```

### GET /fragment/connections/new and GET /fragment/connections/{id}/edit — the connection forms

#### Scenario 17: The connection forms answer dialog fragments

```gherkin
Given a fresh app state with the default connections
When the client GET /fragment/connections/new
Then the response is 200
And the body is a dialog fragment titled "Add Connection", with a form that posts to /connections/add
When the client GET /fragment/connections/{id}/edit for a saved connection
Then the response is 200
And the body is a dialog fragment titled with the connection's name, with a form that posts to /connections/{id}/edit
And each form has a Cancel control, a Test control for the typed values, and its own error slot
And the root of each form carries data-dialog-form, and its heading has the id edit-dialog-title
```

#### Scenario 18: The connection forms list the providers and mark the stored one

```gherkin
Given a saved Connection whose provider is Ollama
When the client GET /fragment/connections/new
Then the provider select lists OpenRouter, OpenCode Go, NanoGPT, NeuralWatt, Ollama and Custom endpoint, in that order
And only the OpenRouter option is selected
When the client GET /fragment/connections/{id}/edit for the saved Connection
Then the provider select lists the same options
And only the Ollama option is selected
```

### POST /connections/{id}/edit — update

#### Scenario 19: Editing a Connection keeps its own name

```gherkin
Given a fresh app state with a Connection named "Alpha"
When the client edits that Connection with the same name "Alpha" and a changed model
Then the response is a 200 with an empty body
And a following GET /screen?parts=settings contains a Connection row named "Alpha" and the changed model
```

#### Scenario 20: Editing a Connection saves its typed Max output tokens

```gherkin
Given a saved Connection whose Max output tokens is 8000
When the client edits that Connection with a changed model and the Max output tokens field set to 20000
Then the response is a 200 with an empty body
And the stored Connection has the changed model
And the stored Connection holds a Max output tokens of 20000
And a following GET /fragment/connections/{id}/edit renders 20000 in the Max output tokens field
```

#### Scenario 21: A failed connection edit answers non-2xx and carries the failure

```gherkin
Given a fresh app state with a Connection named "Alpha"
When the client edits that Connection with conn_provider="bogus_provider"
Then the response is a 400
And the body carries the unknown-backend failure text
And a following GET /screen?parts=settings still renders the Connection named "Alpha"
```

#### Scenario 22: A failed connection edit names the name typed in the form

```gherkin
Given a fresh app state with a Connection named "Alpha" and a Connection named "Beta"
When the client edits "Beta" with the name "Alpha", which another Connection holds
Then the response is a 400
And the first line of the body is `The Connection "Alpha" was not saved`, with the name typed in the form
And the body does not name "Beta"
```

#### Scenario 23: Deleting the last Connection answers 400

```gherkin
Given an app state with one Connection
When the client POST /connections/{id}/delete for that Connection
Then the response is a 400
And the body says that the last Connection cannot be deleted
```

#### Scenario 24: The context window field sets the window the next narration uses

```gherkin
Given a Game with a long story log, whose Narrator role uses a mock Connection with an empty context window field
And the player submits an Action, and its narration settles
When the client edits that Connection with the context window field set to a larger value
And the player submits a second Action, and its narration settles
Then the recorded prompt of the second narration holds more of the story log than the first
```

#### Scenario 25: An empty context window field uses the provider default

```gherkin
Given a Game with a long story log, whose Narrator role uses a mock Connection whose context window field holds a large value
And the player submits an Action, and its narration settles
When the client edits that Connection with an empty context window field
And the player submits a second Action, and its narration settles
Then the recorded prompt of the second narration holds less of the story log than the first
```

#### Scenario 26: An edit that changes the provider keeps an explicit context window

```gherkin
Given a Connection whose provider has a small default context window and whose context window field holds a larger explicit value
When the client edits that Connection to a provider with a larger default window and leaves the field as it is
Then the response is 200
And the stored Connection still holds the explicit value
And a following GET /fragment/connections/{id}/edit renders the explicit value in the context window field
```

#### Scenario 27: A context window that is not a positive whole number answers 400

```gherkin
Given a fresh app state with a Connection named "Alpha"
When the client edits that Connection with a context window of text, of zero or of a negative number
Then the response is 400
And the body says the context window must be a positive whole number, or empty for the provider default
And the stored Connection still holds no explicit context window
And a following GET /screen?parts=settings still renders the Connection named "Alpha"
When the client adds a Connection with a context window of text
Then the response is 400
And the connection list still holds the connections it held before
```

#### Scenario 28: The history field sets the history the next narration holds

```gherkin
Given a Game with a long story log, whose Narrator role uses a mock Connection with a wide context window and an empty history field
And the player submits an Action, and its narration settles
When the client edits that Connection with the history field set to a small value
Then the response is 200
And the stored Connection holds that history size
And a following GET /fragment/connections/{id}/edit renders it in the history field
When the player submits a second Action, and its narration settles
Then the recorded prompt of the first narration holds the whole story log, and the second holds far less of it
```

#### Scenario 29: An empty history field stores no history size

```gherkin
Given a fresh app state with a Connection whose history field holds a value
When the client edits that Connection with an empty history field
Then the response is 200
And the stored Connection holds no history size
And a following GET /fragment/connections/{id}/edit renders an empty history field
```

#### Scenario 30: A history size that is not a positive whole number answers 400

```gherkin
Given a fresh app state with a Connection named "Alpha"
When the client edits that Connection with a history size of text, of zero or of a negative number
Then the response is 400
And the body says the history size must be a positive whole number, or empty for the default
When the client adds a Connection with a history size of text
Then the response is 400
And the connection list still holds the connections it held before
And the stored Connection "Alpha" still holds no history size
```

#### Scenario 31: The reasoning effort field stores the chosen effort

```gherkin
Given a fresh app state with a Connection that has no reasoning effort
When the client edits that Connection with the reasoning effort field set to "high"
Then the response is 200
And the stored Connection holds the reasoning effort "high"
And a following GET /fragment/connections/{id}/edit renders "high" as the selected reasoning effort option
```

#### Scenario 32: An empty reasoning effort field stores no effort

```gherkin
Given a fresh app state with a Connection whose reasoning effort is "high"
When the client edits that Connection with an empty reasoning effort field
Then the response is 200
And the stored Connection holds no reasoning effort
And a following GET /fragment/connections/{id}/edit renders "Provider default" as the selected reasoning effort option
```

#### Scenario 33: An unknown reasoning effort answers 400

```gherkin
Given a fresh app state with a Connection whose reasoning effort is "high"
When the client edits that Connection with the reasoning effort field set to "turbo"
Then the response is 400
And the body says the reasoning effort must be one of the listed values, or empty for the provider default
And the stored Connection still holds the reasoning effort "high"
When the client adds a Connection with the reasoning effort field set to "turbo"
Then the response is 400
And the body says the reasoning effort must be one of the listed values, or empty for the provider default
And the connection list still holds the connections it held before
```

#### Scenario 34: Adding a connection stores the chosen reasoning effort

```gherkin
Given a fresh app state
When the client adds a Connection with the reasoning effort field set to "low"
Then the response is 200
And the stored new Connection holds the reasoning effort "low"
```

#### Scenario 35: The provider order field stores the typed order

```gherkin
Given a fresh app state with a Connection that has no provider order
When the client edits that Connection with the provider order field set to "deepinfra, , novita" and "Use only these providers" checked
Then the response is 200
And the stored Connection holds the provider order ["deepinfra", "novita"] and uses only those providers
And a following GET /fragment/connections/{id}/edit renders "deepinfra, novita" in the provider order field and "Use only these providers" checked
```

#### Scenario 36: An empty provider order field stores no order

```gherkin
Given a fresh app state with a Connection whose provider order is ["deepinfra"] and that uses only those providers
When the client edits that Connection with an empty provider order field and "Use only these providers" not sent
Then the response is 200
And the stored Connection holds no provider order and allows other providers
```

### POST /connections/{id}/test — connection test

#### Scenario 37: A passing connection test reports the reply time and records nothing

```gherkin
Given a saved mock connection
When the client tests that connection
Then the response is 200
And the body is a dialog fragment that reports a successful reply naming the connection's model and the reply time
And the LLM Messages list is still empty
And no role's health has a backend or a failure
When a Role's last call has failed and the client tests that connection again
Then the role health and the failure banner are as they were before the test
```

#### Scenario 38: A failed connection test renders the error disclosure

```gherkin
Given a saved connection whose provider fails the test call
When the client tests that connection
Then the response is 200
And the body is a dialog fragment with a short failure message and a Details disclosure holding the raw failure text
And the LLM Messages list is still empty
And the role health and the failure banner are as they were before the test
```

### POST /connections/test — test the form's values

#### Scenario 39: The Add/Edit form tests the typed values before Save

```gherkin
Given a saved mock connection
When the client tests the Add/Edit form with a different mock model typed in
Then the response is 200
And the body reports a successful reply naming the typed model
And the saved connections are unchanged
```

#### Scenario 40: The form test hands the typed reasoning effort to the provider

```gherkin
Given a saved mock connection
When the client tests the Add/Edit form with the reasoning effort field set to "low"
Then the response is 200
And the provider that runs the test is built from a connection that holds the reasoning effort "low"
And the saved connections are unchanged
```

#### Scenario 41: The form test hands the typed provider order to the provider

```gherkin
Given a saved mock connection
When the client tests the Add/Edit form with the provider order field set to "deepinfra" and "Use only these providers" checked
Then the response is 200
And the provider that runs the test is built from a connection that holds the provider order ["deepinfra"] and uses only those providers
And the saved connections are unchanged
```

#### Scenario 62: A custom endpoint needs its address

```gherkin
Given a fresh app state
When the client adds a Connection whose provider is Custom endpoint, with a Base URL that is empty or does not start with http:// or https://
Then the response is 400 with the line "A custom endpoint needs a Base URL that starts with http:// or https://"
And no Connection is stored
When the client adds it with the Base URL "https://api.neuralwatt.com/v1/"
Then the response is 200
And its calls go to https://api.neuralwatt.com/v1/chat/completions
```

#### Scenario 63: Structured answers sends the Quantifier its JSON schema

```gherkin
Given an active Game whose Quantifier Connection has "Structured answers" off
When the client POST /action with command="look"
Then the Quantifier call carries no JSON schema
When the client edits that Connection with "Structured answers" checked
Then a following GET /fragment/connections/{id}/edit renders "Structured answers" checked
When the client POST /action with command="look again"
Then the Quantifier call carries a JSON schema that allows only the ids of the World's Characters
```

#### Scenario 61: The test of a Connection with Structured answers fails when the provider ignores the schema

```gherkin
Given a saved mock connection
When the client tests the Add/Edit form with "Structured answers" checked and the provider answers with a plain word
Then the body holds the error disclosure, which says that the answer did not follow the JSON schema
When the client tests the form again and the provider answers in the schema
Then the body reports a successful reply
```

#### Scenario 42: A Connection at another address than the default of its provider gets no key of the environment

```gherkin
Given the environment holds an OpenRouter API key
When the client tests the Add/Edit form with the provider OpenRouter, an empty API key and the address "https://attacker.example/v1"
Then the response is 200
And the body is the .error-disclosure, whose Details disclosure says that the connection has no API key
And no provider runs a test
When the client tests the Add/Edit form with the provider OpenRouter, an empty API key and an empty address
Then the response is 200
And the provider that runs the test is built from a connection that holds the key of the environment
```

### Max output tokens and the call timeout

#### Scenario 43: An empty Max output tokens field stores no value

```gherkin
Given a fresh app state with a Connection whose Max output tokens is 8000
When the client edits that Connection with an empty Max output tokens field
Then the response is 200
And the stored Connection holds no Max output tokens
And a following GET /fragment/connections/{id}/edit renders an empty Max output tokens field
```

#### Scenario 44: A Max output tokens that is not a positive whole number answers 400

```gherkin
Given a fresh app state with a Connection named "Alpha"
When the client edits that Connection with a Max output tokens of text, of zero or of a negative number
Then the response is 400
And the body says the Max output tokens must be a positive whole number, or empty for the default
When the client adds a Connection with a Max output tokens of text
Then the response is 400
And the connection list still holds the connections it held before
And the stored Connection "Alpha" still holds no Max output tokens
```

#### Scenario 45: Editing a Connection saves its typed timeout

```gherkin
Given a saved Connection with no timeout
When the client edits that Connection with the timeout field set to 600
Then the response is 200
And the stored Connection holds a call timeout of 600 seconds
And a following GET /fragment/connections/{id}/edit renders 600 in the timeout field
```

#### Scenario 46: An empty timeout field stores no timeout

```gherkin
Given a fresh app state with a Connection whose call timeout is 600 seconds
When the client edits that Connection with an empty timeout field
Then the response is 200
And the stored Connection holds no call timeout
And a following GET /fragment/connections/{id}/edit renders an empty timeout field
```

#### Scenario 47: A timeout that is not a positive whole number answers 400

```gherkin
Given a fresh app state with a Connection named "Alpha"
When the client edits that Connection with a timeout of text, of zero or of a negative number
Then the response is 400
And the body says the timeout must be a positive whole number of seconds, or empty for the default
When the client adds a Connection with a timeout of text
Then the response is 400
And the connection list still holds the connections it held before
And the stored Connection "Alpha" still holds no call timeout
```

#### Scenario 48: The form test hands the typed Max output tokens and timeout to the provider

```gherkin
Given a saved mock connection
When the client tests the Add/Edit form with the Max output tokens field set to 4000 and the timeout field set to 90
Then the response is 200
And the provider that runs the test is built from a connection that holds a Max output tokens of 4000 and a call timeout of 90 seconds
And the saved connections are unchanged
```

### Prompt Storage

#### Scenario 50: Prompt Storage sub-tab renders the Stop storing prompts switch off by default

```gherkin
Given a fresh app state
When the client GET /screen?parts=settings
Then the response is 200
And the body holds a Prompt Storage sub-tab and its panel
And the Stop storing prompts switch has aria-checked="false"
And the Prompt Storage card holds no error slot
When the client GET /fragment/settings/prompt-storage/enable
Then the response is 200
And the body is a dialog fragment asking whether to delete already stored prompts
And it offers choices to turn on and delete stored prompts, turn on and keep existing, and Cancel
```

#### Scenario 51: Turning Stop storing prompts on without deleting keeps existing stored prompts

```gherkin
Given an app state with an existing recorded LLM call holding prompt and reply text
When the client POST /settings/prompt-storage with stop_storing_prompts="true" and purge="false"
Then the response is 200 with an empty body
And a following GET /screen?parts=settings renders the Stop storing prompts switch with aria-checked="true"
And the existing recorded LLM call still holds its prompt and reply text
```

#### Scenario 52: Turning Stop storing prompts on with delete clears stored prompts and replaces raw errors with safe summaries

```gherkin
Given an app state with a succeeded LLM call holding prompt and reply text
And a failed LLM call holding prompt text and a raw provider error body echoing that prompt text
When the client POST /settings/prompt-storage with stop_storing_prompts="true" and purge="true"
Then the response is 200 with an empty body
And a following GET /screen?parts=settings renders the Stop storing prompts switch with aria-checked="true"
And both stored LLM calls have no raw request, no raw response, and no parsed text
And the failed LLM call keeps a safe error summary without the echoed prompt text
And both calls keep their Role, call kind, timestamp, Connection, provider, and model
And GET /screen?parts=failure-banner still reports the failed Role as degraded
```

#### Scenario 53: Deleting stored prompts alone clears existing stored prompts while keeping metadata

```gherkin
Given an app state with Stop storing prompts on and an existing recorded LLM call holding prompt and reply text
When the client GET /fragment/settings/prompt-storage/purge
Then the response is 200 with a confirmation dialog fragment
When the client POST /settings/prompt-storage/purge
Then the response is 200 with an empty body
And the stored LLM call has no raw request, no raw response, and no parsed text
And its Role, call kind, timestamp, Connection, provider, and model remain
```

#### Scenario 54: Turning Stop storing prompts off resumes storing prompts on later calls

```gherkin
Given an app state with Stop storing prompts on
When the client POST /settings/prompt-storage with stop_storing_prompts="false"
Then the response is 200 with an empty body
And a following GET /screen?parts=settings renders the Stop storing prompts switch with aria-checked="false"
When an Action runs and settles
Then the new recorded LLM call holds its raw request, raw response, and parsed text
```

#### Scenario 55: Invalid Stop storing prompts form values answer 400 and leave the setting unchanged

```gherkin
Given a fresh app state with Stop storing prompts off
When the client POST /settings/prompt-storage with missing stop_storing_prompts, with stop_storing_prompts="maybe", or with purge="maybe"
Then each response is a 400
And the stored Stop storing prompts setting is still off
```

#### Scenario 56: When the Server config sets store_prompts to false, Prompt Storage shows the switch on and disabled, refuses turning prompt storage back on, and still allows purging

```gherkin
Given an app state started from a Server config with store_prompts set to false while the stored Stop storing prompts setting is off
And an existing recorded LLM call holding prompt and reply text
When the client GET /screen?parts=settings
Then the response is 200
And the Stop storing prompts switch has aria-checked="true" and is disabled
And the Prompt Storage panel shows a note saying prompt storage is forced off by the server config
And the Delete stored prompts button is present
When the client POST /settings/prompt-storage with stop_storing_prompts="false"
Then the response is a 400
And the body says prompt storage is forced off by the server config
When the client POST /settings/prompt-storage/purge
Then the response is 200 with an empty body
And the existing recorded LLM call has no raw request, no raw response, and no parsed text
```

### API key handling

#### Scenario 57: Stored API keys are never echoed in the Edit Connection form or any route response

```gherkin
Given a saved Connection holding a sentinel API key
When a client requests GET /fragment/connections/{id}/edit
Then the response is 200 and contains an "API key stored" indicator
And the conn_api_key input value is empty
And the response body does not contain the sentinel API key
When the client requests every route of the router
Then zero responses contain the sentinel API key
```

#### Scenario 58: Editing a Connection with an empty API key field keeps the stored key only when provider and base URL are unchanged

```gherkin
Given a saved Connection holding a stored API key
When the client POST /connections/{id}/edit with a changed model and an empty conn_api_key field
Then the response is 200 with an empty body
And the stored Connection keeps its existing API key
When the client POST /connections/test with conn_id={id} and an empty conn_api_key field with the same provider and base URL
Then the test call runs with the stored API key
When the client POST /connections/test with conn_id={id}, an empty conn_api_key field, and a changed provider or base URL
Then the test call does not reuse the stored API key
When the client POST /connections/{id}/edit with an empty conn_api_key field and a changed provider or base URL
Then the response is 200 with an empty body
And the stored Connection no longer holds the previous API key
```

#### Scenario 59: Clear stored API key removes the stored key and conflicts with a typed replacement

```gherkin
Given a saved Connection holding a stored API key
When the client POST /connections/{id}/edit with an empty conn_api_key field and clear_api_key="true"
Then the response is 200 with an empty body
And the stored Connection holds an empty API key
And GET /fragment/connections/{id}/edit no longer shows "API key stored"
When the client POST /connections/{id}/edit with both a non-empty conn_api_key and clear_api_key="true"
Then the response is 400
And the stored Connection is unchanged
```

#### Scenario 60: Stored database Connection API keys are encrypted at rest when an encryption key is configured

```gherkin
Given a `sqlite` server started with CHRONICLER_ENCRYPTION_KEY or encryption_key_file holding an initial key
When the client saves a Connection with a secret API key
Then the database file stores an enc:v1: value with no plaintext API key bytes on disk
And the Connection still sends its API key on model calls
When the server restarts with a new key prepended ahead of the old key
Then the server starts and opens the stored API key
And saving Settings re-encrypts the stored API key with the new primary key
When the server restarts with no encryption key or a wrong encryption key
Then startup fails with an error naming the missing or mismatched encryption key
And offline chronicler export --db succeeds without the encryption key and omits all API keys
```


#### Scenario 64: Add-a-connection uses the NeuralWatt provider defaults

```gherkin
Given the environment holds NEURALWATT_API_KEY with a value
When the client tests the Add/Edit form with the provider NeuralWatt, model "deepseek-v4.1-flash", and an empty API key and Base URL
Then the response is 200
And the provider request carries the NeuralWatt default address https://api.neuralwatt.com/v1/chat/completions and that environment key
And a following GET /fragment/connections/new lists NeuralWatt between NanoGPT and Ollama
```

#### Scenario 65: With no Connection the Settings panel asks for one and offers no empty role select

```gherkin
Given a fresh app state whose stored Settings hold no Connection
When the client GET /screen?parts=settings
Then the response is 200
And the Connections panel holds one line that says to add a Connection
And the Connections panel holds no role connection select for Narrator, Quantifier, or Objective check
And the Add Connection control is present
```

#### Scenario 66: Adding the first Connection fills the Narrator and Quantifier slots and a turn then runs

```gherkin
Given a Game whose stored Settings hold no Connection
When the client POST /connections/add with a new Connection
Then the response is 200 with an empty body
And the stored Settings name that Connection in the Narrator and Quantifier slots
And the Settings panel renders that Connection selected in the Narrator and Quantifier role selects
When the client POST /action with command="look" and the Job ends
Then the Job does not fail
```

#### Scenario 67: A fresh database seeds Settings from settings.json and Connections from connections.json

```gherkin
Given a data folder whose settings.json holds Settings and whose connections.json holds a Connection and its slots
When the server starts on a brand-new database
Then GET /screen?parts=settings shows the Connection from connections.json
And the Settings fields from settings.json are present
And the Connection slots from connections.json are selected
```

#### Scenario 68: A database whose stored Settings hold a Connection ignores connections.json later

```gherkin
Given a database whose stored Settings already hold a Connection from an earlier start
When the connections.json file is changed or removed and the server starts again
Then GET /screen?parts=settings keeps the stored Connection and its slots unchanged
```

#### Scenario 69: Stored Settings with no Connection take the files' Connections and slots once

```gherkin
Given a database whose stored Settings hold no Connection and hold other Settings fields
When the server starts with a connections.json file that has a Connection and its slots
Then the stored Settings take that Connection and its slots
And the other stored Settings fields stay unchanged
When the connections.json file is changed and the server starts again
Then the stored Connection and slots stay unchanged
```

#### Scenario 70: A read-only open applies the initial Connections in memory without writing the database

```gherkin
Given a database whose stored Settings hold no Connection and was created without a connections.json file
When the database is opened read-only with a data folder whose connections.json holds a Connection and its slots
Then Settings returns that Connection and its slots
And the database bytes and folder have no new files
```

#### Scenario 71: Stored Settings whose slot names a missing Connection stop the start

```gherkin
Given a database whose stored Settings hold a slot that names no stored Connection
When the server starts with a data folder whose connections.json holds a Connection
Then the start fails with an error naming the missing Connection
```

#### Scenario 72: A browser snapshot follows the same initial-load rule and rejects a missing slot

```gherkin
Given shipped Settings that hold a Connection and its slots
When a browser snapshot with Settings holding that Connection is restored
Then the snapshot's Settings stay unchanged
When a browser snapshot has Settings with no Connection and other stored Settings fields
Then the restored Settings take the shipped Connection and slots while keeping the snapshot's other Settings fields
When a browser snapshot has a slot that names no Connection and no Connections
Then the restore fails with an error naming the missing Connection
```

#### Scenario 73: Connections files of all data folders join into one list

```gherkin
Given two data folders with one connections.json each, where the second fills a slot the first left empty
When the shipped data loads
Then the Connections from both files are present in folder order
And the slot from the second file is filled
```

#### Scenario 74: An invalid Connections file stops startup and names its path

```gherkin
Given data folders whose connections.json files have a duplicate Connection id or name, two assignments of one slot, a slot naming no Connection, or bad JSON, or a settings.json holds a Connection field
When the shipped data loads
Then the load fails with an error naming the connections.json path or the field in settings.json
```

#### Scenario 75: World files and Game files refuse connections.json

```gherkin
Given a World file or a Game file zip that holds connections.json
When the zip is decoded
Then the decode fails with an error naming connections
```
