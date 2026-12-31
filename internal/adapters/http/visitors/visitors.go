package visitors

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

const (
	VisitorCookieName = "chronicler_visitor"

	DefaultMaxVisitors = 64
	DefaultIdleTTL     = 10 * time.Minute
	defaultReapEvery   = time.Minute
)

var (
	ErrStaleSave        = errors.New("visitors: stale browser storage generation")
	ErrSessionForgotten = errors.New("visitors: session forgotten")
	ErrAtCapacity       = errors.New("visitor capacity reached")
	ErrManagerClosed    = errors.New("visitor manager closed")
)

type SaveBlob struct {
	Data []byte
	Hash string
}

type SaveSnapshot struct {
	ServerID    string
	Revision    uint32
	Generation  uint64
	Fresh       bool
	State       []byte
	StateHash   string
	Games       map[ident.GameID]SaveBlob
	ImageHashes []string
	Images      map[string]SaveBlob
}

type SaveSession interface {
	Revision() uint32
	DataVersion() uint64
	ServerID() string
	SaveSnapshot() (SaveSnapshot, error)
}

type SessionMeta struct {
	ServerID   string
	Revision   uint32
	Generation uint64
	Fresh      bool
}

type Session struct {
	Handler http.Handler
	Close   func() error
	Save    SaveSession
}

type Factory func(ctx context.Context) (Session, error)

type Config struct {
	Factory     Factory
	MaxVisitors int
	IdleTTL     time.Duration
	Clock       func() time.Time
	Log         *slog.Logger
}

type sessionHandle struct {
	session  Session
	inFlight int
	retired  bool
}

type visitorEntry struct {
	token    string
	handle   *sessionHandle
	lastSeen time.Time
	inFlight int
	baseGen  uint64
	baseVer  uint64
	restored bool
}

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

func (m *Manager) ActiveCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.visitors)
}

func (m *Manager) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	entry, h, isNew, err := m.acquireVisitor(r)
	if err != nil {
		if errors.Is(err, ErrAtCapacity) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Retry-After", "60")
			httpkit.Fragment(w, http.StatusServiceUnavailable,
				"The server is full right now.",
				"Too many visitors are playing at once. Please try again in a few minutes.")
			return
		}
		if errors.Is(err, ErrManagerClosed) {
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
	defer m.releaseVisitor(entry, h)

	if isNew {
		setVisitorCookie(w, r, entry.token)
	}
	h.session.Handler.ServeHTTP(w, r)
}

func (m *Manager) AcquireSaveSession(w http.ResponseWriter, r *http.Request) (SaveSession, SessionMeta, func(), error) {
	entry, h, isNew, err := m.acquireVisitor(r)
	if err != nil {
		return nil, SessionMeta{}, nil, err
	}
	if isNew {
		setVisitorCookie(w, r, entry.token)
	}
	m.mu.Lock()
	meta := sessionMetaLocked(entry, h)
	m.mu.Unlock()
	return h.session.Save, meta, func() { m.releaseVisitor(entry, h) }, nil
}

func (m *Manager) CheckRestoreCapacity(r *http.Request) error {
	now := m.now()
	token := visitorToken(r)
	var toClose []*sessionHandle
	defer func() { closeHandles(toClose) }()

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return ErrManagerClosed
	}
	existing, retired := m.lookupActiveEntryLocked(token, now)
	if retired != nil {
		toClose = append(toClose, retired)
	}
	if existing != nil {
		m.mu.Unlock()
		return nil
	}
	toClose = append(toClose, m.drainExpiredLocked(now)...)
	atCap := len(m.visitors)+m.creating >= m.maxVisitors
	m.mu.Unlock()
	if atCap {
		m.log.Warn("visitor capacity reached", "active_visitors", m.maxVisitors)
		return ErrAtCapacity
	}
	return nil
}

func (m *Manager) CheckRestore(r *http.Request, incomingGen uint64) (SessionMeta, error) {
	now := m.now()
	token := visitorToken(r)
	var toClose []*sessionHandle
	defer func() { closeHandles(toClose) }()

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return SessionMeta{}, ErrManagerClosed
	}
	existing, retired := m.lookupActiveEntryLocked(token, now)
	if retired != nil {
		toClose = append(toClose, retired)
	}
	if existing != nil {
		curGen, _ := existing.generationStateLocked(existing.handle)
		if incomingGen <= curGen {
			meta := sessionMetaLocked(existing, existing.handle)
			m.mu.Unlock()
			return meta, ErrStaleSave
		}
		m.mu.Unlock()
		return SessionMeta{}, nil
	}
	if incomingGen == 0 {
		m.mu.Unlock()
		return SessionMeta{}, ErrStaleSave
	}
	toClose = append(toClose, m.drainExpiredLocked(now)...)
	atCap := len(m.visitors)+m.creating >= m.maxVisitors
	m.mu.Unlock()
	if atCap {
		m.log.Warn("visitor capacity reached", "active_visitors", m.maxVisitors)
		return SessionMeta{}, ErrAtCapacity
	}
	return SessionMeta{}, nil
}

func (m *Manager) ReplaceSession(
	w http.ResponseWriter,
	r *http.Request,
	incomingGen uint64,
	build func(context.Context) (Session, error),
) (replaced bool, meta SessionMeta, err error) {
	if build == nil {
		return false, SessionMeta{}, errors.New("visitors: build function must not be nil")
	}
	now := m.now()
	token := visitorToken(r)

	var toClose []*sessionHandle
	defer func() { closeHandles(toClose) }()

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return false, SessionMeta{}, ErrManagerClosed
	}
	existing, retired := m.lookupActiveEntryLocked(token, now)
	if retired != nil {
		toClose = append(toClose, retired)
	}
	hadExisting := existing != nil
	if hadExisting {
		curGen, _ := existing.generationStateLocked(existing.handle)
		if incomingGen <= curGen {
			meta = sessionMetaLocked(existing, existing.handle)
			m.mu.Unlock()
			return false, meta, ErrStaleSave
		}
		// Keep idle reaper from evicting existing while build runs; ForgetSession can still remove it.
		existing.inFlight++
	} else {
		if incomingGen == 0 {
			m.mu.Unlock()
			return false, SessionMeta{}, ErrStaleSave
		}
		toClose = append(toClose, m.drainExpiredLocked(now)...)
		if len(m.visitors)+m.creating >= m.maxVisitors {
			m.mu.Unlock()
			m.log.Warn("visitor capacity reached", "active_visitors", m.maxVisitors)
			return false, SessionMeta{}, ErrAtCapacity
		}
		m.creating++
	}
	m.wg.Add(1)
	m.mu.Unlock()

	closeHandles(toClose)
	toClose = nil

	releaseReservationLocked := func() {
		if hadExisting {
			existing.inFlight--
		} else {
			m.creating--
		}
	}

	newSess, buildErr := build(r.Context())
	if buildErr != nil {
		if newSess.Close != nil {
			_ = newSess.Close()
		}
		m.mu.Lock()
		releaseReservationLocked()
		m.mu.Unlock()
		m.wg.Done()
		return false, SessionMeta{}, buildErr
	}
	if newSess.Handler == nil {
		if newSess.Close != nil {
			_ = newSess.Close()
		}
		m.mu.Lock()
		releaseReservationLocked()
		m.mu.Unlock()
		m.wg.Done()
		return false, SessionMeta{}, errors.New("visitors: restore builder returned nil handler")
	}

	m.mu.Lock()
	releaseReservationLocked()
	if m.closed {
		m.mu.Unlock()
		if newSess.Close != nil {
			_ = newSess.Close()
		}
		m.wg.Done()
		return false, SessionMeta{}, ErrManagerClosed
	}

	if hadExisting {
		curEntry := m.visitors[token]
		if curEntry != existing {
			m.mu.Unlock()
			if newSess.Close != nil {
				_ = newSess.Close()
			}
			m.wg.Done()
			return false, SessionMeta{}, ErrSessionForgotten
		}
		curGen, _ := curEntry.generationStateLocked(curEntry.handle)
		if incomingGen <= curGen {
			meta = sessionMetaLocked(curEntry, curEntry.handle)
			m.mu.Unlock()
			if newSess.Close != nil {
				_ = newSess.Close()
			}
			m.wg.Done()
			return false, meta, ErrStaleSave
		}
		oldHandle := curEntry.handle
		oldHandle.retired = true
		closeOldNow := oldHandle.inFlight == 0
		newHandle := &sessionHandle{session: newSess}
		curEntry.handle = newHandle
		curEntry.baseGen = incomingGen
		curEntry.baseVer = saveDataVersion(newSess)
		curEntry.restored = true
		curEntry.lastSeen = m.now()
		meta = sessionMetaLocked(curEntry, newHandle)
		m.mu.Unlock()
		m.wg.Done()
		if closeOldNow && oldHandle.session.Close != nil {
			_ = oldHandle.session.Close()
		}
		return true, meta, nil
	}

	if len(m.visitors) >= m.maxVisitors {
		m.mu.Unlock()
		if newSess.Close != nil {
			_ = newSess.Close()
		}
		m.wg.Done()
		m.log.Warn("visitor capacity reached", "active_visitors", m.maxVisitors)
		return false, SessionMeta{}, ErrAtCapacity
	}

	newToken := m.uniqueTokenLocked()
	newHandle := &sessionHandle{session: newSess}
	newEntry := &visitorEntry{
		token:    newToken,
		handle:   newHandle,
		lastSeen: m.now(),
		baseGen:  incomingGen,
		baseVer:  saveDataVersion(newSess),
		restored: true,
	}
	m.visitors[newToken] = newEntry
	meta = sessionMetaLocked(newEntry, newHandle)
	m.mu.Unlock()
	m.wg.Done()
	setVisitorCookie(w, r, newToken)
	return true, meta, nil
}

func (m *Manager) ForgetSession(w http.ResponseWriter, r *http.Request) {
	var token string
	if c, err := r.Cookie(VisitorCookieName); err == nil {
		token = c.Value
	}
	var toClose *sessionHandle
	if token != "" {
		m.mu.Lock()
		if entry, ok := m.visitors[token]; ok {
			delete(m.visitors, token)
			entry.handle.retired = true
			if entry.handle.inFlight == 0 {
				toClose = entry.handle
			}
		}
		m.mu.Unlock()
	}
	if toClose != nil && toClose.session.Close != nil {
		_ = toClose.session.Close()
	}
	clearVisitorCookie(w, r)
}

func (m *Manager) acquireVisitor(r *http.Request) (*visitorEntry, *sessionHandle, bool, error) {
	now := m.now()
	var token string
	if c, err := r.Cookie(VisitorCookieName); err == nil {
		token = c.Value
	}

	var toClose []*sessionHandle
	defer func() { closeHandles(toClose) }()

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, nil, false, ErrManagerClosed
	}
	if token != "" {
		if existing, ok := m.visitors[token]; ok {
			if existing.inFlight == 0 && m.expiredLocked(existing, now) {
				delete(m.visitors, token)
				existing.handle.retired = true
				toClose = append(toClose, existing.handle)
			} else {
				h := existing.handle
				existing.lastSeen = now
				existing.inFlight++
				h.inFlight++
				m.wg.Add(1)
				m.mu.Unlock()
				return existing, h, false, nil
			}
		}
	}

	toClose = append(toClose, m.drainExpiredLocked(now)...)
	if len(m.visitors)+m.creating >= m.maxVisitors {
		m.mu.Unlock()
		m.log.Warn("visitor capacity reached", "active_visitors", m.maxVisitors)
		return nil, nil, false, ErrAtCapacity
	}
	m.creating++
	m.wg.Add(1)
	m.mu.Unlock()

	closeHandles(toClose)
	toClose = nil

	sess, err := m.factory(r.Context())
	if err != nil {
		m.mu.Lock()
		m.creating--
		m.mu.Unlock()
		m.wg.Done()
		return nil, nil, false, err
	}
	if sess.Handler == nil {
		if sess.Close != nil {
			_ = sess.Close()
		}
		m.mu.Lock()
		m.creating--
		m.mu.Unlock()
		m.wg.Done()
		return nil, nil, false, errors.New("visitors: factory returned nil handler")
	}

	m.mu.Lock()
	m.creating--
	if m.closed {
		m.mu.Unlock()
		if sess.Close != nil {
			_ = sess.Close()
		}
		m.wg.Done()
		return nil, nil, false, ErrManagerClosed
	}
	newToken := m.uniqueTokenLocked()
	h := &sessionHandle{
		session:  sess,
		inFlight: 1,
	}
	entry := &visitorEntry{
		token:    newToken,
		handle:   h,
		lastSeen: m.now(),
		inFlight: 1,
		baseVer:  saveDataVersion(sess),
	}
	m.visitors[newToken] = entry
	m.mu.Unlock()
	return entry, h, true, nil
}

func (m *Manager) releaseVisitor(entry *visitorEntry, h *sessionHandle) {
	now := m.now()
	m.mu.Lock()
	entry.inFlight--
	entry.lastSeen = now
	h.inFlight--
	closeNow := h.retired && h.inFlight == 0
	m.mu.Unlock()
	m.wg.Done()
	if closeNow && h.session.Close != nil {
		_ = h.session.Close()
	}
}

func (m *Manager) EvictIdle() int {
	now := m.now()
	m.mu.Lock()
	expired := m.drainExpiredLocked(now)
	m.mu.Unlock()
	if len(expired) > 0 {
		closeHandles(expired)
		m.log.Info("evicted idle visitors", "count", len(expired), "active_visitors", m.ActiveCount())
	}
	return len(expired)
}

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

func (m *Manager) Close() error {
	m.stopOnce.Do(func() { close(m.stopCh) })
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		m.wg.Wait()
		return nil
	}
	m.closed = true
	handles := make([]*sessionHandle, 0, len(m.visitors))
	for k, e := range m.visitors {
		e.handle.retired = true
		handles = append(handles, e.handle)
		delete(m.visitors, k)
	}
	m.mu.Unlock()

	m.wg.Wait()
	var firstErr error
	for _, h := range handles {
		if h.session.Close != nil {
			if err := h.session.Close(); err != nil && firstErr == nil {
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

func (m *Manager) drainExpiredLocked(now time.Time) []*sessionHandle {
	var expired []*sessionHandle
	for k, e := range m.visitors {
		if e.inFlight == 0 && m.expiredLocked(e, now) {
			e.handle.retired = true
			expired = append(expired, e.handle)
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

func visitorToken(r *http.Request) string {
	if c, err := r.Cookie(VisitorCookieName); err == nil {
		return c.Value
	}
	return ""
}

func (m *Manager) lookupActiveEntryLocked(token string, now time.Time) (existing *visitorEntry, retired *sessionHandle) {
	if token == "" {
		return nil, nil
	}
	e, ok := m.visitors[token]
	if !ok {
		return nil, nil
	}
	if e.inFlight == 0 && m.expiredLocked(e, now) {
		delete(m.visitors, token)
		e.handle.retired = true
		return nil, e.handle
	}
	return e, nil
}

func saveDataVersion(s Session) uint64 {
	if s.Save == nil {
		return 0
	}
	return s.Save.DataVersion()
}

func (e *visitorEntry) generationStateLocked(h *sessionHandle) (gen uint64, fresh bool) {
	var ver uint64
	if h != nil && h.session.Save != nil {
		ver = h.session.Save.DataVersion()
	}
	if !e.restored && ver <= e.baseVer {
		return 0, true
	}
	var delta uint64
	if ver > e.baseVer {
		delta = ver - e.baseVer
	}
	return e.baseGen + delta, false
}

func sessionMetaLocked(e *visitorEntry, h *sessionHandle) SessionMeta {
	gen, fresh := e.generationStateLocked(h)
	var rev uint32
	var srv string
	if h != nil && h.session.Save != nil {
		rev = h.session.Save.Revision()
		srv = h.session.Save.ServerID()
	}
	return SessionMeta{
		ServerID:   srv,
		Revision:   rev,
		Generation: gen,
		Fresh:      fresh,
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
		Secure:   isHTTPS(r),
	})
}

func clearVisitorCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     VisitorCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPS(r),
	})
}

func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https")
}

func closeHandles(handles []*sessionHandle) {
	for _, h := range handles {
		if h.session.Close != nil {
			_ = h.session.Close()
		}
	}
}
