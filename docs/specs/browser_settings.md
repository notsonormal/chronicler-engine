# Feature Spec: Browser Settings

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: The Settings sub-tabs switch and keep their place across a top-level tab change

```gherkin
Given the dashboard is loaded
When the client opens Settings and activates the Text Check sub-tab
Then the Text Check sub-tab reports itself selected (aria-selected)
And the Text Check panel is the visible sub-tab panel
And the Connections panel is hidden
When the client switches to another top-level tab and back to Settings
Then the Text Check sub-tab is still selected and its panel is still the visible one
```

#### Scenario 2: Add and Edit open the connection form in the dialog

```gherkin
Given the dashboard is loaded on the Connections sub-tab
When the client activates the Add Connection control
Then the edit dialog is open with the connection form, titled "Add Connection"
When the client activates Cancel
Then the edit dialog is closed and its body is empty
And Cancel sent no request
When the client activates a connection's Edit control
Then the edit dialog is open with the same form, titled with the connection's name
When the client activates Cancel
Then the edit dialog is closed
```

#### Scenario 3: A text check change shows "Saved" when it is saved, and the line clears when the next save starts

```gherkin
Given the dashboard is loaded on the Text Check sub-tab
And #text-check-status shows no text
When the client changes the Check Mode select to "spell"
And the engine answers 200
Then the browser POSTs /settings/text-check
And #text-check-status shows the text "Saved"
When the client changes the Check Mode select to "grammar" and the engine has not answered yet
Then #text-check-status shows no text
When the engine answers 200 and the screen shows the answer
Then #text-check-status shows the text "Saved" again
```

#### Scenario 4: A degraded Settings role row shows the failed call time, backend, and model without story wording or a Clear control

```gherkin
Given the dashboard is loaded on the Connections sub-tab with a degraded Role
Then that Role's row shows Degraded with the failed call timestamp, backend, and model
And the row holds no story-effect wording such as no narration was written or keeping the Room
And the row carries no Clear Degraded control
And opening its Details control shows the raw error
```

#### Scenario 5: A Role change that is saved shows the visible "Saved" sign on its row

```gherkin
Given the dashboard is loaded on the Connections sub-tab
And #role-saved-narrator and #role-saved-quantifier show no text
When the client changes the Quantifier role to another Connection
And the engine answers 200
Then #role-saved-quantifier shows the text "Saved"
And #role-saved-narrator shows no text
When the client changes the Narrator role to another Connection
And the engine answers 200
Then #role-saved-narrator shows the text "Saved"
```

#### Scenario 6: Turning Stop storing prompts on confirms deleting stored prompts, supports Cancel, and can turn back off

```gherkin
Given the dashboard is loaded and at least one LLM call with prompt text is recorded
When the client opens Settings and activates the Prompt Storage sub-tab
Then the Stop storing prompts switch is off (aria-checked="false")
When the client activates the Stop storing prompts switch
Then the edit dialog opens asking whether to delete already stored prompts
When the client activates Cancel
Then the edit dialog closes and the Stop storing prompts switch stays off
When the client activates the Stop storing prompts switch again
And activates "Turn on and delete stored prompts"
Then the edit dialog closes
And the Stop storing prompts switch is on (aria-checked="true")
And opening the earlier LLM message record shows no prompt or reply text
When the client activates the Stop storing prompts switch again
Then the Stop storing prompts switch becomes off (aria-checked="false")
And #prompt-storage-status shows the text "Saved"
```

#### Scenario 7: Edit Connection never echoes a stored API key, keeps it on empty save, and clears it with the clear control

```gherkin
Given the dashboard is loaded on the Connections sub-tab with a Connection that has a stored API key
When the client opens Edit on that Connection
Then the dialog shows "API key stored", an empty #conn_api_key input, and the #clear_api_key checkbox
And the dialog HTML does not contain the stored API key
When the client saves without typing a new API key or checking Clear
Then the stored API key is kept and opening Edit again still shows "API key stored"
When the client checks #clear_api_key and saves
Then opening Edit again no longer shows "API key stored" or #clear_api_key
```

#### Scenario 8: With no Connection the dashboard asks for one and the first Connection fills both roles and runs a turn

```gherkin
Given a fresh engine whose Settings hold no Connection
When the dashboard opens Settings
Then the Connections panel shows "No Connection yet. Add one to start playing."
And the Roles section and its selects for Narrator, Quantifier, and Objective check are absent
And the Add Connection control is visible
When the client adds a Connection
And the dashboard opens Settings again
Then the Narrator and Quantifier role selects show the new Connection selected
When the client sends Action "look"
Then the status shows Ready and the turn does not fail
```

#### Scenario 9: A refused turn with no Connection says no Connection exists and names Settings

```gherkin
Given a fresh engine whose Settings hold no Connection
When the dashboard opens and the client sends Action "look"
Then the status shows the failure line "No Connection exists. Add one in Settings."
```
