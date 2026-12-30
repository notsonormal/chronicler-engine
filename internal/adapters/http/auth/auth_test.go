package auth_test

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/auth"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
}

func TestGuardDisabledPassesAllRequests(t *testing.T) {
	t.Parallel()
	for _, pw := range []string{"", "   ", "\t\n"} {
		g := auth.New(auth.Config{Password: pw})
		if g.Enabled() {
			t.Fatalf("Password=%q unexpectedly enabled guard", pw)
		}
		called := false
		h := g.Protect(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			called = true
			w.WriteHeader(http.StatusOK)
		}), nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/screen", nil))
		if !called || rec.Code != http.StatusOK {
			t.Fatalf("disabled guard blocked request: called=%v code=%d", called, rec.Code)
		}
	}
}

func TestGuardBlocksProtectedRoutesUntilAuthenticated(t *testing.T) {
	t.Parallel()
	clk := newFakeClock()
	g := auth.New(auth.Config{Password: "correct-horse", Clock: clk.Now})
	h := g.Protect(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("protected:" + r.URL.Path))
		}),
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("public:" + r.URL.Path))
		}),
	)

	// Public routes pass unauthenticated via the public handler.
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/health"},
		{http.MethodHead, "/health"},
		{http.MethodGet, "/login"},
		{http.MethodHead, "/login"},
		{http.MethodPost, "/login"},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Body.String(), "public:") {
			t.Fatalf("%s %s = %d %q", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}

	// Browser navigation redirects 303 to /login.
	nav := httptest.NewRequest(http.MethodGet, "/", nil)
	nav.Header.Set("Accept", "text/html")
	navRec := httptest.NewRecorder()
	h.ServeHTTP(navRec, nav)
	if navRec.Code != http.StatusSeeOther || navRec.Header().Get("Location") != "/login" {
		t.Fatalf("browser nav = %d loc=%q", navRec.Code, navRec.Header().Get("Location"))
	}

	// HTMX request receives 401 with HX-Redirect: /login.
	htmxReq := httptest.NewRequest(http.MethodGet, "/fragment/connections/new", nil)
	htmxReq.Header.Set("HX-Request", "true")
	htmxRec := httptest.NewRecorder()
	h.ServeHTTP(htmxRec, htmxReq)
	if htmxRec.Code != http.StatusUnauthorized || htmxRec.Header().Get("HX-Redirect") != "/login" {
		t.Fatalf("htmx req = %d hx-redirect=%q", htmxRec.Code, htmxRec.Header().Get("HX-Redirect"))
	}

	// API / asset / POST requests receive 401 with no app data.
	for _, req := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/screen?parts=header", nil),
		httptest.NewRequest(http.MethodGet, "/assets/styles.css", nil),
		httptest.NewRequest(http.MethodGet, "/data/images/a.png", nil),
		httptest.NewRequest(http.MethodPost, "/logout", nil),
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized || strings.Contains(rec.Body.String(), "protected:") {
			t.Fatalf("%s %s = %d %q", req.Method, req.URL.Path, rec.Code, rec.Body.String())
		}
	}

	// Authenticate and verify cookie grants access until logout or expiry.
	loginReq := httptest.NewRequest(http.MethodPost, "/login", nil)
	res := g.Authenticate(loginReq, "correct-horse")
	if !res.OK || res.Token == "" {
		t.Fatalf("Authenticate failed: %+v", res)
	}

	authedReq := httptest.NewRequest(http.MethodGet, "/screen", nil)
	authedReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: res.Token})
	authedRec := httptest.NewRecorder()
	h.ServeHTTP(authedRec, authedReq)
	if authedRec.Code != http.StatusOK || authedRec.Body.String() != "protected:/screen" {
		t.Fatalf("authed /screen = %d %q", authedRec.Code, authedRec.Body.String())
	}

	// Logout invalidates the session token.
	g.Logout(authedReq)
	afterLogout := httptest.NewRecorder()
	h.ServeHTTP(afterLogout, authedReq)
	if afterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("after logout = %d, want 401", afterLogout.Code)
	}
}

func TestAuthenticateBackoffWithClock(t *testing.T) {
	t.Parallel()
	clk := newFakeClock()
	g := auth.New(auth.Config{Password: "secret", Clock: clk.Now})
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.RemoteAddr = "203.0.113.10:4242"

	// First 2 wrong attempts fail without arming a cooldown; 3rd wrong attempt arms 1s.
	for i := 1; i <= 3; i++ {
		out := g.Authenticate(req, "wrong")
		if out.OK || out.Blocked {
			t.Fatalf("attempt %d: %+v, want unblocked failure", i, out)
		}
	}

	// During the 1s cooldown, even the correct password is blocked.
	blocked := g.Authenticate(req, "secret")
	if !blocked.Blocked || blocked.OK || blocked.RetryAfter != time.Second {
		t.Fatalf("blocked attempt = %+v, want Blocked with RetryAfter=1s", blocked)
	}

	// Another client IP is not blocked by the first client's per-client bucket.
	otherReq := httptest.NewRequest(http.MethodPost, "/login", nil)
	otherReq.RemoteAddr = "203.0.113.11:1234"
	if out := g.Authenticate(otherReq, "secret"); !out.OK {
		t.Fatalf("other client = %+v, want OK", out)
	}

	// Advance clock by 1s; wrong attempt arms 2s cooldown.
	clk.Advance(time.Second)
	fourthWrong := g.Authenticate(req, "still-wrong")
	if fourthWrong.OK || fourthWrong.Blocked {
		t.Fatalf("fourth wrong = %+v, want unblocked failure", fourthWrong)
	}
	blockedTwo := g.Authenticate(req, "secret")
	if !blockedTwo.Blocked || blockedTwo.RetryAfter != 2*time.Second {
		t.Fatalf("2s blocked attempt = %+v", blockedTwo)
	}

	// Advance past 2s; correct password succeeds and resets backoff.
	clk.Advance(2 * time.Second)
	ok := g.Authenticate(req, "secret")
	if !ok.OK || ok.Token == "" {
		t.Fatalf("login after cooldown = %+v", ok)
	}
}

func TestSessionCookieAttributesAndHTTPSDetection(t *testing.T) {
	t.Parallel()

	var nilGuard *auth.Guard
	if nilGuard.SessionMaxAge() != 0 {
		t.Fatalf("nil Guard SessionMaxAge() = %d, want 0", nilGuard.SessionMaxAge())
	}

	httpRec := httptest.NewRecorder()
	httpReq := httptest.NewRequest(http.MethodPost, "/login", nil)
	auth.SetSessionCookie(httpRec, httpReq, "tok1", 3600)
	c1 := httpRec.Result().Cookies()[0]
	if !c1.HttpOnly || c1.SameSite != http.SameSiteLaxMode || c1.Path != "/" || c1.Secure {
		t.Fatalf("http cookie = %+v", c1)
	}

	proxyRec := httptest.NewRecorder()
	proxyReq := httptest.NewRequest(http.MethodPost, "/login", nil)
	proxyReq.Header.Set("X-Forwarded-Proto", "https, http")
	auth.SetSessionCookie(proxyRec, proxyReq, "tok2", 3600)
	c2 := proxyRec.Result().Cookies()[0]
	if !c2.Secure {
		t.Fatalf("forwarded-https cookie missing Secure: %+v", c2)
	}

	tlsRec := httptest.NewRecorder()
	tlsReq := httptest.NewRequest(http.MethodPost, "/login", nil)
	tlsReq.TLS = &tls.ConnectionState{}
	auth.ClearSessionCookie(tlsRec, tlsReq)
	c3 := tlsRec.Result().Cookies()[0]
	if !c3.Secure || c3.MaxAge != -1 || c3.Value != "" {
		t.Fatalf("clear tls cookie = %+v", c3)
	}
}
