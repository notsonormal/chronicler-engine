package jobsteps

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
		startPremise: openingStartPremise(msgs),
		history:      historyOf(rows), rows: rows, memory: memory, cards: cards, players: players,
	}, nil
}

func (v storyView) narration() prompt.Narration {
	return prompt.Narration{
		World: v.world, Persona: v.persona, Perspective: v.settings.Perspective, Tense: v.settings.Tense,
		Room: v.room, Present: presentChars(v.world, v.state.CharactersPresent),
		StartPremise: v.startPremise,
		History:      v.history, AuthorsNote: v.settings.AuthorsNote,
		ObjectiveProgress: v.state.Objectives, Nudges: dueNudgeTexts(v.state, v.world, v.settings.Nudges),
		MemoryEntries: v.memory, CardChanges: v.cards, PlayerChanges: v.players,
		LoadedEntries: v.state.LoadedEntries, HeldByRepeatingTriggers: v.state.HeldByRepeatingTriggers,
		Event: v.event,
	}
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
	w, err := loadWorld(ctx, b.store, g.WorldKey)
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
		return callPrompt{}, presetReadError(presetID, err)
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
			if tr, ok := triggerByKey(w.Triggers, spec.eventTrigger); ok {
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
		startPremise: openingStartPremise(msgs),
		history:      spec.history,
		memory:       appendMemoryEntries(mem, stagedEntries),
		cards:        appendCardChanges(cards, stagedChanges),
		players:      players,
		event:        event,
	}.narration()
	narration.Action, narration.Guide, narration.Impersonate = spec.action, spec.guide, spec.impersonate
	narration.LoadedEntries = loadedForCall(call.Kind, spec, w, rows)
	if eventTrigger != nil && len(spec.history) > 0 {
		reserved := prompt.ReserveCut(narration, prompt.BudgetOf(conn))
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

func (b *Steps) NextNarratorPrompt(ctx context.Context, gid ident.GameID, action string) (prompt.NextNarrator, error) {
	failureOfReadError := func(err error) failure.Failure {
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
		var pre *ports.ReadError
		if errors.As(err, &pre) && pre.Record != "" {
			return failure.Failure{Line: failure.LineMissingLead + "the " + string(pre.Record) + ".", Raw: err.Error()}
		}
		return failure.Failure{Line: failure.LineMissingLead + "the " + string(jobspec.RecordWorld) + ".", Raw: err.Error()}
	}
	g, err := b.store.Game(ctx, gid)
	if err != nil {
		return prompt.NextNarrator{}, err
	}
	msgs, err := b.store.Story(ctx, gid)
	if err == nil && len(msgs) == 0 {
		err = errors.New("the Game has no Message")
	}
	if err != nil {
		fl := failureOfReadError(&jobspec.ReadError{Record: jobspec.RecordStartState, Err: err})
		return prompt.NextNarrator{GameID: gid, GameDisplayName: g.DisplayName, Missing: &fl}, nil //nolint:nilerr // missing stored state is surfaced on Missing so Context still opens
	}
	plan := nextStepForLastMessage(msgs[len(msgs)-1])
	var callAction jobspec.Action
	var usedStandIn bool
	var standInMsgID ident.MessageID
	switch {
	case action != "":
		callAction = jobspec.Action{Kind: jobspec.Typed, Text: action}
	case plan.needsStandIn:
		callAction = jobspec.Action{Kind: jobspec.Typed, Text: standInActionText()}
		usedStandIn = true
		standInMsgID = msgs[len(msgs)-1].ID + 1
	default:
		callAction = jobspec.Action{Kind: jobspec.Continue}
	}
	call := jobspec.Call{
		Game:     gid,
		Kind:     jobspec.CallNarration,
		Action:   callAction,
		Settings: settingsSnapshotOf(g),
	}
	collected, err := b.collectPromptWithLoaded(ctx, call, g, msgs)
	if err != nil {
		fl := failureOfReadError(err)
		fallback, insp, rows := b.fallbackNarrationForMissing(ctx, g, msgs)
		return prompt.NextNarrator{
			GameID:          gid,
			GameDisplayName: g.DisplayName,
			Narration:       fallback,
			Inspection:      insp,
			SavedRows:       rows,
			Missing:         &fl,
		}, nil
	}
	reserved, _ := collected.reserve(call)
	insp := prompt.InspectWithCut(collected.narration, prompt.BudgetOf(collected.conn), reserved)
	return prompt.NextNarrator{
		GameID:           gid,
		GameDisplayName:  g.DisplayName,
		ConnectionName:   collected.conn.Name,
		Narration:        collected.narration,
		Inspection:       insp,
		SavedRows:        collected.rows,
		UsedStandIn:      usedStandIn,
		StandInMessageID: standInMsgID,
	}, nil
}

func (b *Steps) fallbackNarrationForMissing(ctx context.Context, g story.Game, msgs []story.Message) (prompt.Narration, prompt.Inspection, []story.Row) {
	w, err := loadWorld(ctx, b.store, g.WorldKey)
	if err != nil {
		return prompt.Narration{}, prompt.Inspection{}, nil
	}
	persona, err := loadPersona(ctx, b.store, g.PersonaKey)
	if err != nil {
		return prompt.Narration{}, prompt.Inspection{}, nil
	}
	cards, err := b.store.CardChanges(ctx, g.ID)
	if err != nil && !errors.Is(err, errtext.ErrNotFound) {
		return prompt.Narration{}, prompt.Inspection{}, nil
	}
	players, err := b.store.PlayerChanges(ctx, g.ID)
	if err != nil && !errors.Is(err, errtext.ErrNotFound) {
		return prompt.Narration{}, prompt.Inspection{}, nil
	}
	overlaid := overlayCards(w.Characters, persona, cards, players, nil)
	snap := settingsSnapshotOf(g)
	vars := preset.VarsFor(overlaid.Persona, world.Perspective(snap.Perspective), world.Tense(snap.Tense))
	vars.StoryFrame = w.StoryFrame
	vars.WritingStyle = w.WritingStyle
	return prompt.Narration{
		World:         w,
		Persona:       persona,
		Perspective:   snap.Perspective,
		Tense:         snap.Tense,
		CardChanges:   cards,
		PlayerChanges: players,
	}, prompt.Inspection{
		Overlaid: overlaid,
		Vars:     vars,
	}, story.Rows(msgs)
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

const historyStartWindowSize = 50

func sumActiveMessageTokens(msgs []story.Message) int {
	total := 0
	for _, m := range msgs {
		if m.ActiveSwipeIndex >= 0 && m.ActiveSwipeIndex < len(m.Swipes) {
			total += prompt.MessageTokens(m.Swipes[m.ActiveSwipeIndex].Text)
		}
	}
	return total
}

func combineOpeningAndTail(opening *story.Message, tail []story.Message, hasEarlier bool) []story.Message {
	if !hasEarlier || opening == nil || len(tail) == 0 || opening.ID >= tail[0].ID {
		return tail
	}
	msgs := make([]story.Message, 0, 1+len(tail))
	msgs = append(msgs, *opening)
	return append(msgs, tail...)
}

func (b *Steps) HistoryStartMessageID(ctx context.Context, gid ident.GameID) (*ident.MessageID, error) {
	g, err := b.store.Game(ctx, gid)
	if errors.Is(err, errtext.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cfg, err := b.store.Settings(ctx)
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
	chosen, err := b.store.Preset(ctx, g.Settings.Presets.System)
	if errors.Is(err, errtext.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	w, err := loadWorld(ctx, b.store, g.WorldKey)
	if errors.Is(err, errtext.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	persona, err := loadPersona(ctx, b.store, g.PersonaKey)
	if errors.Is(err, errtext.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	budget := prompt.BudgetOf(conn)
	win, err := b.store.StoryWindow(ctx, gid, ports.StoryWindowQuery{
		BeforeID: 0,
		Limit:    historyStartWindowSize,
	})
	if errors.Is(err, errtext.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(win.Messages) == 0 {
		return nil, nil
	}
	tail := win.Messages
	hasEarlier := win.HasEarlier
	tailTokens := sumActiveMessageTokens(tail)

	state, ok := activeSwipeState(tail[len(tail)-1])
	if !ok {
		return nil, nil
	}
	room, ok := state.Room(w.Map)
	if !ok {
		return nil, nil
	}

	for hasEarlier && tailTokens <= budget.MaxContext {
		prev, err := b.store.StoryWindow(ctx, gid, ports.StoryWindowQuery{
			BeforeID: tail[0].ID,
			Limit:    historyStartWindowSize,
		})
		if errors.Is(err, errtext.ErrNotFound) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if len(prev.Messages) == 0 {
			hasEarlier = false
			break
		}
		tailTokens += sumActiveMessageTokens(prev.Messages)
		tail = append(prev.Messages, tail...)
		hasEarlier = prev.HasEarlier
	}

	mem, err := b.store.MemoryEntries(ctx, gid)
	if err != nil {
		return nil, err
	}
	cards, err := b.store.CardChanges(ctx, gid)
	if err != nil {
		return nil, err
	}
	players, err := b.store.PlayerChanges(ctx, gid)
	if err != nil {
		return nil, err
	}

	var opening *story.Message
	if hasEarlier {
		openWin, err := b.store.StoryWindow(ctx, gid, ports.StoryWindowQuery{FromID: 1, Limit: 1})
		if errors.Is(err, errtext.ErrNotFound) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if len(openWin.Messages) > 0 && openWin.Messages[0].ID < tail[0].ID {
			m := openWin.Messages[0]
			opening = &m
		} else {
			hasEarlier = false
		}
	}

	needsStandIn := nextStepForLastMessage(tail[len(tail)-1]).needsStandIn

	for {
		msgs := combineOpeningAndTail(opening, tail, hasEarlier)
		rows := story.Rows(msgs)
		narration := storyView{
			world:        w,
			persona:      persona,
			settings:     settingsSnapshotOf(g),
			room:         room,
			state:        state,
			startPremise: openingStartPremise(msgs),
			history:      historyOf(rows),
			memory:       mem,
			cards:        cards,
			players:      players,
		}.narration()
		narration.Preset = chosen
		if needsStandIn {
			narration.Action = standInActionText()
			narration.History = append(narration.History, prompt.HistoryMessage{
				ID: tail[len(tail)-1].ID + 1, Role: ports.RoleUser, Text: narration.Action,
			})
		}
		reserved := prompt.ReserveCut(narration, budget)
		keptFrom := reserved.Cut().KeptFrom()
		if !hasEarlier || keptFrom > 1 {
			if keptFrom <= 0 || keptFrom >= len(rows) {
				return nil, nil
			}
			id := rows[keptFrom].ID
			return &id, nil
		}
		prev, err := b.store.StoryWindow(ctx, gid, ports.StoryWindowQuery{
			BeforeID: tail[0].ID,
			Limit:    historyStartWindowSize,
		})
		if errors.Is(err, errtext.ErrNotFound) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if len(prev.Messages) == 0 {
			hasEarlier = false
			continue
		}
		tail = append(prev.Messages, tail...)
		hasEarlier = prev.HasEarlier
		if opening != nil && tail[0].ID <= opening.ID {
			hasEarlier = false
		}
	}
}
