package scenarios_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/auth"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func fillRoutePattern(pattern string, gameID string) string {
	switch pattern {
	case "/{$}":
		return "/"
	case "/data/images/":
		return "/data/images/a.png"
	case "/assets/{file...}":
		return "/assets/app.js"
	case "/{file...}":
		return "/app.js"
	}
	replacer := strings.NewReplacer(
		"{id}", "c1",
		"{key}", "tower",
		"{world_key}", "tower",
		"{trigger_key}", "t1",
		"{hash}", "deadbeef",
		"{index}", "0",
		"{game}", gameID,
	)
	p := replacer.Replace(pattern)
	if p == "/screen" {
		p = "/screen?parts=header"
	}
	return p
}

// [docs/specs/auth.md] SCENARIO: 1
func TestEveryRouteBlockedWithoutLoginWhenPasswordSet(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithEnv("CHRONICLER_PASSWORD", "secret-pass"))

	for _, route := range a.Handler.Routes {
		if (route.Method == http.MethodGet && route.Pattern == "/health") ||
			((route.Method == http.MethodGet || route.Method == http.MethodPost) && route.Pattern == "/login") {
			continue
		}
		target := fillRoutePattern(route.Pattern, a.Game.String())

		// Direct request (no Accept: text/html, no HX-Request).
		req := httptest.NewRequest(route.Method, target, nil)
		rec := httptest.NewRecorder()
		a.Handler.ServeHTTP(rec, req)
		body := rec.Body.String()
		if got := rec.Header().Get("X-Revision"); got != "" {
			t.Errorf("%s %s direct leaked X-Revision %q", route.Method, target, got)
		}
		if route.Pattern == "/{$}" {
			if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" || body != "" {
				t.Errorf("%s %s direct = %d loc=%q body=%q", route.Method, target, rec.Code, rec.Header().Get("Location"), body)
			}
		} else {
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("%s %s direct = %d, want 401; body=%q", route.Method, target, rec.Code, body)
			}
			for _, leak := range []string{"The Tower", "<html>shell</html>", "PNG", "1+1", "revision"} {
				if strings.Contains(body, leak) {
					t.Errorf("%s %s leaked %q in %q", route.Method, target, leak, body)
				}
			}
		}

		// HTMX request gets 401 with HX-Redirect: /login.
		htmxReq := httptest.NewRequest(route.Method, target, nil)
		htmxReq.Header.Set("HX-Request", "true")
		htmxRec := httptest.NewRecorder()
		a.Handler.ServeHTTP(htmxRec, htmxReq)
		if got := htmxRec.Header().Get("X-Revision"); got != "" {
			t.Errorf("%s %s htmx leaked X-Revision %q", route.Method, target, got)
		}
		if htmxRec.Code != http.StatusUnauthorized || htmxRec.Header().Get("HX-Redirect") != "/login" {
			t.Errorf("%s %s htmx = %d hx-redirect=%q", route.Method, target, htmxRec.Code, htmxRec.Header().Get("HX-Redirect"))
		}

		// Browser GET navigation redirects 303 to /login.
		if route.Method == http.MethodGet {
			navReq := httptest.NewRequest(http.MethodGet, target, nil)
			navReq.Header.Set("Accept", "text/html")
			navRec := httptest.NewRecorder()
			a.Handler.ServeHTTP(navRec, navReq)
			if got := navRec.Header().Get("X-Revision"); got != "" {
				t.Errorf("GET %s nav leaked X-Revision %q", target, got)
			}
			if navRec.Code != http.StatusSeeOther || navRec.Header().Get("Location") != "/login" {
				t.Errorf("GET %s nav = %d loc=%q", target, navRec.Code, navRec.Header().Get("Location"))
			}
		}
	}

	// POST /login carries no X-Revision when auth is enabled (invalid or valid).
	badLogin, _ := loginSessionCookie(t, a, "wrong-pass")
	if got := badLogin.Header().Get("X-Revision"); got != "" {
		t.Errorf("failed POST /login leaked X-Revision %q", got)
	}
	goodLogin, _ := loginSessionCookie(t, a, "secret-pass")
	if got := goodLogin.Header().Get("X-Revision"); got != "" {
		t.Errorf("successful POST /login leaked X-Revision %q", got)
	}
}

// [docs/specs/auth.md] SCENARIO: 2
func TestHealthEndpointReturnsMinimalOKWithoutAuth(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithEnv("CHRONICLER_PASSWORD", "secret-pass"))
	rec := a.Get("/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /health = %d: %s", rec.Code, rec.Body.String())
	}
	body := strings.TrimSpace(rec.Body.String())
	if body != "ok" {
		t.Fatalf("GET /health body = %q, want ok", body)
	}

	headRec := httptest.NewRecorder()
	a.Handler.ServeHTTP(headRec, httptest.NewRequest(http.MethodHead, "/health", nil))
	if headRec.Code != http.StatusOK {
		t.Fatalf("HEAD /health = %d: %s", headRec.Code, headRec.Body.String())
	}
}

// [docs/specs/auth.md] SCENARIO: 3
func TestLoginPageIsSelfContainedWithoutExternalAssets(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithEnv("CHRONICLER_PASSWORD", "secret-pass"))
	rec := a.Get("/login")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /login = %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{`<style>`, `<form method="post" action="/login">`, `name="password"`} {
		if !strings.Contains(body, want) {
			t.Errorf("GET /login missing %q", want)
		}
	}
	if strings.Contains(body, "/assets/") {
		t.Errorf("GET /login must not reference /assets/: %s", body)
	}

	headRec := httptest.NewRecorder()
	a.Handler.ServeHTTP(headRec, httptest.NewRequest(http.MethodHead, "/login", nil))
	if headRec.Code != http.StatusOK {
		t.Fatalf("HEAD /login = %d: %s", headRec.Code, headRec.Body.String())
	}
}

func loginSessionCookie(t *testing.T, a *harness.App, password string, headers ...string) (*httptest.ResponseRecorder, *http.Cookie) {
	t.Helper()
	form := url.Values{"password": {password}}
	rec := a.Post("/login", form, headers...)
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			return rec, c
		}
	}
	return rec, nil
}

// [docs/specs/auth.md] SCENARIO: 4
func TestLoginSetsHardenedCookieAndGrantsRouteAccess(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithEnv("CHRONICLER_PASSWORD", "secret-pass"))

	rec, cookie := loginSessionCookie(t, a, "secret-pass")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("POST /login = %d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	if cookie == nil || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.Secure {
		t.Fatalf("http cookie = %+v", cookie)
	}

	httpsRec, httpsCookie := loginSessionCookie(t, a, "secret-pass", "X-Forwarded-Proto", "https")
	if httpsRec.Code != http.StatusSeeOther || httpsCookie == nil || !httpsCookie.Secure {
		t.Fatalf("https cookie = %+v (status=%d)", httpsCookie, httpsRec.Code)
	}

	for _, path := range []string{"/", "/assets/app.js", "/data/images/a.png", "/screen?parts=header", "/debug/state"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(cookie)
		res := httptest.NewRecorder()
		a.Handler.ServeHTTP(res, req)
		if res.Code != http.StatusOK {
			t.Errorf("authed GET %s = %d: %s", path, res.Code, res.Body.String())
		}
	}

	loginReq := httptest.NewRequest(http.MethodGet, "/login", nil)
	loginReq.AddCookie(cookie)
	loginRes := httptest.NewRecorder()
	a.Handler.ServeHTTP(loginRes, loginReq)
	if loginRes.Code != http.StatusSeeOther || loginRes.Header().Get("Location") != "/" {
		t.Fatalf("authed GET /login = %d loc=%q", loginRes.Code, loginRes.Header().Get("Location"))
	}
}

// [docs/specs/auth.md] SCENARIO: 5
func TestRepeatedWrongPasswordsTriggerDeterministicBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := harness.New(t, harness.WithEnv("CHRONICLER_PASSWORD", "secret-pass"))

		for i := 1; i <= 3; i++ {
			rec, cookie := loginSessionCookie(t, a, "wrong")
			if rec.Code != http.StatusUnauthorized || cookie != nil {
				t.Fatalf("attempt %d: code=%d cookie=%v", i, rec.Code, cookie)
			}
		}

		// Cooldown is active: even the right password returns 429.
		blockedRec, blockedCookie := loginSessionCookie(t, a, "secret-pass")
		if blockedRec.Code != http.StatusTooManyRequests || blockedRec.Header().Get("Retry-After") == "" || blockedCookie != nil {
			t.Fatalf("during cooldown: code=%d retry-after=%q cookie=%v", blockedRec.Code, blockedRec.Header().Get("Retry-After"), blockedCookie)
		}

		time.Sleep(time.Second)

		okRec, okCookie := loginSessionCookie(t, a, "secret-pass")
		if okRec.Code != http.StatusSeeOther || okCookie == nil {
			t.Fatalf("after cooldown: code=%d cookie=%v", okRec.Code, okCookie)
		}
	})
}

// [docs/specs/auth.md] SCENARIO: 6
func TestLogoutInvalidatesSessionAndHeaderReflectsAuthState(t *testing.T) {
	t.Parallel()
	noAuth := harness.New(t)
	if h := noAuth.Screen("header"); strings.Contains(h, "logout-btn") || strings.Contains(h, "/logout") {
		t.Fatalf("header without auth unexpectedly shows logout: %s", h)
	}

	a := harness.New(t, harness.WithEnv("CHRONICLER_PASSWORD", "secret-pass"))
	_, cookie := loginSessionCookie(t, a, "secret-pass")
	if cookie == nil {
		t.Fatal("expected session cookie")
	}

	hdrReq := httptest.NewRequest(http.MethodGet, "/screen?parts=header", nil)
	hdrReq.AddCookie(cookie)
	hdrRec := httptest.NewRecorder()
	a.Handler.ServeHTTP(hdrRec, hdrReq)
	if hdrRec.Code != http.StatusOK || !strings.Contains(hdrRec.Body.String(), `action="/logout"`) || !strings.Contains(hdrRec.Body.String(), `id="logout-btn"`) {
		t.Fatalf("authed header missing logout: %d %s", hdrRec.Code, hdrRec.Body.String())
	}

	logoutReq := httptest.NewRequest(http.MethodPost, "/logout", nil)
	logoutReq.AddCookie(cookie)
	logoutRec := httptest.NewRecorder()
	a.Handler.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusSeeOther || logoutRec.Header().Get("Location") != "/login" {
		t.Fatalf("POST /logout = %d loc=%q", logoutRec.Code, logoutRec.Header().Get("Location"))
	}
	var cleared *http.Cookie
	for _, c := range logoutRec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			cleared = c
		}
	}
	if cleared == nil || cleared.MaxAge >= 0 || cleared.Value != "" {
		t.Fatalf("logout did not clear cookie: %+v", cleared)
	}

	afterReq := httptest.NewRequest(http.MethodGet, "/screen?parts=header", nil)
	afterReq.AddCookie(cookie)
	afterRec := httptest.NewRecorder()
	a.Handler.ServeHTTP(afterRec, afterReq)
	if afterRec.Code != http.StatusUnauthorized {
		t.Fatalf("old cookie after logout = %d, want 401; body=%q", afterRec.Code, afterRec.Body.String())
	}
}

// [docs/specs/auth.md] SCENARIO: 7
func TestCrossSiteLoginAndLogoutRejected(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithEnv("CHRONICLER_PASSWORD", "secret-pass"))

	for _, hdr := range [][2]string{
		{"Sec-Fetch-Site", "cross-site"},
		{"Origin", "https://evil.example"},
	} {
		rec := a.Post("/login", url.Values{"password": {"secret-pass"}}, hdr[0], hdr[1])
		if rec.Code != http.StatusForbidden {
			t.Errorf("POST /login with %s=%s = %d, want 403", hdr[0], hdr[1], rec.Code)
		}
	}

	_, cookie := loginSessionCookie(t, a, "secret-pass")
	if cookie == nil {
		t.Fatal("expected session cookie")
	}
	logoutReq := httptest.NewRequest(http.MethodPost, "/logout", io.Reader(nil))
	logoutReq.AddCookie(cookie)
	logoutReq.Header.Set("Sec-Fetch-Site", "cross-site")
	logoutRec := httptest.NewRecorder()
	a.Handler.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusForbidden {
		t.Fatalf("cross-site POST /logout = %d, want 403", logoutRec.Code)
	}

	// Session cookie must still work after the blocked cross-site logout.
	stillReq := httptest.NewRequest(http.MethodGet, "/screen?parts=header", nil)
	stillReq.AddCookie(cookie)
	stillRec := httptest.NewRecorder()
	a.Handler.ServeHTTP(stillRec, stillReq)
	if stillRec.Code != http.StatusOK {
		t.Fatalf("session after blocked cross-site logout = %d, want 200", stillRec.Code)
	}
}
