package jobsteps

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/presets"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type stashedReading struct {
	result      rules.QuantifierResult
	world       world.World
	persona     world.Persona
	perspective world.Perspective
	tense       world.Tense
	nudges      story.NudgesMode
	events      story.EventsMode
}

func resolveCutFloor(c jobspec.CutFloor, current ident.MessageID) ident.MessageID {
	switch {
	case c.NoCut:
		return 0
	case c.Message != 0:
		return c.Message
	case c.UseCurrent:
		return current
	default:
		return current
	}
}

type Steps struct {
	store                   ports.Store
	models                  calls.Models
	clock                   ports.Clock
	env                     calls.Env
	demo                    calls.DemoKey
	log                     *slog.Logger
	forceStopStoringPrompts bool
}

func New(store ports.Store, models calls.Models, clock ports.Clock, env calls.Env, log *slog.Logger) *Steps {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Steps{store: store, models: models, clock: clock, env: env, log: log}
}

func (b *Steps) WithForceStopStoringPrompts(forced bool) *Steps {
	b.forceStopStoringPrompts = forced
	return b
}

func (b *Steps) WithDemo(demo calls.DemoKey) *Steps {
	b.demo = demo
	return b
}

func (b *Steps) Store() jobspec.Store { return &storeAdapter{b: b} }

func (b *Steps) Model() jobspec.Model { return &modelAdapter{b: b} }

func activeSwipeState(m story.Message) (story.SwipeState, bool) {
	if m.ActiveSwipeIndex < 0 || m.ActiveSwipeIndex >= len(m.Swipes) {
		return story.SwipeState{}, false
	}
	return m.Swipes[m.ActiveSwipeIndex].State, true
}

func eventTriggerOf(m story.Message) ident.TriggerKey {
	if m.Kind != story.MessageEventNarration || m.ActiveSwipeIndex < 0 || m.ActiveSwipeIndex >= len(m.Swipes) {
		return ""
	}
	if record := m.Swipes[m.ActiveSwipeIndex].EventRecord; record != nil {
		return record.TriggerKey
	}
	return ""
}

type storeAdapter struct{ b *Steps }

func failureLineOf(f *failure.Failure) *jobspec.FailureLine {
	if f == nil {
		return nil
	}
	return &jobspec.FailureLine{Failure: *f}
}

func domainFailureOf(f *jobspec.FailureLine) *failure.Failure {
	if f == nil {
		return nil
	}
	cp := f.Failure
	return &cp
}

func callKindOf(r jobspec.Role) story.CallKind {
	switch r {
	case jobspec.RoleQuantifier:
		return story.CallQuantifier
	case jobspec.RoleObjectiveCheck:
		return story.CallObjectiveCheck
	case jobspec.RoleOptions:
		return story.CallOptions
	case jobspec.RoleTrigger:
		return story.CallEvent
	case jobspec.RoleStoryMemory:
		return story.CallStoryMemory
	case jobspec.RoleNarrator:
		return story.CallNarration
	default:
		return story.CallNarration
	}
}

func (s *storeAdapter) Game(ctx context.Context, id jobspec.GameID) (jobspec.Game, error) {
	g, err := s.b.store.Game(ctx, id)
	if err != nil {
		return jobspec.Game{}, &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
	}
	return jobspec.Game{ID: id, Failure: failureLineOf(g.Failure)}, nil
}

func settingsSnapshotOf(g story.Game) jobspec.Settings {
	return jobspec.Settings{
		Name:                  g.DisplayName,
		OptionsAfterNarration: g.Settings.OptionsAlwaysOn,
		Perspective:           string(g.Settings.Perspective),
		Tense:                 string(g.Settings.Tense),
		Nudges:                g.Settings.Nudges.OrDefault(),
		Events:                g.Settings.Events.OrDefault(),
		AuthorsNote:           g.Settings.AuthorsNote,
		Presets:               g.Settings.Presets,
	}
}

func (s *storeAdapter) Settings(ctx context.Context, id jobspec.GameID) (jobspec.Settings, error) {
	g, err := s.b.store.Game(ctx, id)
	if err != nil {
		return jobspec.Settings{}, &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
	}
	return settingsSnapshotOf(g), nil
}

func (s *storeAdapter) Story(ctx context.Context, id jobspec.GameID) (jobspec.Story, error) {
	gid := id
	g, err := s.b.store.Game(ctx, gid)
	if err != nil {
		return nil, &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
	}
	if _, err := loadPersona(ctx, s.b.store, g.PersonaKey); err != nil {
		return nil, &jobspec.ReadError{Record: jobspec.RecordPersona, Err: err}
	}
	msgs, err := s.b.store.Story(ctx, gid)
	if err != nil {
		return nil, &jobspec.ReadError{Record: jobspec.RecordStartState, Err: err}
	}
	chats, err := s.b.store.RewriteChats(ctx, gid)
	if err != nil {
		return nil, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	return convertStory(msgs, chats), nil
}

func convertStory(msgs []story.Message, chats map[ident.MessageID]story.RewriteChat) jobspec.Story {
	out := make(jobspec.Story, len(msgs))
	for i, m := range msgs {
		var hasEvent bool
		if m.ActiveSwipeIndex >= 0 && m.ActiveSwipeIndex < len(m.Swipes) {
			hasEvent = m.Swipes[m.ActiveSwipeIndex].State.EventRecord != nil
		}
		var jchat []jobspec.RewriteRequest
		if rc, ok := chats[m.ID]; ok {
			jchat = make([]jobspec.RewriteRequest, len(rc.Requests))
			for ri, rq := range rc.Requests {
				drafts := make([]jobspec.Draft, len(rq.Drafts))
				for di, d := range rq.Drafts {
					drafts[di] = jobspec.Draft{ID: d.ID, Text: d.Text, Used: d.Used}
				}
				jchat[ri] = jobspec.RewriteRequest{ID: rq.ID, Text: rq.Text, Drafts: drafts}
			}
		}
		out[i] = jobspec.Message{
			ID: m.ID, Kind: m.Kind,
			Swipes: len(m.Swipes), Active: m.ActiveSwipeIndex + 1,
			HasEvent: hasEvent, Chat: jchat,
		}
	}
	return out
}

func (s *storeAdapter) StoryHasText(ctx context.Context, id jobspec.GameID) (bool, error) {
	msgs, err := s.b.store.Story(ctx, id)
	if err != nil {
		return false, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	for _, m := range msgs {
		if m.ActiveSwipeIndex >= 0 && m.ActiveSwipeIndex < len(m.Swipes) && strings.TrimSpace(m.Swipes[m.ActiveSwipeIndex].Text) != "" {
			return true, nil
		}
	}
	return false, nil
}

func (s *storeAdapter) Dock(ctx context.Context, id jobspec.GameID) (jobspec.Dock, error) {
	d, err := s.b.store.Dock(ctx, id)
	if err != nil {
		return jobspec.Dock{}, &jobspec.ReadError{Record: jobspec.RecordDock, Err: err}
	}
	return d, nil
}

func presetReadError(id ident.PresetID, err error) error {
	return &jobspec.ReadError{
		Record: failure.Record("preset " + string(id)),
		Err:    fmt.Errorf("the preset %s is not in the library: %w", id, err),
	}
}

func (s *storeAdapter) Read(ctx context.Context, id jobspec.GameID, record jobspec.Record) error {
	gid := id
	switch record {
	case jobspec.RecordGame, jobspec.RecordSavedState:
		if _, err := s.b.store.Game(ctx, gid); err != nil {
			return &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
		}
		return nil
	case jobspec.RecordStory:
		if _, err := s.b.store.Story(ctx, gid); err != nil {
			return &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
		}
		return nil
	case jobspec.RecordDock:
		if _, err := s.b.store.Dock(ctx, gid); err != nil {
			return &jobspec.ReadError{Record: jobspec.RecordDock, Err: err}
		}
		return nil
	case jobspec.RecordSettings:
		if _, err := s.b.store.Settings(ctx); err != nil {
			return &jobspec.ReadError{Record: jobspec.RecordSettings, Err: err}
		}
		return nil
	case jobspec.RecordPersona:
		g, err := s.b.store.Game(ctx, gid)
		if err != nil {
			return &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
		}
		if _, err := loadPersona(ctx, s.b.store, g.PersonaKey); err != nil {
			return &jobspec.ReadError{Record: jobspec.RecordPersona, Err: err}
		}
		return nil
	case jobspec.RecordPreset:
		g, err := s.b.store.Game(ctx, gid)
		if err != nil {
			return &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
		}
		if _, err := s.b.store.Preset(ctx, g.Settings.Presets.System); err != nil {
			return presetReadError(g.Settings.Presets.System, err)
		}
		return nil
	case jobspec.RecordWorld, failure.RecordCharacter:
		return s.readWorldCheck(ctx, gid)
	case jobspec.RecordStartState:
		return s.readStartStateCheck(ctx, gid)
	default:
		return nil
	}
}

func (s *storeAdapter) readWorldCheck(ctx context.Context, gid ident.GameID) error {
	g, err := s.b.store.Game(ctx, gid)
	if err != nil {
		return &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
	}
	cfg, err := s.b.store.Settings(ctx)
	if err != nil {
		return &jobspec.ReadError{Record: jobspec.RecordSettings, Err: err}
	}
	w, err := loadWorld(ctx, s.b.store, g.WorldKey)
	if err != nil {
		return &jobspec.ReadError{Record: jobspec.RecordWorld, Err: err}
	}
	if _, err := loadPersona(ctx, s.b.store, g.PersonaKey); err != nil {
		return &jobspec.ReadError{Record: jobspec.RecordPersona, Err: err}
	}
	msgs, err := s.b.store.Story(ctx, gid)
	if err != nil {
		return &jobspec.ReadError{Record: jobspec.RecordStartState, Err: err}
	}
	if len(msgs) == 0 {
		return &jobspec.ReadError{Record: jobspec.RecordStartState, Err: errors.New("the Game has no Message")}
	}
	state, ok := activeSwipeState(msgs[len(msgs)-1])
	if !ok {
		return &jobspec.ReadError{Record: jobspec.RecordStartState, Err: errors.New("active swipe index out of range")}
	}
	if _, ok := state.Room(w.Map); !ok {
		return fmt.Errorf("%s: %w", state.CurrentRoomID, jobspec.ErrNoRoom)
	}
	if _, err := s.b.store.Preset(ctx, g.Settings.Presets.System); err != nil {
		return presetReadError(g.Settings.Presets.System, err)
	}
	if _, ok := cfg.Connection(cfg.Slots.Narration); !ok {
		return &jobspec.ReadError{Record: jobspec.RecordSettings, Err: errNoConnection}
	}
	if _, ok := cfg.Connection(cfg.Slots.Quantifier); !ok {
		return &jobspec.ReadError{Record: jobspec.RecordSettings, Err: errNoConnection}
	}
	return nil
}

func (s *storeAdapter) readStartStateCheck(ctx context.Context, gid ident.GameID) error {
	return s.CheckActiveRoom(ctx, gid, nil)
}

func (s *storeAdapter) CheckActiveRoom(ctx context.Context, id jobspec.GameID, worldSnap any) error {
	w, ok := worldSnap.(world.World)
	if !ok {
		g, err := s.b.store.Game(ctx, id)
		if err != nil {
			return &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
		}
		if w, err = loadWorld(ctx, s.b.store, g.WorldKey); err != nil {
			return &jobspec.ReadError{Record: jobspec.RecordWorld, Err: err}
		}
	}
	msgs, err := s.b.store.Story(ctx, id)
	if err != nil {
		return &jobspec.ReadError{Record: jobspec.RecordStartState, Err: err}
	}
	if len(msgs) == 0 {
		return &jobspec.ReadError{Record: jobspec.RecordStartState, Err: errors.New("the Game has no Message")}
	}
	state, ok := activeSwipeState(msgs[len(msgs)-1])
	if !ok {
		return &jobspec.ReadError{Record: jobspec.RecordStartState, Err: errors.New("active swipe index out of range")}
	}
	if _, ok := state.Room(w.Map); !ok {
		return fmt.Errorf("%s: %w", state.CurrentRoomID, jobspec.ErrNoRoom)
	}
	return nil
}

func (s *storeAdapter) CheckStartState(ctx context.Context, id jobspec.GameID, validateRoom bool) (any, error) {
	gid := id
	g, err := s.b.store.Game(ctx, gid)
	if err != nil {
		return nil, &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
	}
	w, err := loadWorld(ctx, s.b.store, g.WorldKey)
	if err != nil {
		return nil, &jobspec.ReadError{Record: jobspec.RecordWorld, Err: err}
	}
	if !validateRoom {
		return w, nil
	}
	msgs, err := s.b.store.Story(ctx, gid)
	if err != nil {
		return nil, &jobspec.ReadError{Record: jobspec.RecordStartState, Err: err}
	}
	if len(msgs) == 0 {
		return nil, &jobspec.ReadError{Record: jobspec.RecordStartState, Err: errors.New("the Game has no Message")}
	}
	start, ok := story.StartStateOf(msgs)
	if !ok {
		return nil, &jobspec.ReadError{Record: jobspec.RecordStartState, Err: errors.New("the Game has no valid start state")}
	}
	if _, ok := start.Room(w.Map); !ok {
		return nil, fmt.Errorf("%s: %w", start.CurrentRoomID, jobspec.ErrNoRoom)
	}
	return w, nil
}

func (s *storeAdapter) Update(ctx context.Context, id jobspec.GameID, fn func(jobspec.Tx) error) error {
	var tx *txAdapter
	err := s.b.store.Update(ctx, id, func(gtx ports.GameTx) error {
		tx = &txAdapter{b: s.b, gid: id, gtx: gtx}
		return fn(tx)
	})
	if err == nil {
		for _, report := range tx.afterCommit {
			report()
		}
	}
	return err
}

const callRecordsKept = 1_000

func (s *storeAdapter) SetRoom(ctx context.Context, id jobspec.GameID, choice rules.RoomChoice) error {
	msgs, err := s.b.store.Story(ctx, id)
	if err != nil {
		return err
	}
	if len(msgs) == 0 {
		return errors.New("the Game has no Message")
	}
	last := msgs[len(msgs)-1]
	state, ok := activeSwipeState(last)
	if !ok {
		return errors.New("active swipe index out of range")
	}
	g, err := s.b.store.Game(ctx, id)
	if err != nil {
		return err
	}
	w, err := s.b.store.World(ctx, g.WorldKey)
	if err != nil {
		return err
	}
	next, err := rules.ApplyRoomChoice(state, w.Map, choice)
	if err != nil {
		return &jobspec.InvalidError{Why: err.Error() + "."}
	}
	return s.b.store.Update(ctx, id, func(tx ports.GameTx) error { return tx.SaveSwipeState(last.ID, next) })
}

func (s *storeAdapter) SaveSettings(ctx context.Context, id jobspec.GameID, displayName string, chosen story.GameSettings) error {
	var err error
	if chosen, err = chosen.NormalizeAndCheck(); err != nil {
		return &jobspec.InvalidError{Why: err.Error()}
	}
	g, err := s.b.store.Game(ctx, id)
	if errors.Is(err, errtext.ErrNotFound) {
		return &jobspec.InvalidError{Why: "Game not found"}
	}
	if err != nil {
		return err
	}
	if chosen.Presets.ObjectiveCheck == "" {
		chosen.Presets.ObjectiveCheck = g.Settings.Presets.ObjectiveCheck
	}
	unusable, err := presets.Unusable(ctx, s.b.store, g.Settings, chosen)
	if err != nil {
		return err
	}
	if unusable != "" {
		return &jobspec.InvalidError{Why: unusable}
	}
	err = s.b.store.Update(ctx, id, func(tx ports.GameTx) error { return tx.UpdateGameSettings(displayName, chosen) })
	// The Game or a preset can change between the check and the write.
	if errors.Is(err, errtext.ErrNotFound) || errors.Is(err, errtext.ErrPresetModeNotAllowed) {
		return &jobspec.InvalidError{Why: err.Error()}
	}
	return err
}

func triggerByKey(triggers []world.Trigger, key ident.TriggerKey) (world.Trigger, bool) {
	for _, tr := range triggers {
		if tr.Key == key {
			return tr, true
		}
	}
	return world.Trigger{}, false
}

func (s *storeAdapter) ReadyEvent(ctx context.Context, id jobspec.GameID, message jobspec.MessageID, trigger ident.TriggerKey) (*jobspec.Fired, error) {
	g, err := s.b.store.Game(ctx, id)
	if err != nil {
		return nil, &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
	}
	w, err := loadWorld(ctx, s.b.store, g.WorldKey)
	if err != nil {
		return nil, &jobspec.ReadError{Record: jobspec.RecordWorld, Err: err}
	}
	persona, err := loadPersona(ctx, s.b.store, g.PersonaKey)
	if err != nil {
		return nil, &jobspec.ReadError{Record: jobspec.RecordPersona, Err: err}
	}
	msgs, err := s.b.store.Story(ctx, id)
	if err != nil {
		return nil, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	if len(msgs) == 0 || msgs[len(msgs)-1].ID != message {
		return nil, &jobspec.InvalidError{Why: "That event is not ready."}
	}
	state, ok := activeSwipeState(msgs[len(msgs)-1])
	if !ok {
		return nil, &jobspec.ReadError{Record: jobspec.RecordStartState, Err: errors.New("active swipe index out of range")}
	}
	for _, tr := range rules.ReadyEvents(state, w, g.Settings) {
		if tr.Key != trigger {
			continue
		}
		cardChanges, err := s.b.store.CardChanges(ctx, id)
		if err != nil {
			return nil, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
		}
		playerChanges, err := s.b.store.PlayerChanges(ctx, id)
		if err != nil {
			return nil, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
		}
		overlaid := overlayCards(w.Characters, persona, cardChanges, playerChanges, nil)
		dir := preset.VarsFor(overlaid.Persona, g.Settings.Perspective, g.Settings.Tense).Render(tr.Narration.Direction)
		return &jobspec.Fired{
			TriggerKey: tr.Key,
			Repeat:     tr.Repeat,
			Name:       tr.Narration.Name,
			Text:       dir,
			Manual:     true,
		}, nil
	}
	return nil, &jobspec.InvalidError{Why: "That event is not ready."}
}

func (s *storeAdapter) SavePlayerChanges(ctx context.Context, id jobspec.GameID, edit jobspec.PlayerCardEdit) (bool, error) {
	return savePlayerChanges(ctx, s.b.store, id, edit)
}

func (s *storeAdapter) ResetPlayerField(ctx context.Context, id jobspec.GameID, reset jobspec.PlayerFieldReset) (bool, error) {
	return resetPlayerField(ctx, s.b.store, id, reset)
}

func (s *storeAdapter) SetCardChangeUndone(ctx context.Context, id jobspec.GameID, undo jobspec.CardChangeUndo) error {
	return setCardChangeUndone(ctx, s.b.store, id, undo)
}

func (s *storeAdapter) RecordCall(ctx context.Context, rec jobspec.CallRecord) (int64, error) {
	if rec.Log.Skip {
		return 0, nil
	}
	var id int64
	if len(rec.Log.Messages) == 0 {
		msg := story.LLMMessage{
			Role: rec.Role, Kind: callKindOf(rec.Role),
			ConnectionName: rec.Connection, Provider: rec.Connection, Model: rec.Model,
			Error: rec.Error, At: rec.At,
		}
		if rec.Game != 0 {
			msg.GameID = &rec.Game
		}
		var err error
		id, err = calls.Record(ctx, s.b.store, msg, rec.Err, s.b.forceStopStoringPrompts)
		if err != nil {
			return 0, err
		}
	} else {
		for _, msg := range rec.Log.Messages {
			var err error
			if rec.Log.Prepared {
				id, err = s.b.store.RecordCall(ctx, msg)
			} else {
				id, err = calls.Record(ctx, s.b.store, msg, rec.Err, s.b.forceStopStoringPrompts)
			}
			if err != nil {
				return 0, err
			}
		}
	}
	if _, err := s.b.store.PruneLLMMessages(ctx, callRecordsKept); err != nil {
		s.b.log.Warn("the old LLM messages could not be deleted", "error", err)
	}
	return id, nil
}

func (s *storeAdapter) Exists(ctx context.Context, id jobspec.GameID) (bool, error) {
	return ports.GameExists(ctx, s.b.store, id)
}

func (s *storeAdapter) Initial(ctx context.Context) (jobspec.GameID, bool, error) {
	return ports.InitialGame(ctx, s.b.store)
}

func (s *storeAdapter) SetActive(ctx context.Context, id jobspec.GameID) error {
	if err := s.b.store.SetActiveGame(ctx, id); err != nil {
		if errors.Is(err, errtext.ErrNotFound) {
			return fmt.Errorf("%w: %w", jobspec.ErrNotFound, err)
		}
		return err
	}
	return nil
}

func (s *storeAdapter) Reset(ctx context.Context, id jobspec.GameID) (jobspec.GameID, error) {
	old, err := s.b.store.Game(ctx, id)
	if err != nil {
		if errors.Is(err, errtext.ErrNotFound) {
			return 0, fmt.Errorf("%w: %w", jobspec.ErrNotFound, err)
		}
		return 0, err
	}
	w, err := s.b.store.World(ctx, old.WorldKey)
	if err != nil {
		return 0, err
	}
	names, err := gameNames(ctx, s.b.store)
	if err != nil {
		return 0, err
	}
	newName := story.GenerateName(w.Name, names, s.b.clock.Now())
	nid, err := s.b.store.ResetGame(ctx, id, newName)
	if err != nil {
		if errors.Is(err, errtext.ErrNotFound) {
			return 0, fmt.Errorf("%w: %w", jobspec.ErrNotFound, err)
		}
		return 0, err
	}
	return nid, nil
}

func (s *storeAdapter) Delete(ctx context.Context, id jobspec.GameID) error {
	if _, err := s.b.store.Game(ctx, id); errors.Is(err, errtext.ErrNotFound) {
		return jobspec.ErrNotFound
	} else if err != nil {
		return err
	}
	return s.b.store.DeleteGame(ctx, id)
}

func gameNames(ctx context.Context, st ports.Store) ([]string, error) {
	ids, err := st.ListAllGameIDs(ctx)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		g, err := st.Game(ctx, id)
		if err != nil {
			return nil, err
		}
		names = append(names, g.Name)
	}
	return names, nil
}

type txAdapter struct {
	b           *Steps
	gid         ident.GameID
	gtx         ports.GameTx
	afterCommit []func()
}

func (t *txAdapter) Game(context.Context, jobspec.GameID) (jobspec.Game, error) {
	g, err := t.gtx.Game()
	if err != nil {
		return jobspec.Game{}, &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
	}
	return jobspec.Game{ID: t.gid, Failure: failureLineOf(g.Failure)}, nil
}

func (t *txAdapter) Settings(context.Context, jobspec.GameID) (jobspec.Settings, error) {
	g, err := t.gtx.Game()
	if err != nil {
		return jobspec.Settings{}, &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
	}
	return settingsSnapshotOf(g), nil
}

func (t *txAdapter) Story(context.Context, jobspec.GameID) (jobspec.Story, error) {
	msgs, err := t.gtx.Story()
	if err != nil {
		return nil, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	chats, err := t.gtx.RewriteChats()
	if err != nil {
		return nil, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	return convertStory(msgs, chats), nil
}

func (t *txAdapter) Dock(context.Context, jobspec.GameID) (jobspec.Dock, error) {
	d, err := t.gtx.Dock()
	if err != nil {
		return jobspec.Dock{}, &jobspec.ReadError{Record: jobspec.RecordDock, Err: err}
	}
	return d, nil
}

func (t *txAdapter) Read(_ context.Context, _ jobspec.GameID, _ jobspec.Record) error { return nil }

func (t *txAdapter) SetFailure(_ context.Context, _ jobspec.GameID, line *jobspec.FailureLine) error {
	return t.gtx.SetFailure(domainFailureOf(line))
}

func (t *txAdapter) lastState() (story.SwipeState, error) {
	msgs, err := t.gtx.Story()
	if err != nil {
		return story.SwipeState{}, err
	}
	if len(msgs) == 0 {
		return story.SwipeState{}, errors.New("the Game has no Message")
	}
	state, ok := activeSwipeState(msgs[len(msgs)-1])
	if !ok {
		return story.SwipeState{}, errors.New("active swipe index out of range")
	}
	return state, nil
}

func (t *txAdapter) SaveText(_ context.Context, _ jobspec.GameID, meta jobspec.WriteMeta, staged []jobspec.MemoryChunk, worldSnap any, entries ...jobspec.StoryEntry) ([]jobspec.MessageID, error) {
	stagedEntries, stagedChanges, stagedCuts := flattenStagedMemory(staged)
	priorMsgs, err := t.gtx.Story()
	if err != nil {
		return nil, err
	}
	if len(priorMsgs) == 0 {
		return nil, errors.New("the Game has no Message")
	}
	prevMsg := priorMsgs[len(priorMsgs)-1]
	state, ok := activeSwipeState(prevMsg)
	if !ok {
		return nil, errors.New("active swipe index out of range")
	}
	now := t.b.clock.Now()
	msgs := make([]story.NewMessage, len(entries))
	for i, e := range entries {
		swState := story.CloneSwipeState(state)
		swState.EventRecord = nil
		swState.PlayerChosenRoom = false
		sw := story.NewSwipe{Text: e.Text, State: swState}
		switch e.Kind {
		case jobspec.KindNarration:
			sw.GuideDirection = meta.Guide
			sw.LLMMessageID = meta.LLMMessageID
		case jobspec.KindImpersonate:
			sw.ImpersonateDirection = meta.Impersonate
			sw.LLMMessageID = meta.LLMMessageID
		case jobspec.KindEvent, story.MessageOpeningNarration:
			sw.LLMMessageID = meta.LLMMessageID
		case jobspec.KindInput:
		}
		msgs[i] = story.NewMessage{Kind: e.Kind, Timestamp: now, Swipe: sw}
	}
	ids, err := t.gtx.SaveText(msgs...)
	if err != nil {
		return nil, err
	}
	if w, hasWorld := worldSnap.(world.World); hasWorld && len(ids) > 0 {
		baseCount := len(state.LoadedEntries.Characters) + len(state.LoadedEntries.Lore)
		cur := story.CloneSwipeState(state)
		cur.EventRecord = nil
		cur.PlayerChosenRoom = false
		for i, e := range entries {
			if e.Kind == jobspec.KindNarration && meta.Guide != "" {
				cur.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, meta.Guide, prevMsg.ID)
			} else if e.Kind == jobspec.KindImpersonate && meta.Impersonate != "" {
				cur.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, meta.Impersonate, prevMsg.ID)
			}
			cur.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, e.Text, ids[i])
			if len(cur.LoadedEntries.Characters)+len(cur.LoadedEntries.Lore) > baseCount {
				if err := t.gtx.SaveSwipeState(ids[i], story.CloneSwipeState(cur)); err != nil {
					return nil, err
				}
			}
		}
	}
	if len(ids) > 0 {
		lastID := ids[len(ids)-1]
		if len(stagedEntries) > 0 {
			if _, err := t.gtx.SaveMemoryEntries(lastID, 0, stagedEntries); err != nil {
				return nil, err
			}
		}
		if len(stagedChanges) > 0 {
			if _, err := t.gtx.SaveCardChanges(lastID, 0, stagedChanges); err != nil {
				return nil, err
			}
		}
		if len(stagedCuts) > 0 {
			if _, err := t.gtx.SaveHistoryCuts(lastID, 0, stagedCuts); err != nil {
				return nil, err
			}
		}
	}
	return ids, nil
}

func (t *txAdapter) AddSwipe(_ context.Context, _ jobspec.GameID, message jobspec.MessageID, staged []jobspec.MemoryChunk, worldSnap any, text string, llmMessageID *int64) error {
	mid := message
	stagedEntries, stagedChanges, stagedCuts := flattenStagedMemory(staged)
	msgs, err := t.gtx.Story()
	if err != nil {
		return err
	}
	w, hasWorld := worldSnap.(world.World)
	start, ok := story.StartStateOf(msgs)
	if !ok {
		return errors.New("the Game has no valid start state")
	}
	last := msgs[len(msgs)-1]
	active := last.Swipes[last.ActiveSwipeIndex]
	swState := story.CloneSwipeState(start)
	swState.EventRecord = nil
	sw := story.NewSwipe{Text: text, LLMMessageID: llmMessageID, State: swState}
	var dir string
	switch last.Kind {
	case story.MessageNarration:
		if len(msgs) > 1 {
			sw.GuideDirection = active.GuideDirection
			dir = sw.GuideDirection
		}
	case story.MessageImpersonateInput:
		sw.ImpersonateDirection = active.ImpersonateDirection
		dir = sw.ImpersonateDirection
	case story.MessageEventNarration:
		sw.EventRecord = story.CloneEventRecord(active.EventRecord)
		rules.MarkEventFired(&sw.State, sw.EventRecord)
		if hasWorld && sw.EventRecord != nil {
			if tr, ok := triggerByKey(w.Triggers, sw.EventRecord.TriggerKey); ok {
				rules.ApplyManualEventLoads(&sw.State, tr, w, mid, 0)
			}
		}
	case story.MessageOpeningNarration:
		sw.StartPremise = active.StartPremise
	case story.MessageTypedInput:
	}
	if hasWorld {
		if dir != "" && len(msgs) > 1 {
			sw.State.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, dir, msgs[len(msgs)-2].ID)
		}
		if last.Kind == story.MessageOpeningNarration && sw.StartPremise != "" {
			sw.State.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, sw.StartPremise, 0)
		}
		sw.State.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, text, mid)
	}
	newIdx, err := t.gtx.AddSwipe(mid, sw)
	if err != nil {
		return err
	}
	if len(stagedEntries) > 0 {
		if _, err := t.gtx.SaveMemoryEntries(mid, newIdx, stagedEntries); err != nil {
			return err
		}
	}
	if len(stagedChanges) > 0 {
		if _, err := t.gtx.SaveCardChanges(mid, newIdx, stagedChanges); err != nil {
			return err
		}
	}
	if len(stagedCuts) > 0 {
		if _, err := t.gtx.SaveHistoryCuts(mid, newIdx, stagedCuts); err != nil {
			return err
		}
	}
	return nil
}

func (t *txAdapter) AddEvent(_ context.Context, _ jobspec.GameID, worldSnap any, fired *jobspec.Fired, text string, llmMessageID *int64) error {
	state, err := t.lastState()
	if err != nil {
		return err
	}
	var evRecord *story.EventRecord
	if fired != nil && fired.Manual {
		evRecord = &story.EventRecord{
			TriggerKey: fired.TriggerKey,
			Repeat:     fired.Repeat,
			Name:       fired.Name,
			Direction:  fired.Text,
		}
	} else {
		evRecord = story.CloneEventRecord(state.EventRecord)
	}
	swState := story.CloneSwipeState(state)
	swState.EventRecord = nil
	swState.PlayerChosenRoom = false
	rules.MarkEventFired(&swState, evRecord)
	eid, err := t.gtx.AddEvent(story.NewMessage{
		Kind: story.MessageEventNarration, Timestamp: t.b.clock.Now(),
		Swipe: story.NewSwipe{Text: text, LLMMessageID: llmMessageID, EventRecord: evRecord, State: swState},
	})
	if err != nil {
		return err
	}
	if w, hasWorld := worldSnap.(world.World); hasWorld {
		changed := false
		if fired != nil && fired.Manual && evRecord != nil {
			if tr, ok := triggerByKey(w.Triggers, evRecord.TriggerKey); ok {
				beforeLoaded := len(swState.LoadedEntries.Characters) + len(swState.LoadedEntries.Lore)
				beforeHeld := len(swState.HeldByRepeatingTriggers)
				rules.ApplyManualEventLoads(&swState, tr, w, eid, 0)
				if len(swState.LoadedEntries.Characters)+len(swState.LoadedEntries.Lore) != beforeLoaded || len(swState.HeldByRepeatingTriggers) != beforeHeld {
					changed = true
				}
			}
		}
		baseCount := len(swState.LoadedEntries.Characters) + len(swState.LoadedEntries.Lore)
		swState.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, text, eid)
		if changed || len(swState.LoadedEntries.Characters)+len(swState.LoadedEntries.Lore) > baseCount {
			if err := t.gtx.SaveSwipeState(eid, swState); err != nil {
				return err
			}
		}
	}
	return nil
}

func (t *txAdapter) SaveQuantifierResult(_ context.Context, _ jobspec.GameID, message jobspec.MessageID, res jobspec.QuantifierResult, _ *jobspec.Fired, cf jobspec.CutFloor) error {
	mid := message
	stashed, hasStashed := res.State.(stashedReading)
	if !hasStashed {
		return &jobspec.ReadError{Record: jobspec.RecordSavedState, Err: errors.New("there is no reading to save")}
	}
	msgs, err := t.gtx.Story()
	if err != nil {
		return &jobspec.ReadError{Record: jobspec.RecordSavedState, Err: err}
	}
	var current story.SwipeState
	var msgKind story.MessageKind
	var eventTrigger ident.TriggerKey
	found := false
	for _, m := range msgs {
		if m.ID == mid {
			state, ok := activeSwipeState(m)
			if !ok {
				return &jobspec.ReadError{Record: jobspec.RecordSavedState, Err: errors.New("active swipe index out of range")}
			}
			current = state
			msgKind = m.Kind
			eventTrigger = eventTriggerOf(m)
			found = true
			break
		}
	}
	if !found {
		return &jobspec.ReadError{Record: jobspec.RecordSavedState, Err: errtext.ErrNotFound}
	}
	outcome, err := rules.Apply(rulesKindOf(msgKind), current, stashed.result, res.Done, eventTrigger, stashed.world, stashed.persona, stashed.perspective, stashed.tense, stashed.nudges, stashed.events, mid, resolveCutFloor(cf, mid))
	if err != nil {
		return fmt.Errorf("%s: %w", err.Error(), jobspec.ErrContradiction)
	}
	t.afterCommit = append(t.afterCommit, func() {
		if outcome.UnknownRegion != "" {
			t.b.log.Warn("the Quantifier named a Region that the map lacks; the added Room takes the Region of the Room before it",
				"game", t.gid.String(), "region", fmt.Sprintf("%.64s", outcome.UnknownRegion))
		}
		if outcome.UnknownJoin != "" {
			t.b.log.Warn("the Quantifier joined an added Room to a Room that does not exist; the added Room stands on its own",
				"game", t.gid.String(), "room", fmt.Sprintf("%.64s", outcome.UnknownJoin))
		}
		for _, key := range rules.NudgesNeverDue(stashed.world) {
			t.b.log.Warn("a nudge Trigger is never due: every must be at least 1", "game", t.gid.String(), "trigger_key", key)
		}
	})
	next := outcome.State
	if err := t.gtx.SaveSwipeState(mid, next); err != nil {
		if errors.Is(err, errtext.ErrNotFound) {
			return &jobspec.ReadError{Record: jobspec.RecordSavedState, Err: err}
		}
		return fmt.Errorf("%s: %w", err.Error(), jobspec.ErrContradiction)
	}
	return nil
}

func (t *txAdapter) SetDock(_ context.Context, _ jobspec.GameID, dock jobspec.Dock) error {
	return t.gtx.SetDock(dock)
}

func (t *txAdapter) SwitchSwipe(_ context.Context, _ jobspec.GameID, message jobspec.MessageID, swipe int) error {
	return t.gtx.SwitchSwipe(message, swipe-1)
}

func (t *txAdapter) DeleteLast(context.Context, jobspec.GameID) error { return t.gtx.DeleteLast() }

func (t *txAdapter) RemoveChatRequest(_ context.Context, _ jobspec.GameID, message jobspec.MessageID, request ident.RequestID) error {
	return t.gtx.RemoveChatRequest(message, request)
}

func (t *txAdapter) ShowDraft(_ context.Context, _ jobspec.GameID, message jobspec.MessageID, draft jobspec.DraftID) error {
	chats, err := t.gtx.RewriteChats()
	if err != nil {
		return err
	}
	chat, ok := chats[message]
	if !ok {
		return errtext.ErrNotFound
	}
	ri, di, _, found := chat.FindDraft(draft)
	if !found {
		return errtext.ErrNotFound
	}
	return t.gtx.ShowDraft(message, chat.Requests[ri].ID, di)
}

func (t *txAdapter) DraftUse(_ context.Context, _ jobspec.GameID, message jobspec.MessageID, draft jobspec.DraftID, worldSnap any) error {
	mid, did := message, draft
	msgsBefore, err := t.gtx.Story()
	if err != nil {
		return err
	}
	w, hasWorld := worldSnap.(world.World)
	start, hasStart := story.StartStateOf(msgsBefore)
	if _, err := t.gtx.UseDraft(mid, did); err != nil {
		return err
	}
	if !hasStart {
		return nil
	}
	msgsAfter, err := t.gtx.Story()
	if err != nil {
		return err
	}
	for _, m := range msgsAfter {
		if m.ID != mid || m.ActiveSwipeIndex < 0 || m.ActiveSwipeIndex >= len(m.Swipes) {
			continue
		}
		sw := m.Swipes[m.ActiveSwipeIndex]
		swState := story.CloneSwipeState(start)
		swState.EventRecord = nil
		var dir string
		switch m.Kind {
		case story.MessageNarration:
			if len(msgsAfter) > 1 {
				dir = sw.GuideDirection
			}
		case story.MessageImpersonateInput:
			dir = sw.ImpersonateDirection
		case story.MessageEventNarration:
			rules.MarkEventFired(&swState, sw.EventRecord)
			if hasWorld && sw.EventRecord != nil {
				if tr, ok := triggerByKey(w.Triggers, sw.EventRecord.TriggerKey); ok {
					rules.ApplyManualEventLoads(&swState, tr, w, mid, 0)
				}
			}
		case story.MessageOpeningNarration:
			if hasWorld && sw.StartPremise != "" {
				swState.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, sw.StartPremise, 0)
			}
		case story.MessageTypedInput:
		}
		if hasWorld {
			if dir != "" && len(msgsAfter) > 1 {
				swState.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, dir, msgsAfter[len(msgsAfter)-2].ID)
			}
			swState.LoadedEntries.RecordMatchesAt(w.Lorebook, w.Characters, sw.Text, mid)
		}
		return t.gtx.SaveSwipeState(mid, swState)
	}
	return nil
}

func (t *txAdapter) AddChatRequest(_ context.Context, _ jobspec.GameID, message jobspec.MessageID, text string) error {
	_, err := t.gtx.AddChatRequest(message, text)
	return err
}

func (t *txAdapter) StoreDraft(_ context.Context, _ jobspec.GameID, message jobspec.MessageID, text string, llmMessageID *int64) (jobspec.DraftID, error) {
	mid := message
	msgs, err := t.gtx.Story()
	if err != nil {
		return 0, err
	}
	var reqID ident.RequestID
	chats, err := t.gtx.RewriteChats()
	if err != nil {
		return 0, err
	}
	if rc, ok := chats[mid]; ok && len(rc.Requests) > 0 {
		reqID = rc.Requests[len(rc.Requests)-1].ID
	} else if len(msgs) > 0 {
		return 0, errors.New("no rewrite request")
	}
	did, err := t.gtx.StoreDraft(mid, reqID, text, llmMessageID)
	if err != nil {
		return 0, err
	}
	return did, nil
}

func (t *txAdapter) SaveMemory(_ context.Context, _ jobspec.GameID, _ string, chunk jobspec.MemoryChunk) error {
	if chunk.LandAt == nil {
		return nil
	}
	existing, err := t.gtx.MemoryEntries()
	if err != nil {
		return err
	}
	uncovered, uncoveredChanges := uncoveredEntriesAndChanges(existing, chunk.Entries, chunk.CardChanges, *chunk.LandAt)
	if len(uncovered) == 0 {
		return nil
	}
	if _, err := t.gtx.SaveMemoryEntries(chunk.LandAt.Message, chunk.LandAt.SwipeIndex, uncovered); err != nil {
		return err
	}
	if len(uncoveredChanges) > 0 {
		if _, err := t.gtx.SaveCardChanges(chunk.LandAt.Message, chunk.LandAt.SwipeIndex, uncoveredChanges); err != nil {
			return err
		}
	}
	if len(chunk.HistoryCuts) > 0 {
		existingCuts, err := t.gtx.HistoryCuts()
		if err != nil {
			return err
		}
		var newCuts []story.NewHistoryCutRecord
		for _, cut := range chunk.HistoryCuts {
			overlaps := false
			for _, ex := range existingCuts {
				if ex.FirstLeftMessageID <= cut.LastLeftMessageID && ex.LastLeftMessageID >= cut.FirstLeftMessageID {
					overlaps = true
					break
				}
			}
			if !overlaps {
				newCuts = append(newCuts, cut)
			}
		}
		if len(newCuts) > 0 {
			if _, err := t.gtx.SaveHistoryCuts(chunk.LandAt.Message, chunk.LandAt.SwipeIndex, newCuts); err != nil {
				return err
			}
		}
	}
	return nil
}

func (t *txAdapter) Edit(_ context.Context, _ jobspec.GameID, message jobspec.MessageID, text string) error {
	return t.gtx.EditMessage(message, text)
}
