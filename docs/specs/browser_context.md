# Feature Spec: Browser Context

Endpoint: browser DOM.

The **Context** tab sits beside the Game tab and loads the `context` screen part (`docs/specs/context.md`). It displays a read-only forecast of the next narrator prompt for the tab's active Game.

## Scenarios

#### Scenario 1: Opening Context shows the ordered window bar, companion meters, and forecast notice with no edit or filter controls

```gherkin
Given an active Game on the dashboard
When the player opens the Context tab
Then the Context panel shows the forecast notice noting that sizes are estimates and what the next Action can change
And the Context window bar displays Characters & Persona, Lore, Objectives, Story memory, Messages, Notes, and Instructions in order alongside Free and Kept for reply
And the Not in prompt button appears beside the bar with its count
And the History space and Story memory companion meters show used, budget, and left estimated token counts
And the Context panel holds no edit, save, filter, search, or toggle controls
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
