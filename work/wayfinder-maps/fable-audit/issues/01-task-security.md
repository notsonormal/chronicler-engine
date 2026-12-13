# Close the key leak and the links in the story log

Type: task
Status: resolved
Blocked by: —

## Question

Put three changes in place (owner, 2026-11-10, D6 and D17 of [the decisions](../decisions.md)). The listen address stays `0.0.0.0`.

### 1. A request from another site is refused (D6)

- **The fault (ran it).** The server has no login. No route checks the `Origin` or the `Host` header. So a web page that the player opens in the same browser can send a form to any route.
- **The change.** One route layer beside `refuse_stale_game` (`src/adapters/driving/http/utils/request_layers.rs:39`). It refuses a request that changes state when `Origin` or `Sec-Fetch-Site` shows another site. A request with neither header passes, because `curl` and the tests send none.
- **The `Host` header.** The report also recommends to refuse a `Host` that is not an address of the server. The owner accepted "a route layer that refuses a request from another site". Decide in the ticket whether the `Host` check is needed for that, and write the reason in `## Answer`. The container case must still work: the browser reaches the server through a mapped port.
- **The failing test first.** `POST /connections/test` with `Origin: http://evil.example` gets a refusal, and no provider call is made.

### 2. The key of the environment goes only to the default address of its provider (D6)

- **The fault (ran it).** `POST /connections/test` takes a Connection from form fields and calls it at once (`test_form_connection_handler`, `settings/handlers/settings.rs:364`). With no key in the form, `LlmConnection::resolve_api_key` (`src/domain/model/settings.rs:399`) reads the key of the environment. So the form can send `Authorization: Bearer <key>` to any `conn_base_url`.
- **The change.** `resolve_api_key` gives the key of the environment only when the Connection has the default address of its provider. A Connection with another address needs its own key.
- **The failing test first.** A Connection with provider OpenRouter, no key and a base address that is not the OpenRouter address resolves to no key.

### 3. The story log renders no `javascript:` link and no remote picture (D17)

- **The fault (ran it).** `sanitize_markdown_event` (`src/adapters/driving/http/utils/view_models.rs:14`) turns raw HTML into text, but it passes links and pictures. Model text gave `<a href="javascript:…">` and `<img src="http://…">` in the story log. The same renderer shows the opening text of a World.
- **The change.** Keep a link only when its address starts with `http://` or `https://`. Drop a picture, or keep it only for an address under `/data/`.
- **The failing test first.** Two cases of `markdown_to_html`: one with each of the two inputs above.

## Rules for every change

- Write the failing test first. Then make the change.
- Line numbers are from commit `e8d6512a`. Find the site again by its name before you edit.
- One change that turns out not to be local stops. Say so in `## Answer`, and do the other changes.
- Use `python build.py clippy` and `python build.py test-pattern` during the work. Run `python build.py` once at the end.
- Do not commit.

## Not in scope

- The listen address (D2: waits for a release).
- A stored key in the HTML of the Connection edit form (D22: no change), and `GET /data/settings.json` (D24: no change).
- A `Content-Security-Policy` header.

## What already exists

- Findings 1 and 5 of [the engine report](../assets/engine-defects-and-risks.md), each with its probe.
- The spec of the Settings routes: `docs/specs/settings.md`. Add the scenarios of changes 1 and 2 there.

## Answer

Built in the worktree `fable-01-security` (base `d86983f3`). Not committed.

### 1. A request from another site is refused

- **The layer.** `refuse_cross_site_request` in `src/adapters/driving/http/utils/request_layers.rs`, beside `refuse_stale_game`. `with_request_layers` (`builders/router.rs`) puts it outside every layer that reads storage, so it covers every route, and a refused request reads and writes nothing. Only `stamp_request_answers` is outside it, so a `403` still carries `X-Revision` (`docs/specs/screen.md` I.1). That stamp reads only the change counters in memory. It refuses a request with a method that is not safe (each `POST`) with a `403` when one of these holds:
  - `Sec-Fetch-Site` is not `same-origin` and not `none`. So `same-site` is refused too: a page on another port of the same host is same-site, but it is not the dashboard.
  - `Origin` is present and its `host:port` is not the `Host` header (case-insensitive). `Origin: null` is refused.
- A request with neither header passes, as the ticket says.
- **The `Host` header: no `Host` check (decided).** The reasons:
  1. The accepted rule is "a route layer that refuses a request from another site". The `Origin` and `Sec-Fetch-Site` checks do this for each browser request that another page sends. A `Host` check adds nothing to that case.
  2. The `Origin` check compares the `Origin` to the `Host` of the same request. The browser sets both from the address that it used, so the container case works with no setting: the page at `http://localhost:8080` (a mapped port) sends `Origin: http://localhost:8080` and `Host: localhost:8080`. The tier-1 test sends this pair.
  3. A `Host` check needs the list of names that reach the server. With the listen address `0.0.0.0` (D2) the server does not know them: `localhost`, a LAN address, a host name of the machine, a mapped port. So a `Host` check needs a new setting, and that is not local.
- **What stays open (known).** A `Host` check is the defence against DNS rebinding. With rebinding the browser sees the attacker page as same-origin, so this layer passes it. The attacker can then read answers, for example a stored key in the Connection edit form (D22) and `GET /data/settings.json` (D24). Change 2 still keeps the key of the environment from a custom address. The private-network rules of current browsers reduce the risk. A follow-up for the owner: a list of allowed host names, as a start option.
- **Tests.** Tier 1 `test_a_form_test_from_another_site_is_refused_and_calls_no_provider` (`tests/http/settings_connection_form.rs`, scenario 45.26 of `docs/specs/screen.md`, property I.7). It failed first with `left: 200, right: 403`. It also checks that a `403` carries `X-Revision`.

### 2. The key of the environment goes only to the default address

- `LlmConnection::resolve_api_key` (`src/domain/model/settings.rs`) reads the variable of the environment only when `resolve_base_url()` equals `default_base_url()` of the provider. The match is exact: `https://openrouter.ai/api/v1/` with an end slash is another address. A Connection with another address needs its own key.
- `check_api_key_available` uses the same rule. Its message for another address says "set one on the connection in Settings. OPENROUTER_API_KEY goes only to the default address …", and does not tell the player to export the variable.
- **Callers (checked).** `ChatCompletionsBackend::from_config`, the boot wiring, and the connection test all go through `resolve_api_key`, so the one change covers them. No test or stub depends on the old fallback. The tests of the transport give their Connection its own key (`chat_completions_tests.rs`). The browser tests use the provider Ollama, which has no variable. The shipped `data/settings.json` sets `base_url` only for Ollama.
- **Tests.** Unit `the_key_of_the_environment_goes_only_to_the_default_address_of_its_provider` (`settings_tests.rs`). It failed first with `assertion left == right failed: https://attacker.example/v1`. Tier 1 `test_the_form_test_sends_the_key_of_the_environment_only_to_the_default_address` (scenario 20.61 of `docs/specs/settings.md`). It failed first against the old `settings.rs` with `left: 200`, because the provider ran. `ApiKeyEnvGuard::set` (`src/test_support/env_guard.rs`) sets the variable for one test and gives the old value back on drop.

### 3. The story log renders no `javascript:` link and no remote picture

- **Links.** `markdown_to_html` keeps a link only when its address starts with `http://` or `https://`, case-insensitively. Another link keeps only its words. An address with a space in front, `JAVASCRIPT:`, `data:`, `vbscript:`, a relative path and an autolink such as `<javascript:alert(1)>` are all dropped. The rule holds for all text, the text of the author too.
- **Pictures: already closed (known).** [Issue 64](../../../issues/closed/64-feature-images-in-the-story-text.md) (2026-12-06, after this ticket) made the story log show a picture only in the text of the author. That text is the World description and the opening Narration of the World. The text of a model or a player shows no picture, and raw `<img>` HTML shows as text. The owner decided in that issue that the text of the author shows a remote picture too. So I did not add the `/data/` rule for the text of the author. D17 names "model text", and issue 64 closes that. D30 says that this ticket "removes pictures from other web sites in the story log", with no limit to model text. On 2026-12-12 the owner confirmed that issue 64 stands, so author text keeps its images.
- **Tests.** Three unit tests in `view_models_tests.rs` (`markdown_to_html` is on the list of unit-test exceptions, and `tests/STRATEGY.md` now names its link edges). The link test failed first with `<a href="javascript:alert(document.domain)">`. The test of raw `<a>` and `<img>` HTML passed at once, because issue 64 had closed it. A remote Markdown picture in model text is already covered by `no_image_shows_in_text_that_is_not_of_the_author_even_a_local_one` and scenario 8.23. Tier 1 `test_a_narration_shows_a_link_only_to_a_web_address` (`tests/http/story_text.rs`, scenario 8.25) shows the rule to the player.

### Docs

- `docs/specs/screen.md`: property I.7 and scenario 45.26.
- `docs/specs/settings.md`: scenario 20.61.
- `docs/specs/story_log.md`: scenario 8.25.
- `tests/STRATEGY.md`: the link edges of `markdown_to_html` in the unit-test exceptions.
- `data/schemas/settings.schema.json`: the description of `api_key` names the rule of the default address.
