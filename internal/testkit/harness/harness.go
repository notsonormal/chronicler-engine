// Package harness is the application wired on memory, for the server scenario tests: the
// real handlers, Job engine and views on memstore and the scripted model. A scenario test
// calls ServeHTTP and reads the answers; no socket and no SQLite.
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
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/presets"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	appsettings "github.com/notsonormal/chronicler-engine/internal/application/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
	"github.com/notsonormal/chronicler-engine/internal/testkit/pageaddr"
	"github.com/notsonormal/chronicler-engine/internal/wiring"
)

// Clock is the clock of the tests: a fixed moment that moves on with the time of the
// process, from NewClock. The zero Clock does not move. Under synctest that time is fake.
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

// App is one wired application.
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
	Model      *mock.Model
	Store      ports.Store
	Faults     *Faults
	Game       ident.GameID // the Game that New made; 0 with NoGame
	// DataDir holds images/a.png, served at /data/images/a.png.
	DataDir string
	// SeedDirs lists optional extra seed directories served alongside DataDir.
	SeedDirs []string
	// SeedDirBase anchors relative SeedDirs entries when set.
	SeedDirBase string
	// Env is the environment that the Connections read their API key from.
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
	seedDirs      []string
	seedDirBase   string
}

// Option changes how New wires the app.
type Option func(*options)

// NoGame starts with no Game at all.
func NoGame() Option { return func(o *options) { o.noGame = true } }

// WithAssets serves these files in place of the two stub files.
func WithAssets(files fs.FS) Option { return func(o *options) { o.assets = files } }

// WithSeed edits the sample shipped dataset before opening the store.
func WithSeed(edit func(*ports.Shipped)) Option {
	return func(o *options) {
		if edit != nil {
			o.seeds = append(o.seeds, edit)
		}
	}
}

// WithGame makes the Game of this World and Persona, for a test that replaces the seed.
func WithGame(world ident.WorldKey, persona ident.PersonaKey) Option {
	return func(o *options) { o.world, o.persona = world, persona }
}

// WithTextChecker injects a TextChecker for POST /action/check. By default the harness
// leaves checking disabled so tests do not spawn a harper-ls child process.
func WithTextChecker(checker ports.TextChecker) Option {
	return func(o *options) { o.textChecker = checker }
}

// WithAutoplayPause attaches an AutoplayPause hook so tests can hold an Autoplay run before
// its next Job deterministically.
func WithAutoplayPause(pause *jobsuite.AutoplayPause) Option {
	return func(o *options) { o.autoplayPause = pause }
}

// WithObserver attaches an additional observe.Observer fanned out alongside the harness's own
// waiter observer on the Job engine.
func WithObserver(obs observe.Observer) Option {
	return func(o *options) { o.extraObs = obs }
}

// WithLog sets the structured logger passed into wiring.Wire. Nil discards logs.
func WithLog(log *slog.Logger) Option {
	return func(o *options) { o.log = log }
}

// WithWrapJobModel wraps jobsteps.Steps.Model in wiring.Wire for fault injection.
func WithWrapJobModel(wrap func(jobspec.Model) jobspec.Model) Option {
	return func(o *options) { o.wrapJobModel = wrap }
}

// WithSeedDir appends an extra seed directory whose images/ folder is served and pickable.
func WithSeedDir(dir string) Option {
	return func(o *options) { o.seedDirs = append(o.seedDirs, dir) }
}

// WithRelativeSeedDir appends a relative seed directory resolved under baseDir so tests can
// mount /<relDir>/images/ without changing the process working directory.
func WithRelativeSeedDir(baseDir, relDir string) Option {
	return func(o *options) {
		o.seedDirBase = baseDir
		o.seedDirs = append(o.seedDirs, relDir)
	}
}

// New wires the app: the sample shipped data, and one Game of World tower with Persona amy.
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
		SeedDirs:      append([]string(nil), o.seedDirs...),
		SeedDirBase:   o.seedDirBase,
		log:           log,
	}
	store, err := memstore.Open(ports.Options{
		Shipped: shipped,
		OnCommit: func() {
			if l := a.currentLedger.Load(); l != nil {
				l.BumpData()
			}
		},
		Clock: clock.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	a.Store = store
	a.wrapped = a.Faults.wrap(store)
	a.DataDir = t.TempDir()
	if err := os.MkdirAll(a.DataDir+"/images", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(a.DataDir+"/images/a.png", []byte("PNG"), 0o644); err != nil {
		t.Fatal(err)
	}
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
		DataDir:      a.DataDir,
		SeedDirs:     a.SeedDirs,
		SeedDirBase:  a.SeedDirBase,
	})
	if err != nil {
		a.T.Fatal(err)
	}
	a.Ledger, a.Games, a.Settings, a.ConnTest, a.Presets, a.Worlds, a.Characters, a.Personas, a.Triggers, a.Images, a.Engine, a.obs, a.Handler =
		wired.Ledger, wired.Games, wired.Settings, wired.ConnTest, wired.Presets, wired.Worlds, wired.Characters, wired.Personas, wired.Triggers, wired.Images, wired.Engine, obs, wired.Handler
	a.addresses = pageaddr.New(wired.Handler.Routes)
}

// Restart closes the current engine and builds a fresh server, engine, ledger and reader over
// the same Store, dropping all in-memory state outside storage.
func (a *App) Restart() {
	a.T.Helper()
	a.Engine.Close()
	a.wire()
}

// Get sends a GET. Headers are name, value pairs.
func (a *App) Get(path string, headers ...string) *httptest.ResponseRecorder {
	a.T.Helper()
	return a.do(httptest.NewRequest("GET", path, nil), headers)
}

// Post sends a form POST.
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

// Do sends a request that Get and Post cannot build.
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

// Command is the form of POST /action.
func Command(text string) url.Values { return url.Values{"command": {text}} }

// Act posts an Action and fails the test unless it was accepted.
func (a *App) Act(text string) {
	a.T.Helper()
	if rec := a.Post("/action", Command(text)); rec.Code != 200 {
		a.T.Fatalf("the Action %q was refused: %d %s", text, rec.Code, rec.Body)
	}
}

// Done waits until the active Game is no longer busy.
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

// WaitFor waits until cond returns true, re-checking on every engine observer step.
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

// WaitLate waits until at least want stopped Jobs have reported LateAnswer.
func (a *App) WaitLate(want int) {
	for {
		ch, late := a.obs.snapshot()
		if late >= want {
			return
		}
		<-ch
	}
}

// Run is Act then Done.
func (a *App) Run(text string) {
	a.T.Helper()
	a.Act(text)
	a.Done()
}

// Rows are the story rows of the Game, oldest first.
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

// AppendInput saves a typed Input Message directly onto the App's Game.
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

// Calls returns all recorded LLM messages oldest first.
func (a *App) Calls() []story.LLMMessage {
	a.T.Helper()
	msgs, err := a.Store.ListAllLLMMessages(context.Background())
	if err != nil {
		a.T.Fatal(err)
	}
	return msgs
}

// Status is the body of the status display.
func (a *App) Status() string {
	a.T.Helper()
	return a.Get("/screen?parts=status-display").Body.String()
}

// Screen is the body of the named parts.
func (a *App) Screen(parts ...string) string {
	a.T.Helper()
	rec := a.Get("/screen?parts=" + strings.Join(parts, ","))
	if rec.Code != 200 {
		a.T.Fatalf("the screen %v answered %d: %s", parts, rec.Code, rec.Body)
	}
	return rec.Body.String()
}

// Held starts an Action whose Narrator call waits on a gate, and waits until that call is at
// the model. The test calls release to open the gate.
func (a *App) Held(text string, reply mock.Reply) (release func()) {
	a.T.Helper()
	gate, started := make(chan struct{}), make(chan struct{})
	reply.Gate, reply.Started = gate, started
	a.Model.Queue("narration", reply)
	a.Act(text)
	<-started
	return func() { close(gate) }
}

// bothObservers tells the harness and the test of each step. The test may have no Observer.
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
