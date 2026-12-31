package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/assets"
	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/browserstorage"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/visitors"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/sealer"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/adapters/textcheck/harper"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/wiring"
)

const DefaultVisitorMaxBytes int64 = 32 * 1024 * 1024

type Config struct {
	Addr              string
	StorageMode       StorageMode
	DataDirs          []string
	DBPath            string
	World             string
	Persona           string
	StorePrompts      *bool
	EncryptionKeyFile string
	Env               calls.Env
	// Non-empty also opens Run's test control listener.
	MockScript       string
	Log              *slog.Logger
	Observer         observe.Observer
	GameLifeObserver observe.Observer
	TextCheckerBin   string
	TextChecker      ports.TextChecker

	VisitorMaxVisitors int
	VisitorIdleTTL     time.Duration
	VisitorMaxBytes    int64
	VisitorClock       func() time.Time
	Demo               DemoConfig
}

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

func modelFor(client *llm.Client, scripted ports.Model, demoEnabled bool) calls.Models {
	remote := llm.WithWorkarounds(client)
	mocked := llm.WithWorkarounds(scripted)
	return func(c settings.Connection) (ports.Model, error) {
		if !demoEnabled && c.Provider == settings.ProviderMock {
			return mocked, nil
		}
		return remote, nil
	}
}

func Build(ctx context.Context, cfg Config) (*App, error) {
	demoPolicy, err := validateDemoConfig(cfg.Demo)
	if err != nil {
		return nil, err
	}
	if demoPolicy.Enabled {
		cfg.StorageMode = StorageBrowser
		forceFalse := false
		cfg.StorePrompts = &forceFalse
	}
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
	slr, err := loadSealer(cfg, env)
	if err != nil {
		return nil, err
	}
	demoAPIKey := ""
	if demoPolicy.Enabled {
		demoAPIKey = strings.TrimSpace(env("CHRONICLER_DEMO_API_KEY"))
		if demoAPIKey == "" {
			demoAPIKey = strings.TrimSpace(env("OPENROUTER_API_KEY"))
		}
		if demoAPIKey == "" && !cfg.Demo.AllowEmptyKey {
			return nil, errors.New("demo mode requires CHRONICLER_DEMO_API_KEY (or OPENROUTER_API_KEY)")
		}
		shipped.DefaultSettings = demoPolicy.SeedSettings(shipped.DefaultSettings)
	}
	scripted := mock.New()
	if cfg.MockScript != "" && !demoPolicy.Enabled {
		if scripted, err = mock.FromFile(cfg.MockScript); err != nil {
			return nil, err
		}
	}
	if cfg.StorageMode == StorageBrowser {
		return buildBrowser(cfg, shipped, scripted, log, env, slr, demoPolicy, demoAPIKey)
	}
	return buildSQLite(ctx, cfg, shipped, scripted, log, env, slr)
}

func loadSealer(cfg Config, env calls.Env) (*sealer.Sealer, error) {
	if raw := env("CHRONICLER_ENCRYPTION_KEY"); raw != "" {
		return sealer.ParseKeys(raw, "CHRONICLER_ENCRYPTION_KEY")
	}
	if cfg.EncryptionKeyFile != "" {
		return sealer.LoadFile(cfg.EncryptionKeyFile)
	}
	return nil, nil
}

func buildSQLite(ctx context.Context, cfg Config, shipped ports.Shipped, scripted *mock.Model, log *slog.Logger, env calls.Env, slr *sealer.Sealer) (*App, error) {
	ledger := revision.New(nil)
	var sqliteOpts []sqlite.Option
	if slr != nil {
		sqliteOpts = append(sqliteOpts, sqlite.WithSealer(slr))
	}
	store, err := sqlite.OpenSQLite(ctx, cfg.DBPath, ports.Options{
		Shipped:       shipped,
		OnCommit:      ledger.BumpData,
		OnStoryCommit: ledger.BumpStory,
		Clock:         systemClock{}.Now,
		Log:           log,
	}, sqliteOpts...)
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
		Models:           modelFor(llm.New(nil), scripted, false),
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

func buildBrowser(cfg Config, shipped ports.Shipped, scripted *mock.Model, log *slog.Logger, env calls.Env, slr *sealer.Sealer, demoPolicy settings.DemoPolicy, demoAPIKey string) (*App, error) {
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
	if demoPolicy.Enabled {
		checker = nil
	} else if checker == nil {
		checker = unavailableTextChecker{}
	}
	var llmClient *llm.Client
	if demoPolicy.Enabled {
		llmClient = llm.NewWithOptions(
			cfg.Demo.HTTPClient,
			llm.WithBlockRedirects(),
			llm.WithDemoPolicy(demoPolicy),
			llm.WithLockedBaseURLOverride(cfg.Demo.BaseURLOverride),
		)
	} else {
		llmClient = llm.New(nil)
	}
	models := modelFor(llmClient, scripted, demoPolicy.Enabled)
	visitorEnv := env
	if demoPolicy.Enabled {
		visitorEnv = func(string) string { return "" }
	}
	maxBytes := cfg.VisitorMaxBytes
	if maxBytes <= 0 {
		maxBytes = DefaultVisitorMaxBytes
	}
	forceStopPrompts := false
	wireVisitor := func(store *memstore.Store, ledger *revision.Ledger, baseGen uint64, restored bool) (*wiring.App, *visitorSaveSession, visitors.Session, error) {
		wired, err := wiring.Wire(store, wiring.Deps{
			Ledger:             ledger,
			Clock:              systemClock{},
			Models:             models,
			Env:                visitorEnv,
			Log:                log,
			Observer:           cfg.Observer,
			GameLifeObserver:   cfg.GameLifeObserver,
			TextChecker:        checker,
			Assets:             assets.Files,
			DataDirs:           cfg.DataDirs,
			StorePrompts:       &forceStopPrompts,
			BrowserStorageMode: true,
			Demo:               demoPolicy,
			DemoAPIKey:         demoAPIKey,
			Renderer:           renderer,
		})
		if err != nil {
			return nil, nil, visitors.Session{}, err
		}
		saveSess := &visitorSaveSession{
			store:    store,
			ledger:   ledger,
			baseGen:  baseGen,
			restored: restored,
			sealer:   slr,
		}
		return wired, saveSess, visitors.Session{
			Handler: wired.Handler,
			Save:    saveSess,
			Close: func() error {
				wired.Engine.Close()
				return store.Close()
			},
		}, nil
	}

	mgr, err := visitors.New(visitors.Config{
		MaxVisitors: cfg.VisitorMaxVisitors,
		IdleTTL:     cfg.VisitorIdleTTL,
		Clock:       cfg.VisitorClock,
		Log:         log,
		Factory: func(ctx context.Context) (visitors.Session, error) {
			ledger := revision.New(nil)
			store, err := memstore.OpenSnapshotStore(memstore.Config{
				Options: ports.Options{
					OnCommit:      ledger.BumpData,
					OnStoryCommit: ledger.BumpStory,
					Clock:         systemClock{}.Now,
					Log:           log,
				},
				Shipped:                 sharedShipped,
				MaxBytes:                maxBytes,
				ForceStopStoringPrompts: true,
			})
			if err != nil {
				return visitors.Session{}, err
			}
			wired, saveSess, sess, err := wireVisitor(store, ledger, 0, false)
			if err != nil {
				_ = store.Close()
				return visitors.Session{}, err
			}
			if _, err := wired.Games.Boot(ctx, ident.WorldKey(cfg.World), ident.PersonaKey(cfg.Persona)); err != nil {
				_ = sess.Close()
				return visitors.Session{}, fmt.Errorf("boot the Game: %w", err)
			}
			saveSess.setBootVersion(store.DataVersion())
			return sess, nil
		},
	})
	if err != nil {
		return nil, err
	}

	browserStorageHandler, err := browserstorage.New(browserstorage.Deps{
		SchemaVersion: datafiles.BrowserStorageSchemaVersion,
		Visitors:      mgr,
		MaxBytes:      maxBytes,
		Log:           log,
		Restore: func(_ context.Context, generation uint64, req browserstorage.RestoreRequest) (visitors.Session, error) {
			snap, err := decodeBrowserStorageSnapshot(req.State, req.Games, req.Images, len(shipped.DefaultSettings.Connections) > 0, slr)
			if err != nil {
				return visitors.Session{}, err
			}
			if demoPolicy.Enabled {
				normalized, err := demoPolicy.NormalizeRestoredSettings(snap.Settings)
				if err != nil {
					return visitors.Session{}, err
				}
				snap.Settings = normalized
			}
			ledger := revision.New(nil)
			store, err := memstore.OpenFromSnapshot(memstore.Config{
				Options: ports.Options{
					OnCommit:      ledger.BumpData,
					OnStoryCommit: ledger.BumpStory,
					Clock:         systemClock{}.Now,
					Log:           log,
				},
				Shipped:                 sharedShipped,
				MaxBytes:                maxBytes,
				ForceStopStoringPrompts: true,
			}, snap)
			if err != nil {
				if errors.Is(err, ports.ErrUnknownImage) || errors.Is(err, ports.ErrPersonaMismatch) {
					return visitors.Session{}, fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
				}
				return visitors.Session{}, err
			}
			_, saveSess, sess, err := wireVisitor(store, ledger, generation, true)
			if err != nil {
				_ = store.Close()
				return visitors.Session{}, err
			}
			saveSess.setBootVersion(store.DataVersion())
			return sess, nil
		},
	})
	if err != nil {
		_ = mgr.Close()
		return nil, err
	}

	handler := server.NewStaticMiddleware(server.StaticDeps{
		Renderer:           renderer,
		Assets:             assets.Files,
		DataDirs:           cfg.DataDirs,
		ResolveStaticImage: datafiles.ResolveStaticImage,
		BrowserStorage:     browserStorageHandler,
		DemoMode:           demoPolicy.Enabled,
		Log:                log,
	}, mgr)
	app := &App{
		Handler:                 handler,
		visitors:                mgr,
		defaultTextCheckEnabled: !demoPolicy.Enabled && shipped.DefaultSettings.TextCheck.Mode.Enabled(),
	}
	if cfg.MockScript != "" && !demoPolicy.Enabled {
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

func Run(ctx context.Context, cfg Config, log *slog.Logger) error {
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
