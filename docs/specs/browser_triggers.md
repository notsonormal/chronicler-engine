# Feature Spec: Browser Triggers

Endpoint: browser DOM.

## Scenarios

#### Scenario 52.1: Creating, editing, reordering, and deleting a Trigger from the Worlds tab updates the tree and preview

```gherkin
Given the Worlds tab is open and the client selects the Triggers group of the test World
When the client activates New Trigger and types the name "Merchant Warning"
Then the key field fills with "merchant_warning"
When the client selects a Character, condition, Room, repeat state, and direction, and submits
Then the edit dialog closes and "Merchant Warning" appears in the tree and Triggers preview
When the client opens Edit for "Merchant Warning"
Then the key field is read-only
When the client sets the condition to "fewer than" 0 times and submits
Then the edit dialog stays open with an inline error and keeps the typed inputs
When the client changes the condition to "at least" 1 times and submits
Then the edit dialog closes and the preview shows the updated condition
When the client activates Move up on "Merchant Warning" in the Triggers preview
Then "Merchant Warning" moves before the previous Trigger and its Move up control becomes disabled at position 1
When the client selects "Merchant Warning" in the tree, activates Delete, and confirms
Then "Merchant Warning" leaves the tree and the preview falls back to the World
```

#### Scenario 52.2: Typing a Trigger name auto-fills the key until the author edits it

```gherkin
Given the New Trigger dialog is open
When the author types a name with accents
Then the key field strips accents and fills a lowercase underscore slug
When the author types a name starting with digits
Then the key field strips leading non-letters and stays empty when no letter follows
When the author types a name longer than 64 characters
Then the key field caps the slug at 64 characters without a trailing underscore
When the author edits the key field manually and then changes the name
Then the key field keeps the edited key
```
