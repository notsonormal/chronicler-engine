# Feature Spec: Browser LLM Messages

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: A new LLM message appears after any number of opens and closes

```gherkin
Given the LLM Messages panel shows an LLM attempt
When the client opens its record and closes it, twice
Then each time the edit dialog shows the full record of that attempt
When the client opens the record again
And a new LLM message is recorded while the record stays open
Then the panel shows the new LLM message without a reload of the page
And the open record does not change
```

#### Scenario 2: The Game filter switches between Games and "All Games", and rows show their call kind

```gherkin
Given the LLM Messages panel has attempts for the active Game, a second saved Game and an attempt whose Game was deleted, each with a call kind
When the client opens the LLM Messages tab
Then the Game dropdown defaults to the active Game
And the panel shows only the active Game's attempts, each with its call kind
When the client chooses the second Game in the Game dropdown
Then the panel shows only the second Game's attempts, each with its call kind
When the client chooses "All Games" in the Game dropdown
Then the panel shows the attempts of the active Game, the second Game and the attempt whose Game was deleted, each with its call kind
When this tab switches to the second Game
Then the Game dropdown resets to the second Game
```

#### Scenario 3: The LLM Messages tab shows the non-storage notice when and only when Stop storing prompts is on

```gherkin
Given the dashboard is loaded with Stop storing prompts off
When the client opens the LLM Messages tab
Then the non-storage notice is not visible
When the client opens Settings, opens Prompt Storage, and turns Stop storing prompts on
And returns to the LLM Messages tab
Then the non-storage notice is visible, stating that prompts and replies are not stored and that the story itself is still stored
When the client turns Stop storing prompts off in Settings
And returns to the LLM Messages tab
Then the non-storage notice is not visible
```
