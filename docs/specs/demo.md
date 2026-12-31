# Feature Spec: Public Demo Rules

Endpoints:
 - `GET /changes`
 - `GET /screen`
 - `GET /fragment/connections/new`
 - `GET /fragment/connections/{id}/edit`
 - `POST /connections/add`
 - `POST /connections/{id}/edit`
 - `POST /connections/{id}/delete`
 - `POST /connections/test`
 - `POST /connections/{id}/test`
 - `POST /settings/text-check`
 - `POST /settings/prompt-storage`
 - `POST /action/check`
 - `POST /browser-storage/restore`
 - `POST /games/import`
 - `GET /games/{id}/export`
 - `GET /worlds/{key}/export`
 - `GET /debug/is_busy`
 - `GET /debug/state`
 - `GET /debug/backend`

## Scenarios

#### Scenario 1: Demo mode seeds the locked Connection and exposes demo metadata

```gherkin
Given a server in demo mode with a locked OpenRouter Connection
When a visitor requests GET /changes and GET /screen?parts=settings
Then GET /changes returns 200 OK with "browser_storage": true and demo metadata naming the provider label, terms URL, privacy URL, and locked Connection ID
And Settings lists only the locked demo Connection assigned to Narrator and Quantifier
And Settings lists no Mock, Ollama, or extra shipped Connections and shows no missing API key warning
And Stop storing prompts is on and disabled in Settings
```

#### Scenario 2: Locked demo Connection cannot be opened, edited, duplicated, or deleted

```gherkin
Given a server in demo mode with a locked Connection
When a visitor requests GET /fragment/connections/{locked_id}/edit, POST /connections/{locked_id}/edit, POST /connections/{locked_id}/delete, or POST /connections/add with the locked Connection name
Then every request is refused with 400 Bad Request
When a visitor submits POST /connections/test with conn_id set to the locked Connection ID
Then the response is 200 OK HTML containing "The demo connection cannot be edited"
And the locked demo Connection remains unchanged in Settings
```

#### Scenario 3: Locked demo Connection uses the demo key only and never leaks it

```gherkin
Given a server in demo mode with a demo API key in the server environment
When a visitor plays an Action on the locked demo Connection and tests the saved locked demo Connection
Then the outbound LLM requests go to the locked model with the demo API key
And the demo API key does not appear in /screen, /browser-storage/state, /games/{id}/export, /worlds/{key}/export, /fragment/llm-messages/{id}, or server logs
And POST /settings/prompt-storage is refused with 400 Bad Request
And stored LLM messages keep no prompt or reply text
```

#### Scenario 4: Visitor Connections never inherit server environment keys

```gherkin
Given a server in demo mode whose environment also sets OPENROUTER_API_KEY and OPENCODE_GO_API_KEY
When a visitor attempts to add, test, or call an OpenRouter or OpenCode Go Connection without an API key
Then the server refuses the Connection before any outbound request leaves
When the visitor adds an OpenRouter Connection with their own API key and assigns Narrator and Quantifier to it
Then an Action sends only the visitor's API key and never the demo key or environment keys
```

#### Scenario 5: Visitor Connections allow only OpenRouter or OpenCode Go at their standard addresses and follow no redirects

```gherkin
Given a server in demo mode
When a visitor attempts to add, test, or call an Ollama or Mock Connection, or an OpenRouter or OpenCode Go Connection with a local, private, or non-standard Base URL
Then every attempt is refused with zero outbound HTTP requests
When an upstream server responds to an LLM request with an HTTP redirect to another host
Then the LLM client refuses the redirect and zero requests leave to the redirect target
```

#### Scenario 6: Tampered browser storage restores and Game imports cannot bypass demo rules

```gherkin
Given a server in demo mode and a visitor session
When the client restores browser storage whose locked Connection was modified, whose prompt storage was enabled, or whose Text Check was enabled
Then POST /browser-storage/restore overwrites the locked Connection from server configuration and forces Stop storing prompts on and Text Check off
When the client restores browser storage containing an Ollama, Mock, keyless, or custom-URL visitor Connection
Then POST /browser-storage/restore refuses the restore with 400 Bad Request
When the visitor imports a Game file
Then the imported Game uses the visitor's existing Connections and cannot inject a Connection
```

#### Scenario 7: Daily demo budget exhaustion is reported only for the locked demo Connection

```gherkin
Given a server in demo mode
When OpenRouter answers HTTP 402, HTTP 403 with "Key limit exceeded", or HTTP 200 with error "Key limit exceeded" for a call on the locked demo Connection
Then the status display shows "Today's demo budget has been used up. Add your own API key in Settings to keep playing, or come back tomorrow."
And testing the locked demo Connection reports the same budget exhaustion message
When OpenRouter answers HTTP 402 or HTTP 403 with "Key limit exceeded" for a visitor's own OpenRouter Connection
Then the status display shows the normal credit or key-refused message and never the demo budget message
```

#### Scenario 8: Debug routes, Text Check, and non-standard providers are disabled in demo mode

```gherkin
Given a server in demo mode with zero active visitors
When a client requests GET /debug/is_busy, GET /debug/state, and GET /debug/backend
Then each endpoint returns 404 Not Found and spawns zero visitor sessions
When a visitor requests POST /settings/text-check
Then the request is refused with 400 Bad Request
When a visitor requests POST /action/check
Then the Action is submitted without running Text Check
And GET /fragment/connections/new offers only OpenRouter and OpenCode Go
```
