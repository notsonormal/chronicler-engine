// Package harness is the application wired on memory, for the server scenario tests: the
// real handlers, Job engine and views on memstore and the scripted model. A scenario test
// calls ServeHTTP and reads the answers, with no socket and no SQLite.
package harness

import (
	"context"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/presets"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	appsettings "github.com/notsonormal/chronicler-engine/internal/application/settings"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
	"github.com/notsonormal/chronicler-engine/internal/testkit/pageaddr"
	"github.com/notsonormal/chronicler-engine/internal/wiring"
)

// A fixed moment that moves on with the time of the process, from NewClock. The zero Clock
// does not move. Under synctest that time is fake.
type Clock struct{ start time.Time }

func NewClock() Clock { return Clock{start: time.Now()} }

func (c Clock) Now() time.Time {
	if c.start.IsZero() {
		return Now
	}
	return Now.Add(time.Since(c.start))
}

// observer notifies Done and WaitLate without blocking or calling back into the engine.
type observer struct {
	mu      sync.Mutex
	changed chan struct{}
	late    int
}

func newObserver() *observer { return &observer{changed: make(chan struct{})} }

func (o *observer) Step(action string, _ observe.Fields) {
	o.mu.Lock()
	if action == jobspec.ActLateAnswer {
		o.late++
	}
	close(o.changed)
	o.changed = make(chan struct{})
	o.mu.Unlock()
}

func (o *observer) snapshot() (ch <-chan struct{}, late int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.changed, o.late
}

type App struct {
	T          *testing.T
	Handler    *server.Server
	Ledger     *revision.Ledger
	Games      *games.Service
	Settings   *appsettings.Service
	ConnTest   *appsettings.TestService
	Presets    *presets.Service
	Worlds     *catalogue.Worlds
	Characters *catalogue.Characters
	Personas   *catalogue.Personas
	Triggers   *catalogue.Triggers
	Images     *catalogue.Images
	Engine     jobspec.Engine
	Steps      *jobsteps.Steps
	Reader     *views.Reader
	Model      *mock.Model
	Store      ports.Store
	Faults     *Faults
	Game       ident.GameID // the Game that New made; 0 with NoGame
	// DataDirs holds ordered data folders; DataDirs[0] starts with images/a.png, served at /data/images/a.png.
	DataDirs      []string
	Env           map[string]string
	obs           *observer
	extraObs      observe.Observer
	wrapped       ports.Store
	textChecker   ports.TextChecker
	autoplayPause *jobsuite.AutoplayPause
	wrapJobModel  func(jobspec.Model) jobspec.Model
	clock         Clock
	assets        fs.FS
	log           *slog.Logger
	storePrompts  *bool
	currentLedger atomic.Pointer[revision.Ledger]
	addresses     pageaddr.Routes
}

type options struct {
	noGame        bool
	assets        fs.FS
	seeds         []func(*ports.Shipped)
	world         ident.WorldKey
	persona       ident.PersonaKey
	legacyNovel   *[2]ident.PresetID
	textChecker   ports.TextChecker
	autoplayPause *jobsuite.AutoplayPause
	extraObs      observe.Observer
	wrapJobModel  func(jobspec.Model) jobspec.Model
	log           *slog.Logger
	extraDataDirs []string
	storePrompts  *bool
}

type Option func(*options)

func NoGame() Option { return func(o *options) { o.noGame = true } }

func WithAssets(files fs.FS) Option { return func(o *options) { o.assets = files } }

func WithSeed(edit func(*ports.Shipped)) Option {
	return func(o *options) {
		if edit != nil {
			o.seeds = append(o.seeds, edit)
		}
	}
}

func WithGame(world ident.WorldKey, persona ident.PersonaKey) Option {
	return func(o *options) { o.world, o.persona = world, persona }
}

// By default POST /action/check is disabled so tests do not spawn a harper-ls child process.
func WithTextChecker(checker ports.TextChecker) Option {
	return func(o *options) { o.textChecker = checker }
}

func WithAutoplayPause(pause *jobsuite.AutoplayPause) Option {
	return func(o *options) { o.autoplayPause = pause }
}

func WithObserver(obs observe.Observer) Option {
	return func(o *options) { o.extraObs = obs }
}

func WithLog(log *slog.Logger) Option {
	return func(o *options) { o.log = log }
}

func WithWrapJobModel(wrap func(jobspec.Model) jobspec.Model) Option {
	return func(o *options) { o.wrapJobModel = wrap }
}

func WithDataDir(dir string) Option {
	return func(o *options) { o.extraDataDirs = append(o.extraDataDirs, dir) }
}

func WithStorePrompts(store bool) Option {
	return func(o *options) { o.storePrompts = &store }
}

// Call it inside a synctest bubble when the test runs a model call past a timeout.
func New(t *testing.T, opts ...Option) *App {
	t.Helper()
	o := options{world: "tower", persona: "amy"}
	for _, opt := range opts {
		opt(&o)
	}
	ctx := context.Background()
	shipped := SampleShipped()
	for _, seed := range o.seeds {
		seed(&shipped)
	}
	if len(o.seeds) > 0 {
		syncCharacters(&shipped)
	}
	clock := NewClock()
	log := o.log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	a := &App{
		T: t, Model: mock.New(), Faults: &Faults{},
		Env: map[string]string{}, clock: clock,
		textChecker:   o.textChecker,
		autoplayPause: o.autoplayPause,
		extraObs:      o.extraObs,
		wrapJobModel:  o.wrapJobModel,
		log:           log,
		storePrompts:  o.storePrompts,
	}
	store, err := memstore.Open(ports.Options{
		Shipped: shipped,
		OnCommit: func() {
			if l := a.currentLedger.Load(); l != nil {
				l.BumpData()
			}
		},
		OnStoryCommit: func() {
			if l := a.currentLedger.Load(); l != nil {
				l.BumpStory()
			}
		},
		Clock: clock.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	a.Store = store
	a.wrapped = a.Faults.wrap(store)
	primaryDataDir := t.TempDir()
	if err := os.MkdirAll(primaryDataDir+"/images", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(primaryDataDir+"/images/a.png", []byte("PNG"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.DataDirs = append([]string{primaryDataDir}, o.extraDataDirs...)
	var files fs.FS = fstest.MapFS{
		"index.html": {Data: []byte("<html>shell</html>")},
		"app.js":     {Data: []byte("1+1")},
	}
	if o.assets != nil {
		files = o.assets
	}
	a.assets = files
	a.wire()
	t.Cleanup(func() {
		a.Engine.Close()
		// The testing package can keep this function, and so the app, until the whole package ends.
		a = nil
	})
	if !o.noGame {
		if a.Game, err = a.Games.Create(ctx, games.CreateRequest{WorldKey: o.world, PersonaKey: o.persona}); err != nil {
			t.Fatal(err)
		}
		if o.legacyNovel != nil {
			g, gerr := store.Game(ctx, a.Game)
			if gerr != nil {
				t.Fatal(gerr)
			}
			b := g.Settings.Presets
			b.System, b.Quantifier = o.legacyNovel[0], o.legacyNovel[1]
			if err := memstore.SetLegacyGamePresets(store, a.Game, g.Settings.NarratorMode, b); err != nil {
				t.Fatal(err)
			}
		}
	}
	return a
}

func (a *App) wire() {
	a.T.Helper()
	ledger := revision.New(nil)
	a.currentLedger.Store(ledger)
	obs := newObserver()
	wrappedModel := llm.WithWorkarounds(a.Model)
	env := func(name string) string { return a.Env[name] }
	models := func(settings.Connection) (ports.Model, error) { return wrappedModel, nil }
	wired, err := wiring.Wire(a.wrapped, wiring.Deps{
		Ledger:       ledger,
		Clock:        a.clock,
		Models:       models,
		Env:          env,
		Log:          a.log,
		Observer:     bothObservers{obs, a.extraObs},
		HoldRun:      a.holdRun(),
		WrapJobModel: a.wrapJobModel,
		TextChecker:  a.textChecker,
		Assets:       a.assets,
		DataDirs:     a.DataDirs,
		StorePrompts: a.storePrompts,
	})
	if err != nil {
		a.T.Fatal(err)
	}
	a.Ledger, a.Games, a.Settings, a.ConnTest, a.Presets, a.Worlds, a.Characters, a.Personas, a.Triggers, a.Images, a.Engine, a.Steps, a.Reader, a.obs, a.Handler =
		wired.Ledger, wired.Games, wired.Settings, wired.ConnTest, wired.Presets, wired.Worlds, wired.Characters, wired.Personas, wired.Triggers, wired.Images, wired.Engine, wired.Steps, wired.Reader, obs, wired.Handler
	a.addresses = pageaddr.New(wired.Handler.Routes)
}

func (a *App) Restart() {
	a.T.Helper()
	a.Engine.Close()
	a.wire()
}

// headers are name, value pairs.
func (a *App) Get(path string, headers ...string) *httptest.ResponseRecorder {
	a.T.Helper()
	return a.do(httptest.NewRequest("GET", path, nil), headers)
}

func (a *App) Post(path string, form url.Values, headers ...string) *httptest.ResponseRecorder {
	a.T.Helper()
	req := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return a.do(req, headers)
}

func (a *App) do(req *http.Request, headers []string) *httptest.ResponseRecorder {
	a.T.Helper()
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	a.Handler.ServeHTTP(rec, req)
	a.checkAddresses(req, rec)
	return rec
}

func (a *App) Do(req *http.Request) *httptest.ResponseRecorder {
	a.T.Helper()
	return a.do(req, nil)
}

func (a *App) checkAddresses(req *http.Request, rec *httptest.ResponseRecorder) {
	a.T.Helper()
	if !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		return
	}
	for _, problem := range a.addresses.CheckAnswer(rec.Body.String()) {
		a.T.Errorf("the answer to %s %s has %s", req.Method, req.URL, problem)
	}
}

func Command(text string) url.Values { return url.Values{"command": {text}} }

func (a *App) Act(text string) {
	a.T.Helper()
	if rec := a.Post("/action", Command(text)); rec.Code != 200 {
		a.T.Fatalf("the Action %q was refused: %d %s", text, rec.Code, rec.Body)
	}
}

func (a *App) Done() {
	ctx := context.Background()
	for {
		ch, _ := a.obs.snapshot()
		if !a.Engine.Status(ctx, a.Game).Busy {
			return
		}
		<-ch
	}
}

func (a *App) WaitFor(cond func() bool) {
	a.T.Helper()
	for {
		ch, _ := a.obs.snapshot()
		if cond() {
			return
		}
		<-ch
	}
}

func (a *App) WaitLate(want int) {
	for {
		ch, late := a.obs.snapshot()
		if late >= want {
			return
		}
		<-ch
	}
}

func (a *App) Run(text string) {
	a.T.Helper()
	a.Act(text)
	a.Done()
}

func (a *App) Rows() []story.Row {
	a.T.Helper()
	return a.rowsOfGame(a.Game)
}

func (a *App) rowsOfGame(id ident.GameID) []story.Row {
	a.T.Helper()
	msgs, err := a.Store.Story(context.Background(), id)
	if err != nil {
		a.T.Fatal(err)
	}
	return story.Rows(msgs)
}

func (a *App) AppendInput(text string) {
	a.T.Helper()
	rows := a.Rows()
	state := rows[len(rows)-1].State
	err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind: story.MessageTypedInput, Timestamp: Now,
			Swipe: story.NewSwipe{Text: text, State: state},
		})
		return err
	})
	if err != nil {
		a.T.Fatal(err)
	}
}

func (a *App) Calls() []story.LLMMessage {
	a.T.Helper()
	msgs, err := a.Store.ListAllLLMMessages(context.Background())
	if err != nil {
		a.T.Fatal(err)
	}
	return msgs
}

func (a *App) Status() string {
	a.T.Helper()
	return a.Get("/screen?parts=status-display").Body.String()
}

func (a *App) Screen(parts ...string) string {
	a.T.Helper()
	rec := a.Get("/screen?parts=" + strings.Join(parts, ","))
	if rec.Code != 200 {
		a.T.Fatalf("the screen %v answered %d: %s", parts, rec.Code, rec.Body)
	}
	return rec.Body.String()
}

func (a *App) Held(text string, reply mock.Reply) (release func()) {
	a.T.Helper()
	gate, started := make(chan struct{}), make(chan struct{})
	reply.Gate, reply.Started = gate, started
	a.Model.Queue("narration", reply)
	a.Act(text)
	<-started
	return func() { close(gate) }
}

type bothObservers struct{ harness, test observe.Observer }

func (b bothObservers) Step(name string, fields observe.Fields) {
	b.harness.Step(name, fields)
	if b.test != nil {
		b.test.Step(name, fields)
	}
}

func (a *App) holdRun() func(jobspec.GameID) func(context.Context) {
	if a.autoplayPause == nil {
		return nil
	}
	return a.autoplayPause.HoldRun
}
