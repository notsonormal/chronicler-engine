# Feature Spec: Prompt Presets

Endpoints:
- `GET /screen?parts=prompt-presets`
- `GET /fragment/prompt-presets/new?type={type}`
- `GET /fragment/prompt-presets/{id}/edit`
- `GET /fragment/prompt-presets/{id}/view`
- `POST /prompt-presets`
- `POST /prompt-presets/{id}`
- `POST /prompt-presets/{id}/mode-default`
- `POST /prompt-presets/{id}/delete`
- `POST /prompt-presets/{id}/duplicate`

## Scenarios

### Panel

#### Scenario 1: Panel renders the full surface

```gherkin
Given a fresh app state seeded with at least one built-in system preset and one built-in quantifier preset
When the client GET /screen?parts=prompt-presets
Then the response is 200
And the response body repeats no `prompt-presets-panel` root of its own
And the body contains a "System Prompts" heading
And the body contains a "Quantifier Prompts" heading
And the body contains one preset-card per seeded system preset (with a stable id, name and "Built-in" badge)
And the body contains one preset-card per seeded quantifier preset (with name and "Built-in" badge)
And the body contains an "Add System Prompt Preset" control
And the body contains an "Add Quantifier Prompt Preset" control
And the body contains an "Impersonate Prompts" heading
And the body contains an "Add Impersonate Prompt Preset" control
And the body holds no form and no textarea
And the card of a built-in preset has a View control that loads `/fragment/prompt-presets/{id}/view` into `#edit-dialog-body`
```

#### Scenario 2: Each Add control opens the dialog

```gherkin
Given a fresh app state
When the client GET /screen?parts=prompt-presets
Then the response is 200
And each category has an Add control that loads `/fragment/prompt-presets/new?type={type}` into `#edit-dialog-body`
And the panel holds no disclosure
```

#### Scenario 3: The Add form is a dialog fragment for its type

```gherkin
Given a fresh app state
When the client GET /fragment/prompt-presets/new?type={type} for each of system, quantifier, impersonate and options
Then the response is 200
And the body is a dialog form (`data-dialog-form`) with the title `edit-dialog-title`
And the form posts to /prompt-presets and carries a hidden input named preset_type with that type
And the form has inputs named name, role, instructions and output_format
And the form has an input named writing_style for every type except quantifier
And the form carries the Allowed Modes checkboxes checked by default and the hidden input allowed_modes_present
And the form has an error slot for that type and a Cancel control that closes the dialog
```

#### Scenario 4: The Add form of an unknown type answers 400

```gherkin
Given a fresh app state
When the client GET /fragment/prompt-presets/new?type=bogus
Then the response is a 400
And the response body is `<div class="error-message">The form was not opened: Invalid preset type.</div>`
```

### GET /fragment/prompt-presets/{id}/edit — edit form

#### Scenario 5: Edit form returns a populated form for a custom preset

```gherkin
Given a fresh app state with a seeded custom system preset named "Editable"
When the client GET /fragment/prompt-presets/{id}/edit for that preset's id
Then the response is 200
And the response body contains a `preset-form edit-form` root that is a dialog form (`data-dialog-form`), with the title `edit-dialog-title` "Edit {name}"
And the body contains a form posting to /prompt-presets/{id}
And the body contains a hidden input named preset_type with value "system"
And the body contains a name input whose value is "Editable"
And the body contains textarea inputs named role, instructions, writing_style, output_format
And the body contains a "Save" button
And the body contains a "Cancel" button that closes the dialog
```

#### Scenario 6: Edit form for a built-in preset answers 400

```gherkin
Given a fresh app state with a seeded built-in system preset
When the client GET /fragment/prompt-presets/{default_id}/edit
Then the response is a 400
And the response body is `<div class="error-message">The form was not opened: Cannot edit default presets.</div>`
```

### GET /fragment/prompt-presets/{id}/view — view form

#### Scenario 7: View form returns a read-only form

```gherkin
Given a fresh app state with a seeded built-in system preset named "Viewer"
When the client GET /fragment/prompt-presets/{id}/view for that preset's id
Then the response is 200
And the response body contains a `preset-form view-form` root that is a dialog form (`data-dialog-form`), with the title `edit-dialog-title` "View {name}"
And the body contains the preset name "Viewer"
And the body contains read-only fields for Role, Instructions, Writing Style, Output Format
And the body contains a "Close" button that closes the dialog
```

### POST /prompt-presets — create

#### Scenario 8: Create a system preset → the panel shows the new preset

```gherkin
Given a fresh app state
When the client POST /prompt-presets with name="My System Prompt" and instructions="You are a test narrator." and preset_type="system"
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains the preset name "My System Prompt"
And the body contains the preview text "You are a test narrator."
And the body contains a "Make Novel default" button for the new preset (it is not a Mode default)
And the body contains an "Edit" button for the new preset (it is custom), which loads `/fragment/prompt-presets/{id}/edit` into `#edit-dialog-body`
```

#### Scenario 9: Create a quantifier preset → the panel shows the new preset

```gherkin
Given a fresh app state
When the client POST /prompt-presets with name="My Quantifier Prompt" and instructions="Quantify this scene." and preset_type="quantifier"
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains the preset name "My Quantifier Prompt"
And the body contains the preview text "Quantify this scene."
```

#### Scenario 10: Create with an invalid preset_type answers non-2xx with the failure

```gherkin
Given a fresh app state
When the client POST /prompt-presets with name="Bad Type" and instructions="Test." and preset_type="invalid"
Then the response is a 400
And the response body is `<div class="error-message">The preset was not saved: Invalid preset type.</div>`
```

#### Scenario 11: Create with a missing required field returns 422

```gherkin
Given a fresh app state
When the client POST /prompt-presets with name="Missing Type" and instructions="Test." and no preset_type
Then the response is 422 Unprocessable Entity
And the response body names the missing field preset_type
And a following GET /screen?parts=prompt-presets does not list "Missing Type"
```

### POST /prompt-presets/{id} — update

#### Scenario 12: Update a preset → the card shows the new name

```gherkin
Given a fresh app state with a seeded custom system preset named "Before"
When the client POST /prompt-presets/{id} with name="After" and instructions="Updated text." and preset_type="system"
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets lists the card of that preset with the new name "After"
And it does not contain the old name "Before"
And it preserves the stored allowed modes (the form omitted them)
And it preserves the stored generation parameters (the form omitted them)
```

#### Scenario 13: Update ignores the form's preset_type and keeps the stored type

```gherkin
Given a fresh app state with a seeded custom system preset
When the client POST /prompt-presets/{id} with name="Updated" and instructions="Updated." and preset_type="quantifier"
Then the response is a 200 with an empty body
And the stored preset still has preset_type "system" and name "Updated"
```

#### Scenario 14: Update a built-in preset returns an error fragment

```gherkin
Given a fresh app state with a seeded built-in system preset
When the client POST /prompt-presets/{default_id} with name="Changed" and instructions="Changed." and preset_type="system"
Then the response is a 400
And the response body is `<div class="error-message">The preset "Changed" was not saved: Cannot edit default presets.</div>`, with the name typed in the form
```

### POST /prompt-presets/{id}/delete — delete

#### Scenario 15: Delete a preset → empty body, and the panel no longer lists it

```gherkin
Given a fresh app state with a seeded custom system preset
When the client POST /prompt-presets/{id}/delete
Then the response is 200
And the response body is empty
And a following GET /screen?parts=prompt-presets does not list the preset
```

#### Scenario 16: Delete a built-in preset returns an error fragment

```gherkin
Given a fresh app state with a seeded built-in system preset
When the client POST /prompt-presets/{default_id}/delete
Then the response is a 400
And the response body is `<div class="error-message">The preset &quot;Default Test System&quot; was not deleted: Cannot delete default presets.</div>`
```

#### Scenario 17: Delete a preset referenced as a mode default answers 400

```gherkin
Given a fresh app state with a custom system preset referenced as the Interactive Fiction bundle's system default
When the client POST /prompt-presets/{id}/delete
Then the response is a 400
And the response body contains "Preset is a mode default; change the default before deleting"
And the preset is not deleted
Given the same app state with a custom Quantifier, Objective check or Impersonate preset referenced only by the Novel bundle's slot of its kind
When the client POST /prompt-presets/{id}/delete
Then the response is a 400
And the response body contains "Preset is a mode default; change the default before deleting"
And the preset is not deleted
```

#### Scenario 18: Delete a preset that an Options slot of a bundle names answers 400

```gherkin
Given a fresh app state with a custom Options preset that is the Options slot of the Interactive Fiction bundle
When the client POST /prompt-presets/{id}/delete
Then the response is a 400
And the response body contains "Preset is a mode default; change the default before deleting"
And the preset is not deleted
```

#### Scenario 19: Delete a preset that a Game uses answers 400 with the count of Games

```gherkin
Given a fresh app state with a custom system preset
And one Game whose system preset is that preset
When the client POST /prompt-presets/{id}/delete
Then the response is a 400
And the response body is `<div class="error-message">The preset &quot;Game Ref&quot; was not deleted: Cannot delete preset used by 1 game.</div>`
When a second Game takes that preset as its system preset
And the client POST /prompt-presets/{id}/delete
Then the response is a 400
And the response body is `<div class="error-message">The preset &quot;Game Ref&quot; was not deleted: Cannot delete preset used by 2 games.</div>`
And the preset is not deleted
```

### POST /prompt-presets/{id}/duplicate — duplicate

#### Scenario 20: Duplicate a preset → the panel shows the copy

```gherkin
Given a fresh app state with a seeded custom system preset named "Original"
When the client POST /prompt-presets/{id}/duplicate
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains the copy name "Original (Copy)"
```

### POST /prompt-presets/{id}/mode-default — Mode default

#### Scenario 21: Make a system preset the Mode default → the panel shows the Mode default badge

```gherkin
Given a fresh app state with a seeded non-default system preset that is not the Novel default
When the client POST /prompt-presets/{id}/mode-default?mode=novel
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains a "Novel default" badge with its tooltip in the system preset's card-badges
And that preset's card does not contain a "Make Novel default" button (it is now the Novel default)
When the client POST /prompt-presets/{id}/mode-default?mode=novel for a custom Quantifier preset
Then the Quantifier slot of the Novel bundle holds that preset's id
And the System slot of the Novel bundle still holds the System preset
```

#### Scenario 22: Make an Interactive Fiction-only preset the Mode default of the IF bundle

```gherkin
Given a fresh app state with a seeded system preset whose allowed Narrator Modes contain only Interactive Fiction
When the client POST /prompt-presets/{id}/mode-default?mode=interactive_fiction
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains an "Interactive Fiction default" badge with its tooltip in that preset's card-badges
And the Interactive Fiction bundle's system slot holds that preset's id
```

#### Scenario 23: Making a preset the Mode default with a missing, unknown, or disallowed Mode answers 400

```gherkin
Given a fresh app state with a seeded system preset named "IF Only" whose allowed Narrator Modes contain only Interactive Fiction and a custom system preset named "Both Modes" allowing both modes
When the client POST /prompt-presets/{if_only_id}/mode-default with mode=novel
Then the response is a 400 with `<div class="error-message">The preset &quot;IF Only&quot; was not made Mode default: Preset not allowed for novel mode.</div>`
When the client POST /prompt-presets/{both_id}/mode-default without a mode parameter and with mode=bogus
Then each response is a 400
And the missing mode response is `<div class="error-message">The preset &quot;Both Modes&quot; was not made Mode default: Narrator mode is required.</div>`
And the unknown mode response is `<div class="error-message">The preset &quot;Both Modes&quot; was not made Mode default: Unknown narrator mode: bogus.</div>`
And neither Mode default bundle changes
```

#### Scenario 24: Panel gates Mode default buttons by allowed Modes

```gherkin
Given a fresh app state with a seeded system preset whose allowed Narrator Modes contain only Interactive Fiction
When the client GET /screen?parts=prompt-presets
Then that preset's card contains a "Make Interactive Fiction default" button
And that preset's card does not contain a "Make Novel default" button
```

#### Scenario 25: Duplicate → edit-form flags → save toggles per-mode Mode default buttons

```gherkin
Given a fresh app state with a system preset whose allowed Narrator Modes are Novel and Interactive Fiction
When the client POST /prompt-presets/{id}/duplicate (the copy carries the source's flags)
And the client GET /fragment/prompt-presets/{copy_id}/edit
Then the edit form renders the allowed_mode_novel and allowed_mode_if checkboxes checked
When the client POST /prompt-presets/{copy_id} with allowed_mode_novel and allowed_mode_if both set
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets has the copy's card with a "Make Interactive Fiction default" button
And it contains a "Make Novel default" button
And storage reports that the copy allows Novel and Interactive Fiction
```

#### Scenario 26: The edit form checks only the modes the preset allows

```gherkin
Given a fresh app state with a system preset that allows only the Novel mode
When the client GET /fragment/prompt-presets/{id}/edit
Then the edit form renders the allowed_mode_novel checkbox checked
And it renders the allowed_mode_if checkbox unchecked
```

### Duplicate names

#### Scenario 27: Creating a preset whose name already exists in its category answers 400

```gherkin
Given a fresh app state with a System preset named "Alpha"
When the client POST /prompt-presets with name "Alpha" and then with a name differing only in case and surrounding space ("  alpha  "), both with preset_type "system"
Then each response is a 400
And each body says a system preset with that name already exists
```

#### Scenario 28: The same name in a different category is allowed

```gherkin
Given a fresh app state with a System preset named "Alpha"
When the client POST /prompt-presets with name "Alpha" and preset_type "quantifier"
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains a Quantifier preset named "Alpha"
```

#### Scenario 29: Editing a preset keeps its own name

```gherkin
Given a fresh app state with a System preset named "Alpha"
When the client POST /prompt-presets/{id} for that preset with the same name "Alpha" and changed instructions
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets lists a preset card named "Alpha" and no error
```

#### Scenario 30: Duplicating the same preset three times yields three distinct copies

```gherkin
Given a fresh app state with a System preset named "Original"
When the client POST /prompt-presets/{id}/duplicate for that preset
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains the copy name "Original (Copy)"
When the client POST /prompt-presets/{id}/duplicate for the same preset again
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains the copy name "Original (Copy 2)"
And it still contains the first copy name "Original (Copy)"
When the client POST /prompt-presets/{id}/duplicate for the same preset a third time
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains the copy name "Original (Copy 3)"
And it still contains the copy name "Original (Copy 2)"
```

#### Scenario 31: Renaming a preset onto a same-category sibling's name answers 400

```gherkin
Given a fresh app state with a System preset named "Alpha"
And a System preset named "Beta"
When the client POST /prompt-presets/{beta_id} with name "Alpha"
Then the response is a 400
And the body names "Alpha" and says a system preset with that name already exists
And the preset named "Beta" is unchanged
```

### Options prompts

#### Scenario 32: The panel renders the Options Prompts section

```gherkin
Given a fresh app state with a seeded Options preset named "Custom Options"
When the client GET /screen?parts=prompt-presets
Then the response is 200
And the body contains an "Options Prompts" heading
And the body contains an "Add Options Prompt Preset" control that loads a form with preset_type "options"
And the body contains one card per seeded Options preset
And that card offers a "Make Novel default" and a "Make Interactive Fiction default" button (one for each Narrator Mode that the preset allows)
```

#### Scenario 33: Making an Options preset a Mode default sets the Options slot of the Mode

```gherkin
Given a fresh app state with a seeded Options preset that allows both Narrator Modes and is the Options slot of neither bundle
When the client POST /prompt-presets/{id}/mode-default?mode=interactive_fiction
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets renders the Options card with the "Interactive Fiction default" badge and hides its "Make Interactive Fiction default" button
And the card still offers "Make Novel default"
And the Options slot of the Interactive Fiction bundle is that preset's id
And the Options slot of the Novel bundle is unchanged
```

### The preset samplers and the Connection limits at a model call

#### Scenario 34: The preset samplers and the Connection's Max output set the calls

```gherkin
Given a Game whose System preset asks for a temperature of 0.3
And whose Quantifier preset asks for a temperature of 0.5
And a Narration Connection whose Max output tokens is 10,000, in a window that leaves room for it
And a Quantifier Connection whose Max output tokens is 9,000
And an Options Connection whose Max output tokens is 8,000
When the client POST /action with command="look"
And the client POST /action with command="/options"
Then the Narrator call carries an output token limit of 10,000 tokens, a temperature of 0.3 and the Game's id
And the Quantifier call carries an output token limit of 9,000 tokens, a temperature of 0.5 and the Game's id
And the Options call carries an output token limit of 8,000 tokens
```

### Create with one mode, and the lists of the panel

#### Scenario 35: A create that checks one mode saves the preset for that mode only

```gherkin
Given a fresh app state
When the client POST /prompt-presets with preset_type="system" and allowed_mode_novel=true only
Then the stored preset allows Novel and not Interactive Fiction
When the client POST /prompt-presets with preset_type="system" and allowed_mode_if=true only
Then the stored preset allows Interactive Fiction and not Novel
When the client POST /prompt-presets with preset_type="system" and both flags true
Then the stored preset allows both modes
When the client POST /prompt-presets with preset_type="system" and no flag
Then the stored preset allows both modes
```

#### Scenario 36: Each list of the panel shows the presets of its own type

```gherkin
Given a created System, Quantifier, Objective check, Impersonate and Options preset, each with its own name
When the client GET /screen?parts=prompt-presets
Then the "System Prompts" section shows the name of the System preset
And the "Quantifier Prompts" section shows the name of the Quantifier preset
And the "Objective Check Prompts" section shows the name of the Objective check preset
And the "Impersonate Prompts" section shows the name of the Impersonate preset
And the "Options Prompts" section shows the name of the Options preset
```

### A Connection with no Max output tokens

#### Scenario 37: A call under a Connection with no Max output tokens asks for the default

```gherkin
Given a Game with a System, a Quantifier and an Options preset
And Connections with no Max output tokens, whose context windows leave room for the default
When the client POST /action with command="look"
And the client POST /action with command="/options"
Then the Narrator, Quantifier and Options calls each carry an output token limit of 32,768 tokens
```

### Active Game usage

#### Scenario 38: Cards show "Used by this Game" for the Initial Game's presets, and omit it with no Initial Game

```gherkin
Given an Initial Game in Novel mode whose System preset is a copy of the Novel default, and a second Game whose System preset is the Novel default
When the client GET /screen?parts=prompt-presets
Then the copy's card carries a "Used by this Game" badge and a "Make Novel default" button
And the Novel default's card carries a "Novel default" badge and a "Built-in" badge, and no "Used by this Game" badge
When the client POST /games/{second}/switch
And the client GET /screen?parts=prompt-presets
Then the Novel default's card carries a "Used by this Game" badge and the copy's card carries none

Given an engine with no Initial Game
When the client GET /screen?parts=prompt-presets
Then no card carries a "Used by this Game" badge
```

### System preset response length

#### Scenario 39: Prompt preset dialogs show Response Length for System presets only

```gherkin
Given a fresh app state with editable and default presets of each type
When the client GET /fragment/prompt-presets/new?type={type} for system, quantifier, objective_check, impersonate, and options
Then only the System Add form includes a response_length select with flexible selected by default
When the client GET /fragment/prompt-presets/{id}/edit for a System preset whose text includes "{{response_length}}" and whose response_length is "moderate", and for a Quantifier preset
Then the System edit form selects "moderate" in response_length and the Quantifier edit form omits response_length
When the client GET /fragment/prompt-presets/{id}/view for that System preset and for a Quantifier preset
Then the System view form displays Response Length and its value, and the Quantifier view form omits it
Given a System preset whose text lacks "{{response_length}}"
When the client GET /fragment/prompt-presets/{id}/edit and /fragment/prompt-presets/{id}/view for that preset
Then both forms show "Set by the preset text" in place of the Response Length control and value
```

#### Scenario 40: Create, duplicate, and update preserve or change a System preset's response length

```gherkin
Given a fresh app state
When the client POST /prompt-presets with name="Short Story", preset_type="system", output_format="Length: {{response_length}}", and response_length="short"
Then the response is 200 with an empty body
And the edit form for "Short Story" selects "short" in response_length
When the client POST /prompt-presets/{id}/duplicate for "Short Story"
Then the copy's edit form still selects "short" in response_length
When the client POST /prompt-presets/{copy_id} with name="Long Story", preset_type="system", output_format="Length: {{response_length}}", and response_length="long"
Then the copy's edit form selects "long" in response_length
When the client POST /prompt-presets/{copy_id} with name="Long Story Kept", preset_type="system", output_format="Length: {{response_length}}", and no response_length field
Then the copy's edit form still selects "long" in response_length
```

#### Scenario 41: Unknown or non-System response length is rejected with 400

```gherkin
Given a fresh app state with an editable System preset and an editable Quantifier preset
When the client POST /prompt-presets with preset_type="system" and response_length="bogus"
Then the response is 400 and no preset is created
When the client POST /prompt-presets/{system_id} with response_length="bogus"
Then the response is 400 and the System preset stays unchanged
When the client POST /prompt-presets with preset_type="quantifier" and response_length="short"
Then the response is 400 and no preset is created
When the client POST /prompt-presets/{quantifier_id} with response_length="short"
Then the response is 400 and the Quantifier preset stays unchanged
```

#### Scenario 42: System preset response length renders into Narrator prompts when the placeholder is present

```gherkin
Given a Game whose System preset output format contains "{{response_length}}"
When the preset sets each response length (unset, flexible, short, moderate, long) and the client POST /action with command="look"
Then the Narrator model call carries that choice's exact response length text
When the Game's System preset sets response length "short" but its output format omits "{{response_length}}"
And the client POST /action with command="look"
Then the Narrator model call carries neither "{{response_length}}" nor the Short instruction
When the client POST /action with command="/impersonate"
Then the Impersonate model call carries neither "{{response_length}}" nor the Short instruction
```

### The window clamps the output of every call

#### Scenario 43: Each call asks for no more than the room its own prompt leaves in the window

```gherkin
Given Connections with no Max output tokens, whose context window is smaller than the default of 32,768 tokens
When the client POST /action with command="look"
And the client POST /action with command="/options"
Then the Narrator, Quantifier and Options calls each carry an output token limit under 32,768 tokens
And for each call, its prompt, its output token limit and the safety margin together fit the window
```

### Clearing Allowed Modes checkboxes

#### Scenario 44: Clearing both Allowed Modes checkboxes on Create or Edit answers 400 without changing presets

```gherkin
Given a fresh app state with a seeded custom system preset named "Kept" that allows only Novel
When the client POST /prompt-presets with name="No Modes", preset_type="system", and allowed_modes_present=true with both Allowed Modes checkboxes cleared
Then the response is a 400 with `<div class="error-message">The preset &quot;No Modes&quot; was not saved: Choose at least one mode.</div>`
And no preset named "No Modes" is stored
When the client POST /prompt-presets/{id} for "Kept" with name="Kept", preset_type="system", and allowed_modes_present=true with both Allowed Modes checkboxes cleared
Then the response is a 400 with `<div class="error-message">The preset &quot;Kept&quot; was not saved: Choose at least one mode.</div>`
And "Kept" still allows Novel
```

### Deleting a preset named by a World

#### Scenario 45: Deleting a preset that a World names is refused as a World use

```gherkin
Given a World whose system_preset names a System preset "Named", and a Game of that World
When the client POST /prompt-presets/{id}/delete for "Named"
Then the response is a 400 with `<div class="error-message">The preset &quot;Named&quot; was not deleted: Cannot delete preset used by 1 World.</div>`
And "Named" is still stored
```

#### Scenario 46: Saving a preset that a World names without the World's Narrator Mode is refused

```gherkin
Given a World in Novel mode whose system_preset names a System preset "Named" allowing Novel
When the client POST /prompt-presets/{id} for "Named" with the Interactive Fiction Allowed Mode and Novel cleared
Then the response is a 400 whose first line starts with `The preset "Named" was not saved:` and says the preset is in use for novel mode
And "Named" is still stored with its original instructions and allowed Modes
```

### System preset speaker markup

#### Scenario 47: System preset dialogs, create, duplicate, and update handle speaker markup while non-System presets reject it

```gherkin
Given a fresh app state with editable and built-in presets of each type
When the client GET /fragment/prompt-presets/new?type={type} for system, quantifier, objective_check, impersonate, and options
Then only the System add form includes a speaker_markup checkbox (unchecked by default) and speaker_markup_present
When the client POST /prompt-presets with name="Speaker Sys", preset_type="system", and speaker_markup="true"
Then the response is 200 with an empty body
And the edit and view forms for "Speaker Sys" show Speaker Markup enabled
When the client POST /prompt-presets/{id}/duplicate for "Speaker Sys"
Then the copy's edit form still has speaker_markup checked
When the client POST /prompt-presets/{copy_id} with name="Speaker Sys Kept" and no speaker_markup or speaker_markup_present field
Then the copy's edit form still has speaker_markup checked
When the client POST /prompt-presets/{copy_id} with name="Speaker Sys Off" and speaker_markup_present="true" without speaker_markup
Then the copy's edit form has speaker_markup unchecked
And the Quantifier edit and view forms omit speaker_markup
When the client POST /prompt-presets with preset_type="quantifier" and speaker_markup="true"
Or POST /prompt-presets/{quantifier_id} with speaker_markup="true"
Then each response is 400 and no Quantifier preset enables speaker markup
```
