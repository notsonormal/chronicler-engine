package storyview

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

var errNoConnection = errors.New("a Role names a Connection that the settings do not hold")

func missingSlotConnection(cfg settings.Settings) error {
	if len(cfg.Connections) == 0 {
		return settings.ErrNoConnection
	}
	return errNoConnection
}

type NextNarrator struct {
	GameID           ident.GameID
	GameDisplayName  string
	ConnectionName   string
	Narration        prompt.Narration
	Inspection       prompt.Inspection
	SavedRows        []story.Row
	UsedStandIn      bool
	StandInMessageID ident.MessageID
	Missing          *failure.Failure
}

type Reader struct {
	store ports.Store
}

func New(store ports.Store) *Reader {
	return &Reader{store: store}
}

func failureOfReadError(err error) failure.Failure {
	if errors.Is(err, jobspec.ErrNoRoom) {
		if room, _, ok := strings.Cut(err.Error(), ": "); ok && room != "" {
			return failure.Failure{Line: failure.InvalidRoom.Line(room), Raw: err.Error()}
		}
		return failure.Failure{Line: failure.LineStartStateRoom, Raw: err.Error()}
	}
	var re *jobspec.ReadError
	if errors.As(err, &re) && re.Record != "" {
		return failure.Failure{Line: failure.LineMissingLead + "the " + string(re.Record) + ".", Raw: err.Error()}
	}
	return failure.Failure{Line: failure.LineMissingLead + "the " + string(jobspec.RecordWorld) + ".", Raw: err.Error()}
}

func (r *Reader) NextNarratorPrompt(ctx context.Context, gid ident.GameID, action string) (NextNarrator, error) {
	g, err := r.store.Game(ctx, gid)
	if err != nil {
		return NextNarrator{}, err
	}
	outline, missing := r.loadOutlineOrMissing(ctx, g)
	if missing != nil {
		return *missing, nil
	}

	next, missingFail := r.buildNextNarrator(ctx, g, outline, action)
	if missingFail != nil {
		fallback, insp, rows := r.fallbackNarrationForMissing(ctx, g, outline)
		return NextNarrator{
			GameID:          gid,
			GameDisplayName: g.DisplayName,
			Narration:       fallback,
			Inspection:      insp,
			SavedRows:       rows,
			Missing:         missingFail,
		}, nil
	}
	return next, nil
}

func (r *Reader) loadOutlineOrMissing(ctx context.Context, g story.Game) ([]story.OutlineRow, *NextNarrator) {
	outline, err := r.store.StoryOutline(ctx, g.ID)
	if err != nil {
		fl := failureOfReadError(&jobspec.ReadError{Record: jobspec.RecordStartState, Err: err})
		return nil, &NextNarrator{GameID: g.ID, GameDisplayName: g.DisplayName, Missing: &fl}
	}
	if len(outline) == 0 {
		fl := failureOfReadError(&jobspec.ReadError{Record: jobspec.RecordStartState, Err: errors.New("the Game has no Message")})
		return nil, &NextNarrator{GameID: g.ID, GameDisplayName: g.DisplayName, Missing: &fl}
	}
	return outline, nil
}

func (r *Reader) buildNextNarrator(
	ctx context.Context,
	g story.Game,
	outline []story.OutlineRow,
	action string,
) (NextNarrator, *failure.Failure) {
	failWith := func(err error) (NextNarrator, *failure.Failure) {
		fl := failureOfReadError(err)
		return NextNarrator{}, &fl
	}

	gid := g.ID
	cfg, err := r.store.Settings(ctx)
	if err != nil {
		return failWith(&jobspec.ReadError{Record: jobspec.RecordSettings, Err: err})
	}
	w, err := LoadWorld(ctx, r.store, g.WorldKey)
	if err != nil {
		return failWith(&jobspec.ReadError{Record: jobspec.RecordWorld, Err: err})
	}
	persona, err := r.store.Persona(ctx, g.PersonaKey)
	if err != nil {
		return failWith(&jobspec.ReadError{Record: jobspec.RecordPersona, Err: err})
	}
	snap := SettingsSnapshotOf(g)
	chosen, err := r.store.Preset(ctx, snap.Presets.System)
	if err != nil {
		return failWith(PresetReadError(snap.Presets.System, err))
	}
	conn, ok := cfg.SlotConnection(preset.System)
	if !ok {
		return failWith(&jobspec.ReadError{Record: jobspec.RecordSettings, Err: missingSlotConnection(cfg)})
	}
	last := outline[len(outline)-1]
	room, ok := last.State.Room(w.Map)
	if !ok {
		return failWith(fmt.Errorf("%s: %w", last.State.CurrentRoomID, jobspec.ErrNoRoom))
	}
	mem, cards, players, err := LoadStoryAnnotations(ctx, r.store, gid)
	if err != nil {
		return failWith(&jobspec.ReadError{Record: jobspec.RecordStory, Err: err})
	}

	plan := PlanNextStep(last.Kind)
	var usedStandIn bool
	var standInMsgID ident.MessageID
	loaded := story.CloneSwipeState(last.State).LoadedEntries
	cand := CutCandidate{
		Kind:       preset.System,
		Preset:     chosen,
		Connection: conn,
	}
	switch {
	case action != "":
		cand.Action = action
		loaded.RecordMatchesAt(w.Lorebook, w.Characters, action, last.ID+1)
	case plan.NeedsStandIn:
		cand.UseStandIn = true
		usedStandIn = true
		standInMsgID = last.ID + 1
	}

	planned, err := PlanWindowedCuts(ctx, r.store, CutInput{
		GameID:        gid,
		GameSettings:  snap,
		World:         w,
		Persona:       persona,
		Room:          room,
		State:         last.State,
		Outline:       outline,
		MemoryEntries: mem,
		CardChanges:   cards,
		PlayerChanges: players,
		LoadedEntries: &loaded,
	}, []CutCandidate{cand})
	if err != nil {
		return failWith(err)
	}
	res := planned.Results[0]
	insp := prompt.InspectWithCut(res.Narration, res.Budget, res.Reserved)
	keptSaved := min(insp.KeptFrom, len(planned.Rows))
	firstUncovered := story.FirstUncovered(mem, planned.Rows[:keptSaved])
	if firstUncovered < keptSaved {
		if err := planned.EnsureRowsFrom(ctx, r.store, gid, firstUncovered); err != nil {
			return failWith(err)
		}
	}
	return NextNarrator{
		GameID:           gid,
		GameDisplayName:  g.DisplayName,
		ConnectionName:   conn.Name,
		Narration:        res.Narration,
		Inspection:       insp,
		SavedRows:        planned.Rows,
		UsedStandIn:      usedStandIn,
		StandInMessageID: standInMsgID,
	}, nil
}

func (r *Reader) fallbackNarrationForMissing(
	ctx context.Context,
	g story.Game,
	outline []story.OutlineRow,
) (prompt.Narration, prompt.Inspection, []story.Row) {
	w, err := LoadWorld(ctx, r.store, g.WorldKey)
	if err != nil {
		return prompt.Narration{}, prompt.Inspection{}, nil
	}
	persona, err := r.store.Persona(ctx, g.PersonaKey)
	if err != nil {
		return prompt.Narration{}, prompt.Inspection{}, nil
	}
	cards, err := r.store.CardChanges(ctx, g.ID)
	if err != nil && !errors.Is(err, errtext.ErrNotFound) {
		return prompt.Narration{}, prompt.Inspection{}, nil
	}
	players, err := r.store.PlayerChanges(ctx, g.ID)
	if err != nil && !errors.Is(err, errtext.ErrNotFound) {
		return prompt.Narration{}, prompt.Inspection{}, nil
	}
	snap := SettingsSnapshotOf(g)
	narration := prompt.Narration{
		World:         w,
		Persona:       persona,
		Perspective:   snap.Perspective,
		Tense:         snap.Tense,
		CardChanges:   cards,
		PlayerChanges: players,
	}
	return narration, prompt.InspectCards(narration), RowsFromOutline(outline)
}

func (r *Reader) HistoryStartMessageID(ctx context.Context, gid ident.GameID) (*ident.MessageID, error) {
	g, err := r.store.Game(ctx, gid)
	if errors.Is(err, errtext.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cfg, err := r.store.Settings(ctx)
	if errors.Is(err, errtext.ErrNotFound) || errors.Is(err, ports.ErrMissingSettings) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	conn, ok := cfg.SlotConnection(preset.System)
	if !ok {
		return nil, nil
	}
	chosen, err := r.store.Preset(ctx, g.Settings.Presets.System)
	if errors.Is(err, errtext.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	w, err := LoadWorld(ctx, r.store, g.WorldKey)
	if errors.Is(err, errtext.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	persona, err := r.store.Persona(ctx, g.PersonaKey)
	if errors.Is(err, errtext.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	outline, err := r.store.StoryOutline(ctx, gid)
	if errors.Is(err, errtext.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(outline) == 0 {
		return nil, nil
	}
	last := outline[len(outline)-1]
	room, ok := last.State.Room(w.Map)
	if !ok {
		return nil, nil
	}
	mem, cards, players, err := LoadStoryAnnotations(ctx, r.store, gid)
	if err != nil {
		return nil, err
	}

	plan := PlanNextStep(last.Kind)
	planned, err := PlanWindowedCuts(ctx, r.store, CutInput{
		GameID:        gid,
		GameSettings:  SettingsSnapshotOf(g),
		World:         w,
		Persona:       persona,
		Room:          room,
		State:         last.State,
		Outline:       outline,
		MemoryEntries: mem,
		CardChanges:   cards,
		PlayerChanges: players,
	}, []CutCandidate{{
		Kind:       preset.System,
		Preset:     chosen,
		Connection: conn,
		UseStandIn: plan.NeedsStandIn,
	}})
	if errors.Is(err, errtext.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	keptFrom := planned.Results[0].Reserved.Cut().KeptFrom()
	if keptFrom <= 0 || keptFrom >= len(outline) {
		return nil, nil
	}
	id := outline[keptFrom].ID
	return &id, nil
}
