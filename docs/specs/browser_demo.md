# Feature Spec: Browser Public Demo

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Privacy notice gates the first Action in demo mode, remembers acknowledgement, and skips already-played Games

```gherkin
Given the dashboard is loaded in public demo mode for a fresh Game
Then #demo-privacy-notice is visible above the Action area with no horizontal overflow at desktop, tablet, and phone widths
And #demo-privacy-notice states that saves stay in this browser, the server holds the open Game in memory, and prompts are sent to OpenRouter
And #demo-privacy-notice links to OpenRouter Terms of Service and Privacy Policy with target="_blank"
And #command-input and #submit-btn are disabled and submitting #command-form sends no request
When the player activates #demo-privacy-ack with the keyboard
Then #demo-privacy-notice is removed
And #command-input is enabled and focused
When the page reloads
Then #demo-privacy-notice remains hidden
When the player sends an Action and the browser restores from synced IndexedDB after clearing localStorage
Then #demo-privacy-notice is not shown for the already-played Game
```

#### Scenario 2: Settings in demo mode shows the locked demo Connection read-only, hides Text Check, and restricts Add Connection

```gherkin
Given the dashboard is loaded in public demo mode
When the player opens Settings
Then the Text Check sub-tab and panel are absent
And the locked demo Connection row shows its name, provider, model, and locked badge without Edit or Delete buttons
When the player opens Add Connection
Then only OpenRouter and OpenCode Go appear in the provider list
And the API key input is required with a browser-storage key note
And custom Base URL editing is hidden with a standard-address note
```

#### Scenario 3: Daily demo budget exhaustion shows the budget notice only for the locked demo Connection

```gherkin
Given the dashboard is loaded in public demo mode and the privacy notice is acknowledged
When OpenRouter answers 402 or 403 "Key limit exceeded" for the locked demo Connection
Then #demo-budget-banner is visible above the Action area at desktop, tablet, and phone widths
And #demo-budget-banner states that today's demo budget has been used up and offers "Add your own key" and "come back tomorrow"
When the player clicks "Add your own key"
Then the dashboard switches to the Settings tab on the Connections sub-tab
When the player adds their own OpenRouter Connection, assigns Narrator and Quantifier to it, returns to the Game tab, and sends Actions that receive 402 and 403 "Key limit exceeded"
Then #status-display shows the visitor key failure lines
And #demo-budget-banner is not shown
```

#### Scenario 4: Non-demo sqlite mode omits demo privacy notice, locked badge, and demo budget banner while keeping Text Check

```gherkin
Given the dashboard is loaded in sqlite storage mode without demo mode
Then #demo-privacy-notice and #demo-budget-banner are absent
And #command-input is enabled immediately
When the player opens Settings
Then the Text Check sub-tab is visible
And Connections show Edit and Delete buttons without a locked demo badge
```
