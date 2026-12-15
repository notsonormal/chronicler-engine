# Feature Spec: Prompt Presets

Endpoints:
- `GET /screen?parts=prompt-presets`
- `GET /fragment/prompt-presets/new?type={type}`
- `GET /fragment/prompt-presets/{id}/edit`
- `GET /fragment/prompt-presets/{id}/view`
- `POST /prompt-presets`
- `POST /prompt-presets/{id}`
- `POST /prompt-presets/{id}/activate`
- `POST /prompt-presets/{id}/delete`
- `POST /prompt-presets/{id}/duplicate`

The Prompt Presets panel is a part of the screen (`prompt-presets`). Its fragment carries no root element of its own. Each preset
card carries a stable id (`preset-card-{id}`), so a load keeps the cards it does
not change. The panel holds no form that waits for a Save.

The Add control of each
type, and the Edit and View controls of a card, load a form into the edit dialog
(`#edit-dialog-body`). The root of each such form (`data-dialog-form`) carries the
title of the dialog (`edit-dialog-title`). A form fragment that cannot open answers a
non-2xx error fragment, which the page shows in the notice place.

A create, an update, a delete, a duplicate and an activate answer nothing on
success: an empty 200. An invalid value answers a 400 error fragment, and a failure a
500 error fragment. The page shows the report of a request in the notice place, or in the
form that holds the typed input. The change reaches the screen when the panel loads.

## Scenarios

### Panel

#### Scenario 21.1: Panel renders the full surface

```gherkin
Given a fresh app state seeded with at least one default system preset and one default quantifier preset
When the client GET /screen?parts=prompt-presets
Then the response is 200
And the response body repeats no `prompt-presets-panel` root of its own
And the body contains an "System Prompts" heading
And the body contains an "Quantifier Prompts" heading
And the body contains one preset-card per seeded system preset (with a stable id, name and "Default" badge)
And the body contains one preset-card per seeded quantifier preset (with name and "Default" badge)
And the body contains an "Add System Prompt Preset" control
And the body contains an "Add Quantifier Prompt Preset" control
And the body contains an "Impersonate Prompts" heading
And the body contains an "Add Impersonate Prompt Preset" control
And the body holds no form and no textarea
```

#### Scenario 21.28: Each Add control opens the dialog

```gherkin
Given a fresh app state
When the client GET /screen?parts=prompt-presets
Then the response is 200
And each category has an Add control that loads `/fragment/prompt-presets/new?type={type}` into `#edit-dialog-body`
And the panel holds no disclosure
```

#### Scenario 21.42: The Add form is a dialog fragment for its type

```gherkin
Given a fresh app state
When the client GET /fragment/prompt-presets/new?type={type} for each of system, quantifier, impersonate and options
Then the response is 200
And the body is a dialog form (`data-dialog-form`) with the title `edit-dialog-title`
And the form posts to /prompt-presets and carries a hidden input named preset_type with that type
And the form has inputs named name, role, instructions and output_format
And the form has an input named writing_style for every type except quantifier
And the form has an error slot for that type and a Cancel control that closes the dialog
```

#### Scenario 21.43: The Add form of an unknown type answers 400

```gherkin
Given a fresh app state
When the client GET /fragment/prompt-presets/new?type=bogus
Then the response is a 400
And the response body is `<div class="error-message">The form was not opened: Invalid preset type.</div>`
```

### GET /fragment/prompt-presets/{id}/edit — edit form

#### Scenario 21.4: Edit form returns a populated form for a non-default preset

```gherkin
Given a fresh app state with a seeded non-default system preset named "Editable"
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

#### Scenario 21.6: Edit form for a default preset answers 400

```gherkin
Given a fresh app state with a seeded default system preset
When the client GET /fragment/prompt-presets/{default_id}/edit
Then the response is a 400
And the response body is `<div class="error-message">The form was not opened: Cannot edit default presets.</div>`
```

### GET /fragment/prompt-presets/{id}/view — view form

#### Scenario 21.7: View form returns a read-only form

```gherkin
Given a fresh app state with a seeded default system preset named "Viewer"
When the client GET /fragment/prompt-presets/{id}/view for that preset's id
Then the response is 200
And the response body contains a `preset-form view-form` root that is a dialog form (`data-dialog-form`), with the title `edit-dialog-title` "View {name}"
And the body contains the preset name "Viewer"
And the body contains read-only fields for Role, Instructions, Writing Style, Output Format
And the body contains a "Close" button that closes the dialog
```

### POST /prompt-presets — create

#### Scenario 21.9: Create a system preset → the panel shows the new preset

```gherkin
Given a fresh app state
When the client POST /prompt-presets with name="My System Prompt" and instructions="You are a test narrator." and preset_type="system"
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains the preset name "My System Prompt"
And the body contains the preview text "You are a test narrator."
And the body contains a "Set Active" button for the new preset (it is not active)
And the body contains an "Edit" button for the new preset (it is not default)
```

#### Scenario 21.10: Create a quantifier preset → the panel shows the new preset

```gherkin
Given a fresh app state
When the client POST /prompt-presets with name="My Quantifier Prompt" and instructions="Quantify this scene." and preset_type="quantifier"
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains the preset name "My Quantifier Prompt"
And the body contains the preview text "Quantify this scene."
```

#### Scenario 21.11: Create with an invalid preset_type answers non-2xx with the failure

```gherkin
Given a fresh app state
When the client POST /prompt-presets with name="Bad Type" and instructions="Test." and preset_type="invalid"
Then the response is a 400
And the response body is `<div class="error-message">The preset was not saved: Invalid preset type.</div>`
```

#### Scenario 21.12: Create with a missing required field returns 422

```gherkin
Given a fresh app state
When the client POST /prompt-presets with name="Missing Type" and instructions="Test." and no preset_type
Then the response is 422 Unprocessable Entity
And the response body names the missing field preset_type
And a following GET /screen?parts=prompt-presets does not list "Missing Type"
```

### POST /prompt-presets/{id} — update

#### Scenario 21.14: Update a preset → the card shows the new name

```gherkin
Given a fresh app state with a seeded non-default system preset named "Before"
When the client POST /prompt-presets/{id} with name="After" and instructions="Updated text." and preset_type="system"
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets lists the card of that preset with the new name "After"
And it does not contain the old name "Before"
And it preserves the stored allowed modes (the form omitted them)
And it preserves the stored generation parameters (the form omitted them)
```

#### Scenario 21.16: Update ignores the form's preset_type and keeps the stored type

```gherkin
Given a fresh app state with a seeded non-default system preset
When the client POST /prompt-presets/{id} with name="Updated" and instructions="Updated." and preset_type="quantifier"
Then the response is a 200 with an empty body
And the stored preset still has preset_type "system" and name "Updated"
```

#### Scenario 21.17: Update a default preset returns an error fragment

```gherkin
Given a fresh app state with a seeded default system preset
When the client POST /prompt-presets/{default_id} with name="Changed" and instructions="Changed." and preset_type="system"
Then the response is a 400
And the response body is `<div class="error-message">The preset "Changed" was not saved: Cannot edit default presets.</div>`, with the name typed in the form
```

### POST /prompt-presets/{id}/delete — delete

#### Scenario 21.18: Delete a preset → empty body, and the panel no longer lists it

```gherkin
Given a fresh app state with a seeded non-default system preset
When the client POST /prompt-presets/{id}/delete
Then the response is 200
And the response body is empty
And a following GET /screen?parts=prompt-presets does not list the preset
```

#### Scenario 21.20: Delete a default preset returns an error fragment

```gherkin
Given a fresh app state with a seeded default system preset
When the client POST /prompt-presets/{default_id}/delete
Then the response is a 400
And the response body is `<div class="error-message">The preset &quot;Default Test System&quot; was not deleted: Cannot delete default presets.</div>`
```

#### Scenario 21.37: Delete a preset referenced as a mode default answers 400

A bundle names a preset in its system, Quantifier, Impersonate or Options slot. Each slot protects its preset.

```gherkin
Given a fresh app state with a non-default system preset referenced as the Interactive Fiction bundle's system default
When the client POST /prompt-presets/{id}/delete
Then the response is a 400
And the response body contains "Preset is a mode default; change the default before deleting"
And the preset is not deleted
Given the same app state with a non-default Quantifier or Impersonate preset referenced only by the Novel bundle's slot of its kind
When the client POST /prompt-presets/{id}/delete
Then the response is a 400
And the response body contains "Preset is a mode default; change the default before deleting"
And the preset is not deleted
```

#### Scenario 21.38: Delete a preset that an Options slot of a bundle names answers 400

```gherkin
Given a fresh app state with a non-default Options preset that is the Options slot of the Interactive Fiction bundle
When the client POST /prompt-presets/{id}/delete
Then the response is a 400
And the response body contains "Preset is a mode default; change the default before deleting"
And the preset is not deleted
```

#### Scenario 21.40: Delete a preset that a Game uses answers 400 with the count of Games

```gherkin
Given a fresh app state with a non-default system preset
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

#### Scenario 21.21: Duplicate a preset → the panel shows the copy

```gherkin
Given a fresh app state with a seeded non-default system preset named "Original"
When the client POST /prompt-presets/{id}/duplicate
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains the copy name "Original (Copy)"
```

### POST /prompt-presets/{id}/activate — activate

#### Scenario 21.23: Activate a system preset → the panel shows an Active badge

```gherkin
Given a fresh app state with a seeded non-default system preset that is not the active system preset
When the client POST /prompt-presets/{id}/activate?mode=novel
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains an "Active · Novel" badge in the system preset's card-badges
And that preset's card does not contain a "Set Active (Novel)" button (it is now active for the Novel bundle)
```

Activating a quantifier preset follows the same shape, writing to the
quantifier slot instead of the system slot. Not enumerated as a
separate scenario. This one covers the shape.

Activation is per narrator mode: the `mode` query parameter selects the
bundle the preset becomes active in (absent or invalid falls back to
`novel`). Each card renders one activation button per allowed mode,
gated by the preset's allowed_modes and hidden for the bundle the
preset already leads.

#### Scenario 21.25: Activate an Interactive Fiction-only preset for the IF bundle

```gherkin
Given a fresh app state with a seeded system preset whose allowed_modes is ["interactive_fiction"]
When the client POST /prompt-presets/{id}/activate?mode=interactive_fiction
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains an "Active · Interactive Fiction" badge in that preset's card-badges
And the Interactive Fiction bundle's system slot holds that preset's id
```

#### Scenario 21.49: Activating a Narrator Mode-restricted preset without a matching mode answers 400

```gherkin
Given a fresh app state with a seeded system preset named "IF Only" whose allowed Narrator Modes contain only Interactive Fiction
When the client POST /prompt-presets/{id}/activate without a mode parameter
Then the response is a 400 with `<div class="error-message">The preset &quot;IF Only&quot; was not activated: Preset not allowed for novel mode.</div>`
```

#### Scenario 21.26: Panel gates activation buttons by allowed_modes

```gherkin
Given a fresh app state with a seeded system preset whose allowed_modes is ["interactive_fiction"]
When the client GET /screen?parts=prompt-presets
Then that preset's card contains a "Set Active (Interactive Fiction)" button
And that preset's card does not contain a "Set Active (Novel)" button
```

#### Scenario 21.27: Duplicate → edit-form flags → save toggles per-mode activation

```gherkin
Given a fresh app state with a system preset whose allowed_modes are ["novel", "interactive_fiction"]
When the client POST /prompt-presets/{id}/duplicate (the copy carries the source's flags)
And the client GET /fragment/prompt-presets/{copy_id}/edit
Then the edit form renders the allowed_mode_novel and allowed_mode_if checkboxes checked
When the client POST /prompt-presets/{copy_id} with allowed_mode_novel and allowed_mode_if both set
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets has the copy's card with a "Set Active (Interactive Fiction)" button
And it contains a "Set Active (Novel)" button
And storage reports the copy's allowed_modes as ["novel", "interactive_fiction"]
```

#### Scenario 21.45: The edit form checks only the modes the preset allows

```gherkin
Given a fresh app state with a system preset that allows only the Novel mode
When the client GET /fragment/prompt-presets/{id}/edit
Then the edit form renders the allowed_mode_novel checkbox checked
And it renders the allowed_mode_if checkbox unchecked
```

### Duplicate names

#### Scenario 21.29: Creating a preset whose name already exists in its category answers 400

```gherkin
Given a fresh app state with a System preset named "Alpha"
When the client POST /prompt-presets with name "Alpha" and then with a name differing only in case and surrounding space ("  alpha  "), both with preset_type "system"
Then each response is a 400
And each body says a system preset with that name already exists
```

#### Scenario 21.31: The same name in a different category is allowed

```gherkin
Given a fresh app state with a System preset named "Alpha"
When the client POST /prompt-presets with name "Alpha" and preset_type "quantifier"
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains a Quantifier preset named "Alpha"
```

#### Scenario 21.32: Editing a preset keeps its own name

```gherkin
Given a fresh app state with a System preset named "Alpha"
When the client POST /prompt-presets/{id} for that preset with the same name "Alpha" and changed instructions
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets lists a preset card named "Alpha" and no error
```

#### Scenario 21.33: Duplicating the same preset twice yields two distinct copies

```gherkin
Given a fresh app state with a System preset named "Original"
When the client POST /prompt-presets/{id}/duplicate for that preset
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains the copy name "Original (Copy)"
When the client POST /prompt-presets/{id}/duplicate for the same preset again
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets contains the copy name "Original (Copy 2)"
And it still contains the first copy name "Original (Copy)"
```

#### Scenario 21.34: Renaming a preset onto a same-category sibling's name answers 400

```gherkin
Given a fresh app state with a System preset named "Alpha"
And a System preset named "Beta"
When the client POST /prompt-presets/{beta_id} with name "Alpha"
Then the response is a 400
And the body names "Alpha" and says a system preset with that name already exists
And the preset named "Beta" is unchanged
```

### Options prompts

Each Mode's `ModePresetBundle` has an Options slot, like the slots of the
other three types. A new Game takes its Options preset
from the bundle of its Mode.

The panel's Options section works like the Impersonate section. A card shows
an Active badge for each Mode whose slot names it. It offers a Set Active
button for each other Mode that the preset allows. Activating one writes the
Options slot of the bundle of that Mode.

A Game keeps the Options preset that it chose. The Game settings form changes
the Options selection with the Narrator Mode, as it does for the other three
selects.

#### Scenario 21.35: The panel renders the Options Prompts section

```gherkin
Given a fresh app state with a seeded Options preset named "Custom Options"
When the client GET /screen?parts=prompt-presets
Then the response is 200
And the body contains an "Options Prompts" heading
And the body contains an "Add Options Prompt Preset" toggle whose form posts preset_type "options"
And the body contains one card per seeded Options preset
And that card offers a "Set Active" button for each Narrator Mode that the preset allows
```

#### Scenario 21.36: Activating an Options preset sets the Options slot of the Mode

```gherkin
Given a fresh app state with a seeded Options preset that allows both Narrator Modes and is the Options slot of neither bundle
When the client POST /prompt-presets/{id}/activate?mode=interactive_fiction
Then the response is a 200 with an empty body
And a following GET /screen?parts=prompt-presets renders the Options card with the "Active · Interactive Fiction" badge and hides its "Set Active (Interactive Fiction)" button
And the card still offers "Set Active (Novel)"
And the Options slot of the Interactive Fiction bundle is that preset's id
And the Options slot of the Novel bundle is unchanged
```

### The preset parameters at a model call

A preset's output token limit and temperature reach the model call that the Job
makes. A Connection's ceiling lowers the output token limit when the preset asks
for more. Each slot reads the preset of its own kind and the Connection of its
own kind.

#### Scenario 21.44: The preset parameters and the Connection ceilings set the calls

```gherkin
Given a Game whose System preset asks for an output token limit of 900 tokens and a temperature of 0.3
And whose Quantifier preset asks for an output token limit of 900 tokens and a temperature of 0.5
And a Narration Connection whose ceiling is 700 tokens
And a Quantifier Connection whose ceiling is 600 tokens
And an Options Connection whose ceiling is 500 tokens
When the client POST /action with command="look"
And the client POST /action with command="/options"
Then the Narrator call carries an output token limit of 700 tokens, a temperature of 0.3 and the Game's id
And the Quantifier call carries an output token limit of 600 tokens, a temperature of 0.5 and the Game's id
And the Options call carries an output token limit of 500 tokens
```

### Create with one mode, and the four lists of the panel

#### Scenario 21.46: A create that checks one mode saves the preset for that mode only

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

#### Scenario 21.47: Each list of the panel shows the presets of its own type

```gherkin
Given a created System, Quantifier, Impersonate and Options preset, each with its own name
When the client GET /screen?parts=prompt-presets
Then the "System Prompts" section shows the name of the System preset
And the "Quantifier Prompts" section shows the name of the Quantifier preset
And the "Impersonate Prompts" section shows the name of the Impersonate preset
And the "Options Prompts" section shows the name of the Options preset
```

### A preset with no output token limit

A preset that sets no output token limit leaves its call to ask for the default of the preset type.

#### Scenario 21.48: A call whose preset sets no output token limit asks for the default of its preset type

```gherkin
Given a Game whose System, Quantifier and Options presets set no output token limit
And Connections with no ceiling, whose context windows leave room for the defaults
When the client POST /action with command="look"
And the client POST /action with command="/options"
Then the Narrator call carries the default output token limit of the System preset type
And the Quantifier call carries the default output token limit of the Quantifier preset type
And the Options call carries the default output token limit of the Options preset type
```

### System preset response length

A System preset carries an optional Response Length setting (`flexible`, `short`, `moderate`, or `long`). When unset, it defaults to `flexible`. Only System presets show or accept it. When a System preset's text includes `{{response_length}}`, Narrator calls substitute that choice's instruction.

#### Scenario 21.50: Prompt preset dialogs show Response Length for System presets only

```gherkin
Given a fresh app state with editable and default presets of each type
When the client GET /fragment/prompt-presets/new?type={type} for system, quantifier, impersonate and options
Then only the System Add form includes a response_length select with flexible selected by default
When the client GET /fragment/prompt-presets/{id}/edit for a System preset with response_length "moderate" and for a Quantifier preset
Then the System edit form selects "moderate" in response_length and the Quantifier edit form omits response_length
When the client GET /fragment/prompt-presets/{id}/view for a System preset and for a Quantifier preset
Then the System view form displays Response Length and its value, and the Quantifier view form omits it
```

#### Scenario 21.51: Create, duplicate, and update preserve or change a System preset's response length

```gherkin
Given a fresh app state
When the client POST /prompt-presets with name="Short Story", preset_type="system", and response_length="short"
Then the response is 200 with an empty body
And the edit form for "Short Story" selects "short" in response_length
When the client POST /prompt-presets/{id}/duplicate for "Short Story"
Then the copy's edit form still selects "short" in response_length
When the client POST /prompt-presets/{copy_id} with name="Long Story", preset_type="system", and response_length="long"
Then the copy's edit form selects "long" in response_length
When the client POST /prompt-presets/{copy_id} with name="Long Story Kept", preset_type="system", and no response_length field
Then the copy's edit form still selects "long" in response_length
```

#### Scenario 21.52: Unknown or non-System response length is rejected with 400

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

#### Scenario 21.53: System preset response length renders into Narrator prompts when the placeholder is present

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
