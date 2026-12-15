# Feature Spec: Settings

Endpoints: 
 - `GET /screen?parts=settings`
 - `GET /fragment/connections/new`
 - `GET /fragment/connections/{id}/edit`
 - `POST /settings/text-check`
 - `POST /connections/add`
 - `POST /connections/test`
 - `POST /connections/{id}/test`
 - `POST /connections/{id}/edit`
 - `POST /connections/{id}/delete`
 - `POST /connections/set-narrator`
 - `POST /connections/set-quantifier`
 - `GET /debug/backend`

## Scenarios

### Settings panel

The panel splits into two client-side sub-tabs: **Connections** (default) and
**Text Check**. The selected sub-tab is view state. It lives in `aria-selected`
on the sub-tab buttons and in `hidden` on the sub-tab panels. Each lists
its attribute in `data-keep`, so a load of the panel keeps the selected
sub-tab.

The panel is a part of the screen (`settings`): its
fragment carries no root element of its own. The connection forms and the
result of a connection Test open in the edit dialog, outside the panel. So a
load of the panel never meets them.

A save answers nothing on success: an empty 200. An invalid value answers a 400 error
fragment, and a failure a 500 error fragment. The page shows the report of a save in
the notice place, or in the form that holds the typed input. The change reaches the
screen when the panel loads.

#### Scenario 20.1: Settings panel renders the Connections and Text Check sub-tabs

```gherkin
Given a fresh app state with the default connections
When the client GET /screen?parts=settings
Then the response is 200
And the body holds a Connections sub-tab and a Text Check sub-tab, and no root element of its own
And the body holds no editor slot and no slot for the result of a connection Test
And the Connections sub-tab is the selected one, and the sub-tab attributes are listed in data-keep
And the connection rows and the role rows carry stable ids
And the Connections panel holds a role row for Narrator and a role row for Quantifier, each with a connection select
And the Connections panel holds one connection row per connection with its name, provider and model, role tags, Edit, Test and Delete
And the Connections panel offers an Add Connection control
And the Text Check panel holds the check_mode select
And the body contains no "Set as Narrator" or "Set as Quantifier" control
And the body contains no always-open Add Connection form
```

#### Scenario 20.34: A role row, a connection row and the text-check card hold no error slot

```gherkin
Given a fresh app state with the default connections
When the client GET /screen?parts=settings
Then the Narrator and Quantifier role rows and each connection row hold no error slot
And the text-check card holds no error slot
```

#### Scenario 20.35: The controls of the panel swap nothing into the panel

```gherkin
Given a fresh app state with the default connections
When the client GET /screen?parts=settings
Then each role select saves on change and swaps nothing
And the Add Connection, Edit and Test controls target the edit dialog
And no control targets the panel
```

#### Scenario 20.16: The role rows report each role's health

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

#### Scenario 20.78: The panel warns about a Connection that a slot names and that has no API key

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

#### Scenario 20.79: The Connections list places the Narration and Quantifier Connections first

```gherkin
Given an app state with four Connections in stored order Alpha, Beta, Gamma, Delta
And whose Narration slot names Delta and whose Quantifier slot names Beta
When the client GET /screen?parts=settings
Then the Connection rows appear in order Delta, Beta, Alpha, Gamma
When the client sets the Quantifier slot to Delta
And the client GET /screen?parts=settings
Then the Connection rows appear in order Delta, Alpha, Beta, Gamma
```

#### Scenario 20.80: The Settings panel disables a Connection's Delete control that cannot succeed and names why in its title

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

#### Scenario 20.23: A failed Settings panel load answers non-2xx and carries the failure

```gherkin
Given a fresh app state whose settings cannot be read
When the client GET /screen?parts=settings
Then the response is non-2xx and does not ask the client to swap nothing
And the body carries the read failure text
And the body carries no Settings panel
```

### POST /settings/text-check — auto-save

Text Check is instant: the mode applies on change, with no Save button.

#### Scenario 20.12: The text-check auto-save stores the mode

```gherkin
Given a fresh app state
When the client POST /settings/text-check with check_mode="spell"
Then the response is a 200 with an empty body
And a following GET /screen?parts=settings renders "spell" selected
```

#### Scenario 20.22: A failed text-check save keeps the card

```gherkin
Given a fresh app state whose settings cannot be saved
When the client POST /settings/text-check
Then the response is a 500
And the body carries the save failure text
And the body carries no Text Check card
```

### Role rows

#### Scenario 20.8: Setting the Narrator from its role row takes effect on the next request

```gherkin
Given an app state whose Narrator role uses the mock connection with model mock-model-a
And a second mock connection with model mock-model-b
When the client sets the Narrator role to the second connection
Then the response is a 200 with an empty body
And a following GET /screen?parts=settings renders the second connection selected in the Narrator role row
And a following GET /debug/backend reports mock-model-b (settings resolve per request, so the switch needs no restart)
```

#### Scenario 20.14: Setting the Quantifier from its role row takes effect at once

```gherkin
Given an app state whose Quantifier role uses the mock connection with model mock-model-a
And a second mock connection with model mock-model-b
When the client sets the Quantifier role to the second connection
Then the response is a 200 with an empty body
And a following GET /screen?parts=settings renders the second connection selected in the Quantifier role row
And the Quantifier role now uses the second connection
```

### POST /connections/{id}/delete — delete

#### Scenario 20.15: Deleting a connection a role uses answers 400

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

#### Scenario 20.53: A refused delete keeps the optional Connection slots, and an accepted delete empties the slot that names the Connection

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

#### Scenario 20.54: The Options slot decides the model of the Options call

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

#### Scenario 20.55: The Impersonate slot decides the model of the Impersonate call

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

#### Scenario 20.9: Adding a Connection whose name already exists answers 400

```gherkin
Given a fresh app state with a Connection named "Duplicate Probe"
When the client adds a second Connection named "Duplicate Probe"
Then the response is a 400
And the body names "Duplicate Probe" and says a connection with that name already exists
And the Connection list still holds exactly one Connection named "Duplicate Probe"
```

#### Scenario 20.10: Adding a Connection differing only in case and surrounding space answers 400

```gherkin
Given a fresh app state with a Connection named "Alpha"
When the client adds a Connection named "  alpha  "
Then the response is a 400
And the body says a connection with that name already exists
```

#### Scenario 20.17: A failed connection add answers non-2xx and carries the failure

```gherkin
Given a fresh app state with the default connections
When the client POST /connections/add with conn_provider="bogus_provider", a name and a model
Then the response is a 400
And the body carries the unknown-backend failure text naming "bogus_provider"
And a following GET /screen?parts=settings still lists the connection rows
```

### GET /fragment/connections/new and GET /fragment/connections/{id}/edit — the connection forms

A connection form is a dialog fragment: its root carries `data-dialog-form`, and
its heading has the id `edit-dialog-title`. The client puts it in the edit
dialog. Cancel closes the dialog in the browser and sends no request.

#### Scenario 20.36: The connection forms answer dialog fragments

```gherkin
Given a fresh app state with the default connections
When the client GET /fragment/connections/new
Then the response is 200
And the body is a dialog fragment titled "Add Connection", with a form that posts to /connections/add
When the client GET /fragment/connections/{id}/edit for a saved connection
Then the response is 200
And the body is a dialog fragment titled with the connection's name, with a form that posts to /connections/{id}/edit
And each form has a Cancel control, a Test control for the typed values, and its own error slot
```

#### Scenario 20.59: The connection forms list the providers and mark the stored one

```gherkin
Given a saved Connection whose provider is Ollama
When the client GET /fragment/connections/new
Then the provider select lists OpenRouter, OpenCode Go and Ollama, in that order
And only the OpenRouter option is selected
When the client GET /fragment/connections/{id}/edit for the saved Connection
Then the provider select lists the same three options
And only the Ollama option is selected
```

#### Scenario 20.24: The connection Edit form answers 404 for an unknown connection and opens no dialog

```gherkin
Given a fresh app state
When the client GET /fragment/connections/does-not-exist/edit
Then the response is a 404
And the body says the connection was not found
And the body carries no connection form
```

### POST /connections/{id}/edit — update

#### Scenario 20.11: Editing a Connection keeps its own name

```gherkin
Given a fresh app state with a Connection named "Alpha"
When the client edits that Connection with the same name "Alpha" and a changed model
Then the response is a 200 with an empty body
And a following GET /screen?parts=settings contains a Connection row named "Alpha" and the changed model
```

#### Scenario 20.60: Editing a Connection keeps its ceiling

```gherkin
Given a saved Connection whose ceiling is 8000 tokens
When the client edits that Connection with a changed model
Then the response is a 200 with an empty body
And the stored Connection has the changed model
And the stored Connection still has the ceiling of 8000 tokens
```

#### Scenario 20.18: A failed connection edit answers non-2xx and carries the failure

```gherkin
Given a fresh app state with a Connection named "Alpha"
When the client edits that Connection with conn_provider="bogus_provider"
Then the response is a 400
And the body carries the unknown-backend failure text
And a following GET /screen?parts=settings still renders the Connection named "Alpha"
```

#### Scenario 20.46: A failed connection edit names the name typed in the form

```gherkin
Given a fresh app state with a Connection named "Alpha" and a Connection named "Beta"
When the client edits "Beta" with the name "Alpha", which another Connection holds
Then the response is a 400
And the first line of the body is `The Connection "Alpha" was not saved`, with the name typed in the form
And the body does not name "Beta"
```

#### Scenario 20.47: A Connection that is gone is invalid, and a setup fault of the engine is a failure

```gherkin
Given a fresh app state with the default connections
When the client edits a Connection that does not exist
Then the response is a 400
And the body says that the Connection was not found

When the client POST /connections/{id}/delete for a Connection that does not exist
Then the response is a 400
And the body says that the Connection was not found

Given an app state with one Connection
When the client POST /connections/{id}/delete for that Connection
Then the response is a 400
And the body says that the last Connection cannot be deleted

Given a storage whose settings write fails with a configuration fault
When the client POST /connections/{id}/delete for a Connection
Then the response is a 500
And the body holds the text of the fault
```

#### Scenario 20.48: A Connection edit with an invalid form names the typed name

```gherkin
Given a fresh app state
When the client edits a Connection with the name "Typed" and a provider that does not exist
Then the response is a 400
And the first line of the body starts with `The Connection "Typed" was not saved`, with the name typed in the form
```

#### Scenario 20.49: A Connection add with an invalid form names the typed name

```gherkin
Given a fresh app state
When the client adds a Connection with the name "Typed" and a provider that does not exist
Then the response is a 400
And the first line of the body starts with `The Connection "Typed" was not saved`, with the name typed in the form
```

#### Scenario 20.25: The context window field sets the window the next narration uses

```gherkin
Given a Game with a long story log, whose Narrator role uses a mock Connection with an empty context window field
And the player submits an Action, and its narration settles
When the client edits that Connection with the context window field set to a larger value
And the player submits a second Action, and its narration settles
Then the recorded prompt of the second narration holds more of the story log than the first
```

#### Scenario 20.26: An empty context window field uses the provider default

```gherkin
Given a Game with a long story log, whose Narrator role uses a mock Connection whose context window field holds a large value
And the player submits an Action, and its narration settles
When the client edits that Connection with an empty context window field
And the player submits a second Action, and its narration settles
Then the recorded prompt of the second narration holds less of the story log than the first
```

#### Scenario 20.27: An edit that changes the provider keeps an explicit context window

```gherkin
Given a Connection whose provider has a small default context window and whose context window field holds a larger explicit value
When the client edits that Connection to a provider with a larger default window and leaves the field as it is
Then the response is 200
And the stored Connection still holds the explicit value
And a following GET /fragment/connections/{id}/edit renders the explicit value in the context window field
```

#### Scenario 20.28: A context window that is not a positive whole number answers 400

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

#### Scenario 20.56: The history field sets the history the next narration holds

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

#### Scenario 20.57: An empty history field stores no history size

```gherkin
Given a fresh app state with a Connection whose history field holds a value
When the client edits that Connection with an empty history field
Then the response is 200
And the stored Connection holds no history size
And a following GET /fragment/connections/{id}/edit renders an empty history field
```

#### Scenario 20.58: A history size that is not a positive whole number answers 400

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

#### Scenario 20.29: The reasoning effort field stores the chosen effort

```gherkin
Given a fresh app state with a Connection that has no reasoning effort
When the client edits that Connection with the reasoning effort field set to "high"
Then the response is 200
And the stored Connection holds the reasoning effort "high"
And a following GET /fragment/connections/{id}/edit renders "high" as the selected reasoning effort option
```

#### Scenario 20.30: An empty reasoning effort field stores no effort

```gherkin
Given a fresh app state with a Connection whose reasoning effort is "high"
When the client edits that Connection with an empty reasoning effort field
Then the response is 200
And the stored Connection holds no reasoning effort
And a following GET /fragment/connections/{id}/edit renders "Provider default" as the selected reasoning effort option
```

#### Scenario 20.31: An unknown reasoning effort answers 400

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

#### Scenario 20.32: Adding a connection stores the chosen reasoning effort

```gherkin
Given a fresh app state
When the client adds a Connection with the reasoning effort field set to "low"
Then the response is 200
And the stored new Connection holds the reasoning effort "low"
```

#### Scenario 20.50: The provider order field stores the typed order

```gherkin
Given a fresh app state with a Connection that has no provider order
When the client edits that Connection with the provider order field set to "deepinfra, , novita" and "Use only these providers" checked
Then the response is 200
And the stored Connection holds the provider order ["deepinfra", "novita"] and uses only those providers
And a following GET /fragment/connections/{id}/edit renders "deepinfra, novita" in the provider order field and "Use only these providers" checked
```

#### Scenario 20.51: An empty provider order field stores no order

```gherkin
Given a fresh app state with a Connection whose provider order is ["deepinfra"] and that uses only those providers
When the client edits that Connection with an empty provider order field and "Use only these providers" not sent
Then the response is 200
And the stored Connection holds no provider order and allows other providers
```

### POST /connections/{id}/test — connection test

The test sends one short fixed prompt to a connection and reports the result
inline. It runs only on a click and writes no LLM Messages row, so it never
moves role health or the failure banner.

#### Scenario 20.19: A passing connection test reports the reply time and records nothing

```gherkin
Given a saved mock connection
When the client tests that connection
Then the response is 200
And the body is a dialog fragment that reports a successful reply naming the connection's model and the reply time
And the LLM Messages list is still empty
And no role's health has a backend or a failure
```

#### Scenario 20.20: A failed connection test renders the error disclosure

```gherkin
Given a saved connection whose provider fails the test call
When the client tests that connection
Then the response is 200
And the body is a dialog fragment with a short failure message and a Details disclosure holding the raw failure text
And the LLM Messages list is still empty
```

### POST /connections/test — test the form's values

#### Scenario 20.21: The Add/Edit form tests the typed values before Save

```gherkin
Given a saved mock connection
When the client tests the Add/Edit form with a different mock model typed in
Then the response is 200
And the body reports a successful reply naming the typed model
And the saved connections are unchanged
```

#### Scenario 20.33: The form test hands the typed reasoning effort to the provider

```gherkin
Given a saved mock connection
When the client tests the Add/Edit form with the reasoning effort field set to "low"
Then the response is 200
And the provider that runs the test is built from a connection that holds the reasoning effort "low"
And the saved connections are unchanged
```

#### Scenario 20.52: The form test hands the typed provider order to the provider

```gherkin
Given a saved mock connection
When the client tests the Add/Edit form with the provider order field set to "deepinfra" and "Use only these providers" checked
Then the response is 200
And the provider that runs the test is built from a connection that holds the provider order ["deepinfra"] and uses only those providers
And the saved connections are unchanged
```

#### Scenario 20.61: A Connection at another address than the default of its provider gets no key of the environment

A Connection gets the API key of the environment only when its address is the default address of its provider.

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
