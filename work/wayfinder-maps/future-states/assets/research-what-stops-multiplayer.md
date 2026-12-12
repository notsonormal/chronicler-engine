# Research: what stops two people from playing one Game

Ticket [03](../issues/03-research-what-stops-two-people-playing-one-game.md) of [the future-states map](../map.md).
The idea is the owner's idea 6: player 1 writes, player 2 writes or skips, then the model writes.

- **Code read at:** commit `376db49d` (2026-12-12). Every file path below was read at that commit.
- **Web claims:** each one names its URL and the date I read the page (all 2026-12-12).
- **Labels:** each claim is `known` (I read it in the code, or the source says it), `inferred` (the code or the source implies it, but nothing states it) or `guessed` (my estimate, no measurement).
- **Sizes:** `small` is one module and no new stored state, `medium` is a new layer across the request path or a new stored table, `large` is a new subsystem. Every size here is `guessed` unless it says otherwise.
- **Not a design.** This file lists what is missing and how large each part is. [Ticket 05](../issues/05-decide-the-first-shape-of-multiplayer.md) decides.

## Summary

| Part | What exists | What is missing | Size |
|---|---|---|---|
| Hosting | the server listens on every address, port 3000, plain HTTP | any protection; the tuning tabs and the provider keys are open | small to reach, large to expose |
| Many Games at once | the gate and the Jobs are keyed by `GameId` | a Game for each person; the screen, the change numbers and the active pointer are engine-wide | medium in one process, large across processes |
| The busy state | one holder for each Game, correct for two Games | a queue, a handover, a name on the holder, and any protection of stop and delete | small to show, medium to order |
| One Game, two players | one Persona, one player-character layer | a second Persona, or a record of which person wrote an Input | small to share one Persona, large to have two |
| Turns | an Input, a Narration, a Job that needs the last Message | an author on a Message and a rule for whose turn it is | small to record, medium to order |
| Live updates | a 1 s poll of one global revision, the whole story each load | a stamp for each Game, a smaller payload, a push | works today, medium to make cheap |
| Invites and logins | nothing | any way to let a known person in, and any way to keep the tuning tabs away from them | medium for a link, large for accounts |

## 1. Hosting

### What exists

- The server binds `SocketAddr::new(config.host, config.port)` and serves it with `axum::serve` (`src/adapters/driving/http/bootstrap/server.rs:38-57`). That is plain HTTP with no TLS. `known`
- `--host` defaults to `0.0.0.0` and `--port` to `3000` (`src/utils/cli.rs:30-36`). The comment there says the default is all interfaces so a container is reachable. `known`
- So a second person on the same network reaches the dashboard today, with no step of mine, if the host's firewall lets the port through. `inferred`
- The router has 47 routes, 31 of them `POST` (`src/adapters/driving/http/builders/router.rs`, counted 2026-12-12). No route has a guard. The layers are `read_active_game_once`, `describe_answers`, `stamp_request_answers`, `refuse_stale_game` and `TraceLayer`. `known`
- There is no cookie, no session, no login and no account anywhere in the HTTP layer. A search of `src/` for `auth`, `login`, `cookie`, `session` finds only the provider API key and the LLM `session_id` field. `known`
- `refuse_stale_game` reads the `x-chronicler-game` header only when the request has one. A request with no header passes (`src/adapters/driving/http/utils/request_layers.rs:40-53`). The check stops a page that shows an old Game; it stops no person. `known`
- The tuning tabs are open to whoever reaches the server. `GET /fragment/connections/:id/edit` puts the stored API key of a Connection into the `value` of a password input (`src/adapters/driving/http/settings/templates/settings.rs:174` with `:247-250`). So any visitor reads the model keys, and the same visitor can change them. `known`
- The LLM Messages tab lists the records of every Game, with the prompts (`src/adapters/driving/http/screen/handlers/parts.rs:103-105`). `known`
- `/assets` and `/data` are served from disk (`router.rs`), so `data/settings.json` and the World files are readable. That file holds no key today (I read it). `known`
- Any visitor can start an Autoplay run and spend the owner's money at a Connection. `known`
- The database file is `db/chronicler_<port>.db` (`src/utils/cli.rs:48-55`). Two servers on two ports therefore hold two separate databases. `known` That means two people who each run their own server cannot share a Game, unless they share one database file. `inferred`
- A tunnel is the smallest way to reach a machine at home: `tailscale serve` shares a local service inside a tailnet with an automatically provisioned HTTPS certificate ([tailscale.com/kb/1242/tailscale-serve](https://tailscale.com/kb/1242/tailscale-serve), read 2026-12-12), and `tailscale funnel` opens the same service to the whole internet ([tailscale.com/kb/1223/funnel](https://tailscale.com/kb/1223/funnel), read 2026-12-12). A Cloudflare Tunnel maps a public hostname to a local service ([developers.cloudflare.com/tunnel/concepts/routing/](https://developers.cloudflare.com/tunnel/concepts/routing/), read 2026-12-12).
- HTTP Basic auth is not secure on plain HTTP: MDN says the credentials are only base64 and that HTTPS/TLS should be used, and that a site behind Basic auth is "particularly vulnerable" to CSRF ([developer.mozilla.org HTTP authentication](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Authentication), read 2026-12-12).

### What is missing

- A reason for a stranger to be refused. Every tab is open, every key is readable, and every control is live. `known`
- A way to serve two machines from one database and one set of holders. Today the only shared thing is the database file, and it is named after the port. `inferred`
- TLS, if the address leaves the local machine, because the server has none. `known`

### Size

- Reachable from another machine: `small`, and mostly already true. `guessed`
- Safe to expose: `large`. It needs a guard on 31 `POST` routes, a permission for the tuning tabs, a CSRF rule if a cookie arrives, TLS, and a decision about the provider keys. `guessed`

### Also in

- The release sentence of `PRODUCT.md`: "a release stays a local install with no accounts, and every player sees every tab". Multiplayer meets that sentence. `known`
- [Ticket 04](../issues/04-research-how-other-apps-share-a-story.md) covers how other apps host and invite. [Ticket 05](../issues/05-decide-the-first-shape-of-multiplayer.md) decides.

## 2. Many Games at once

### What exists

- One active Game for the whole server: `ActiveGame` holds `Mutex<Option<GameId>>` in memory (`src/application/games/active.rs:16-20`). `GameCatalogue` is its only reader and writer, and `GameCatalogue::active_game_id` is the only public read (`src/application/games/catalogue.rs:149`). `known`
- `CurrentGame` reads a per-request copy, so one request cannot move between two reads (`src/adapters/driving/http/utils/current_game.rs:18-38`). `known`
- 41 places in `src/` name the pointer, its extractor or the request copy, without the tests (counted with `grep`, 2026-12-12). Every one of them follows the active Game. `known`
- The screen is engine-wide too: `GET /screen` takes its Game from `active_game_id` (`src/adapters/driving/http/screen/handlers/screen.rs:74`), and `GET /changes` reads the same pointer (`src/adapters/driving/http/layout/handlers/endpoints.rs:36-41`). `known`
- One revision number for the whole engine: `Numbers` keeps `revision` and adds one for every change of any Game (`src/adapters/driven/storage/changes.rs:13-48`). The client reloads when `server:revision` moves (`assets/dashboard-screen.js:340-343`). So a change in one Game reloads the screen of every Game. `known`
- The client already names its Game on every `POST` (`assets/dashboard-screen.js:418-437`), and the server already refuses a request whose header names another Game. That is the shipping half of [issue 01](../../../issues/pending/01-per-tab-games.md). `known`
- The other half of issue 01 is not built: `CurrentGame` does not read the header, and the polls do not carry a Game id. `known` Issue 01 also names routes that no longer exist (`/status/generating`, `/fragment/story-log`), so its first step is a re-read of the code. `inferred`
- One SQLite `Connection` behind one `Mutex` (`src/adapters/driven/storage/db.rs:9-30`), so every storage call in the process takes turns. `known`
- A Job runs on `spawn_blocking` (`src/application/pipeline/job.rs:129`), and the model call is a blocking client (`src/adapters/driven/llm/transport/utils/client.rs:24`). Two Jobs in one process can therefore wait on two models at the same time, while their storage calls take turns. `inferred`
- SQLite itself allows one writer at a time: "There can only be a single writer at a time to an SQLite database. There can be multiple database connections open at the same time, and all of those database connections can write to the database file, but they have to take turns", and the rollback journal is the default mode ([sqlite.org/isolation.html](https://sqlite.org/isolation.html), read 2026-12-12).
- The busy registry, the Job ids and the change numbers are memory-only and per process (`src/application/generation/gate.rs:164-175` and `:336-348`). `known` Two server processes on one database file would each hold their own idea of which Game is busy, and their Job ids would collide. `inferred`
- Two people in one process, each on their own Game, already work: the gate and every Job API take a `GameId`. `known`

### What is missing

- A Game for each person rather than one for the server. Issue 01 gives each browser tab its own Game, which is close, but a tab is not a person: two people who each reload, or who open the same link, still share one pointer. `inferred`
- A per-Game stamp, so a change in one Game wakes only the screens that show it. `known` as missing, from the single `revision`.
- A decision about one process or two. One process is cheaper today, because all the shared state is already in one place. `inferred`

### Size

- Issue 01 as written (the request names its Game, the polls carry it): `medium`. `guessed`
- From there to two people who do not fight over one pointer: one more small step, a binding of person to Game, `small`. `guessed`
- Two server processes over one database: `large`. It needs the holders, the Job ids, the change numbers and the pointer to leave memory, and the write path to accept SQLite's single writer. `guessed`

### Also in

- [Issue 01 per-tab games](../../../issues/pending/01-per-tab-games.md).
- Opus future 6, The Household, in [futures-opus.md](futures-opus.md).

## 3. The busy state

### What exists

- One holder for each Game: `BusyRegistry` is a `HashMap<GameId, Holder>` under a mutex (`src/application/generation/gate.rs:164-175`). A holder is either a plain Job or an Autoplay run. `known`
- A second request for a busy Game is refused with `StillThinking`, which answers `409` "Still thinking..." (`gate.rs:352-357`). `known`
- An Autoplay run holds its Game from its start to its end, also between two Jobs (`gate.rs:118-135`). While it holds the Game, the Game is view-only (`docs/diataxis/reference/frontend/dashboard.md`: "While an Autoplay run holds the Game, the Game is view-only"). `known`
- A Game settings save is refused while an Autoplay run holds the Game (`gate.rs:498-512`). `known`
- Nothing else is guarded. `POST /status/reset-busy` calls `game_writer.stop` for the current Game (`src/adapters/driving/http/layout/handlers/endpoints.rs:103-111`), so any visitor ends any Job or Autoplay run. `/reset`, `/games/:id/delete` and `/history/delete` are open the same way. `known`
- Nothing says who holds a Game. The status display names the Step, not the person. `known`
- There is no queue and no wait. The refused person reads one line and tries again. `known`
- The holders are memory only, so a restart makes every Game idle (`gate.rs:167` comment). `known`

### What is missing

- A name on the holder, if a person must know that another person has the Game. `inferred`
- A way to hand the Game over, or a queue, if a refused person must not have to guess. `inferred`
- A guard on the controls that end another person's work, if two people share a server. `known` as missing, from the open routes.

### Size

- Show who holds the Game: `small`, a field on `Busy` and one line of HTML. `guessed`
- A queue or a handover: `medium`, because a Job is accepted once and has no place to wait. `guessed`
- The same holder seen by two processes: `large`, same reason as section 2. `guessed`

### Also in

- `docs/diataxis/reference/game_flow.md` and the gate model in `.agents/skills/verify-gate/`.
- [Issue 02](../../../issues/pending/02-narrator-role-health-after-a-stop.md) on what a stop leaves behind.

## 4. One Game, two players

### What exists

- A Game names one Persona, fixed for its life: `persona_key` and `persona_name` in `Game` (`src/domain/model/game.rs:29-30`), chosen in `GameCatalogue::create_game`. `CONTEXT.md` says the Persona is "fixed for its life". `known`
- The prompt has one player-character layer: `render_persona_layer` writes the one Persona's name and description (`src/application/prompting/assembler.rs:522-531`), and the assembler holds one `PersonaCard` (`assembler.rs:39-52`). `known`
- Impersonate writes an Input as that Persona. `known`
- The story has no author for an Input: `Maker` is `WorldOpening`, `Player` or `Narrator` (`src/domain/model/message.rs:15-22`). The `messages` table has a `sender` column (`src/adapters/driven/storage/utils/plumbing.rs:212-221`), which stores that Maker, not a person. `known`
- The Swipe state holds the Room, the added Rooms, the Characters present, the encounters and the fired Triggers (`CONTEXT.md`), so it has one place: the Persona's. `known`
- The Quantifier reads the new text and gives the Characters present and the Persona's destination (`CONTEXT.md`). It assumes one Persona. `inferred`
- Story memory is a record of what happened, written by one state writer, so it does not need to know who spoke. `inferred`

### What is missing

Two shapes, and the ticket names both:

- **Two people share one Persona.** Almost nothing is missing in the engine: both people type Actions for the same Persona, and the story holds. Missing: a record of who wrote which Input, and a turn rule so that the two do not overwrite each other. `known` (the engine half), `inferred` (the record and the rule).
- **Two Personas in one Game.** Missing: a second persona key on the Game, a second player-character layer and a "who speaks" marker in the prompt, an Impersonate that knows which one, a Swipe state with two places, a Quantifier that reports two destinations, and a story log that shows two voices. `inferred`
- `VISION.md` says the engine keeps the state of each Game and that the Persona is one protagonist. Two Personas in one Game is not in `VISION.md` at all. `known`

### Size

- Two people share one Persona: `small` for the engine, `medium` with the record and the turn rule. `guessed`
- Two Personas in one Game: `large`, across the domain, the prompt, the Quantifier, the Game rules and the screen. `guessed`

### Also in

- [Ticket 04](../issues/04-research-how-other-apps-share-a-story.md): other apps and their choice of one shared character against one each.
- [Ticket 05](../issues/05-decide-the-first-shape-of-multiplayer.md): the choice between the two shapes.

## 5. Turns

### What exists

- A `Job` is the work of one accepted request, and a `Cycle` is one Input and the Narration that answers it (`CONTEXT.md`). `known`
- A Job's plan needs the last Message: `JobPlan::for_request` reads the `Tail`, and `require_last` refuses a `Message` id that is no longer the last one, which answers `409` (`src/domain/model/generation.rs:262-316`). `known`
- So two people who send at once meet one of two refusals: `StillThinking` while the first Job runs, or "The page showed a Message that is no longer the last one" if the first Job has ended and the second page is stale (`gate.rs:36-56`). `inferred`
- Two Inputs in a row already exist: Impersonate writes an Input, and Retry can redo it (`Generation::Impersonate`, `generation.rs:300-306`). `known`
- A skipped turn is already expressible: `JobRequest::Action("")` sets `input = None` (`generation.rs:289-292`), so the engine writes a Narration with no Input in front of it. The send control does not offer this. `known` (the code), `inferred` (the screen)
- Nothing stores whose turn it is, and nothing stores which person sent an Input. `known`
- `PRODUCT.md` lists no second player, and `CONTEXT.md` has no word for one. A new word would be needed for "the person whose turn it is". `known`

### What is missing

- An author on an Input, or a separate record beside it. `inferred`
- A turn rule, if the turns are strict: who may send now, and what the other person sees while they wait. `inferred`
- A rule for a skip, for a person who leaves, and for an Input that arrives twice. `inferred`

### Size

- An author on an Input: `small`, one column and one field, with the screen showing it. `guessed`
- A strict turn order inside the gate: `medium`, because the accept would read a new stored fact before it plans, and the screen and the status line must show it. `guessed`
- Free turns with a conflict rule: `medium`, with the harder question being what the narrator is told about who wrote what. `guessed`

### Also in

- [Issue 30 stream the narration](../../../issues/pending/30-feature-stream-the-narration-to-the-screen.md) touches the same status and screen paths.
- [Issue 58 a failed turn gives the action back](../../../issues/pending/58-feature-a-failed-turn-gives-the-action-back.md).

## 6. Live updates

### What exists

- The page polls: `DEFAULT_POLL_MS = 1000` (`assets/dashboard-screen.js:1`), and `screenTick` asks `GET /changes`, then loads `GET /screen` when the stamp moved (`assets/dashboard-screen.js:326-386`). `known`
- The stamp is the per-process server id plus one revision for the whole engine (`src/adapters/driven/storage/changes.rs:14-32`, compared at `assets/dashboard-screen.js:340-343`). `known`
- `GET /screen` renders the parts of the visible tab only, each part in a `template[data-part]` (`src/adapters/driving/http/screen/handlers/screen.rs:59-98`). `known`
- The story-log part renders the whole story: `STORY_LIMIT = i32::MAX as usize` (`src/adapters/driven/storage/stories.rs:17`). Measured in `db/eval08_third.db` (read 2026-12-12): one Game of 96 Messages holds 69,345 characters of Swipe text, and the HTML that carries it is larger. `known` (the numbers)
- So a second screen on a second computer already sees a new Message about one second after it is stored, if it shows the same active Game and reaches the same server. `inferred` from the code; no browser test in this ticket.
- What a second person does not see: another Game's story, because the screen is the active Game's. And a person on another tab sees no story at all. `known`
- htmx has an SSE extension and a `every <time>` poll trigger ([htmx.org/extensions/sse/](https://htmx.org/extensions/sse/), [htmx.org/attributes/hx-trigger/](https://htmx.org/attributes/hx-trigger/), read 2026-12-12), so a push needs no framework.

### What is missing

- A stamp for each Game, so one person's Narration does not reload the other person's screen. `known` as missing, from the single `revision`.
- A payload that grows with the change rather than with the story. Each load sends the whole story log of a long Game to every open screen. `known`
- A decision between the poll and a push. `inferred`

### Size

- Works for two screens on one server as it is: `none` to write, one browser test to prove. `guessed`
- A stamp for each Game and a cheaper payload: `medium`. `guessed`
- A push over SSE, which [issue 30](../../../issues/pending/30-feature-stream-the-narration-to-the-screen.md) also wants: `medium`. `guessed`

### Also in

- [Issue 30 stream the narration](../../../issues/pending/30-feature-stream-the-narration-to-the-screen.md) (a draft part or SSE).
- [Issue 01 per-tab games](../../../issues/pending/01-per-tab-games.md) (the polls carry a Game id).
- `docs/diataxis/reference/frontend/dashboard.md`, "The Screen".

## 7. Invites and logins

Not a design. Five options, with what each needs and what it does not do.

| Option | What it needs | What it leaves open | Size |
|---|---|---|---|
| 1. Nothing new | the address of the host, reachable over LAN or a tunnel | every visitor sees every tab, every provider key and every Game; any visitor can spend money at a Connection | `small` `guessed` |
| 2. A reverse proxy with HTTP Basic auth in front | a proxy, a hashed password (Caddy: `caddy hash-password`), and HTTPS because Basic auth is clear text | one password for both people; no way to tell them apart; the CSRF weakness of Basic auth | `medium` `guessed` |
| 3. A tunnel with an identity layer | a Tailscale tailnet, or a Cloudflare account with a domain and an identity provider for Access | the app still trusts everyone who arrives | `medium` `guessed` |
| 4. A shared secret in the app (a link with a token that sets a cookie) | a cookie, a CSRF token on the 31 `POST` routes, and a rule for what the token grants | one secret for everyone unless each person gets one; the owner's own tabs | `medium` `guessed` |
| 5. Accounts in the app | stored users, a login, a session, a permission for the tuning tabs, and a Game for each person | the whole release sentence of `PRODUCT.md` | `large` `guessed` |

- Sources for the table: Caddy's `basic_auth` needs a hashed password and warns that basic auth is not secure over plain HTTP ([caddyserver.com/docs/caddyfile/directives/basic_auth](https://caddyserver.com/docs/caddyfile/directives/basic_auth), read 2026-12-12). MDN says HTTPS/TLS must be used with Basic auth, and that a Basic-auth site is "particularly vulnerable" to CSRF ([developer.mozilla.org HTTP authentication](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Authentication), read 2026-12-12). Tailscale Serve shares a service only inside the tailnet ([tailscale.com/kb/1242/tailscale-serve](https://tailscale.com/kb/1242/tailscale-serve), read 2026-12-12) and Funnel opens it to everyone ([tailscale.com/kb/1223/funnel](https://tailscale.com/kb/1223/funnel), read 2026-12-12). Cloudflare Tunnel publishes a hostname to a local service, and Access policies are the optional login layer ([developers.cloudflare.com/tunnel/concepts/routing/](https://developers.cloudflare.com/tunnel/concepts/routing/), [developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/routing-to-tunnel/](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/routing-to-tunnel/), read 2026-12-12).
- The engine has no CSRF token today, and it does not need one while it has no cookie. Any option that adds a cookie adds that need. `inferred`
- Every option above still leaves the provider keys readable, because the key reaches the HTML of the Connection form (`settings/templates/settings.rs:174`). Fixing that is its own small change, and it is not a multiplayer question. `inferred`

### Also in

- [Ticket 04](../issues/04-research-how-other-apps-share-a-story.md): what the other apps choose for invites and logins.
- [Ticket 05](../issues/05-decide-the-first-shape-of-multiplayer.md): the choice between a link and accounts.

## The order of the parts

The parts are not equal. `known` as an ordering of dependencies, from the code above:

1. **A person needs their own Game.** Without it, two people change each other's story through one pointer, and no later part helps. `inferred`
2. **The screen needs to follow a Game rather than the server.** Without it, the second person's screen shows the first person's story. `inferred`
3. **The tuning tabs and the keys need a guard**, if the address leaves the local machine. `inferred`
4. Turns, a second Persona and a push come after these. `guessed`

## What this leaves to ticket 05

- One machine or two? Two people at one keyboard is a different job from two people at two computers. `inferred`
- One Persona or two? Section 4 gives the cost of each.
- Strict turns, free turns or a skip? Section 5 shows the skip already exists in the engine.
- A secret link or accounts? Section 7 gives what each needs.
- Does the release sentence of `PRODUCT.md` ("no accounts, every player sees every tab") hold after multiplayer? `known` that it is a sentence in `PRODUCT.md`; the decision is the owner's.
