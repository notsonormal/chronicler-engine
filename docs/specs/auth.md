# Feature Spec: Instance Auth

Endpoints:
- `GET /health` (`HEAD /health`)
- `GET /login` (`HEAD /login`)
- `POST /login`
- `POST /logout`

When `CHRONICLER_PASSWORD` is empty or unset, instance auth is inactive and all routes remain directly accessible.
When `CHRONICLER_PASSWORD` is non-empty, every route in `server.Routes` (including static assets, `/data/images/`, `/images/`, `/debug/*`, `/screen`, `/changes`, and fragments) requires a valid session cookie, except `GET`/`HEAD` `/health`, `GET`/`HEAD` `/login`, and `POST /login`.

## Scenarios

#### Scenario 1: Unauthenticated requests to protected routes return no app data

```gherkin
Given an app configured with CHRONICLER_PASSWORD="secret-pass"
When an unauthenticated client sends GET / or GET any protected route with Accept: text/html
Then the response is 303 See Other redirecting to /login with an empty body
When an unauthenticated client sends a request with HX-Request: true to any protected route
Then the response is 401 Unauthorized with HX-Redirect: /login
When an unauthenticated client sends any other request to any route in server.Routes other than GET/HEAD /health, GET/HEAD /login, POST /login, or GET /
Then the response is 401 Unauthorized with no app, Game, or asset data
```

#### Scenario 2: Health check returns 200 OK with no app or Game info

```gherkin
Given an app configured with CHRONICLER_PASSWORD="secret-pass"
When an unauthenticated client sends GET /health or HEAD /health
Then GET /health responds with 200 OK and body "ok" and HEAD /health responds with 200 OK
And neither response carries Game, World, or instance information
```

#### Scenario 3: Login page renders self-contained HTML with inline CSS

```gherkin
Given an app configured with CHRONICLER_PASSWORD="secret-pass"
When an unauthenticated client sends GET /login or HEAD /login
Then GET /login responds with 200 OK, a form posting to /login, and an inline <style> block
And HEAD /login responds with 200 OK
And the body references no /assets/ stylesheet or script
```

#### Scenario 4: Signing in issues a hardened session cookie and grants access

```gherkin
Given an app configured with CHRONICLER_PASSWORD="secret-pass"
When a client POST /login with password="secret-pass"
Then the response is 303 See Other redirecting to /
And Set-Cookie sets the session cookie with HttpOnly, SameSite=Lax, and Path=/
And Secure is omitted over plain HTTP and set when TLS or X-Forwarded-Proto: https is present
When the client sends that cookie to GET /, GET /assets/*, GET /data/images/*, GET /screen, and GET /debug/state
Then each request succeeds normally
And GET /login while authenticated redirects 303 See Other to /
```

#### Scenario 5: Repeated wrong passwords trigger backoff before succeeding

```gherkin
Given an app configured with CHRONICLER_PASSWORD="secret-pass" and a controllable clock
When a client submits consecutive wrong passwords on POST /login past the free-attempt threshold
Then the next attempt fails with 401 Unauthorized and arms a cooldown window
And an attempt during the cooldown (even with the correct password) is refused with 429 Too Many Requests and a Retry-After header
When the clock advances past the cooldown and the client submits password="secret-pass"
Then the login succeeds with 303 See Other to /
```

#### Scenario 6: Logging out invalidates the session and renders the Log out control only when auth is active

```gherkin
Given an app configured with CHRONICLER_PASSWORD="secret-pass"
When an authenticated client requests GET /screen?parts=header
Then the header includes a Log out form posting to /logout
When the client POST /logout with its session cookie
Then the response is 303 See Other redirecting to /login and clears the session cookie
When the client reuses the previous session cookie on GET /screen?parts=header
Then the request is rejected with 401 Unauthorized
Given an app without CHRONICLER_PASSWORD set
When a client requests GET /screen?parts=header
Then the header contains no Log out form
```

#### Scenario 7: Cross-site login and logout POST requests are refused

```gherkin
Given an app configured with CHRONICLER_PASSWORD="secret-pass"
When a client sends POST /login or POST /logout with Sec-Fetch-Site: cross-site or a mismatched Origin header
Then the response is 403 Forbidden
```
