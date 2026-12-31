package jobsteps

import (
	"context"
	"errors"
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/storyview"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type storyView struct {
	world        world.World
	persona      world.Persona
	settings     jobspec.Settings
	room         world.Room
	state        story.SwipeState
	startPremise string
	history      []prompt.HistoryMessage
	rows         []story.Row
	memory       []story.MemoryEntry
	cards        []story.CardChange
	players      []story.PlayerChange
	event        *prompt.Event
}

// readStoryView assumes msgs is non-empty and ends at the Message the call reads.
func (m *modelAdapter) readStoryView(ctx context.Context, g story.Game, snap jobspec.Settings, w world.World, msgs []story.Message) (storyView, error) {
	persona, err := loadPersona(ctx, m.b.store, g.PersonaKey)
	if err != nil {
		return storyView{}, &jobspec.ReadError{Record: jobspec.RecordPersona, Err: err}
	}
	state, ok := activeSwipeState(msgs[len(msgs)-1])
	if !ok {
		return storyView{}, &jobspec.CallError{Failure: jobspec.CallOther, Detail: "active swipe index out of range"}
	}
	room, ok := state.Room(w.Map)
	if !ok {
		return storyView{}, fmt.Errorf("%s: %w", state.CurrentRoomID, jobspec.ErrNoRoom)
	}
	memory, err := m.b.store.MemoryEntries(ctx, g.ID)
	if err != nil {
		return storyView{}, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	cards, err := m.b.store.CardChanges(ctx, g.ID)
	if err != nil {
		return storyView{}, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	players, err := m.b.store.PlayerChanges(ctx, g.ID)
	if err != nil {
		return storyView{}, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	rows := story.Rows(msgs)
	return storyView{
		world: w, persona: persona, settings: snap, room: room, state: state,
		startPremise: storyview.OpeningStartPremise(msgs),
		history:      historyOf(rows), rows: rows, memory: memory, cards: cards, players: players,
	}, nil
}

func (v storyView) narration() prompt.Narration {
	return storyview.NarrationInput{
		GameSettings:  v.settings,
		World:         v.world,
		Persona:       v.persona,
		Room:          v.room,
		State:         v.state,
		StartPremise:  v.startPremise,
		History:       v.history,
		MemoryEntries: v.memory,
		CardChanges:   v.cards,
		PlayerChanges: v.players,
		Event:         v.event,
	}.Build()
}

func (v storyView) varsAt(cut *ident.MessageID) preset.Vars {
	persona := v.persona
	if len(v.cards) > 0 || len(v.players) > 0 {
		persona = overlayCards(v.world.Characters, v.persona, v.cards, v.players, cut).Persona
	}
	vars := preset.NewVars(persona.Name)
	vars.PersonaDescription = persona.Description
	vars.PersonaPersonality = persona.Personality
	vars.PersonaBackground = persona.Scenario
	vars.NarrativePerspective = v.settings.Perspective
	vars.NarrativeTense = v.settings.Tense
	return vars
}

func (v storyView) assemble(n prompt.Narration, conn settings.Connection) (prompt.Built, error) {
	budget := prompt.BudgetOf(conn)
	reserved := prompt.ReserveCutWithin(n, budget, story.FirstUncovered(v.memory, v.rows))
	return prompt.AssembleWithCut(n, budget, reserved)
}

// Narrator, Draft, and Cut share collectPrompt so Cut's ReservedCut fits the call.
type callPrompt struct {
	spec      narratorSpec
	cfg       settings.Settings
	conn      settings.Connection
	rows      []story.Row
	narration prompt.Narration
}

func (b *Steps) collectPrompt(ctx context.Context, call jobspec.Call) (callPrompt, error) {
	gid := call.Game
	g, err := b.store.Game(ctx, gid)
	if err != nil {
		return callPrompt{}, &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
	}
	msgs, err := b.store.Story(ctx, gid)
	if err == nil && len(msgs) == 0 {
		err = errors.New("the Game has no Message")
	}
	if err != nil {
		return callPrompt{}, &jobspec.ReadError{Record: jobspec.RecordStartState, Err: err}
	}
	return b.collectPromptWithLoaded(ctx, call, g, msgs)
}

func (b *Steps) collectPromptWithLoaded(ctx context.Context, call jobspec.Call, g story.Game, msgs []story.Message) (callPrompt, error) {
	gid := call.Game
	cfg, err := b.store.Settings(ctx)
	if err != nil {
		return callPrompt{}, &jobspec.ReadError{Record: jobspec.RecordSettings, Err: err}
	}
	w, err := storyview.LoadWorld(ctx, b.store, g.WorldKey)
	if err != nil {
		return callPrompt{}, &jobspec.ReadError{Record: jobspec.RecordWorld, Err: err}
	}
	persona, err := loadPersona(ctx, b.store, g.PersonaKey)
	if err != nil {
		return callPrompt{}, &jobspec.ReadError{Record: jobspec.RecordPersona, Err: err}
	}
	spec, err := planNarrator(call, msgs)
	if err != nil {
		return callPrompt{}, &jobspec.ReadError{Record: jobspec.RecordStartState, Err: err}
	}
	presetID := call.Settings.Presets.Preset(spec.presetType)
	chosen, err := b.store.Preset(ctx, presetID)
	if err != nil {
		return callPrompt{}, storyview.PresetReadError(presetID, err)
	}
	conn, ok := cfg.SlotConnection(spec.presetType)
	if !ok {
		return callPrompt{}, &jobspec.ReadError{Record: jobspec.RecordSettings, Err: errNoConnection}
	}
	room, ok := spec.state.Room(w.Map)
	if !ok {
		return callPrompt{}, fmt.Errorf("%s: %w", spec.state.CurrentRoomID, jobspec.ErrNoRoom)
	}
	mem, err := b.store.MemoryEntries(ctx, gid)
	if err != nil {
		return callPrompt{}, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	cards, err := b.store.CardChanges(ctx, gid)
	if err != nil {
		return callPrompt{}, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	players, err := b.store.PlayerChanges(ctx, gid)
	if err != nil {
		return callPrompt{}, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	var rewrite *prompt.Rewrite
	if call.Kind == jobspec.CallDraft {
		block, err := b.loadRewriteBlock(ctx, gid, spec)
		if err != nil {
			return callPrompt{}, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
		}
		rewrite = &block
		mem, cards = story.KeptByDraft(mem, cards, spec.lastMsgID)
	} else {
		var before *ident.MessageID
		if call.Kind == jobspec.CallRetry || (call.Kind == jobspec.CallRetrigger && call.MessageKind == jobspec.KindEvent) {
			before = &msgs[len(msgs)-1].ID
		}
		mem = memoryEntriesBefore(mem, before)
		cards = cardChangesBefore(cards, before)
	}
	var event *prompt.Event
	var eventTrigger *world.Trigger
	if spec.eventDir != "" {
		var charID ident.CharacterID
		if spec.eventTrigger != "" {
			if tr, ok := storyview.TriggerByKey(w.Triggers, spec.eventTrigger); ok {
				charID = tr.CharacterID
				if call.Kind == jobspec.CallEvent || call.Kind == jobspec.CallRetrigger || (call.Kind == jobspec.CallRetry && spec.callKind == story.CallEvent) {
					eventTrigger = &tr
					var anchor ident.MessageID
					if len(spec.history) > 0 {
						anchor = spec.history[len(spec.history)-1].ID
					}
					spec.state = story.CloneSwipeState(spec.state)
					rules.ApplyManualEventLoads(&spec.state, tr, w, anchor, 0)
				}
			}
		}
		event = &prompt.Event{Direction: spec.eventDir, CharacterID: charID}
	}
	stagedEntries, stagedChanges, _ := flattenStagedMemory(call.StagedMemory)
	rows := story.Rows(msgs)
	narration := storyView{
		world: w, persona: persona, settings: call.Settings, room: room, state: spec.state,
		startPremise: storyview.OpeningStartPremise(msgs),
		history:      spec.history,
		memory:       appendMemoryEntries(mem, stagedEntries),
		cards:        appendCardChanges(cards, stagedChanges),
		players:      players,
		event:        event,
	}.narration()
	narration.Action, narration.Guide, narration.Impersonate = spec.action, spec.guide, spec.impersonate
	narration.LoadedEntries = loadedForCall(call.Kind, spec, w, rows)
	if eventTrigger != nil && len(spec.history) > 0 {
		var reserved prompt.ReservedCut
		if pinned, ok := call.MemoryState.(cutState); ok {
			reserved = pinned.reserved
		} else {
			reserved = prompt.ReserveCut(narration, prompt.BudgetOf(conn))
		}
		if keptFrom := reserved.Cut().KeptFrom(); keptFrom > 0 && keptFrom < len(spec.history) {
			floor := spec.history[keptFrom].ID
			anchor := spec.history[len(spec.history)-1].ID
			rules.ApplyManualEventLoads(&spec.state, *eventTrigger, w, anchor, floor)
			narration.LoadedEntries = loadedForCall(call.Kind, spec, w, rows)
			narration.HeldByRepeatingTriggers = spec.state.HeldByRepeatingTriggers
		}
	}
	narration.Rewrite, narration.Preset = rewrite, chosen
	return callPrompt{spec: spec, cfg: cfg, conn: conn, rows: rows, narration: narration}, nil
}

func (p callPrompt) reserve(call jobspec.Call) (prompt.ReservedCut, jobspec.CutFloor) {
	if pinned, ok := call.MemoryState.(cutState); ok {
		return pinned.reserved, pinned.cutFloor
	}
	reserved := prompt.ReserveCut(p.narration, prompt.BudgetOf(p.conn))
	var floor jobspec.CutFloor
	if kind := p.spec.callKind; kind == story.CallNarration || kind == story.CallImpersonate || kind == story.CallEvent {
		hasPendingInput := kind == story.CallNarration && call.Kind != jobspec.CallRetry && call.Action.Kind == jobspec.Typed
		floor = cutFloorOf(reserved.Cut().KeptFrom(), p.spec.history, p.spec.savedCount, hasPendingInput)
	}
	return reserved, floor
}
