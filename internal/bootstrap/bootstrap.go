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
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/auth"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/visitors"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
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

// DefaultVisitorMaxBytes caps one visitor's in-memory store in browser storage mode.
const DefaultVisitorMaxBytes int64 = 32 * 1024 * 1024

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

	// VisitorMaxVisitors caps concurrent visitors in browser mode (<= 0 uses DefaultMaxVisitors).
	VisitorMaxVisitors int
	// VisitorIdleTTL sets idle eviction duration in browser mode (<= 0 uses DefaultIdleTTL).
	VisitorIdleTTL time.Duration
	// VisitorMaxBytes caps one visitor's in-memory store in browser mode (<= 0 uses DefaultVisitorMaxBytes).
	VisitorMaxBytes int64
	// VisitorClock overrides the visitor idle-eviction clock when non-nil.
	VisitorClock func() time.Time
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
	Handler                 http.Handler
	Engine                  jobspec.Engine
	Game                    ident.GameID
	store                   ports.Store
	textChecker             *harper.Checker
	scripted                *mock.Model
	visitors                *visitors.Manager
	defaultTextCheckEnabled bool
}

func (a *App) Close() error {
	var firstErr error
	if a.visitors != nil {
		if err := a.visitors.Close(); err != nil {
			firstErr = err
		}
	}
	if a.Engine != nil {
		a.Engine.Close()
	}
	if a.textChecker != nil {
		_ = a.textChecker.Close()
	}
	if a.store != nil {
		if err := a.store.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// Starts the harper-ls helper early, so the first check does not wait for its dictionary.
func (a *App) warmUpTextCheck(ctx context.Context, log *slog.Logger) {
	if a.textChecker == nil {
		return
	}
	enabled := a.defaultTextCheckEnabled
	if a.store != nil {
		cfg, err := a.store.Settings(ctx)
		if err != nil {
			log.Warn("could not read settings for the text check warm-up; continuing", "err", err)
			return
		}
		enabled = cfg.TextCheck.Mode.Enabled()
	}
	if !enabled {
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
	if cfg.StorageMode == StorageBrowser {
		return buildBrowser(cfg, shipped, scripted, log, env)
	}
	return buildSQLite(ctx, cfg, shipped, scripted, log, env)
}

func buildSQLite(ctx context.Context, cfg Config, shipped ports.Shipped, scripted *mock.Model, log *slog.Logger, env calls.Env) (*App, error) {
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
		if harperChecker != nil {
			_ = harperChecker.Close()
		}
		_ = store.Close()
		return nil, err
	}
	game, err := wired.Games.Boot(ctx, ident.WorldKey(cfg.World), ident.PersonaKey(cfg.Persona))
	if err != nil {
		wired.Engine.Close()
		if harperChecker != nil {
			_ = harperChecker.Close()
		}
		_ = store.Close()
		return nil, fmt.Errorf("boot the Game: %w", err)
	}
	app := &App{Handler: wired.Handler, Engine: wired.Engine, Game: game, store: store, textChecker: harperChecker}
	if cfg.MockScript != "" {
		app.scripted = scripted
	}
	return app, nil
}

type unavailableTextChecker struct{}

func (unavailableTextChecker) Check(context.Context, string, settings.TextCheckMode, []string) (ports.TextCheckResult, error) {
	return ports.TextCheckResult{}, errors.New("text check is unavailable in browser storage mode")
}

func buildBrowser(cfg Config, shipped ports.Shipped, scripted *mock.Model, log *slog.Logger, env calls.Env) (*App, error) {
	sharedShipped, err := memstore.PrepareShipped(shipped)
	if err != nil {
		return nil, err
	}
	if cfg.World != "" {
		if err := requireShippedWorld(shipped, ident.WorldKey(cfg.World)); err != nil {
			return nil, err
		}
	}
	renderer, err := render.New()
	if err != nil {
		return nil, err
	}
	checker := cfg.TextChecker
	if checker == nil {
		checker = unavailableTextChecker{}
	}
	models := modelFor(llm.New(nil), scripted)
	guard := auth.New(auth.Config{
		Password: env("CHRONICLER_PASSWORD"),
		Clock:    systemClock{}.Now,
	})
	maxBytes := cfg.VisitorMaxBytes
	if maxBytes <= 0 {
		maxBytes = DefaultVisitorMaxBytes
	}
	forceStopPrompts := false

	mgr, err := visitors.New(visitors.Config{
		MaxVisitors: cfg.VisitorMaxVisitors,
		IdleTTL:     cfg.VisitorIdleTTL,
		Clock:       cfg.VisitorClock,
		Log:         log,
		Factory: func(ctx context.Context) (visitors.Session, error) {
			ledger := revision.New(nil)
			store, err := memstore.OpenWithConfig(memstore.Config{
				Options: ports.Options{
					OnCommit: ledger.BumpData,
					Clock:    systemClock{}.Now,
					Log:      log,
				},
				Shipped:  sharedShipped,
				MaxBytes: maxBytes,
			})
			if err != nil {
				return visitors.Session{}, err
			}
			wired, err := wiring.Wire(store, wiring.Deps{
				Ledger:           ledger,
				Clock:            systemClock{},
				Models:           models,
				Env:              env,
				Log:              log,
				Observer:         cfg.Observer,
				GameLifeObserver: cfg.GameLifeObserver,
				TextChecker:      checker,
				Assets:           assets.Files,
				DataDirs:         cfg.DataDirs,
				StorePrompts:     &forceStopPrompts,
				Renderer:         renderer,
				Auth:             guard,
				SkipAuthProtect:  true,
			})
			if err != nil {
				_ = store.Close()
				return visitors.Session{}, err
			}
			if _, err := wired.Games.Boot(ctx, ident.WorldKey(cfg.World), ident.PersonaKey(cfg.Persona)); err != nil {
				wired.Engine.Close()
				_ = store.Close()
				return visitors.Session{}, fmt.Errorf("boot the Game: %w", err)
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
		return nil, err
	}
	handler := server.NewStaticMiddleware(server.StaticDeps{
		Renderer:           renderer,
		Assets:             assets.Files,
		DataDirs:           cfg.DataDirs,
		ResolveStaticImage: datafiles.ResolveStaticImage,
		Auth:               guard,
		Log:                log,
	}, mgr)
	app := &App{
		Handler:                 handler,
		visitors:                mgr,
		defaultTextCheckEnabled: shipped.DefaultSettings.TextCheck.Mode.Enabled(),
	}
	if cfg.MockScript != "" {
		app.scripted = scripted
	}
	return app, nil
}

func requireShippedWorld(shipped ports.Shipped, key ident.WorldKey) error {
	keys := make([]string, 0, len(shipped.Worlds))
	for _, w := range shipped.Worlds {
		if w.Key == key {
			return nil
		}
		keys = append(keys, string(w.Key))
	}
	available := "none"
	if len(keys) > 0 {
		available = strings.Join(keys, ", ")
	}
	return fmt.Errorf("boot the Game: the World %q does not exist; the Worlds that exist are: %s; pass -world with the key of one of them", key, available)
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
	if app.visitors != nil {
		app.visitors.StartReaper(ctx, time.Minute)
	}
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
	if app.visitors != nil {
		log.Info("serving", "addr", listener.Addr().String(), "storage_mode", string(StorageBrowser))
	} else {
		log.Info("serving", "addr", listener.Addr().String(), "game", app.Game.String())
	}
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
