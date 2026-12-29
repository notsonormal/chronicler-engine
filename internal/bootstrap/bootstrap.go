// Package bootstrap wires the engine: it reads the data folder, opens the database,
// makes the boot Game active, and builds the HTTP handler. It is the only
// package that names every other, so no other package has to.
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/notsonormal/chronicler-engine/assets"
	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/adapters/textcheck/harper"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/wiring"
)

// Config is what the command line and optional Server config decide.
type Config struct {
	// Addr is the address to listen on, `host:port`.
	Addr string
	// StorageMode names the storage backend (`"sqlite"` is supported). Empty defaults to SQLite.
	StorageMode StorageMode
	// DataDirs holds ordered folders of authored data (`worlds/`, `personas/`, …) and `images/`.
	DataDirs []string
	// DBPath is the SQLite file.
	DBPath string
	// World and Persona choose the Game that the server starts on.
	World   string
	Persona string
	// StorePrompts controls whether prompt and reply bodies may be stored. Nil defaults to true.
	StorePrompts *bool
	// Env reads the environment, for the API keys. Nil reads the process's.
	Env calls.Env
	// MockScript is the file of the scripted model that a Connection of the Mock provider
	// uses. Empty gives the mock its default answers. With a script, Run also opens the
	// test control listener (see mockControl).
	MockScript string
	// Log is the logger of the engine. Nil discards.
	Log *slog.Logger
	// Observer receives job-engine state steps. Nil uses observe.Nop.
	Observer observe.Observer
	// GameLifeObserver receives Model 3 Game-lifecycle steps. Nil emits nothing.
	GameLifeObserver observe.Observer
	// TextCheckerBin overrides harper-ls lookup when non-empty.
	TextCheckerBin string
	// TextChecker overrides the supervised harper-ls adapter when non-nil.
	TextChecker ports.TextChecker
}

// DefaultConfig is the config of a server started with no flags.
func DefaultConfig() Config {
	storePrompts := true
	return Config{
		Addr: "0.0.0.0:3000", StorageMode: StorageSQLite,
		DataDirs: []string{"data"}, DBPath: "db/chronicler.sqlite",
		World: "", Persona: "leon_blackwood", StorePrompts: &storePrompts,
	}
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }

// App is the wired engine.
type App struct {
	Handler http.Handler
	// Engine runs the Jobs and tracks busy state of all Games.
	Engine jobspec.Engine
	// Game is the active Game after the boot.
	Game        ident.GameID
	store       ports.Store
	textChecker *harper.Checker
	// scripted is the model of the mock script; nil without one.
	scripted *mock.Model
}

// Close ends background Jobs, stops the text-check helper if started, and closes the database.
func (a *App) Close() error {
	a.Engine.Close()
	if a.textChecker != nil {
		_ = a.textChecker.Close()
	}
	return a.store.Close()
}

// warmUpTextCheck starts the harper-ls helper when Text Check is on, so the first check does not
// wait for its dictionary. A failure is logged and never stops the start.
func (a *App) warmUpTextCheck(ctx context.Context, log *slog.Logger) {
	if a.textChecker == nil {
		return
	}
	cfg, err := a.store.Settings(ctx)
	if err != nil {
		log.Warn("could not read settings for the text check warm-up; continuing", "err", err)
		return
	}
	if !cfg.TextCheck.Mode.Enabled() {
		return
	}
	warmCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := a.textChecker.WarmUp(warmCtx); err != nil {
		log.Warn("text check warm-up failed; continuing without warm helper", "err", err)
	}
}

// modelFor picks the model of a Connection: the scripted one for the Mock provider, the
// chat-completions client for every other. Every model is wrapped with the active workarounds.
func modelFor(client *llm.Client, scripted ports.Model) calls.Models {
	remote := llm.WithWorkarounds(client)
	mocked := llm.WithWorkarounds(scripted)
	return func(c settings.Connection) (ports.Model, error) {
		if c.Provider == settings.ProviderMock {
			return mocked, nil
		}
		return remote, nil
	}
}

// Build opens the database with shipped data from the data folders, wires the engine, and boots the Game.
func Build(ctx context.Context, cfg Config) (*App, error) {
	if err := validateStorageMode(cfg.StorageMode); err != nil {
		return nil, err
	}
	shipped, err := datafiles.LoadShippedDirs(cfg.DataDirs)
	if err != nil {
		return nil, err
	}
	log := cfg.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	env := cfg.Env
	if env == nil {
		env = os.Getenv
	}
	scripted := mock.New()
	if cfg.MockScript != "" {
		if scripted, err = mock.FromFile(cfg.MockScript); err != nil {
			return nil, err
		}
	}
	ledger := revision.New(nil)
	store, err := sqlite.OpenSQLite(ctx, cfg.DBPath, ports.Options{
		Shipped:  shipped,
		OnCommit: ledger.BumpData,
		Clock:    systemClock{}.Now,
		Log:      log,
	})
	if err != nil {
		return nil, fmt.Errorf("open the database: %w", err)
	}
	var harperChecker *harper.Checker
	checker := cfg.TextChecker
	if checker == nil {
		harperChecker = harper.New(harper.Config{BinaryPath: cfg.TextCheckerBin, Log: log})
		checker = harperChecker
	}
	wired, err := wiring.Wire(store, wiring.Deps{
		Ledger:           ledger,
		Clock:            systemClock{},
		Models:           modelFor(llm.New(nil), scripted),
		Env:              env,
		Log:              log,
		Observer:         cfg.Observer,
		GameLifeObserver: cfg.GameLifeObserver,
		TextChecker:      checker,
		Assets:           assets.Files,
		DataDirs:         cfg.DataDirs,
		StorePrompts:     cfg.StorePrompts,
	})
	if err != nil {
		_ = store.Close()
		return nil, err
	}
	game, err := wired.Games.Boot(ctx, ident.WorldKey(cfg.World), ident.PersonaKey(cfg.Persona))
	if err != nil {
		wired.Engine.Close()
		_ = store.Close()
		return nil, fmt.Errorf("boot the Game: %w", err)
	}
	app := &App{Handler: wired.Handler, Engine: wired.Engine, Game: game, store: store, textChecker: harperChecker}
	if cfg.MockScript != "" {
		app.scripted = scripted
	}
	return app, nil
}

// Run builds the engine and serves it until the context ends, then stops the server
// within five seconds.
func Run(ctx context.Context, cfg Config, log *slog.Logger) error {
	cfg.Log = log
	app, err := Build(ctx, cfg)
	if err != nil {
		return err
	}
	// Close runs after ctx ends and creates its own shutdown deadline.
	defer func() { _ = app.Close() }()
	app.warmUpTextCheck(ctx, log)
	listener, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	if app.scripted != nil {
		control, err := startMockControl(app.scripted, log)
		if err != nil {
			return err
		}
		defer func() { _ = control.Close() }()
	}
	srv := &http.Server{Handler: app.Handler, ReadHeaderTimeout: 10 * time.Second}
	log.Info("serving", "addr", listener.Addr().String(), "game", app.Game.String())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	stop, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(stop); err != nil {
		return err
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
