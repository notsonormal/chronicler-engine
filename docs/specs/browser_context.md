# Feature Spec: Browser Context

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Opening Context shows the ordered window bar, companion meters, forecast notice, and Edit buttons on Character and Persona rows only

```gherkin
Given an active Game on the dashboard
When the player opens the Context tab
Then the Context panel shows the forecast notice noting that sizes are estimates and what the next Action can change
And the Context window bar displays Characters & Persona, Lore, Objectives, Story memory, Messages, World & State, and Instructions in order alongside Free and Reserved for reply
And the Not in prompt button appears beside the bar with its count
And the History space and Story memory companion meters show used, budget, and left estimated token counts alongside their descriptions
And Character and Persona rows in Next prompt show Edit buttons opening the edit dialog, while the Context panel holds no inline input, save, filter, search, or item turn-off/spoiler toggle controls (and Last prompt sent shows no Edit buttons)
```

#### Scenario 2: Clicking window segments switches the slice list and expanding a row shows read-only structured fields

```gherkin
Given an active Game with an applied Engine Card change on a Character and keyed Material loaded by an Objective
When the player opens the Context tab
Then clicking each slice segment in the Context window bar shows only that slice's item list
And expanding a Character row reveals read-only structured fields with the Engine Card change highlighted
```

#### Scenario 3: Not in prompt groups excluded items with a reason on every line

```gherkin
Given an active Game with unloaded keyed Lore, an absent keyed Character, and a waiting Objective
When the player opens the Context tab and clicks Not in prompt
Then excluded items are grouped by type
And every excluded item states why it is not in the prompt
```

#### Scenario 4: An overflowing prompt opens Context and names the oversized part

```gherkin
Given an active Game whose prompt exceeds its Connection's input limit
When the player opens the Context tab
Then Context opens with the overflow callout naming the oversized slice
And that slice's segment and panel mark it as too large
```

#### Scenario 5: Screen refreshes keep the selected slice and open disclosures while switching Games resets them

```gherkin
Given the Context tab is open with a non-default slice selected and an item disclosure expanded
When a screen refresh runs for the same Game
Then the selected slice stays active and the item disclosure stays open
When this tab switches to a second saved Game
Then the Context panel displays the second Game's data
And the selected slice resets to Characters & Persona and disclosures reset closed
```

#### Scenario 6: Per-tab Context isolation and responsive layout at desktop, tablet, and phone widths

```gherkin
Given two saved Games G1 and G2 open in two tabs
When each tab opens the Context tab
Then each tab renders only its own Game's Display name and Context items
And at 1280px, 768px, and 375px viewport widths the Context panel fits without horizontal page overflow
```

#### Scenario 7: Switching between Next prompt and Last prompt sent displays call metadata and resets slices

```gherkin
Given a Game with a Narration reply linked to an LLM call carrying provider token counts
When the player opens the Context tab and switches to Last prompt sent
Then the Context tab loads the Last prompt sent from the server
And the Context panel displays the call's provider, model, timestamp, and provider token counts alongside the seven category segments
And switching between Next prompt and Last prompt sent resets the selected slice to Characters & Persona and closes open disclosures
```

#### Scenario 8: Changing a Character card after a call keeps the old text in Last prompt sent and marks Changed since call

```gherkin
Given a Game with a Narration reply linked to an LLM call
When the player changes a Character card via a Player change
And opens Context in Last prompt sent mode
Then Last prompt sent still shows the old Character card text and marks that item as "Changed since call"
And Next prompt shows the updated Character card text
```

#### Scenario 9: Retry and switching back to Swipe 0 shows Swipe 0's sent prompt

```gherkin
Given a Game with a Narration Message having Swipe 0 and a Retry Swipe 1
When the player switches back to Swipe 0 and views Context in Last prompt sent mode
Then Last prompt sent displays the prompt that wrote Swipe 0 rather than Swipe 1
```

#### Scenario 10: Edited replies show the linked call with an edited notice in Last prompt sent

```gherkin
Given a Game whose last Narration reply was edited by the player after generation
When the player views Context in Last prompt sent mode
Then Last prompt sent still shows the call's prompt and displays a notice that the reply text was edited after the call
```

#### Scenario 11: Prompt storing off shows part names and sizes in Last prompt sent without prompt text

```gherkin
Given a Game whose last Narration ran with Stop storing prompts enabled
When the player views Context in Last prompt sent mode
Then Last prompt sent shows the seven slices with part names and byte and token sizes, hides all prompt text, and explains why prompt text is absent
```

#### Scenario 12: Switching Games resets Last prompt sent back to Next prompt

```gherkin
Given two saved Games and the Context tab open in Last prompt sent mode
When the player switches to the second Game
Then the Context tab goes back to Next prompt
```

#### Scenario 13: Missing Narrator Connection still renders editable Character and Persona cards below the failure notice

```gherkin
Given an active Game whose Narrator Connection is missing while its World and Persona are readable
When the player opens the Context tab
Then the failure notice for the missing Connection appears above the Characters & Persona section
And the Persona and Character Edit buttons stay visible and open the per-Game card edit dialog
```
