package scenarios_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/notsonormal/chronicler-engine/assets"
	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/auth"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/visitors"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/wiring"
)

type visitorRig struct {
	handler http.Handler
	mgr     *visitors.Manager
	model   *mock.Model
	clock   *rigClock
	obs     *rigObserver
}

type rigClock struct {
	mu  sync.Mutex
	cur time.Time
}

func (c *rigClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cur
}

func (c *rigClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.cur = c.cur.Add(d)
	c.mu.Unlock()
}

type rigObserver struct {
	mu sync.Mutex
	ch chan struct{}
}

func newRigObserver() *rigObserver { return &rigObserver{ch: make(chan struct{})} }

func (o *rigObserver) Step(string, observe.Fields) {
	o.mu.Lock()
	close(o.ch)
	o.ch = make(chan struct{})
	o.mu.Unlock()
}

func (o *rigObserver) next() <-chan struct{} {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.ch
}

type visitorRigOpts struct {
	maxVisitors int
	idleTTL     time.Duration
	maxBytes    int64
	password    string
}

func newVisitorRig(t *testing.T, opts visitorRigOpts) *visitorRig {
	t.Helper()
	dataDir := filepath.Join("..", "..", "data")
	shipped, err := datafiles.LoadShippedDirs([]string{dataDir})
	if err != nil {
		t.Fatalf("LoadShippedDirs: %v", err)
	}
	shipped.DefaultSettings.Connections = []settings.Connection{{
		ID: "mock", Name: "Mock", Provider: settings.ProviderMock, Model: "mock-1",
		MaxContextTokens: 32768, MaxOutputTokens: 1024,
	}}
	shipped.DefaultSettings.Slots = settings.ConnectionSlots{Narration: "mock", Quantifier: "mock"}
	cache, err := memstore.PrepareShipped(shipped)
	if err != nil {
		t.Fatalf("PrepareShipped: %v", err)
	}
	renderer, err := render.New()
	if err != nil {
		t.Fatalf("render.New: %v", err)
	}
	clk := &rigClock{cur: time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)}
	mdl := mock.New()
	obs := newRigObserver()
	guard := auth.New(auth.Config{Password: opts.password, Clock: clk.Now})
	forceFalse := false

	mgr, err := visitors.New(visitors.Config{
		MaxVisitors: opts.maxVisitors,
		IdleTTL:     opts.idleTTL,
		Clock:       clk.Now,
		Factory: func(ctx context.Context) (visitors.Session, error) {
			ledger := revision.New(nil)
			store, err := memstore.OpenWithConfig(memstore.Config{
				Options: ports.Options{
					OnCommit: ledger.BumpData,
					Clock:    clk.Now,
				},
				Shipped:  cache,
				MaxBytes: opts.maxBytes,
			})
			if err != nil {
				return visitors.Session{}, err
			}
			wired, err := wiring.Wire(store, wiring.Deps{
				Ledger:          ledger,
				Clock:           clk,
				Models:          mockModels(mdl),
				Observer:        obs,
				Assets:          assets.Files,
				DataDirs:        []string{dataDir},
				StorePrompts:    &forceFalse,
				Renderer:        renderer,
				Auth:            guard,
				SkipAuthProtect: true,
			})
			if err != nil {
				_ = store.Close()
				return visitors.Session{}, err
			}
			if _, err := wired.Games.Boot(ctx, "death_flag", "leon_blackwood"); err != nil {
				wired.Engine.Close()
				_ = store.Close()
				return visitors.Session{}, err
			}
			return visitors.Session{
				Handler: wired.Handler,
				Close: func() error {
					wired.Engine.Close()
					return store.Close()
				},
			}, nil
		},
	})
	if err != nil {
		t.Fatalf("visitors.New: %v", err)
	}
	t.Cleanup(func() { _ = mgr.Close() })

	handler := server.NewStaticMiddleware(server.StaticDeps{
		Renderer:           renderer,
		Assets:             assets.Files,
		DataDirs:           []string{dataDir},
		ResolveStaticImage: datafiles.ResolveStaticImage,
		Auth:               guard,
	}, mgr)
	return &visitorRig{handler: handler, mgr: mgr, model: mdl, clock: clk, obs: obs}
}

type visitorClient struct {
	t       *testing.T
	handler http.Handler
	cookie  *http.Cookie
}

func (r *visitorRig) newClient(t *testing.T) *visitorClient {
	return &visitorClient{t: t, handler: r.handler}
}

func (c *visitorClient) do(req *http.Request) *httptest.ResponseRecorder {
	c.t.Helper()
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	rec := httptest.NewRecorder()
	c.handler.ServeHTTP(rec, req)
	for _, sc := range rec.Result().Cookies() {
		if sc.Name == visitors.VisitorCookieName {
			c.cookie = sc
		}
	}
	return rec
}

func (c *visitorClient) get(target string) *httptest.ResponseRecorder {
	return c.do(httptest.NewRequest(http.MethodGet, target, nil))
}

func (c *visitorClient) postForm(target string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return c.do(req)
}

func (c *visitorClient) waitIdle(obs *rigObserver) {
	c.t.Helper()
	for {
		ch := obs.next()
		rec := c.get("/debug/is_busy")
		if rec.Code == http.StatusOK && rec.Body.String() == "false" {
			return
		}
		<-ch
	}
}

// [docs/specs/visitors.md] SCENARIO: 1
func TestVisitorsReceiveIsolatedEnginesAndHardenedCookies(t *testing.T) {
	t.Parallel()
	rig := newVisitorRig(t, visitorRigOpts{})

	recA := httptest.NewRecorder()
	rig.handler.ServeHTTP(recA, httptest.NewRequest(http.MethodGet, "/", nil))
	if recA.Code != http.StatusOK {
		t.Fatalf("GET / (HTTP) = %d", recA.Code)
	}
	var cookieA *http.Cookie
	for _, c := range recA.Result().Cookies() {
		if c.Name == visitors.VisitorCookieName {
			cookieA = c
		}
	}
	if cookieA == nil || cookieA.Value == "" {
		t.Fatal("missing visitor cookie on HTTP GET /")
	}
	if !cookieA.HttpOnly || cookieA.SameSite != http.SameSiteLaxMode || cookieA.Path != "/" || cookieA.Secure {
		t.Fatalf("HTTP cookie attributes = %+v, want HttpOnly, SameSite=Lax, Path=/, Secure=false", cookieA)
	}

	reqB := httptest.NewRequest(http.MethodGet, "/", nil)
	reqB.Header.Set("X-Forwarded-Proto", "https")
	recB := httptest.NewRecorder()
	rig.handler.ServeHTTP(recB, reqB)
	var cookieB *http.Cookie
	for _, c := range recB.Result().Cookies() {
		if c.Name == visitors.VisitorCookieName {
			cookieB = c
		}
	}
	if cookieB == nil || !cookieB.Secure {
		t.Fatalf("HTTPS forwarded cookie = %+v, want Secure=true", cookieB)
	}

	reqTLS := httptest.NewRequest(http.MethodGet, "/", nil)
	reqTLS.TLS = &tls.ConnectionState{}
	recTLS := httptest.NewRecorder()
	rig.handler.ServeHTTP(recTLS, reqTLS)
	var cookieTLS *http.Cookie
	for _, c := range recTLS.Result().Cookies() {
		if c.Name == visitors.VisitorCookieName {
			cookieTLS = c
		}
	}
	if cookieTLS == nil || !cookieTLS.Secure {
		t.Fatalf("TLS cookie = %+v, want Secure=true", cookieTLS)
	}

	if cookieA.Value == cookieB.Value {
		t.Fatal("expected distinct random visitor cookies")
	}

	changesReqA := httptest.NewRequest(http.MethodGet, "/changes", nil)
	changesReqA.AddCookie(cookieA)
	changesRecA := httptest.NewRecorder()
	rig.handler.ServeHTTP(changesRecA, changesReqA)

	changesReqB := httptest.NewRequest(http.MethodGet, "/changes", nil)
	changesReqB.AddCookie(cookieB)
	changesRecB := httptest.NewRecorder()
	rig.handler.ServeHTTP(changesRecB, changesReqB)

	var chA, chB struct {
		Server   string `json:"server"`
		Revision uint64 `json:"revision"`
	}
	if err := json.Unmarshal(changesRecA.Body.Bytes(), &chA); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(changesRecB.Body.Bytes(), &chB); err != nil {
		t.Fatal(err)
	}
	if chA.Server == "" || chB.Server == "" || chA.Server == chB.Server {
		t.Fatalf("expected distinct server IDs: A=%q B=%q", chA.Server, chB.Server)
	}
}

// [docs/specs/visitors.md] SCENARIO: 2
func TestTwoConcurrentVisitorsAreCompletelyIsolated(t *testing.T) {
	t.Parallel()
	rig := newVisitorRig(t, visitorRigOpts{})
	clientA := rig.newClient(t)
	clientB := rig.newClient(t)

	const (
		secretStoryA   = "VISITOR_A_SECRET_STORY_PHRASE"
		secretWorldA   = "visitor_a_custom_world"
		secretWorldNmA = "Visitor A Secret Realm"
		secretCharA    = "Visitor A Secret Ally"
	)

	// Visitor A plays an Action.
	if rec := clientA.postForm("/action", url.Values{"command": {secretStoryA}}); rec.Code != http.StatusOK {
		t.Fatalf("A POST /action = %d: %s", rec.Code, rec.Body)
	}
	clientA.waitIdle(rig.obs)

	// Visitor A creates a custom World.
	worldForm := url.Values{
		"key":                   {secretWorldA},
		"name":                  {secretWorldNmA},
		"description":           {"Private realm of Visitor A."},
		"narrator_mode":         {"novel"},
		"narrative_perspective": {"third"},
		"narrative_tense":       {"past"},
		"map_json":              {`{"overworld":{"id":"m1","name":"M1","regions":[{"id":"r1","name":"R1","rooms":[{"id":"start","name":"Start"}]}]}}`},
		"scenarios_json":        {`[{"id":"s1","name":"S1","starting_room_id":"start","text":"Secret opening."}]`},
	}
	if rec := clientA.postForm("/worlds", worldForm); rec.Code != http.StatusOK {
		t.Fatalf("A POST /worlds = %d: %s", rec.Code, rec.Body)
	}

	// Visitor A uploads a portrait on a Character in that custom World.
	pngBytes := makePNGBytes("visitor-a-only-portrait")
	imgHash := sha256Hex(pngBytes)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range map[string]string{
		"id":          "ally_a",
		"name":        secretCharA,
		"description": "Secret companion.",
	} {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	fw, err := mw.CreateFormFile("headshot_upload", "ally.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(pngBytes); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	charReq := httptest.NewRequest(http.MethodPost, "/worlds/"+secretWorldA+"/characters", &body)
	charReq.Header.Set("Content-Type", mw.FormDataContentType())
	if rec := clientA.do(charReq); rec.Code != http.StatusOK {
		t.Fatalf("A POST character = %d: %s", rec.Code, rec.Body)
	}

	// Visitor A sees its own uploaded image, screen, debug state, and exports.
	imgRecA := clientA.get("/images/" + imgHash)
	if imgRecA.Code != http.StatusOK || !bytes.Equal(imgRecA.Body.Bytes(), pngBytes) {
		t.Fatalf("A GET /images/%s = (%d, len=%d)", imgHash, imgRecA.Code, imgRecA.Body.Len())
	}
	screenRecA := clientA.get("/screen?parts=story-log,worlds")
	if !strings.Contains(screenRecA.Body.String(), secretStoryA) || !strings.Contains(screenRecA.Body.String(), secretWorldNmA) {
		t.Fatalf("A screen missing own data")
	}
	if rec := clientA.get("/worlds/" + secretWorldA + "/export"); rec.Code != http.StatusOK {
		t.Fatalf("A export World = %d", rec.Code)
	}

	// Visitor B plays its own Action and checks every read and export surface.
	if rec := clientB.postForm("/action", url.Values{"command": {"VISITOR_B_OWN_ACTION"}}); rec.Code != http.StatusOK {
		t.Fatalf("B POST /action = %d: %s", rec.Code, rec.Body)
	}
	clientB.waitIdle(rig.obs)

	if rec := clientB.get("/images/" + imgHash); rec.Code != http.StatusNotFound {
		t.Fatalf("B GET A's /images/%s = %d, want 404", imgHash, rec.Code)
	}
	if rec := clientB.get("/worlds/" + secretWorldA + "/export"); rec.Code != http.StatusNotFound {
		t.Fatalf("B GET A's World export = %d, want 404", rec.Code)
	}

	screenB := clientB.get("/screen?parts=header,story-log,visual-sidebar,worlds,games,llm-messages")
	debugB := clientB.get("/debug/state")
	exportGameB := clientB.get("/games/1/export")
	if exportGameB.Code != http.StatusOK {
		t.Fatalf("B Game export = %d: %s", exportGameB.Code, exportGameB.Body)
	}
	zr, err := zip.NewReader(bytes.NewReader(exportGameB.Body.Bytes()), int64(exportGameB.Body.Len()))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}
	var exportTextB strings.Builder
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		exportTextB.Write(raw)
	}

	surfaces := map[string]string{
		"B /screen":         screenB.Body.String(),
		"B /debug/state":    debugB.Body.String(),
		"B /games/1/export": exportTextB.String(),
	}
	for name, content := range surfaces {
		for _, forbidden := range []string{secretStoryA, secretWorldA, secretWorldNmA, secretCharA, imgHash} {
			if strings.Contains(content, forbidden) {
				t.Fatalf("%s leaked Visitor A data %q", name, forbidden)
			}
		}
	}
}

// [docs/specs/visitors.md] SCENARIO: 3
func TestStaticRoutesDoNotSpawnVisitorEngines(t *testing.T) {
	t.Parallel()
	rig := newVisitorRig(t, visitorRigOpts{})

	for _, tc := range []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodGet, "/health", http.StatusOK},
		{http.MethodGet, "/assets/styles.css", http.StatusOK},
		{http.MethodGet, "/data/images/Redmist%20Estate.png", http.StatusOK},
		{http.MethodGet, "/favicon.ico", http.StatusNotFound},
		{http.MethodGet, "/robots.txt", http.StatusNotFound},
		{http.MethodGet, "/wp-admin", http.StatusNotFound},
		{http.MethodPost, "/wp-admin", http.StatusNotFound},
	} {
		rec := httptest.NewRecorder()
		rig.handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != tc.want {
			t.Fatalf("%s %s = %d, want %d", tc.method, tc.path, rec.Code, tc.want)
		}
		for _, c := range rec.Result().Cookies() {
			if c.Name == visitors.VisitorCookieName {
				t.Fatalf("%s %s unexpectedly set visitor cookie", tc.method, tc.path)
			}
		}
	}
	if got := rig.mgr.ActiveCount(); got != 0 {
		t.Fatalf("ActiveCount = %d after static/404 requests, want 0", got)
	}
}

// [docs/specs/visitors.md] SCENARIO: 4
func TestIdleEvictionStopsJobsAndKeepsActiveVisitorsAlive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rig := newVisitorRig(t, visitorRigOpts{idleTTL: 10 * time.Minute})
		clientA := rig.newClient(t)
		clientB := rig.newClient(t)

		if rec := clientA.get("/changes"); rec.Code != http.StatusOK {
			t.Fatalf("A GET /changes = %d", rec.Code)
		}
		if rec := clientB.get("/changes"); rec.Code != http.StatusOK {
			t.Fatalf("B GET /changes = %d", rec.Code)
		}
		if got := rig.mgr.ActiveCount(); got != 2 {
			t.Fatalf("ActiveCount = %d, want 2", got)
		}

		// Visitor B starts a held Job and then disconnects (stops polling).
		gate := make(chan struct{})
		started := make(chan struct{})
		rig.model.Queue("narration", mock.Reply{Text: "held", Gate: gate, Started: started})
		if rec := clientB.postForm("/action", url.Values{"command": {"wait in dark"}}); rec.Code != http.StatusOK {
			t.Fatalf("B POST /action = %d: %s", rec.Code, rec.Body)
		}
		<-started

		// 5 minutes pass: Visitor A polls /changes; Visitor B does not.
		rig.clock.Advance(5 * time.Minute)
		if rec := clientA.get("/changes"); rec.Code != http.StatusOK {
			t.Fatalf("A poll /changes = %d", rec.Code)
		}
		if evicted := rig.mgr.EvictIdle(); evicted != 0 {
			t.Fatalf("EvictIdle at 5m = %d, want 0", evicted)
		}

		// 6 more minutes pass: 11m since B's last request, 6m since A's last request.
		rig.clock.Advance(6 * time.Minute)
		if evicted := rig.mgr.EvictIdle(); evicted != 1 {
			t.Fatalf("EvictIdle at 11m = %d, want 1", evicted)
		}
		if got := rig.mgr.ActiveCount(); got != 1 {
			t.Fatalf("ActiveCount = %d after evicting B, want 1", got)
		}
		// Ensure A still has its existing session (no new cookie issued).
		oldCookieA := clientA.cookie.Value
		if rec := clientA.get("/screen?parts=header"); rec.Code != http.StatusOK {
			t.Fatalf("A GET /screen = %d", rec.Code)
		}
		if clientA.cookie.Value != oldCookieA {
			t.Fatalf("Visitor A cookie rotated unexpectedly")
		}

		// Returning Visitor B with the evicted cookie gets a new cookie and fresh engine.
		oldCookieB := clientB.cookie.Value
		if rec := clientB.get("/changes"); rec.Code != http.StatusOK {
			t.Fatalf("B reconnect /changes = %d", rec.Code)
		}
		if clientB.cookie.Value == oldCookieB {
			t.Fatalf("evicted Visitor B did not receive a fresh visitor cookie")
		}
		close(gate)
	})
}

// [docs/specs/visitors.md] SCENARIO: 5
func TestVisitorCapacityCapReturns503WithoutEvictingActive(t *testing.T) {
	t.Parallel()
	rig := newVisitorRig(t, visitorRigOpts{maxVisitors: 2, idleTTL: 10 * time.Minute})
	clientA := rig.newClient(t)
	clientB := rig.newClient(t)
	clientC := rig.newClient(t)

	if rec := clientA.get("/"); rec.Code != http.StatusOK {
		t.Fatalf("A GET / = %d", rec.Code)
	}
	if rec := clientB.get("/screen?parts=header"); rec.Code != http.StatusOK {
		t.Fatalf("B GET /screen = %d", rec.Code)
	}

	recC := clientC.get("/")
	if recC.Code != http.StatusServiceUnavailable {
		t.Fatalf("C GET / = %d, want 503", recC.Code)
	}
	if !strings.Contains(recC.Body.String(), "The server is full right now.") {
		t.Fatalf("503 body = %q, want plain-English capacity message", recC.Body.String())
	}

	// Active visitors continue unaffected.
	if rec := clientA.get("/changes"); rec.Code != http.StatusOK {
		t.Fatalf("A GET /changes = %d after cap", rec.Code)
	}
	if rec := clientB.get("/changes"); rec.Code != http.StatusOK {
		t.Fatalf("B GET /changes = %d after cap", rec.Code)
	}
}

// [docs/specs/visitors.md] SCENARIO: 6
func TestPerVisitorMemoryCapRefusesOversizedWritesCleanly(t *testing.T) {
	t.Parallel()
	rig := newVisitorRig(t, visitorRigOpts{maxBytes: 128 * 1024})
	client := rig.newClient(t)

	if rec := client.get("/screen?parts=header"); rec.Code != http.StatusOK {
		t.Fatalf("initial screen = %d", rec.Code)
	}

	oversizedPNG := makePNGBytes(strings.Repeat("x", 200*1024))
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range map[string]string{
		"id":          "big_char",
		"name":        "Big Char",
		"description": "Too big.",
	} {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	fw, err := mw.CreateFormFile("headshot_upload", "big.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(oversizedPNG); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/worlds/death_flag/characters", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := client.do(req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized character upload = %d: %s, want 413", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), "storage limit") {
		t.Fatalf("413 body = %q, want plain-English storage limit message", rec.Body.String())
	}

	// Synchronous jobs.Engine write (message edit) exceeding MaxBytes also returns 413 cleanly.
	editRec := client.postForm("/history/1", url.Values{"text": {strings.Repeat("e", 200*1024)}})
	if editRec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized message edit = %d: %s, want 413", editRec.Code, editRec.Body)
	}
	if !strings.Contains(editRec.Body.String(), "Visitor storage limit reached") {
		t.Fatalf("oversized edit 413 body = %q, want plain-English storage limit message", editRec.Body.String())
	}

	// Visitor's existing Game continues working cleanly.
	if act := client.postForm("/action", url.Values{"command": {"look around"}}); act.Code != http.StatusOK {
		t.Fatalf("POST /action after 413 = %d: %s", act.Code, act.Body)
	}
	client.waitIdle(rig.obs)
}

// [docs/specs/visitors.md] SCENARIO: 7
func TestBrowserModeForcesPromptStorageOffAndLocked(t *testing.T) {
	t.Parallel()
	rig := newVisitorRig(t, visitorRigOpts{})
	client := rig.newClient(t)

	settingsPanel := client.get("/screen?parts=settings")
	if settingsPanel.Code != http.StatusOK {
		t.Fatalf("GET settings = %d", settingsPanel.Code)
	}
	for _, want := range []string{
		`id="stop-storing-prompts-switch"`,
		`aria-checked="true"`,
		` disabled`,
		`id="prompt-storage-forced-note"`,
	} {
		if !strings.Contains(settingsPanel.Body.String(), want) {
			t.Fatalf("settings panel missing %q", want)
		}
	}

	refused := client.postForm("/settings/prompt-storage", url.Values{"stop_storing_prompts": {"false"}})
	if refused.Code != http.StatusBadRequest || !strings.Contains(refused.Body.String(), "server config") {
		t.Fatalf("POST /settings/prompt-storage = (%d, %q), want 400", refused.Code, refused.Body.String())
	}

	const sentinel = "BROWSER_PROMPT_NOT_STORED"
	if rec := client.postForm("/action", url.Values{"command": {sentinel}}); rec.Code != http.StatusOK {
		t.Fatalf("POST /action = %d", rec.Code)
	}
	client.waitIdle(rig.obs)

	panel := client.get("/screen?parts=llm-messages")
	re := regexp.MustCompile(`id="llm-msg-open-(\d+)"`)
	matches := re.FindAllStringSubmatch(panel.Body.String(), -1)
	if len(matches) == 0 {
		t.Fatalf("expected recorded LLM messages")
	}
	for _, m := range matches {
		detail := client.get("/fragment/llm-messages/" + m[1])
		if detail.Code != http.StatusOK || !strings.Contains(detail.Body.String(), "No prompt or reply is stored for this call.") {
			t.Fatalf("LLM message %s stored prompt/reply: %s", m[1], detail.Body.String())
		}
		if strings.Contains(detail.Body.String(), sentinel) {
			t.Fatalf("LLM message %s leaked prompt text", m[1])
		}
	}
}

// [docs/specs/visitors.md] SCENARIO: 8
func TestBrowserModeWithPasswordProtectsStaticAndVisitorRoutes(t *testing.T) {
	t.Parallel()
	rig := newVisitorRig(t, visitorRigOpts{password: "secret-pass"})

	// Unauthenticated /assets/* and /data/images/* return 401 and spawn 0 visitors.
	for _, p := range []string{"/assets/styles.css", "/data/images/Redmist%20Estate.png"} {
		rec := httptest.NewRecorder()
		rig.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("unauthenticated GET %s = %d, want 401", p, rec.Code)
		}
	}
	if got := rig.mgr.ActiveCount(); got != 0 {
		t.Fatalf("ActiveCount after unauthenticated static = %d, want 0", got)
	}

	// Unauthenticated /health returns 200 and spawns 0 visitors.
	healthRec := httptest.NewRecorder()
	rig.handler.ServeHTTP(healthRec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if healthRec.Code != http.StatusOK {
		t.Fatalf("GET /health = %d, want 200", healthRec.Code)
	}
	if got := rig.mgr.ActiveCount(); got != 0 {
		t.Fatalf("ActiveCount after /health = %d, want 0", got)
	}

	// Login via POST /login.
	loginReq := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(url.Values{"password": {"secret-pass"}}.Encode()))
	loginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	loginRec := httptest.NewRecorder()
	rig.handler.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusSeeOther {
		t.Fatalf("POST /login = %d, want 303", loginRec.Code)
	}
	var sessionCookie *http.Cookie
	for _, c := range loginRec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			sessionCookie = c
		}
	}
	if sessionCookie == nil {
		t.Fatal("missing session cookie after login")
	}

	// Authenticated static asset returns 200 and still spawns 0 visitors.
	assetReq := httptest.NewRequest(http.MethodGet, "/assets/styles.css", nil)
	assetReq.AddCookie(sessionCookie)
	assetRec := httptest.NewRecorder()
	rig.handler.ServeHTTP(assetRec, assetReq)
	if assetRec.Code != http.StatusOK {
		t.Fatalf("authenticated GET /assets/styles.css = %d, want 200", assetRec.Code)
	}
	if got := rig.mgr.ActiveCount(); got != 0 {
		t.Fatalf("ActiveCount after authenticated static = %d, want 0", got)
	}

	// Authenticated GET / creates 1 visitor.
	rootReq := httptest.NewRequest(http.MethodGet, "/", nil)
	rootReq.AddCookie(sessionCookie)
	rootRec := httptest.NewRecorder()
	rig.handler.ServeHTTP(rootRec, rootReq)
	if rootRec.Code != http.StatusOK {
		t.Fatalf("authenticated GET / = %d, want 200", rootRec.Code)
	}
	if got := rig.mgr.ActiveCount(); got != 1 {
		t.Fatalf("ActiveCount after authenticated GET / = %d, want 1", got)
	}
	var visitorCookie *http.Cookie
	for _, c := range rootRec.Result().Cookies() {
		if c.Name == visitors.VisitorCookieName {
			visitorCookie = c
		}
	}
	if visitorCookie == nil {
		t.Fatal("missing visitor cookie after authenticated GET /")
	}

	// Authenticated header renders the Log out button even with SkipAuthProtect enabled.
	hdrReq := httptest.NewRequest(http.MethodGet, "/screen?parts=header", nil)
	hdrReq.AddCookie(sessionCookie)
	hdrReq.AddCookie(visitorCookie)
	hdrRec := httptest.NewRecorder()
	rig.handler.ServeHTTP(hdrRec, hdrReq)
	if hdrRec.Code != http.StatusOK || !strings.Contains(hdrRec.Body.String(), `id="logout-btn"`) {
		t.Fatalf("authenticated GET /screen?parts=header = (%d, %s), want logout-btn", hdrRec.Code, hdrRec.Body.String())
	}

	// POST /logout invalidates the auth session without creating an extra visitor.
	logoutReq := httptest.NewRequest(http.MethodPost, "/logout", nil)
	logoutReq.AddCookie(sessionCookie)
	logoutRec := httptest.NewRecorder()
	rig.handler.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusSeeOther {
		t.Fatalf("POST /logout = %d, want 303", logoutRec.Code)
	}
	if got := rig.mgr.ActiveCount(); got != 1 {
		t.Fatalf("ActiveCount after POST /logout = %d, want 1", got)
	}
}

func mockModels(m *mock.Model) func(settings.Connection) (ports.Model, error) {
	return func(settings.Connection) (ports.Model, error) {
		return m, nil
	}
}
