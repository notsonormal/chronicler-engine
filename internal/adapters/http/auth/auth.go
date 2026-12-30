// Package auth guards the HTTP server with an optional instance password,
// hardened session cookies, and deterministic wrong-try backoff.
//
// Cookie-based login is used instead of HTTP Basic Auth because Basic Auth has
// no reliable browser logout, lacks HttpOnly/SameSite/Secure cookie attributes,
// and offers no custom rate-limited login UI.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// SessionCookieName holds the random session token when instance auth is active.
	SessionCookieName = "chronicler_session"

	defaultSessionTTL = 24 * time.Hour
	maxSessions       = 256
	maxClientBuckets  = 4096

	freeClientAttempts = 3
	freeGlobalAttempts = 20
	baseBackoff        = time.Second
	maxBackoff         = 60 * time.Second
)

// Config configures an instance password Guard.
type Config struct {
	// Password enables instance auth when non-empty after trimming whitespace check.
	Password string
	// Clock supplies UTC timestamps; nil uses time.Now().UTC().
	Clock func() time.Time
	// SessionTTL overrides the session lifetime; non-positive uses 24 hours.
	SessionTTL time.Duration
}

type AttemptOutcome struct {
	OK         bool
	Blocked    bool
	RetryAfter time.Duration
	Token      string
}

type failureBucket struct {
	failures     int
	blockedUntil time.Time
	lastSeen     time.Time
}

// Guard enforces instance-wide password authentication for HTTP requests.
type Guard struct {
	enabled      bool
	passwordHash [32]byte
	clock        func() time.Time
	sessionTTL   time.Duration

	mu       sync.Mutex
	sessions map[string]time.Time
	clients  map[string]*failureBucket
	global   failureBucket
}

// New creates a Guard. When cfg.Password is empty or whitespace-only, auth is inactive.
func New(cfg Config) *Guard {
	clock := cfg.Clock
	if clock == nil {
		clock = func() time.Time { return time.Now().UTC() }
	}
	ttl := cfg.SessionTTL
	if ttl <= 0 {
		ttl = defaultSessionTTL
	}
	g := &Guard{
		clock:      clock,
		sessionTTL: ttl,
		sessions:   make(map[string]time.Time),
		clients:    make(map[string]*failureBucket),
	}
	if strings.TrimSpace(cfg.Password) != "" {
		g.enabled = true
		g.passwordHash = sha256.Sum256([]byte(cfg.Password))
	}
	return g
}

// Enabled reports whether an instance password is configured.
func (g *Guard) Enabled() bool {
	return g != nil && g.enabled
}

// Protect enforces instance authentication when enabled. Public routes (/health
// and /login) bypass session checks via public; authenticated requests run
// protected; unauthenticated requests to any other route are rejected before
// protected (and before revision stamping) runs. When disabled, protected runs directly.
func (g *Guard) Protect(protected, public http.Handler) http.Handler {
	if !g.Enabled() {
		return protected
	}
	if public == nil {
		public = protected
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isPublicRoute(r) {
			public.ServeHTTP(w, r)
			return
		}
		if g.Authenticated(r) {
			protected.ServeHTTP(w, r)
			return
		}
		writeUnauthenticated(w, r)
	})
}

func isPublicRoute(r *http.Request) bool {
	isGetOrHead := r.Method == http.MethodGet || r.Method == http.MethodHead
	if isGetOrHead && r.URL.Path == "/health" {
		return true
	}
	if (isGetOrHead || r.Method == http.MethodPost) && r.URL.Path == "/login" {
		return true
	}
	return false
}

func writeUnauthenticated(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if strings.EqualFold(r.Header.Get("HX-Request"), "true") {
		w.Header().Set("HX-Redirect", "/login")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if isDocumentNavigation(r) {
		w.Header().Set("Location", "/login")
		w.WriteHeader(http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte("Authentication required.\n"))
}

func isDocumentNavigation(r *http.Request) bool {
	if r.Method != http.MethodGet {
		return false
	}
	if r.URL.Path == "/" {
		return true
	}
	if strings.EqualFold(r.Header.Get("Sec-Fetch-Dest"), "document") ||
		strings.EqualFold(r.Header.Get("Sec-Fetch-Mode"), "navigate") {
		return true
	}
	return strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/html")
}

// Authenticated reports whether r carries a valid, unexpired session cookie.
func (g *Guard) Authenticated(r *http.Request) bool {
	if !g.Enabled() {
		return true
	}
	c, err := r.Cookie(SessionCookieName)
	if err != nil || c.Value == "" {
		return false
	}
	now := g.now()
	g.mu.Lock()
	defer g.mu.Unlock()
	exp, ok := g.sessions[c.Value]
	if !ok {
		return false
	}
	if !now.Before(exp) {
		delete(g.sessions, c.Value)
		return false
	}
	return true
}

// Authenticate verifies password in constant time, enforces per-client and global
// wrong-attempt backoff, and issues a session token on success.
func (g *Guard) Authenticate(r *http.Request, password string) AttemptOutcome {
	if !g.Enabled() {
		return AttemptOutcome{OK: true}
	}
	now := g.now()
	client := clientKey(r)

	g.mu.Lock()
	defer g.mu.Unlock()

	if rem := remainingCooldown(&g.global, now); rem > 0 {
		return AttemptOutcome{Blocked: true, RetryAfter: rem}
	}
	bucket := g.clients[client]
	if bucket != nil {
		if rem := remainingCooldown(bucket, now); rem > 0 {
			return AttemptOutcome{Blocked: true, RetryAfter: rem}
		}
	}

	submittedHash := sha256.Sum256([]byte(password))
	if subtle.ConstantTimeCompare(submittedHash[:], g.passwordHash[:]) != 1 {
		if bucket == nil {
			g.pruneClients(now)
			bucket = &failureBucket{}
			g.clients[client] = bucket
		}
		recordFailure(bucket, freeClientAttempts, now)
		recordFailure(&g.global, freeGlobalAttempts, now)
		return AttemptOutcome{OK: false}
	}

	delete(g.clients, client)
	g.global = failureBucket{}
	token := g.issueSessionLocked(now)
	return AttemptOutcome{OK: true, Token: token}
}

// Logout invalidates the session cookie on r, if present.
func (g *Guard) Logout(r *http.Request) {
	if !g.Enabled() {
		return
	}
	c, err := r.Cookie(SessionCookieName)
	if err != nil || c.Value == "" {
		return
	}
	g.mu.Lock()
	delete(g.sessions, c.Value)
	g.mu.Unlock()
}

// SetSessionCookie writes the session cookie with HttpOnly, SameSite=Lax, and
// Secure when served over HTTPS.
func SetSessionCookie(w http.ResponseWriter, r *http.Request, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   IsHTTPS(r),
	})
}

// ClearSessionCookie expires the session cookie immediately.
func ClearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0).UTC(),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   IsHTTPS(r),
	})
}

// SessionMaxAge returns the cookie Max-Age in seconds.
func (g *Guard) SessionMaxAge() int {
	if g == nil {
		return 0
	}
	return int(g.sessionTTL.Seconds())
}

// IsHTTPS reports whether the request arrived over TLS or an HTTPS proxy hop.
func IsHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	proto := r.Header.Get("X-Forwarded-Proto")
	if first, _, ok := strings.Cut(proto, ","); ok {
		proto = first
	}
	return strings.EqualFold(strings.TrimSpace(proto), "https")
}

// RetryAfterHeader formats a duration as whole ceiling seconds for Retry-After.
func RetryAfterHeader(d time.Duration) string {
	secs := int((d + time.Second - 1) / time.Second)
	if secs < 1 {
		secs = 1
	}
	return strconv.Itoa(secs)
}

func (g *Guard) now() time.Time {
	return g.clock().UTC()
}

func (g *Guard) issueSessionLocked(now time.Time) string {
	for tok, exp := range g.sessions {
		if !now.Before(exp) {
			delete(g.sessions, tok)
		}
	}
	for len(g.sessions) >= maxSessions {
		var oldestTok string
		var oldestExp time.Time
		for tok, exp := range g.sessions {
			if oldestTok == "" || exp.Before(oldestExp) {
				oldestTok = tok
				oldestExp = exp
			}
		}
		if oldestTok == "" {
			break
		}
		delete(g.sessions, oldestTok)
	}
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("auth: generate session token: %v", err))
	}
	token := base64.RawURLEncoding.EncodeToString(b[:])
	g.sessions[token] = now.Add(g.sessionTTL)
	return token
}

func (g *Guard) pruneClients(now time.Time) {
	if len(g.clients) < maxClientBuckets {
		return
	}
	for key, b := range g.clients {
		if now.After(b.blockedUntil) && now.Sub(b.lastSeen) > maxBackoff {
			delete(g.clients, key)
		}
	}
	if len(g.clients) < maxClientBuckets {
		return
	}
	var oldestKey string
	var oldestTime time.Time
	for key, b := range g.clients {
		if oldestKey == "" || b.lastSeen.Before(oldestTime) {
			oldestKey = key
			oldestTime = b.lastSeen
		}
	}
	if oldestKey != "" {
		delete(g.clients, oldestKey)
	}
}

func remainingCooldown(b *failureBucket, now time.Time) time.Duration {
	if b.blockedUntil.IsZero() || !now.Before(b.blockedUntil) {
		return 0
	}
	return b.blockedUntil.Sub(now)
}

func recordFailure(b *failureBucket, freeAttempts int, now time.Time) {
	b.failures++
	b.lastSeen = now
	if b.failures < freeAttempts {
		return
	}
	shift := min(b.failures-freeAttempts, 10)
	delay := min(baseBackoff<<shift, maxBackoff)
	b.blockedUntil = now.Add(delay)
}

func clientKey(r *http.Request) string {
	addr := strings.TrimSpace(r.RemoteAddr)
	if addr == "" {
		return "unknown"
	}
	if host, _, err := net.SplitHostPort(addr); err == nil && host != "" {
		return host
	}
	return addr
}
