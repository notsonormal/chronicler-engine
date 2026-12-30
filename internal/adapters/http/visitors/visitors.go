// Package visitors routes HTTP requests to isolated per-visitor engine instances
// keyed by a hardened random cookie, enforcing capacity and idle eviction.
package visitors

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/auth"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
)

const (
	// VisitorCookieName holds the random per-visitor session identifier.
	VisitorCookieName = "chronicler_visitor"

	DefaultMaxVisitors = 64
	DefaultIdleTTL     = 10 * time.Minute
	defaultReapEvery   = time.Minute
)

// Session is one isolated visitor engine instance.
type Session struct {
	Handler http.Handler
	Close   func() error
}

// Factory constructs a fresh isolated visitor Session.
type Factory func(ctx context.Context) (Session, error)

// Config configures a visitor Manager.
type Config struct {
	Factory     Factory
	MaxVisitors int
	IdleTTL     time.Duration
	Clock       func() time.Time
	Log         *slog.Logger
}

type visitorEntry struct {
	token    string
	session  Session
	lastSeen time.Time
	inFlight int
}

// Manager maintains per-visitor sessions, capacity caps, and idle eviction.
type Manager struct {
	factory     Factory
	maxVisitors int
	idleTTL     time.Duration
	clock       func() time.Time
	log         *slog.Logger

	mu       sync.Mutex
	visitors map[string]*visitorEntry
	creating int
	closed   bool
	stopOnce sync.Once
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

// New creates a Manager. Factory must be non-nil.
func New(cfg Config) (*Manager, error) {
	if cfg.Factory == nil {
		return nil, errors.New("visitors: factory must not be nil")
	}
	maxVisitors := cfg.MaxVisitors
	if maxVisitors <= 0 {
		maxVisitors = DefaultMaxVisitors
	}
	idleTTL := cfg.IdleTTL
	if idleTTL <= 0 {
		idleTTL = DefaultIdleTTL
	}
	clock := cfg.Clock
	if clock == nil {
		clock = func() time.Time { return time.Now().UTC() }
	}
	log := cfg.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Manager{
		factory:     cfg.Factory,
		maxVisitors: maxVisitors,
		idleTTL:     idleTTL,
		clock:       clock,
		log:         log,
		visitors:    make(map[string]*visitorEntry),
		stopCh:      make(chan struct{}),
	}, nil
}

// ActiveCount returns the number of live visitor sessions.
func (m *Manager) ActiveCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.visitors)
}

func (m *Manager) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	entry, isNew, err := m.acquireVisitor(r)
	if err != nil {
		if errors.Is(err, errAtCapacity) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Retry-After", "60")
			httpkit.Fragment(w, http.StatusServiceUnavailable,
				"The server is full right now.",
				"Too many visitors are playing at once. Please try again in a few minutes.")
			return
		}
		if errors.Is(err, errManagerClosed) {
			w.Header().Set("Cache-Control", "no-store")
			httpkit.Fragment(w, http.StatusServiceUnavailable,
				"The server is shutting down.",
				"Please try again shortly.")
			return
		}
		m.log.Error("failed to start visitor engine", "error", err)
		httpkit.Fragment(w, http.StatusInternalServerError,
			"Could not start a new game session.",
			"Please refresh the page and try again.")
		return
	}
	defer m.releaseVisitor(entry)

	if isNew {
		setVisitorCookie(w, r, entry.token)
	}
	entry.session.Handler.ServeHTTP(w, r)
}

var (
	errAtCapacity    = errors.New("visitor capacity reached")
	errManagerClosed = errors.New("visitor manager closed")
)

func (m *Manager) acquireVisitor(r *http.Request) (*visitorEntry, bool, error) {
	now := m.now()
	var token string
	if c, err := r.Cookie(VisitorCookieName); err == nil {
		token = c.Value
	}

	var toClose []*visitorEntry
	defer func() { closeEntries(toClose) }()

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, false, errManagerClosed
	}
	if token != "" {
		if existing, ok := m.visitors[token]; ok {
			if existing.inFlight == 0 && m.expiredLocked(existing, now) {
				delete(m.visitors, token)
				toClose = append(toClose, existing)
			} else {
				existing.lastSeen = now
				existing.inFlight++
				m.wg.Add(1)
				m.mu.Unlock()
				return existing, false, nil
			}
		}
	}

	// Reclaim any already-idle entries before enforcing the visitor cap.
	toClose = append(toClose, m.drainExpiredLocked(now)...)
	if len(m.visitors)+m.creating >= m.maxVisitors {
		m.mu.Unlock()
		m.log.Warn("visitor capacity reached", "active_visitors", m.maxVisitors)
		return nil, false, errAtCapacity
	}
	m.creating++
	m.wg.Add(1)
	m.mu.Unlock()

	closeEntries(toClose)
	toClose = nil

	sess, err := m.factory(r.Context())
	if err != nil {
		m.mu.Lock()
		m.creating--
		m.mu.Unlock()
		m.wg.Done()
		return nil, false, err
	}
	if sess.Handler == nil {
		if sess.Close != nil {
			_ = sess.Close()
		}
		m.mu.Lock()
		m.creating--
		m.mu.Unlock()
		m.wg.Done()
		return nil, false, errors.New("visitors: factory returned nil handler")
	}

	m.mu.Lock()
	m.creating--
	if m.closed {
		m.mu.Unlock()
		if sess.Close != nil {
			_ = sess.Close()
		}
		m.wg.Done()
		return nil, false, errManagerClosed
	}
	newToken := m.uniqueTokenLocked()
	entry := &visitorEntry{
		token:    newToken,
		session:  sess,
		lastSeen: m.now(),
		inFlight: 1,
	}
	m.visitors[newToken] = entry
	m.mu.Unlock()
	return entry, true, nil
}

func (m *Manager) releaseVisitor(entry *visitorEntry) {
	now := m.now()
	m.mu.Lock()
	entry.inFlight--
	entry.lastSeen = now
	m.mu.Unlock()
	m.wg.Done()
}

// EvictIdle removes and closes all visitor sessions that have no in-flight HTTP
// requests and have been idle for at least IdleTTL. Returns the number evicted.
func (m *Manager) EvictIdle() int {
	now := m.now()
	m.mu.Lock()
	expired := m.drainExpiredLocked(now)
	m.mu.Unlock()
	if len(expired) > 0 {
		closeEntries(expired)
		m.log.Info("evicted idle visitors", "count", len(expired), "active_visitors", m.ActiveCount())
	}
	return len(expired)
}

// StartReaper periodically calls EvictIdle until ctx is cancelled or Close is called.
func (m *Manager) StartReaper(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = defaultReapEvery
	}
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-m.stopCh:
				return
			case <-ticker.C:
				m.EvictIdle()
			}
		}
	}()
}

// Close stops accepting new visitors, stops the reaper, waits for in-flight HTTP
// requests and factory calls to finish, and closes every active visitor session cleanly.
func (m *Manager) Close() error {
	m.stopOnce.Do(func() { close(m.stopCh) })
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		m.wg.Wait()
		return nil
	}
	m.closed = true
	entries := make([]*visitorEntry, 0, len(m.visitors))
	for k, e := range m.visitors {
		entries = append(entries, e)
		delete(m.visitors, k)
	}
	m.mu.Unlock()

	m.wg.Wait()
	var firstErr error
	for _, e := range entries {
		if e.session.Close != nil {
			if err := e.session.Close(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

func (m *Manager) now() time.Time { return m.clock().UTC() }

func (m *Manager) expiredLocked(e *visitorEntry, now time.Time) bool {
	return !now.Before(e.lastSeen.Add(m.idleTTL))
}

func (m *Manager) drainExpiredLocked(now time.Time) []*visitorEntry {
	var expired []*visitorEntry
	for k, e := range m.visitors {
		if e.inFlight == 0 && m.expiredLocked(e, now) {
			expired = append(expired, e)
			delete(m.visitors, k)
		}
	}
	return expired
}

func (m *Manager) uniqueTokenLocked() string {
	for {
		tok := randomToken()
		if _, exists := m.visitors[tok]; !exists {
			return tok
		}
	}
}

func randomToken() string {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("visitors: generate visitor token: %v", err))
	}
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func setVisitorCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     VisitorCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   auth.IsHTTPS(r),
	})
}

func closeEntries(entries []*visitorEntry) {
	for _, e := range entries {
		if e.session.Close != nil {
			_ = e.session.Close()
		}
	}
}
