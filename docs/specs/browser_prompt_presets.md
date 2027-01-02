# Feature Spec: Browser Prompt Presets

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Duplicating, editing and saving a preset through its buttons

```gherkin
Given a custom system preset exists that allows only Novel and has "{{response_length}}" in its output format
When the client opens the Prompt Presets tab
And clicks the preset card's Duplicate button
Then the panel loads with a copy named "<preset> (Copy)"
And the copy offers only "Make Novel default"
When the client clicks the copy's Edit button
Then the edit dialog opens with the edit form and the mode checkboxes
When the client clears all mode checkboxes and submits Save
Then the edit dialog stays open and shows "Choose at least one mode"
When the client ticks both mode checkboxes, sets Response Length to "short", ticks Speaker Markup, and submits Save
Then the dialog closes and the panel loads the saved card
When the page is reloaded
Then the re-opened panel's copy card offers both "Make Novel default" and "Make Interactive Fiction default"
And reopening Edit on the copy shows "short" selected in Response Length and Speaker Markup checked
```

#### Scenario 2: The panel marks the presets the active Game uses, and reloads when Game settings or the active Game changes

```gherkin
Given an active Game using the Novel default System preset and a copy of that preset
When the client opens the Prompt Presets tab
Then the Novel default's card carries "Built-in", "Novel default" with its tooltip, and "Used by this Game"
And the copy's card carries "Make Novel default" and no "Used by this Game"
When the client changes the active Game's System preset to the copy in Game settings and saves
And the client opens the Prompt Presets tab
Then the copy's card carries "Used by this Game" and "Make Novel default"
And the Novel default's card carries "Novel default" and no "Used by this Game"
When the page reloads and the client opens the Prompt Presets tab
Then the copy's card still carries "Used by this Game" and the Novel default's card carries no "Used by this Game"
When the active Game switches while the Prompt Presets tab stays open
Then the Prompt Presets tab reloads and moves "Used by this Game" to the new active Game's preset
```
