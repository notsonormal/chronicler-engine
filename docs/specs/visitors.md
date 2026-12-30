# Feature Spec: Per-Visitor In-Memory Mode

When the server starts with `storage_mode: "browser"`, it keeps no SQLite database and creates one isolated in-memory engine per visitor.

## Behaviour

- Each new visitor (a request without a valid visitor cookie) receives a fresh in-memory store and engine seeded with the shared shipped data, and a random `chronicler_visitor` cookie (`HttpOnly`, `SameSite=Lax`, `Path=/`, and `Secure` when served over TLS or `X-Forwarded-Proto: https`).
- `GET /health`, `GET /assets/*`, `GET /data/images/*`, and `GET /favicon.ico` are served from shared static resources without creating a visitor engine.
- Visitors are completely isolated across Games, stories, Worlds, Characters, Personas, uploaded `/images/<hash>`, `/changes`, `/screen`, `/debug/*`, and World/Game exports.
- Idle visitors are evicted after the idle timeout (default 10 minutes), stopping any running Jobs and Autoplay runs cleanly before closing their store. Active polling (`GET /changes`) keeps a visitor alive. A returning browser whose visitor engine was evicted gets a fresh engine and a new cookie.
- A server at visitor capacity answers new visitors with `503 Service Unavailable` in plain English without crashing or evicting active visitors.
- Each visitor's in-memory store enforces a hard byte cap; writes that exceed it fail cleanly with `413 Request Entity Too Large` without crashing or mutating state.
- Prompt storage is forced off and locked (`Stop storing prompts` on and disabled in Settings), and the server opens no file for writing.

## Scenarios

#### Scenario 1: New visitors receive isolated engines and hardened cookies

```gherkin
Given a server in browser storage mode
When Visitor A sends GET / over plain HTTP without a cookie
Then the response is 200 OK with Set-Cookie for chronicler_visitor having HttpOnly, SameSite=Lax, Path=/, and no Secure flag
When Visitor B sends GET / with X-Forwarded-Proto: https and no cookie
Then the response sets chronicler_visitor with Secure
And GET /changes returns distinct server IDs for Visitor A and Visitor B
```

#### Scenario 2: Two concurrent visitors see none of each other's data

```gherkin
Given a server in browser storage mode with Visitor A and Visitor B active
When Visitor A plays an Action, creates a custom World, and uploads a Character portrait
Then Visitor A's /screen, /debug/state, /images/<hash>, Game export, and World export show Visitor A's data
And Visitor B's /screen, /debug/state, Game export, and World export contain zero bytes of Visitor A's story, custom World, or portrait
And Visitor B requesting Visitor A's /images/<hash> receives 404 Not Found
```

#### Scenario 3: Health checks and static assets do not spawn visitor engines

```gherkin
Given a server in browser storage mode with zero active visitors
When a client requests GET /health, GET /assets/styles.css, GET /data/images/Redmist%20Estate.png, and GET /favicon.ico without cookies
Then GET /health returns 200 OK, static assets return 200 OK, and zero visitor engines are created
And none of those responses set a chronicler_visitor cookie
```

#### Scenario 4: Idle visitors are evicted and active polling keeps them alive

```gherkin
Given a server in browser storage mode with an idle timeout and an injectable clock
And Visitor A has an active Autoplay run or Job and Visitor B is idle
When the clock advances by half the idle timeout and Visitor A polls GET /changes
And the clock advances again past one full idle timeout from Visitor B's last request
When idle eviction runs
Then Visitor B's engine is stopped and evicted while Visitor A remains active with its existing state
When Visitor B sends a new request with the old cookie
Then Visitor B receives a new visitor cookie and a fresh engine
```

#### Scenario 5: Visitor capacity limit returns 503 without evicting active visitors

```gherkin
Given a server in browser storage mode with MaxVisitors set to 2 and two active visitors
When a third client without a visitor cookie requests GET / or GET /screen
Then the response is 503 Service Unavailable with a plain-English capacity message
And the two active visitors continue playing without interruption
```

#### Scenario 6: Per-visitor memory cap refuses oversized writes cleanly

```gherkin
Given a server in browser storage mode with a small per-visitor byte cap
When a visitor uploads a Character portrait or imports a World that exceeds the remaining cap
Then the request fails with 413 Request Entity Too Large and a plain-English storage limit message
And the visitor's existing Game and story continue working without crashing
```

#### Scenario 7: Prompt storage is forced off and locked in browser storage mode

```gherkin
Given a server in browser storage mode
When a visitor inspects Settings and runs an Action that triggers a model call
Then Stop storing prompts is on and disabled in Settings
And POST /settings/prompt-storage is refused with 400 Bad Request
And LLM messages store no prompt or reply text
```

#### Scenario 8: Instance password guards static assets and visitor creation in browser storage mode

```gherkin
Given a server in browser storage mode with CHRONICLER_PASSWORD set
When an unauthenticated client sends GET /assets/styles.css or GET /data/images/Redmist%20Estate.png
Then the response is 401 Unauthorized and zero visitor engines are created
When an unauthenticated client sends GET /health
Then the response is 200 OK and zero visitor engines are created
When the client logs in via POST /login
Then GET /assets/styles.css returns 200 OK with zero visitor engines created
And GET / returns 200 OK and creates one visitor engine
And POST /logout succeeds without creating an extra visitor engine
```
