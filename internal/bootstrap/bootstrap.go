// Package bootstrap wires the engine. It is the only package that names every
// other, so no other package has to.
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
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

type Config struct {
	// `host:port`.
	Addr string
	// AllowUnauthenticatedNetwork permits non-loopback listening without CHRONICLER_PASSWORD.
	AllowUnauthenticatedNetwork bool
	// Empty defaults to SQLite.
	StorageMode StorageMode
	// Ordered folders holding `worlds/`, `personas/`, … and `images/`.
	DataDirs []string
	DBPath   string
	World    string
	Persona  string
	// Controls whether prompt and reply bodies may be stored. Nil defaults to true.
	StorePrompts *bool
	// Nil reads the process environment.
	Env calls.Env
	// MockScript is the script file of the Mock provider. Empty gives the mock its default
	// answers. When set, Run also opens the test control listener (see mockControl).
	MockScript string
	// Nil discards.
	Log *slog.Logger
	// Nil uses observe.Nop.
	Observer observe.Observer
	// Nil emits nothing.
	GameLifeObserver observe.Observer
	// Overrides the harper-ls lookup when non-empty.
	TextCheckerBin string
	// Overrides the supervised harper-ls adapter when non-nil.
	TextChecker ports.TextChecker
}

func DefaultConfig() Config {
	storePrompts := true
	return Config{
		Addr: "127.0.0.1:3000", StorageMode: StorageSQLite,
		DataDirs: []string{"data"}, DBPath: "db/chronicler.sqlite",
		World: "", Persona: "leon_blackwood", StorePrompts: &storePrompts,
	}
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }

type App struct {
	Handler     http.Handler
	Engine      jobspec.Engine
	Game        ident.GameID
	store       ports.Store
	textChecker *harper.Checker
	scripted    *mock.Model
}

func (a *App) Close() error {
	a.Engine.Close()
	if a.textChecker != nil {
		_ = a.textChecker.Close()
	}
	return a.store.Close()
}

// Starts the harper-ls helper early, so the first check does not wait for its dictionary.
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

// ValidateNetworkGuard refuses non-loopback listening without CHRONICLER_PASSWORD
// unless the storage mode is browser-only or allow_unauthenticated_network is enabled.
func ValidateNetworkGuard(cfg Config) error {
	host, _, err := net.SplitHostPort(strings.TrimSpace(cfg.Addr))
	if err != nil {
		return fmt.Errorf("invalid listen address %q: %w", cfg.Addr, err)
	}
	if isLoopbackHost(host) {
		return nil
	}
	env := cfg.Env
	if env == nil {
		env = os.Getenv
	}
	if strings.TrimSpace(env("CHRONICLER_PASSWORD")) != "" {
		return nil
	}
	if !cfg.StorageMode.RequiresNetworkPassword() {
		return nil
	}
	if cfg.AllowUnauthenticatedNetwork {
		return nil
	}
	return fmt.Errorf("refusing to listen on non-loopback address %q without CHRONICLER_PASSWORD; set CHRONICLER_PASSWORD or allow_unauthenticated_network: true in a Server config", cfg.Addr)
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	return addr.Unmap().IsLoopback()
}

func Run(ctx context.Context, cfg Config, log *slog.Logger) error {
	if err := ValidateNetworkGuard(cfg); err != nil {
		return err
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	cfg.Log = log
	app, err := Build(ctx, cfg)
	if err != nil {
		return err
	}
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
