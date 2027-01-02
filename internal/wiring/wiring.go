// Keep SQLite out of package wiring so production bootstrap and in-memory test rigs share one wiring path.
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
	"github.com/notsonormal/chronicler-engine/internal/application/storyview"
	apptextcheck "github.com/notsonormal/chronicler-engine/internal/application/textcheck"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }

type Deps struct {
	Ledger             *revision.Ledger
	Clock              ports.Clock
	Models             calls.Models
	Env                calls.Env
	Log                *slog.Logger
	Observer           observe.Observer
	GameLifeObserver   observe.Observer
	HoldRun            func(jobspec.GameID) func(context.Context)
	StoryMemory        jobspec.StoryMemory
	WrapJobModel       func(jobspec.Model) jobspec.Model
	TextChecker        ports.TextChecker
	Assets             fs.FS
	DataDirs           []string
	StorePrompts       *bool
	BrowserStorageMode bool
	Demo               settings.DemoPolicy
	DemoAPIKey         string
	Renderer           *render.Renderer
}

type App struct {
	Handler    *server.Server
	Ledger     *revision.Ledger
	Games      *games.Service
	Settings   *appsettings.Service
	Presets    *presets.Service
	Worlds     *catalogue.Worlds
	Characters *catalogue.Characters
	Personas   *catalogue.Personas
	Engine     *jobs.Engine
	StoryView  *storyview.Reader
	Reader     *views.Reader
}

type resolvedPolicy struct {
	policy      settings.RuntimePolicy
	env         calls.Env
	textChecker ports.TextChecker
	demoKey     calls.DemoKey
}

func resolvePolicy(deps Deps, env calls.Env) resolvedPolicy {
	policy := settings.ResolveRuntimePolicy(deps.BrowserStorageMode, deps.StorePrompts, deps.Demo)
	textChecker := deps.TextChecker
	var demoKey calls.DemoKey
	if policy.Demo.Enabled {
		// Visitor Connections in demo mode must never inherit server environment variables.
		env = func(string) string { return "" }
		textChecker = nil
		demoAPIKey := deps.DemoAPIKey
		demoKey = calls.DemoKey{
			Policy: policy.Demo,
			APIKey: func() string { return demoAPIKey },
		}
	}
	return resolvedPolicy{
		policy:      policy,
		env:         env,
		textChecker: textChecker,
		demoKey:     demoKey,
	}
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
	resolved := resolvePolicy(deps, env)
	steps := jobsteps.New(store, deps.Models, clock, resolved.env, log).
		WithForceStopStoringPrompts(resolved.policy.ForceStopStoringPrompts).
		WithDemo(resolved.demoKey)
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
	settingsService := appsettings.New(store, resolved.env).
		WithForceStopStoringPrompts(resolved.policy.ForceStopStoringPrompts).
		WithBrowserStorageMode(resolved.policy.BrowserStorageMode).
		WithDemo(resolved.demoKey)
	connTestService := appsettings.NewTestService(settingsService, deps.Models, resolved.env).
		WithDemo(resolved.demoKey)
	presetService := presets.New(store)
	worldCatalogue := catalogue.NewWorlds(store).WithWorldFiles(
		datafiles.WorldFileCodec{},
		datafiles.NewStaticImageReader(deps.DataDirs),
	)
	characterCatalogue := catalogue.NewCharacters(worldCatalogue)
	personaCatalogue := catalogue.NewPersonas(worldCatalogue)
	triggerCatalogue := catalogue.NewTriggers(worldCatalogue)
	objectiveCatalogue := catalogue.NewObjectives(worldCatalogue)
	imageCatalogue := catalogue.NewImages(store)
	actionCheckService := apptextcheck.New(store, resolved.textChecker, log).
		WithBrowserStorageMode(resolved.policy.BrowserStorageMode)
	storyView := storyview.New(store)
	reader := views.NewReader(store, worldCatalogue, engine, views.ReaderConfig{
		StoryView:  storyView,
		Env:        resolved.env,
		Policy:     resolved.policy,
		DemoAPIKey: resolved.demoKey.APIKey,
	})
	renderer := deps.Renderer
	if renderer == nil {
		var err error
		renderer, err = render.New()
		if err != nil {
			engine.Close()
			return nil, err
		}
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
		Objectives:         objectiveCatalogue,
		Images:             imageCatalogue,
		ActionCheck:        actionCheckService,
		Engine:             engine,
		Reader:             reader,
		Editor:             worldeditor.NewReader(store, worldCatalogue),
		Renderer:           renderer,
		Assets:             deps.Assets,
		DataDirs:           deps.DataDirs,
		ResolveStaticImage: datafiles.ResolveStaticImage,
		Policy:             resolved.policy,
		Log:                log,
	})
	return &App{
		Handler:    handler,
		Ledger:     ledger,
		Games:      gameService,
		Settings:   settingsService,
		Presets:    presetService,
		Worlds:     worldCatalogue,
		Characters: characterCatalogue,
		Personas:   personaCatalogue,
		Engine:     engine,
		StoryView:  storyView,
		Reader:     reader,
	}, nil
}
