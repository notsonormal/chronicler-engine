package jobsteps

import (
	"context"
	"errors"
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// storyView is the story input of a narrator prompt. The calls that write the story, those that
// only ask about it and the cuts that Story memory plans all take the common fields from it.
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
}

func openingStartPremise(msgs []story.Message) string {
	if len(msgs) == 0 {
		return ""
	}
	open := msgs[0]
	if open.ActiveSwipeIndex < 0 || open.ActiveSwipeIndex >= len(open.Swipes) {
		return ""
	}
	return open.Swipes[open.ActiveSwipeIndex].StartPremise
}

// readStoryView reads what the Options call and the Objective check share: the story at its end.
// msgs is the story up to the Message that the call reads, and is not empty.
func (m *modelAdapter) readStoryView(ctx context.Context, g story.Game, snap jobspec.Settings, w world.World, msgs []story.Message) (storyView, error) {
	persona, err := m.b.store.Persona(ctx, g.PersonaKey)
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
	rows := story.Rows(msgs)
	return storyView{
		world: w, persona: persona, settings: snap, room: room, state: state,
		startPremise: openingStartPremise(msgs),
		history:      historyOf(rows), rows: rows, memory: memory, cards: cards,
	}, nil
}

// narration is the input of the prompt, without what the one call asks.
func (v storyView) narration() prompt.Narration {
	return prompt.Narration{
		World: v.world, Persona: v.persona, Perspective: v.settings.Perspective, Tense: v.settings.Tense,
		Room: v.room, Present: presentChars(v.world, v.state.CharactersPresent),
		StartPremise: v.startPremise,
		History:      v.history, AuthorsNote: v.settings.AuthorsNote,
		ObjectiveProgress: v.state.Objectives, Nudges: dueNudgeTexts(v.state, v.world),
		MemoryEntries: v.memory, CardChanges: v.cards,
		LoadedEntries: v.state.LoadedEntries, HeldByRepeatingTriggers: v.state.HeldByRepeatingTriggers,
	}
}

// vars fills the placeholders of a text of the World that the question of a call quotes.
func (v storyView) vars() preset.Vars {
	vars := preset.NewVars(v.persona.Name)
	vars.PersonaDescription = v.persona.Description
	vars.PersonaPersonality = v.persona.Personality
	vars.PersonaBackground = v.persona.Scenario
	vars.NarrativePerspective = v.settings.Perspective
	vars.NarrativeTense = v.settings.Tense
	return vars
}

// assemble cuts the history of n for the context window of conn, keeping each Message that no
// memory entry covers, and builds the prompt.
func (v storyView) assemble(n prompt.Narration, conn settings.Connection) (prompt.Built, error) {
	budget := prompt.BudgetOf(conn)
	reserved := prompt.ReserveCutWithin(n, budget, story.FirstUncovered(v.memory, v.rows))
	return prompt.AssembleWithCut(n, budget, reserved)
}

// callPrompt is what Narrator, Draft and Cut collect for one call. All three collect it here,
// so the ReservedCut that Cut plans fits the call.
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
		return callPrompt{}, err
	}
	cfg, err := b.store.Settings(ctx)
	if err != nil {
		return callPrompt{}, err
	}
	w, err := loadWorld(ctx, b.store, g.WorldKey)
	if err != nil {
		return callPrompt{}, err
	}
	persona, err := b.store.Persona(ctx, g.PersonaKey)
	if err != nil {
		return callPrompt{}, err
	}
	msgs, err := b.store.Story(ctx, gid)
	if err == nil && len(msgs) == 0 {
		err = errors.New("the Game has no Message")
	}
	if err != nil {
		return callPrompt{}, err
	}
	spec, err := planNarrator(call, msgs)
	if err != nil {
		return callPrompt{}, err
	}
	chosen, err := b.store.Preset(ctx, call.Settings.Presets.Preset(spec.presetType))
	if err != nil {
		return callPrompt{}, err
	}
	conn, ok := cfg.SlotConnection(spec.presetType)
	if !ok {
		return callPrompt{}, errNoConnection
	}
	room, ok := spec.state.Room(w.Map)
	if !ok {
		return callPrompt{}, fmt.Errorf("%s: %w", spec.state.CurrentRoomID, jobspec.ErrNoRoom)
	}
	mem, err := b.store.MemoryEntries(ctx, gid)
	if err != nil {
		return callPrompt{}, err
	}
	cards, err := b.store.CardChanges(ctx, gid)
	if err != nil {
		return callPrompt{}, err
	}
	var rewrite *prompt.Rewrite
	if call.Kind == jobspec.CallDraft {
		block, err := b.loadRewriteBlock(ctx, gid, spec)
		if err != nil {
			return callPrompt{}, err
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
	stagedEntries, stagedChanges := flattenStagedMemory(call.StagedMemory)
	rows := story.Rows(msgs)
	narration := storyView{
		world: w, persona: persona, settings: call.Settings, room: room, state: spec.state,
		startPremise: openingStartPremise(msgs),
		history:      spec.history,
		memory:       appendMemoryEntries(mem, stagedEntries),
		cards:        appendCardChanges(cards, stagedChanges),
	}.narration()
	narration.Action, narration.Guide, narration.Impersonate = spec.action, spec.guide, spec.impersonate
	narration.LoadedEntries = loadedForCall(call.Kind, spec, w, rows)
	narration.Rewrite, narration.Preset = rewrite, chosen
	return callPrompt{spec: spec, cfg: cfg, conn: conn, rows: rows, narration: narration}, nil
}

// reserve gives the cut that Cut pinned on the call, or else plans it, and the Message that the
// cut keeps as the oldest.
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
