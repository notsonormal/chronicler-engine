// Package wiring builds the engine object graph over any ports.Store. It imports no SQLite,
// so production bootstrap and in-memory test rigs share one wiring path.
package wiring

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/auth"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/presets"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	appsettings "github.com/notsonormal/chronicler-engine/internal/application/settings"
	apptextcheck "github.com/notsonormal/chronicler-engine/internal/application/textcheck"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
)

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }

type Deps struct {
	// Reused when non-nil; nil allocates a fresh ledger.
	Ledger *revision.Ledger
	// Supplies UTC timestamps; nil uses the wall clock.
	Clock ports.Clock
	// Required.
	Models calls.Models
	// Nil returns empty strings.
	Env calls.Env
	// Nil discards.
	Log *slog.Logger
	// Nil uses observe.Nop.
	Observer observe.Observer
	// Nil emits nothing.
	GameLifeObserver observe.Observer
	// Passed to jobspec.Deps.HoldRun: tests hold an Autoplay run before its next Job with it.
	HoldRun func(jobspec.GameID) func(context.Context)
	// StoryMemory overrides jobsteps.Steps.StoryMemory when non-nil.
	StoryMemory jobspec.StoryMemory
	// Wraps jobsteps.Steps.Model when non-nil, for scripted test rigs.
	WrapJobModel func(jobspec.Model) jobspec.Model
	// TextChecker enables POST /action/check when non-nil.
	TextChecker ports.TextChecker
	// Static files, with index.html at its root.
	Assets fs.FS
	// DataDirs holds ordered data folders whose images/ directories are served at /data/images/.
	DataDirs []string
	// StorePrompts controls whether prompt and reply bodies may be stored. Nil defaults to true.
	StorePrompts *bool
	// Optional shared Renderer; nil creates one from the cached template set.
	Renderer *render.Renderer
	// Optional shared Auth guard; nil creates one from Env("CHRONICLER_PASSWORD").
	Auth *auth.Guard
	// SkipAuthProtect skips wrapping routes in Auth.Protect when an outer middleware
	// already enforces Auth. Header still reads Auth.Enabled().
	SkipAuthProtect bool
}

type App struct {
	Handler     *server.Server
	Ledger      *revision.Ledger
	Games       *games.Service
	Settings    *appsettings.Service
	ConnTest    *appsettings.TestService
	Presets     *presets.Service
	Worlds      *catalogue.Worlds
	Characters  *catalogue.Characters
	Personas    *catalogue.Personas
	Triggers    *catalogue.Triggers
	Images      *catalogue.Images
	ActionCheck *apptextcheck.Service
	Engine      *jobs.Engine
	Reader      *views.Reader
	Renderer    *render.Renderer
}

// Callers own store.Close and Engine.Close.
func Wire(store ports.Store, deps Deps) (*App, error) {
	if store == nil {
		return nil, errors.New("wiring: store must not be nil")
	}
	if deps.Models == nil {
		return nil, errors.New("wiring: models must not be nil")
	}
	ledger := deps.Ledger
	if ledger == nil {
		ledger = revision.New(nil)
	}
	clock := deps.Clock
	if clock == nil {
		clock = systemClock{}
	}
	env := deps.Env
	if env == nil {
		env = func(string) string { return "" }
	}
	log := deps.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	obs := deps.Observer
	if obs == nil {
		obs = observe.Nop{}
	}
	forceStopStoringPrompts := deps.StorePrompts != nil && !*deps.StorePrompts
	steps := jobsteps.New(store, deps.Models, clock, env, log).
		WithForceStopStoringPrompts(forceStopStoringPrompts)
	jobModel := steps.Model()
	if deps.WrapJobModel != nil {
		jobModel = deps.WrapJobModel(jobModel)
	}
	storyMemory := deps.StoryMemory
	if storyMemory == nil {
		storyMemory = steps.StoryMemory()
	}
	engine := jobs.New(jobspec.Deps{
		Store:       steps.Store(),
		Model:       jobModel,
		Clock:       clock,
		StoryMemory: storyMemory,
		Ledger:      ledger,
		Observer:    obs,
		Log:         log,
		HoldRun:     deps.HoldRun,
	})
	gameService := games.New(store, clock, engine, log).WithGameFiles(
		datafiles.GameFileCodec{},
		datafiles.NewStaticImageReader(deps.DataDirs),
	)
	if deps.GameLifeObserver != nil {
		engine.SetGameLifeObserver(deps.GameLifeObserver)
	}
	settingsService := appsettings.New(store, env).
		WithForceStopStoringPrompts(forceStopStoringPrompts)
	connTestService := appsettings.NewTestService(settingsService, deps.Models, env)
	presetService := presets.New(store)
	worldCatalogue := catalogue.NewWorlds(store).WithWorldFiles(
		datafiles.WorldFileCodec{},
		datafiles.NewStaticImageReader(deps.DataDirs),
	)
	characterCatalogue := catalogue.NewCharacters(store)
	personaCatalogue := catalogue.NewPersonas(store)
	triggerCatalogue := catalogue.NewTriggers(store)
	imageCatalogue := catalogue.NewImages(store)
	actionCheckService := apptextcheck.New(store, deps.TextChecker, log)
	reader := views.NewReader(store, engine).
		WithEnv(env).
		WithForceStopStoringPrompts(forceStopStoringPrompts)
	renderer := deps.Renderer
	if renderer == nil {
		var err error
		renderer, err = render.New()
		if err != nil {
			engine.Close()
			return nil, err
		}
	}
	guard := deps.Auth
	if guard == nil {
		guard = auth.New(auth.Config{
			Password: env("CHRONICLER_PASSWORD"),
			Clock:    clock.Now,
		})
	}
	handler := server.New(server.Deps{
		Ledger:             ledger,
		Games:              gameService,
		Settings:           settingsService,
		ConnTest:           connTestService,
		Presets:            presetService,
		Worlds:             worldCatalogue,
		Characters:         characterCatalogue,
		Personas:           personaCatalogue,
		Triggers:           triggerCatalogue,
		Images:             imageCatalogue,
		ActionCheck:        actionCheckService,
		Engine:             engine,
		Reader:             reader,
		Renderer:           renderer,
		Assets:             deps.Assets,
		DataDirs:           deps.DataDirs,
		ResolveStaticImage: datafiles.ResolveStaticImage,
		Log:                log,
		Auth:               guard,
		SkipAuthProtect:    deps.SkipAuthProtect,
	})
	return &App{
		Handler:     handler,
		Ledger:      ledger,
		Games:       gameService,
		Settings:    settingsService,
		ConnTest:    connTestService,
		Presets:     presetService,
		Worlds:      worldCatalogue,
		Characters:  characterCatalogue,
		Personas:    personaCatalogue,
		Triggers:    triggerCatalogue,
		Images:      imageCatalogue,
		ActionCheck: actionCheckService,
		Engine:      engine,
		Reader:      reader,
		Renderer:    renderer,
	}, nil
}
