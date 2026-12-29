// Package wiring builds the shared engine object graph over any ports.Store without importing
// SQLite, so production bootstrap and in-memory test rigs share one wiring path.
package wiring

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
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

// Deps supplies dependencies and optional test or trace hooks for Wire.
type Deps struct {
	// Ledger is reused when non-nil; nil allocates a fresh revision.Ledger.
	Ledger *revision.Ledger
	// Clock supplies UTC timestamps; nil uses the wall clock.
	Clock ports.Clock
	// Models resolves a ports.Model for each Connection. Required.
	Models calls.Models
	// Env reads API keys by variable name; nil returns empty strings.
	Env calls.Env
	// Log receives structured diagnostics; nil discards.
	Log *slog.Logger
	// Observer receives job-engine state steps; nil uses observe.Nop.
	Observer observe.Observer
	// GameLifeObserver receives Model 3 Game-lifecycle steps; nil emits nothing.
	GameLifeObserver observe.Observer
	// HoldRun is jobspec.Deps.HoldRun: tests hold an Autoplay run before its next Job with it.
	HoldRun func(jobspec.GameID) func(context.Context)
	// StoryMemory overrides jobsteps.Steps.StoryMemory when non-nil.
	StoryMemory jobspec.StoryMemory
	// WrapJobModel optionally wraps jobsteps.Steps.Model for scripted test rigs.
	WrapJobModel func(jobspec.Model) jobspec.Model
	// TextChecker enables POST /action/check when non-nil.
	TextChecker ports.TextChecker
	// Assets holds the dashboard static files, with index.html at its root.
	Assets fs.FS
	// DataDirs holds ordered data folders whose images/ directories are served at /data/images/.
	DataDirs []string
	// StorePrompts controls whether prompt and reply bodies may be stored. Nil defaults to true.
	StorePrompts *bool
}

// App holds the wired services, Job engine, revision ledger, and HTTP handler.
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

// Wire constructs the shared engine graph over store. Callers own store.Close and Engine.Close.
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
	gameService := games.New(store, clock, engine, log)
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
	renderer, err := render.New()
	if err != nil {
		engine.Close()
		return nil, err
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
