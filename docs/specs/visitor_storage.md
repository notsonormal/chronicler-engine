# Feature Spec: Visitor Storage Protocol

Endpoints:
- `GET /browser-storage/manifest`
- `GET /browser-storage/state`
- `GET /browser-storage/game?id=<id>`
- `GET /browser-storage/image?hash=<hash>`
- `POST /browser-storage/restore`
- `POST /browser-storage/forget`

## Scenarios

#### Scenario 1: Manifest and delta fetching of state, Games, and images

```gherkin
Given a server in browser storage mode with a visitor who played an Action, created a custom World, and uploaded an image
When the visitor requests GET /browser-storage/manifest
Then the response is 200 OK with Cache-Control: no-store and JSON containing schema_version 1, server, revision, generation >= 1, fresh false, state_hash, games keyed by Game ID with SHA-256 digests, images listing uploaded image hashes, and image_wire_hashes mapping each image hash to its wire SHA-256 digest
When the visitor requests GET /browser-storage/state, GET /browser-storage/game?id=<id>, and GET /browser-storage/image?hash=<hash>
Then each response returns 200 OK with Cache-Control: no-store and application/octet-stream bytes
And state, game, and image responses include X-Browser-Storage-Hash matching the manifest wire digest, with X-Browser-Storage-Generation on state and game responses
And GET /browser-storage/game?id=99999 and GET /browser-storage/image?hash=missing return 404 Not Found
```

#### Scenario 2: Atomic restore preserves exact IDs, prompt parity, and Connection keys

```gherkin
Given a visitor in browser storage mode with a played Game, a custom Connection with an API key, and a recorded next-Action prompt
When the server restarts fresh and the visitor sends POST /browser-storage/restore with the saved generation, state, game, and image parts
Then the response is 200 OK JSON with server, revision, and the restored generation
And a fresh GET /browser-storage/manifest reports fresh false and the restored generation
And the restored Game keeps every original ID and builds a byte-for-byte identical next-Action prompt
And the restored Connection's API key is used on the next model call while Settings HTML, /screen, and /games/<id>/export still omit the API key
```

#### Scenario 3: Stale generation restore is refused with 409 Conflict

```gherkin
Given a visitor session in browser storage mode at generation 2
When a client sends POST /browser-storage/restore with generation 1 or generation 2
Then the response is 409 Conflict JSON with the newer server, revision, and generation
And the existing server engine state remains unchanged
```

#### Scenario 4: Unsupported versions and tampered records are refused with 400

```gherkin
Given a visitor session in browser storage mode
When a client sends POST /browser-storage/restore with an unsupported future schema_version or tampered state, game, or image bytes
Then the response is 400 Bad Request
And the existing server engine state remains unchanged
```

#### Scenario 5: Oversized restore is refused with 413 Request Entity Too Large

```gherkin
Given a server in browser storage mode with a visitor byte cap
When a client sends POST /browser-storage/restore whose multipart body or restored store exceeds the byte cap
Then the response is 413 Request Entity Too Large
And the existing server engine state remains unchanged
```

#### Scenario 6: Forget wipes the server engine and clears the visitor cookie

```gherkin
Given a server in browser storage mode with an active visitor session
When the visitor sends POST /browser-storage/forget
Then the response is 200 OK JSON {"ok":true} with Cache-Control: no-store
And Set-Cookie clears chronicler_visitor with Max-Age=-1
And the active visitor count drops to 0
When a client with no cookie or an unknown cookie sends POST /browser-storage/forget
Then the response is 200 OK JSON {"ok":true} and zero new visitor engines are created
```

#### Scenario 7: The `sqlite` storage mode hides browser storage endpoints and browser storage UI

```gherkin
Given a server in `sqlite` storage mode and a server in browser storage mode
When clients request GET /browser-storage/manifest, GET /changes, Settings, and Connection form on both servers
Then the `sqlite` server returns 404 Not Found on /browser-storage/manifest, omits browser_storage from /changes, and omits the Browser Storage subtab and browser API key note
And the browser-storage server includes "browser_storage": true in /changes, renders the Browser Storage subtab with Forget everything, and renders the browser API key note in the Connection form
```

#### Scenario 8: Sealing protects browser storage payloads at rest and supports key rotation

```gherkin
Given a server in browser storage mode started with an encryption key
When a visitor plays an Action, saves a Connection API key, and uploads an image
Then /browser-storage/state, /browser-storage/game, and /browser-storage/image return sealed bytes containing no story text, names, or API key in plain text
And unchanged Games and images keep identical wire hashes across generations
When a fresh server starts with a new key prepended ahead of the old key and the visitor sends POST /browser-storage/restore
Then the restore succeeds and the next save re-seals with the new primary key
When a fresh server starts with an encryption key and receives an earlier plain restore
Then the restore succeeds and the next save seals the payloads
When a fresh server starts with no key or a wrong key and receives sealed restore bytes
Then POST /browser-storage/restore returns 400 Bad Request without crashing
```
