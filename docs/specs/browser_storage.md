# Feature Spec: Browser Storage

## Scenarios

#### Scenario 1: Server restart recovery preserves story and next-Action prompt parity

```gherkin
Given a visitor playing a Game in browser storage mode
When the server restarts fresh and the visitor reloads the page
Then the browser restores the Game automatically from the data it keeps
And the next Action builds the exact same prompt as without a restart
```

#### Scenario 2: Two tabs with two Games survive server restart

```gherkin
Given a visitor with two Games open in two browser tabs in browser storage mode
When the server restarts fresh and both tabs reload
Then both Games and their stories are restored and remain playable in their tabs
```

#### Scenario 3: Visitor Connection and API key survive server restart

```gherkin
Given a visitor who added a Connection with an API key in Settings in browser storage mode
When the server restarts fresh and the visitor sends an Action
Then the restored Connection and API key remain available for model calls without re-entering them
```

#### Scenario 4: Incremental sync fetches only changed Games and fetches each image once

```gherkin
Given a visitor with two Games and an uploaded portrait saved in the browser
When the visitor plays an Action in one Game
Then the next browser sync fetches state and only the changed Game without re-fetching unchanged Games or existing images
```

#### Scenario 5: Stale tab refuses to overwrite newer server state

```gherkin
Given two tabs in browser storage mode where Tab A advances the Game to a newer generation
When stale Tab B attempts to restore an older generation
Then the server refuses with 409 Conflict and Tab B shows a notice instead of overwriting Tab A's progress
```

#### Scenario 6: Blocked browser storage shows a clear notice pointing to Game file backup

```gherkin
Given a browser session where the browser's database is unavailable or refuses writes
When the visitor opens the page or plays an Action in browser storage mode
Then Settings and the status notice warn that browser storage is unavailable and point to Games → Export for a Game file backup
```

#### Scenario 7: Tampered stored data shows an error notice

```gherkin
Given tampered or corrupted stored data in the browser
When the page attempts to restore it on a fresh server
Then the server refuses the restore and the dashboard shows a clear error notice
```

#### Scenario 8: Server restart during an active Job shows a recovery notice

```gherkin
Given a visitor in browser storage mode whose server restarts while a Job is running
When the page detects the new server and restores the saved state
Then the dashboard shows a notice explaining that the interrupted generation did not finish
```

#### Scenario 9: Forget everything wipes the browser's data and the server session

```gherkin
Given a visitor in browser storage mode with saved Games and Connections
When the visitor opens Settings → Browser Storage, clicks Forget everything, and confirms
Then the server forgets the visitor
And the browser keeps no stored data of the visitor, in its database or for the tab
And reloading starts a fresh visitor session
```

#### Scenario 10: Encrypted browser storage hides story text, names, and API keys in IndexedDB, rotates keys, and rejects a wrong server key

```gherkin
Given a visitor in browser storage mode on a server with CHRONICLER_ENCRYPTION_KEY set
When the visitor plays an Action, uploads a Character portrait, sets a Connection API key, and syncs to IndexedDB
Then no story text, Character or Game name, API key, or portrait header appears in plain text anywhere in IndexedDB
When the server restarts with a rotated key list, the visitor plays another Action, and the server restarts again with only the new primary key
Then the session and uploaded portrait restore automatically and continue playing with the Connection API key
When the server restarts with a different encryption key and the visitor reloads
Then the dashboard stays up and shows the error notice with Forget everything
```

#### Scenario 11: Text Check controls are hidden in browser storage mode

```gherkin
Given a visitor playing in browser storage mode
When the visitor opens Settings
Then the Text Check sub-tab and panel are absent
And a direct POST /settings/text-check enabling Text Check receives 400 Bad Request
And sending an Action through the command form dispatches cleanly
```
