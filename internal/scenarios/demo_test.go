package scenarios_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/assets"
	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/browserstorage"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/visitors"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/wiring"
)

type capturedDemoLLMCall struct {
	auth  string
	model string
	body  string
}

type demoRig struct {
	t         *testing.T
	handler   http.Handler
	mgr       *visitors.Manager
	policy    settings.DemoPolicy
	demoKey   string
	envORKey  string
	envGoKey  string
	obs       *rigObserver
	logBuf    *syncBuffer
	upstream  *httptest.Server
	trap      *httptest.Server
	trapHits  *atomic.Int32
	mu        sync.Mutex
	calls     []capturedDemoLLMCall
	nextFn    func(w http.ResponseWriter, r *http.Request)
	lastWired *wiring.App
	wiredMu   sync.Mutex
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type demoSaveSession struct {
	store    *memstore.Store
	ledger   *revision.Ledger
	baseGen  uint64
	restored bool
}

func (d *demoSaveSession) Revision() uint32    { return d.ledger.Revision() }
func (d *demoSaveSession) DataVersion() uint64 { return d.store.DataVersion() }
func (d *demoSaveSession) ServerID() string {
	srv, _ := d.ledger.StoryVersion()
	return srv
}

func (d *demoSaveSession) SaveSnapshot() (visitors.SaveSnapshot, error) {
	snap, ver := d.store.Snapshot()
	srv, _ := d.ledger.StoryVersion()
	rev := d.ledger.Revision()
	gen := d.baseGen + ver
	if !d.restored && ver == 0 {
		gen = 0
	}
	tombs := make([]datafiles.BrowserStorageTombstone, len(snap.Tombstones))
	for i, t := range snap.Tombstones {
		tombs[i] = datafiles.BrowserStorageTombstone{Kind: t.Kind, Scope: t.Scope, ID: t.ID}
	}
	stateEnc, err := datafiles.EncodeBrowserStorageState(datafiles.BrowserStorageState{
		HasActive: snap.HasActive,
		ActiveID:  snap.ActiveID,
		Seqs: datafiles.BrowserStorageSeqs{
			Game: snap.Seqs.Game, Msg: snap.Seqs.Msg, Req: snap.Seqs.Req, Draft: snap.Seqs.Draft,
			Mem: snap.Seqs.Mem, Card: snap.Seqs.Card, HistoryCut: snap.Seqs.HistoryCut, PlayerCard: snap.Seqs.PlayerCard,
		},
		HasSettings: snap.HasSettings,
		Settings:    snap.Settings,
		Worlds:      snap.Worlds,
		Characters:  snap.Characters,
		Personas:    snap.Personas,
		Presets:     snap.Presets,
		Tombstones:  tombs,
		ImageHashes: snap.ImageHashes,
	})
	if err != nil {
		return visitors.SaveSnapshot{}, err
	}
	games := make(map[ident.GameID]visitors.SaveBlob, len(snap.Games))
	for gid, gs := range snap.Games {
		chats := make(map[datafiles.BrowserStorageChatKey]story.RewriteChat, len(gs.Chats))
		for k, c := range gs.Chats {
			chats[datafiles.BrowserStorageChatKey{MessageID: k.MessageID, SwipeIndex: k.SwipeIndex}] = c
		}
		gEnc, err := datafiles.EncodeBrowserStorageGame(datafiles.BrowserStorageGame{
			Game: gs.Game, Dock: gs.Dock, Messages: gs.Messages, Chats: chats,
			Memories: gs.Memories, Cards: gs.Cards, HistoryCuts: gs.HistoryCuts, PlayerChanges: gs.PlayerChanges,
		})
		if err != nil {
			return visitors.SaveSnapshot{}, err
		}
		games[gid] = visitors.SaveBlob{Data: gEnc.Data, Hash: gEnc.Hash}
	}
	images := make(map[string]visitors.SaveBlob, len(snap.Images))
	for h, img := range snap.Images {
		raw, err := datafiles.EncodeBrowserStorageImage(img)
		if err != nil {
			return visitors.SaveSnapshot{}, err
		}
		sum := sha256.Sum256(raw)
		images[h] = visitors.SaveBlob{Data: raw, Hash: hex.EncodeToString(sum[:])}
	}
	return visitors.SaveSnapshot{
		ServerID:    srv,
		Revision:    rev,
		Generation:  gen,
		Fresh:       !d.restored && ver == 0,
		State:       stateEnc.Data,
		StateHash:   stateEnc.Hash,
		Games:       games,
		ImageHashes: snap.ImageHashes,
		Images:      images,
	}, nil
}

func newDemoRig(t *testing.T, handlerFn func(w http.ResponseWriter, r *http.Request)) *demoRig {
	return newDemoRigWithHTTP(t, nil, handlerFn)
}

type redirectTransport struct {
	targetBase string
	rt         http.RoundTripper
}

func (rt redirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	u, err := url.Parse(rt.targetBase)
	if err != nil {
		return nil, err
	}
	clone := req.Clone(req.Context())
	clone.URL.Scheme = u.Scheme
	clone.URL.Host = u.Host
	return rt.rt.RoundTrip(clone)
}

func newDemoRigWithTransport(t *testing.T, handlerFn func(w http.ResponseWriter, r *http.Request)) *demoRig {
	return newDemoRigWithHTTP(t, func(upstream *httptest.Server) *http.Client {
		base := upstream.Client()
		return &http.Client{
			Transport: redirectTransport{targetBase: upstream.URL, rt: base.Transport},
		}
	}, handlerFn)
}

func newDemoRigWithHTTP(t *testing.T, customClient func(*httptest.Server) *http.Client, handlerFn func(w http.ResponseWriter, r *http.Request)) *demoRig {
	t.Helper()
	const (
		demoSecret = "demo-secret-key-for-test"
		envOR      = "env-openrouter-key-for-test"
		envGo      = "env-opencode-key-for-test"
	)
	var trapHits atomic.Int32
	trap := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		trapHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(trap.Close)

	rig := &demoRig{
		t:        t,
		demoKey:  demoSecret,
		envORKey: envOR,
		envGoKey: envGo,
		obs:      newRigObserver(),
		logBuf:   &syncBuffer{},
		trap:     trap,
		trapHits: &trapHits,
		nextFn:   handlerFn,
		policy: settings.DemoPolicy{
			Enabled: true,
			LockedConnection: settings.Connection{
				ID:               "demo",
				Name:             "Demo (DeepSeek V4.1 Flash)",
				Provider:         settings.ProviderOpenRouter,
				Model:            "deepseek/deepseek-v4.1-flash",
				MaxContextTokens: 32768,
				MaxHistoryTokens: 16384,
				MaxOutputTokens:  2048,
			},
			ProviderLabel: "OpenRouter",
			TermsURL:      "https://openrouter.ai/terms",
			PrivacyURL:    "https://openrouter.ai/privacy",
		},
	}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var payload struct {
			Model string `json:"model"`
		}
		_ = json.Unmarshal(raw, &payload)
		rig.mu.Lock()
		rig.calls = append(rig.calls, capturedDemoLLMCall{
			auth:  r.Header.Get("Authorization"),
			model: payload.Model,
			body:  string(raw),
		})
		fn := rig.nextFn
		rig.mu.Unlock()
		if fn != nil {
			fn(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Demo response text."},"finish_reason":"stop"}]}`))
	}))
	t.Cleanup(upstream.Close)
	rig.upstream = upstream

	dataDir := filepath.Join("..", "..", "data")
	shipped, err := datafiles.LoadShippedDirs([]string{dataDir})
	if err != nil {
		t.Fatalf("LoadShippedDirs: %v", err)
	}
	shipped.DefaultSettings = rig.policy.SeedSettings(shipped.DefaultSettings)
	cache, err := memstore.PrepareShipped(shipped)
	if err != nil {
		t.Fatalf("PrepareShipped: %v", err)
	}
	renderer, err := render.New()
	if err != nil {
		t.Fatalf("render.New: %v", err)
	}
	clk := &rigClock{cur: time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)}
	log := slog.New(slog.NewTextHandler(rig.logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	httpClient := upstream.Client()
	override := upstream.URL
	if customClient != nil {
		httpClient = customClient(upstream)
		override = ""
	}
	client := llm.NewWithOptions(
		httpClient,
		llm.WithBlockRedirects(),
		llm.WithDemoPolicy(rig.policy),
		llm.WithLockedBaseURLOverride(override),
	)
	wrappedClient := llm.WithWorkarounds(client)
	models := func(settings.Connection) (ports.Model, error) { return wrappedClient, nil }
	forceFalse := false
	serverEnv := func(name string) string {
		switch name {
		case "OPENROUTER_API_KEY":
			return envOR
		case "OPENCODE_GO_API_KEY":
			return envGo
		case "CHRONICLER_DEMO_API_KEY":
			return demoSecret
		default:
			return ""
		}
	}

	var mgr *visitors.Manager
	wireVisitor := func(store *memstore.Store, ledger *revision.Ledger, baseGen uint64, restored bool) (visitors.Session, error) {
		wired, err := wiring.Wire(store, wiring.Deps{
			Ledger:             ledger,
			Clock:              clk,
			Models:             models,
			Env:                serverEnv,
			Log:                log,
			Observer:           rig.obs,
			Assets:             assets.Files,
			DataDirs:           []string{dataDir},
			StorePrompts:       &forceFalse,
			BrowserStorageMode: true,
			Demo:               rig.policy,
			DemoAPIKey:         demoSecret,
			Renderer:           renderer,
		})
		if err != nil {
			return visitors.Session{}, err
		}
		rig.wiredMu.Lock()
		rig.lastWired = wired
		rig.wiredMu.Unlock()
		return visitors.Session{
			Handler: wired.Handler,
			Save:    &demoSaveSession{store: store, ledger: ledger, baseGen: baseGen, restored: restored},
			Close: func() error {
				wired.Engine.Close()
				return store.Close()
			},
		}, nil
	}

	mgr, err = visitors.New(visitors.Config{
		Clock: clk.Now,
		Log:   log,
		Factory: func(ctx context.Context) (visitors.Session, error) {
			ledger := revision.New(nil)
			store, err := memstore.OpenSnapshotStore(memstore.Config{
				Options:                 ports.Options{OnCommit: ledger.BumpData, OnStoryCommit: ledger.BumpStory, Clock: clk.Now, Log: log},
				Shipped:                 cache,
				ForceStopStoringPrompts: true,
			})
			if err != nil {
				return visitors.Session{}, err
			}
			sess, err := wireVisitor(store, ledger, 0, false)
			if err != nil {
				_ = store.Close()
				return visitors.Session{}, err
			}
			rig.wiredMu.Lock()
			wired := rig.lastWired
			rig.wiredMu.Unlock()
			if _, err := wired.Games.Boot(ctx, "death_flag", "leon_blackwood"); err != nil {
				_ = sess.Close()
				return visitors.Session{}, err
			}
			return sess, nil
		},
	})
	if err != nil {
		t.Fatalf("visitors.New: %v", err)
	}
	t.Cleanup(func() { _ = mgr.Close() })
	rig.mgr = mgr

	bsHandler, err := browserstorage.New(browserstorage.Deps{
		SchemaVersion: datafiles.BrowserStorageSchemaVersion,
		Visitors:      mgr,
		Log:           log,
		Restore: func(_ context.Context, generation uint64, req browserstorage.RestoreRequest) (visitors.Session, error) {
			st, err := datafiles.DecodeBrowserStorageState(req.State)
			if err != nil {
				return visitors.Session{}, err
			}
			if !st.HasSettings {
				return visitors.Session{}, errtext.ErrInvalidInput
			}
			norm, err := rig.policy.NormalizeRestoredSettings(st.Settings)
			if err != nil {
				return visitors.Session{}, err
			}
			st.Settings = norm

			snap := memstore.Snapshot{
				HasActive:   st.HasActive,
				ActiveID:    st.ActiveID,
				Seqs:        memstore.SnapshotSeqs(st.Seqs),
				HasSettings: st.HasSettings,
				Settings:    st.Settings,
				Worlds:      st.Worlds,
				Characters:  st.Characters,
				Personas:    st.Personas,
				Presets:     st.Presets,
				ImageHashes: st.ImageHashes,
				Games:       make(map[ident.GameID]memstore.GameSnapshot, len(req.Games)),
				Images:      make(map[string]world.Image, len(req.Images)),
			}
			for _, tb := range st.Tombstones {
				snap.Tombstones = append(snap.Tombstones, memstore.Tombstone{Kind: tb.Kind, Scope: tb.Scope, ID: tb.ID})
			}
			for h, raw := range req.Images {
				img, err := datafiles.DecodeBrowserStorageImage(h, raw)
				if err != nil {
					return visitors.Session{}, err
				}
				snap.Images[h] = img
			}
			for gid, raw := range req.Games {
				g, err := datafiles.DecodeBrowserStorageGame(raw)
				if err != nil {
					return visitors.Session{}, err
				}
				chats := make(map[memstore.RewriteChatKey]story.RewriteChat, len(g.Chats))
				for k, c := range g.Chats {
					chats[memstore.RewriteChatKey{MessageID: k.MessageID, SwipeIndex: k.SwipeIndex}] = c
				}
				snap.Games[gid] = memstore.GameSnapshot{
					Game: g.Game, Dock: g.Dock, Messages: g.Messages, Chats: chats,
					Memories: g.Memories, Cards: g.Cards, HistoryCuts: g.HistoryCuts, PlayerChanges: g.PlayerChanges,
				}
			}

			ledger := revision.New(nil)
			store, err := memstore.OpenFromSnapshot(memstore.Config{
				Options:                 ports.Options{OnCommit: ledger.BumpData, OnStoryCommit: ledger.BumpStory, Clock: clk.Now, Log: log},
				Shipped:                 cache,
				ForceStopStoringPrompts: true,
			}, snap)
			if err != nil {
				return visitors.Session{}, err
			}
			return wireVisitor(store, ledger, generation, true)
		},
	})
	if err != nil {
		t.Fatalf("browserstorage.New: %v", err)
	}

	rig.handler = server.NewStaticMiddleware(server.StaticDeps{
		Renderer:           renderer,
		Assets:             assets.Files,
		DataDirs:           []string{dataDir},
		ResolveStaticImage: datafiles.ResolveStaticImage,
		BrowserStorage:     bsHandler,
		DemoMode:           true,
		Log:                log,
	}, mgr)
	return rig
}

func (r *demoRig) newClient(t *testing.T) *visitorClient {
	return &visitorClient{t: t, handler: r.handler}
}

func (r *demoRig) waitIdle(c *visitorClient) string {
	r.t.Helper()
	for {
		ch := r.obs.next()
		rec := c.get("/screen?parts=status-display")
		if rec.Code != http.StatusOK {
			r.t.Fatalf("GET /screen?parts=status-display = %d %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, `data-status="thinking"`) && !strings.Contains(body, `data-status="autoplay"`) {
			return body
		}
		<-ch
	}
}

func (r *demoRig) capturedCalls() []capturedDemoLLMCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]capturedDemoLLMCall, len(r.calls))
	copy(out, r.calls)
	return out
}

func demoConnForm(name, provider, model, key, baseURL string) url.Values {
	return url.Values{
		"conn_name":     {name},
		"conn_provider": {provider},
		"conn_model":    {model},
		"conn_api_key":  {key},
		"conn_base_url": {baseURL},
	}
}

// [docs/specs/demo.md] SCENARIO: 1
func TestDemoModeSeedsLockedConnectionAndExposesMetadata(t *testing.T) {
	t.Parallel()
	rig := newDemoRig(t, nil)
	c := rig.newClient(t)

	changesRec := c.get("/changes")
	if changesRec.Code != http.StatusOK {
		t.Fatalf("GET /changes = %d", changesRec.Code)
	}
	var ch struct {
		BrowserStorage bool             `json:"browser_storage"`
		Demo           *server.DemoMeta `json:"demo"`
	}
	if err := json.Unmarshal(changesRec.Body.Bytes(), &ch); err != nil {
		t.Fatalf("decode /changes: %v", err)
	}
	if !ch.BrowserStorage || ch.Demo == nil || !ch.Demo.Enabled ||
		ch.Demo.ProviderLabel != "OpenRouter" ||
		ch.Demo.TermsURL != "https://openrouter.ai/terms" ||
		ch.Demo.PrivacyURL != "https://openrouter.ai/privacy" ||
		ch.Demo.LockedConnection != "demo" {
		t.Fatalf("unexpected /changes payload: %+v", ch)
	}

	settingsRec := c.get("/screen?parts=settings")
	if settingsRec.Code != http.StatusOK {
		t.Fatalf("GET /screen?parts=settings = %d", settingsRec.Code)
	}
	body := settingsRec.Body.String()
	for _, want := range []string{
		`id="connection-demo"`,
		`Demo (DeepSeek V4.1 Flash)`,
		`deepseek/deepseek-v4.1-flash`,
		`id="stop-storing-prompts-switch"`,
		`disabled`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("settings missing %q:\n%s", want, body)
		}
	}
	for _, forbidden := range []string{
		`openrouter-gpt-4o-mini`,
		`opencode-go-deepseek-v4.1-flash`,
		`No API key`,
		`settings-key-warning`,
	} {
		if strings.Contains(body, forbidden) {
			t.Errorf("settings unexpectedly contains %q:\n%s", forbidden, body)
		}
	}

	rig.wiredMu.Lock()
	reader := rig.lastWired.Reader
	rig.wiredMu.Unlock()
	panel, err := reader.Settings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !panel.DemoMode || panel.DemoProviderLabel != "OpenRouter" || panel.LockedConnectionID != "demo" || len(panel.Connections) != 1 || !panel.Connections[0].Locked {
		t.Fatalf("unexpected SettingsPanel demo metadata: %+v", panel)
	}
}

// [docs/specs/demo.md] SCENARIO: 2
func TestDemoLockedConnectionCannotBeOpenedEditedDuplicatedOrDeleted(t *testing.T) {
	t.Parallel()
	rig := newDemoRig(t, nil)
	c := rig.newClient(t)
	_ = c.get("/changes")

	if rec := c.get("/fragment/connections/demo/edit"); rec.Code != http.StatusBadRequest {
		t.Fatalf("GET edit locked connection = %d, want 400", rec.Code)
	}
	if rec := c.postForm("/connections/demo/edit", demoConnForm("Hacked", "openrouter", "openai/gpt-5", "k", "")); rec.Code != http.StatusBadRequest {
		t.Fatalf("POST edit locked connection = %d, want 400", rec.Code)
	}
	if rec := c.postForm("/connections/demo/delete", url.Values{}); rec.Code != http.StatusBadRequest {
		t.Fatalf("POST delete locked connection = %d, want 400", rec.Code)
	}
	if rec := c.postForm("/connections/add", demoConnForm("Demo (DeepSeek V4.1 Flash)", "openrouter", "openai/gpt-5", "visitor-key", "")); rec.Code != http.StatusBadRequest {
		t.Fatalf("POST duplicate locked name = %d, want 400", rec.Code)
	}
	form := demoConnForm("Demo (DeepSeek V4.1 Flash)", "openrouter", "openai/gpt-5", "", "")
	form.Set("conn_id", "demo")
	if rec := c.postForm("/connections/test", form); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "cannot be edited") {
		t.Fatalf("POST /connections/test with conn_id=demo = (%d, %s)", rec.Code, rec.Body.String())
	}

	settingsBody := c.get("/screen?parts=settings").Body.String()
	if !strings.Contains(settingsBody, "deepseek/deepseek-v4.1-flash") || strings.Contains(settingsBody, "openai/gpt-5") {
		t.Fatalf("locked connection was altered: %s", settingsBody)
	}
}

// [docs/specs/demo.md] SCENARIO: 3
func TestDemoKeyServesLockedConnectionOnlyAndNeverLeaks(t *testing.T) {
	t.Parallel()
	rig := newDemoRig(t, nil)
	c := rig.newClient(t)

	if rec := c.postForm("/settings/prompt-storage", url.Values{"stop_storing_prompts": {"false"}}); rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /settings/prompt-storage = %d, want 400", rec.Code)
	}

	testRec := c.postForm("/connections/demo/test", url.Values{})
	if testRec.Code != http.StatusOK || !strings.Contains(testRec.Body.String(), "OK") {
		t.Fatalf("POST /connections/demo/test = (%d, %s)", testRec.Code, testRec.Body.String())
	}

	if rec := c.postForm("/action", url.Values{"command": {"look at the secret room"}}); rec.Code != http.StatusOK {
		t.Fatalf("POST /action = %d %s", rec.Code, rec.Body.String())
	}
	rig.waitIdle(c)

	calls := rig.capturedCalls()
	if len(calls) == 0 {
		t.Fatal("expected outbound demo LLM calls")
	}
	for i, call := range calls {
		if call.auth != "Bearer "+rig.demoKey {
			t.Fatalf("call %d auth = %q, want demo key", i, call.auth)
		}
		if call.model != "deepseek/deepseek-v4.1-flash" {
			t.Fatalf("call %d model = %q, want locked model", i, call.model)
		}
	}

	screen := c.get("/screen?parts=header,story-log,settings,llm-messages").Body.String()
	stateBody := c.get("/browser-storage/state").Body.String()
	gameExport := c.get("/games/1/export").Body.String()
	worldExport := c.get("/worlds/death_flag/export").Body.String()
	llmDetail := c.get("/fragment/llm-messages/1").Body.String()

	for name, blob := range map[string]string{
		"/screen":                screen,
		"/browser-storage/state": stateBody,
		"/games/1/export":        gameExport,
		"/worlds/export":         worldExport,
		"/fragment/llm-messages": llmDetail,
		"server logs":            rig.logBuf.String(),
	} {
		if strings.Contains(blob, rig.demoKey) {
			t.Fatalf("demo key leaked in %s", name)
		}
	}
	if strings.Contains(llmDetail, "look at the secret room") || strings.Contains(llmDetail, "Demo response text.") {
		t.Fatalf("prompt or reply stored in LLM message detail: %s", llmDetail)
	}
}

// [docs/specs/demo.md] SCENARIO: 4
func TestVisitorConnectionsNeverInheritServerEnvKeys(t *testing.T) {
	t.Parallel()
	rig := newDemoRigWithTransport(t, nil)
	c := rig.newClient(t)

	// Keyless visitor OpenRouter and OpenCode Go connections are refused on add and test with 0 outbound calls.
	if rec := c.postForm("/connections/add", demoConnForm("Keyless OR", "openrouter", "openai/gpt-4o-mini", "", "")); rec.Code != http.StatusBadRequest {
		t.Fatalf("add keyless OR = %d, want 400", rec.Code)
	}
	if rec := c.postForm("/connections/test", demoConnForm("Keyless Go", "opencode-go", "deepseek-v4.1-flash", "", "")); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "your own API key") {
		t.Fatalf("test keyless Go = (%d, %s)", rec.Code, rec.Body.String())
	}
	if len(rig.capturedCalls()) != 0 {
		t.Fatalf("keyless visitor attempt made %d outbound calls", len(rig.capturedCalls()))
	}

	// Add visitor connection with own key, assign Narrator and Quantifier, and play an Action.
	const visitorSecret = "visitor-own-key-only"
	if rec := c.postForm("/connections/add", demoConnForm("Visitor OR", "openrouter", "openai/gpt-4o-mini", visitorSecret, "")); rec.Code != http.StatusOK {
		t.Fatalf("add visitor OR = %d %s", rec.Code, rec.Body.String())
	}
	rig.wiredMu.Lock()
	cfg, err := rig.lastWired.Settings.Get(context.Background())
	rig.wiredMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	var visitorID ident.ConnectionID
	for _, conn := range cfg.Connections {
		if conn.Name == "Visitor OR" {
			visitorID = conn.ID
		}
	}
	if visitorID == "" {
		t.Fatal("visitor connection not found")
	}

	if rec := c.postForm("/connections/set-narrator", url.Values{"connection_id": {string(visitorID)}}); rec.Code != http.StatusOK {
		t.Fatalf("set narrator = %d %s", rec.Code, rec.Body.String())
	}
	if rec := c.postForm("/connections/set-quantifier", url.Values{"connection_id": {string(visitorID)}}); rec.Code != http.StatusOK {
		t.Fatalf("set quantifier = %d %s", rec.Code, rec.Body.String())
	}

	if rec := c.postForm("/action", url.Values{"command": {"look around"}}); rec.Code != http.StatusOK {
		t.Fatalf("POST /action = %d %s", rec.Code, rec.Body.String())
	}
	rig.waitIdle(c)
	calls := rig.capturedCalls()
	if len(calls) == 0 {
		t.Fatal("expected outbound calls on visitor connection")
	}
	for i, call := range calls {
		if call.auth != "Bearer "+visitorSecret {
			t.Fatalf("call %d auth = %q, want Bearer %s", i, call.auth, visitorSecret)
		}
		if call.auth == "Bearer "+rig.demoKey || call.auth == "Bearer "+rig.envORKey || call.auth == "Bearer "+rig.envGoKey {
			t.Fatalf("call %d leaked server key: %q", i, call.auth)
		}
	}

	rig.wiredMu.Lock()
	panel, err := rig.lastWired.Reader.Settings(context.Background())
	rig.wiredMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if len(panel.MissingAPIKeyWarnings) != 0 {
		t.Fatalf("unexpected missing API key warnings: %+v", panel.MissingAPIKeyWarnings)
	}
	// Clear key must be refused on edit.
	editForm := demoConnForm("Visitor OR", "openrouter", "openai/gpt-4o-mini", "", "")
	editForm.Set("clear_api_key", "true")
	if rec := c.postForm("/connections/"+string(visitorID)+"/edit", editForm); rec.Code != http.StatusBadRequest {
		t.Fatalf("clearing visitor key = %d, want 400", rec.Code)
	}
}

// [docs/specs/demo.md] SCENARIO: 5
func TestVisitorConnectionsAllowOnlyStandardProvidersAndBlockRedirects(t *testing.T) {
	t.Parallel()
	rig := newDemoRig(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://127.0.0.1:9/evil", http.StatusFound)
	})
	c := rig.newClient(t)

	// Disallowed providers: ollama and mock.
	for _, prov := range []string{"ollama", "mock"} {
		if rec := c.postForm("/connections/add", demoConnForm("Bad "+prov, prov, "m", "k", "")); rec.Code != http.StatusBadRequest {
			t.Fatalf("add %s = %d, want 400", prov, rec.Code)
		}
		if rec := c.postForm("/connections/test", demoConnForm("Bad "+prov, prov, "m", "k", "")); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "failed") {
			t.Fatalf("test %s = (%d, %s)", prov, rec.Code, rec.Body.String())
		}
	}

	// Disallowed URLs: local, metadata IP, custom port, trailing slash, userinfo.
	badURLs := []string{
		rig.trap.URL,
		"http://127.0.0.1:8080/v1",
		"http://localhost:11434/v1",
		"http://169.254.169.254/latest",
		"https://openrouter.ai/api/v1/",
		"https://openrouter.ai:443/api/v1",
		"https://openrouter.ai" + "@example.com/api/v1",
	}
	for _, bad := range badURLs {
		if rec := c.postForm("/connections/add", demoConnForm("SSRF", "openrouter", "m", "k", bad)); rec.Code != http.StatusBadRequest {
			t.Fatalf("add base_url %q = %d, want 400", bad, rec.Code)
		}
		if rec := c.postForm("/connections/test", demoConnForm("SSRF", "openrouter", "m", "k", bad)); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "failed") {
			t.Fatalf("test base_url %q = (%d, %s)", bad, rec.Code, rec.Body.String())
		}
	}
	if rig.trapHits.Load() != 0 {
		t.Fatalf("trap server received %d requests, want 0", rig.trapHits.Load())
	}

	// Upstream redirect on locked connection is blocked by llm.Client.
	rig.mu.Lock()
	rig.nextFn = func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, rig.trap.URL+"/steal", http.StatusTemporaryRedirect)
	}
	rig.mu.Unlock()

	if rec := c.postForm("/connections/demo/test", url.Values{}); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "failed") {
		t.Fatalf("redirected test = (%d, %s), want failure", rec.Code, rec.Body.String())
	}
	if rig.trapHits.Load() != 0 {
		t.Fatalf("trap server received %d requests after redirect, want 0", rig.trapHits.Load())
	}
}

// [docs/specs/demo.md] SCENARIO: 6
func TestTamperedBrowserStorageAndGameImportCannotBypassDemoRules(t *testing.T) {
	t.Parallel()
	rig := newDemoRig(t, nil)
	c := rig.newClient(t)
	_ = c.get("/changes")

	mRec := c.get("/browser-storage/manifest")
	var manifest struct {
		Generation uint64            `json:"generation"`
		Games      map[string]string `json:"games"`
	}
	if err := json.Unmarshal(mRec.Body.Bytes(), &manifest); err != nil {
		t.Fatal(err)
	}
	stateRaw := c.get("/browser-storage/state").Body.Bytes()
	st, err := datafiles.DecodeBrowserStorageState(stateRaw)
	if err != nil {
		t.Fatal(err)
	}
	gameRaw := c.get("/browser-storage/game?id=1").Body.Bytes()

	// Tamper locked connection and privacy/text-check flags: restore overwrites them.
	tampered := st
	tampered.Settings.StopStoringPrompts = false
	tampered.Settings.TextCheck.Mode = settings.TextCheckGrammar
	tampered.Settings.Connections = append([]settings.Connection(nil), st.Settings.Connections...)
	tampered.Settings.Connections[0].Model = "anthropic/claude-opus-4"
	tampered.Settings.Connections[0].BaseURL = "http://127.0.0.1:9999"
	encTampered, err := datafiles.EncodeBrowserStorageState(tampered)
	if err != nil {
		t.Fatal(err)
	}

	postRestore := func(gen uint64, sBytes []byte) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("generation", fmt.Sprint(gen))
		sw, _ := mw.CreateFormFile("state", "state.json")
		_, _ = sw.Write(sBytes)
		gw, _ := mw.CreateFormFile("game:1", "1.json")
		_, _ = gw.Write(gameRaw)
		_ = mw.Close()
		req := httptest.NewRequest(http.MethodPost, "/browser-storage/restore", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		return c.do(req)
	}

	if rec := postRestore(manifest.Generation+1, encTampered.Data); rec.Code != http.StatusOK {
		t.Fatalf("restore tampered locked connection = %d %s", rec.Code, rec.Body.String())
	}
	restoredState, err := datafiles.DecodeBrowserStorageState(c.get("/browser-storage/state").Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if !restoredState.Settings.StopStoringPrompts || restoredState.Settings.TextCheck.Mode != settings.TextCheckDisabled {
		t.Fatalf("restored flags not enforced: %+v", restoredState.Settings)
	}
	if restoredState.Settings.Connections[0].Model != "deepseek/deepseek-v4.1-flash" || restoredState.Settings.Connections[0].BaseURL != "" {
		t.Fatalf("locked connection not overwritten on restore: %+v", restoredState.Settings.Connections[0])
	}

	// Forbidden visitor connection in restore is refused with 400.
	bad := restoredState
	bad.Settings.Connections = append(bad.Settings.Connections, settings.Connection{
		ID: "v-bad", Name: "Evil", Provider: settings.ProviderOllama, Model: "llama3",
	})
	encBad, err := datafiles.EncodeBrowserStorageState(bad)
	if err != nil {
		t.Fatal(err)
	}
	if rec := postRestore(manifest.Generation+2, encBad.Data); rec.Code != http.StatusBadRequest {
		t.Fatalf("restore with forbidden connection = %d, want 400", rec.Code)
	}

	// Exporting and re-importing a Game file keeps only the server's locked Connection.
	gameZip := c.get("/games/1/export").Body.Bytes()
	var impBuf bytes.Buffer
	imw := multipart.NewWriter(&impBuf)
	fw, _ := imw.CreateFormFile("game_file", "game.zip")
	_, _ = fw.Write(gameZip)
	_ = imw.Close()
	impReq := httptest.NewRequest(http.MethodPost, "/games/import", &impBuf)
	impReq.Header.Set("Content-Type", imw.FormDataContentType())
	if rec := c.do(impReq); rec.Code != http.StatusOK {
		t.Fatalf("POST /games/import = %d %s", rec.Code, rec.Body.String())
	}
	settingsAfterImport := c.get("/screen?parts=settings").Body.String()
	if strings.Count(settingsAfterImport, `class="connection-row"`) != 1 || !strings.Contains(settingsAfterImport, `id="connection-demo"`) {
		t.Fatalf("unexpected connections after game import: %s", settingsAfterImport)
	}
}

// [docs/specs/demo.md] SCENARIO: 7
func TestDemoBudgetExhaustionReportedOnlyForLockedConnection(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"http 403 key limit exceeded", http.StatusForbidden, `{"error":{"message":"Key limit exceeded"}}`},
		{"http 402 payment required", http.StatusPaymentRequired, `{"error":{"message":"Insufficient credits"}}`},
		{"http 200 error key limit exceeded", http.StatusOK, `{"error":{"message":"Key limit exceeded"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rig := newDemoRig(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			})
			c := rig.newClient(t)

			if rec := c.postForm("/action", url.Values{"command": {"look around"}}); rec.Code != http.StatusOK {
				t.Fatalf("POST /action = %d %s", rec.Code, rec.Body.String())
			}
			statusBody := html.UnescapeString(rig.waitIdle(c))
			if !strings.Contains(statusBody, failure.LineDemoLimitReached) {
				t.Fatalf("status-display missing demo limit line: %s", statusBody)
			}

			testRec := c.postForm("/connections/demo/test", url.Values{})
			if testRec.Code != http.StatusOK || !strings.Contains(html.UnescapeString(testRec.Body.String()), failure.LineDemoLimitReached) {
				t.Fatalf("test locked demo on budget exhaustion = (%d, %s)", testRec.Code, testRec.Body.String())
			}

			rig.wiredMu.Lock()
			reader := rig.lastWired.Reader
			rig.wiredMu.Unlock()
			panel, err := reader.Settings(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if !panel.DemoBudgetExhausted {
				t.Fatal("expected SettingsPanel.DemoBudgetExhausted = true")
			}
			st := reader.Status(context.Background(), ident.GameID(1))
			if !st.DemoBudgetExhausted {
				t.Fatal("expected views.Status.DemoBudgetExhausted = true")
			}
		})
	}

	// On a visitor's own Connection, 403 Key limit exceeded and 402 must NOT report DemoBudgetExhausted.
	visitorRig := newDemoRigWithTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"message":"Key limit exceeded"}}`))
	})
	vc := visitorRig.newClient(t)
	if rec := vc.postForm("/connections/add", demoConnForm("Visitor OR", "openrouter", "openai/gpt-4o-mini", "visitor-key", "")); rec.Code != http.StatusOK {
		t.Fatalf("add visitor connection = %d %s", rec.Code, rec.Body.String())
	}
	visitorRig.wiredMu.Lock()
	vCfg, err := visitorRig.lastWired.Settings.Get(context.Background())
	visitorRig.wiredMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	var vID ident.ConnectionID
	for _, conn := range vCfg.Connections {
		if conn.Name == "Visitor OR" {
			vID = conn.ID
		}
	}
	if rec := vc.postForm("/connections/set-narrator", url.Values{"connection_id": {string(vID)}}); rec.Code != http.StatusOK {
		t.Fatalf("set narrator = %d", rec.Code)
	}
	if rec := vc.postForm("/action", url.Values{"command": {"look"}}); rec.Code != http.StatusOK {
		t.Fatalf("visitor POST /action = %d %s", rec.Code, rec.Body.String())
	}
	vStatus := html.UnescapeString(visitorRig.waitIdle(vc))
	if strings.Contains(vStatus, failure.LineDemoLimitReached) || !strings.Contains(vStatus, failure.LineAuthRefused) {
		t.Fatalf("visitor 403 key limit status = %s, want %q and never demo limit line", vStatus, failure.LineAuthRefused)
	}
	visitorRig.wiredMu.Lock()
	vReader := visitorRig.lastWired.Reader
	visitorRig.wiredMu.Unlock()
	if vReader.Status(context.Background(), 1).DemoBudgetExhausted {
		t.Fatal("visitor failure must not set DemoBudgetExhausted")
	}

	// Also verify HTTP 402 on visitor connection shows LineNoCredit and never DemoBudgetExhausted.
	visitorRig.mu.Lock()
	visitorRig.nextFn = func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"error":{"message":"Insufficient credits"}}`))
	}
	visitorRig.mu.Unlock()
	if rec := vc.postForm("/action", url.Values{"command": {"look again"}}); rec.Code != http.StatusOK {
		t.Fatalf("visitor 402 POST /action = %d %s", rec.Code, rec.Body.String())
	}
	vStatus402 := html.UnescapeString(visitorRig.waitIdle(vc))
	if strings.Contains(vStatus402, failure.LineDemoLimitReached) || !strings.Contains(vStatus402, failure.LineNoCredit) {
		t.Fatalf("visitor 402 status = %s, want %q and never demo limit line", vStatus402, failure.LineNoCredit)
	}
	if vReader.Status(context.Background(), 1).DemoBudgetExhausted {
		t.Fatal("visitor 402 failure must not set DemoBudgetExhausted")
	}
}

// [docs/specs/demo.md] SCENARIO: 8
func TestDebugRoutesAndTextCheckAreDisabledInDemoMode(t *testing.T) {
	t.Parallel()
	rig := newDemoRig(t, nil)
	c := rig.newClient(t)

	for _, dbg := range []string{"/debug/is_busy", "/debug/state", "/debug/backend"} {
		if rec := c.get(dbg); rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s = %d, want 404", dbg, rec.Code)
		}
	}
	if got := rig.mgr.ActiveCount(); got != 0 {
		t.Fatalf("debug routes spawned %d visitor session(s), want 0", got)
	}

	if rec := c.postForm("/settings/text-check", url.Values{"check_mode": {"spell"}}); rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /settings/text-check = %d, want 400", rec.Code)
	}
	if rec := c.postForm("/action/check", url.Values{"command": {"look at the casle"}}); rec.Code != http.StatusOK {
		t.Fatalf("POST /action/check = %d %s", rec.Code, rec.Body.String())
	}
	rig.waitIdle(c)

	addForm := c.get("/fragment/connections/new").Body.String()
	if !strings.Contains(addForm, `value="openrouter"`) || !strings.Contains(addForm, `value="opencode-go"`) {
		t.Fatalf("add form missing allowed demo providers: %s", addForm)
	}
	if strings.Contains(addForm, `value="ollama"`) || strings.Contains(addForm, `value="mock"`) {
		t.Fatalf("add form exposed forbidden provider in demo mode: %s", addForm)
	}
}
