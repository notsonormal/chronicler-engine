package views

import (
	"context"
	"errors"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type GameRow struct {
	ID           ident.GameID
	DisplayName  string
	WorldName    string
	PersonaName  string
	SettingsHeld bool
	RunHeld      bool
}

type GamesPager struct {
	Page         int
	PageCount    int
	Show         bool
	HasPrevious  bool
	HasNext      bool
	PreviousPage int
	NextPage     int
}

type GamesPanel struct {
	ActiveGame  *GameRow
	MissingGame bool
	SavedGames  []GameRow
	Pager       GamesPager
	HasWorlds   bool
}

type GameSettingsForm struct {
	GameID               ident.GameID
	DisplayName          string
	WorldName            string
	PersonaName          string
	SettingsHeld         bool
	Mode                 []ChoiceOption
	ModeDescription      string
	Perspectives, Tenses []ChoiceOption
	OptionsAlwaysOn      bool
	Nudges, Events       []ChoiceOption
	AllowRoomChange      bool
	AuthorsNote          string
	System, Quantifier   []PresetOption
	ObjectiveCheck       []PresetOption
	Impersonate, Options []PresetOption
	ModeDefaults         map[string]ModeDefaults
}

func (r *Reader) GamesPanel(ctx context.Context, active *ident.GameID, requestedPage int, missing bool) (GamesPanel, error) {
	worlds, err := r.store.Worlds(ctx)
	if err != nil {
		return GamesPanel{}, err
	}
	worldNames := make(map[ident.WorldKey]string, len(worlds))
	for _, w := range worlds {
		worldNames[w.Key] = w.Name
	}
	personas, err := r.store.Personas(ctx)
	if err != nil {
		return GamesPanel{}, err
	}
	personaNames := make(map[ident.PersonaKey]string, len(personas))
	for _, p := range personas {
		personaNames[p.Key] = p.Name
	}
	rowOf := func(g story.Game) GameRow {
		wname := worldNames[g.WorldKey]
		if wname == "" {
			wname = string(g.WorldKey)
		}
		pname := personaNames[g.PersonaKey]
		if pname == "" {
			pname = string(g.PersonaKey)
		}
		var settingsHeld, runHeld bool
		if snap, ok := r.snapshotFor(g.ID); ok {
			settingsHeld = snap.Status.SendHeld
			runHeld = snap.Status.State == jobspec.StatusAutoplay
		} else if r.engine != nil {
			st := r.engine.Status(ctx, g.ID)
			settingsHeld = st.SendHeld
			runHeld = st.State == jobspec.StatusAutoplay
		}
		return GameRow{
			ID:           g.ID,
			DisplayName:  g.DisplayName,
			WorldName:    wname,
			PersonaName:  pname,
			SettingsHeld: settingsHeld,
			RunHeld:      runHeld,
		}
	}
	panel := GamesPanel{
		HasWorlds:   len(worlds) > 0,
		MissingGame: active == nil && missing,
	}
	if active != nil {
		g, err := r.store.Game(ctx, *active)
		if err != nil {
			return GamesPanel{}, err
		}
		row := rowOf(g)
		panel.ActiveGame = &row
	}
	page, err := r.store.ListSavedGames(ctx, active, requestedPage, story.SavedGamesPageSize)
	if err != nil {
		return GamesPanel{}, err
	}
	panel.SavedGames = make([]GameRow, len(page.Items))
	for i, g := range page.Items {
		panel.SavedGames[i] = rowOf(g)
	}
	pageCount := page.PageCount()
	panel.Pager = GamesPager{
		Page:         page.Page,
		PageCount:    pageCount,
		Show:         pageCount > 1,
		HasPrevious:  page.HasPrevious(),
		HasNext:      page.HasNext(),
		PreviousPage: page.PreviousPage(),
		NextPage:     page.NextPage(),
	}
	return panel, nil
}

func (r *Reader) GameSettingsForm(ctx context.Context, id ident.GameID) (GameSettingsForm, bool, error) {
	g, err := r.store.Game(ctx, id)
	if errors.Is(err, errtext.ErrNotFound) {
		return GameSettingsForm{}, false, nil
	}
	if err != nil {
		return GameSettingsForm{}, false, err
	}
	worldName := string(g.WorldKey)
	var worldMeta world.WorldMeta
	if w, err := r.store.World(ctx, g.WorldKey); err == nil {
		worldName = w.Name
		worldMeta = w.WorldMeta
	} else if !errors.Is(err, errtext.ErrNotFound) {
		return GameSettingsForm{}, false, err
	}
	personaName := string(g.PersonaKey)
	if p, err := r.store.Persona(ctx, g.PersonaKey); err == nil {
		personaName = p.Name
	} else if !errors.Is(err, errtext.ErrNotFound) {
		return GameSettingsForm{}, false, err
	}
	presets, err := r.store.Presets(ctx)
	if err != nil {
		return GameSettingsForm{}, false, err
	}
	cfg, err := r.store.Settings(ctx)
	if err != nil {
		return GameSettingsForm{}, false, err
	}
	modeDefaults := make(map[string]ModeDefaults, len(story.NarratorModes))
	for _, mode := range story.NarratorModes {
		bundle, _ := cfg.PresetsOf(mode)
		meta := world.WorldMeta{NarratorMode: mode}
		if mode == worldMeta.NarratorMode {
			meta.SystemPreset = worldMeta.SystemPreset
		}
		defaults := valuesOf(story.SettingsOf(world.World{WorldMeta: meta}, bundle))
		modeDefaults[string(mode)] = ModeDefaults{
			Perspective: string(story.DefaultPerspective(mode)), System: defaults.System, Quantifier: defaults.Quantifier,
			ObjectiveCheck: defaults.ObjectiveCheck, Impersonate: defaults.Impersonate, Options: defaults.Options,
		}
	}
	held := false
	if snap, ok := r.snapshotFor(g.ID); ok {
		held = snap.Status.SendHeld
	} else if r.engine != nil {
		held = r.engine.Status(ctx, g.ID).SendHeld
	}
	v := valuesOf(g.Settings)
	mode := world.NarratorMode(v.NarratorMode)
	return GameSettingsForm{
		GameID:          g.ID,
		DisplayName:     g.DisplayName,
		WorldName:       worldName,
		PersonaName:     personaName,
		SettingsHeld:    held,
		Mode:            choices(story.NarratorModes, mode, story.NarratorModeLabel, story.NarratorModeDescription),
		ModeDescription: story.NarratorModeDescription(mode),
		Perspectives:    choices(story.Perspectives, world.Perspective(v.Perspective), story.PerspectiveLabel, nil),
		Tenses:          choices(story.Tenses, world.Tense(v.Tense), story.TenseLabel, nil),
		OptionsAlwaysOn: v.OptionsAlwaysOn,
		Nudges:          choices(story.NudgeModes, g.Settings.Nudges.OrDefault(), story.NudgesModeLabel, nil),
		Events:          choices(story.EventModes, g.Settings.Events.OrDefault(), story.EventsModeLabel, nil),
		AllowRoomChange: g.Settings.AllowRoomChange,
		AuthorsNote:     g.Settings.AuthorsNote,
		System:          presetOptions(presets, preset.System, mode, v.System),
		Quantifier:      presetOptions(presets, preset.Quantifier, mode, v.Quantifier),
		ObjectiveCheck:  presetOptions(presets, preset.ObjectiveCheck, mode, v.ObjectiveCheck),
		Impersonate:     presetOptions(presets, preset.Impersonate, mode, v.Impersonate),
		Options:         presetOptions(presets, preset.Options, mode, v.Options),
		ModeDefaults:    modeDefaults,
	}, true, nil
}
