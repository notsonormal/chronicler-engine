package jobsteps

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/options"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/quantifier"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const agentHistoryWindow = 4

type loadError string

func (e loadError) Error() string { return string(e) }

const errNoConnection = loadError("a Role names a Connection that the settings do not hold")

type modelAdapter struct{ b *Steps }

type callSink struct {
	store    ports.Store
	mu       sync.Mutex
	msgs     []story.LLMMessage
	recorded bool
}

func (s *callSink) Settings(ctx context.Context) (settings.Settings, error) {
	return s.store.Settings(ctx)
}

func (s *callSink) RecordCall(_ context.Context, msg story.LLMMessage) (int64, error) {
	s.mu.Lock()
	s.recorded = true
	s.msgs = append(s.msgs, msg)
	s.mu.Unlock()
	return 0, nil
}

func (s *callSink) log() jobspec.CallLog {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.recorded {
		return jobspec.CallLog{Skip: true}
	}
	return jobspec.CallLog{Messages: slices.Clone(s.msgs), Prepared: true}
}

func (m *modelAdapter) newRecorder() (*calls.Recorder, *callSink) {
	sink := &callSink{store: m.b.store}
	return calls.New(m.b.models, sink, m.b.clock, m.b.env, m.b.log).
		WithForceStopStoringPrompts(m.b.forceStopStoringPrompts).
		WithDemo(m.b.demo), sink
}

type narratorSpec struct {
	recRole      failure.Role
	callKind     story.CallKind
	presetType   preset.Type
	state        story.SwipeState
	history      []prompt.HistoryMessage
	savedCount   int
	action       string
	guide        string
	eventDir     string
	eventTrigger ident.TriggerKey
	impersonate  bool
	meta         jobspec.WriteMeta
	rewriteOf    story.DraftOf
	currentText  string
	lastMsgID    ident.MessageID
	lastSwipeIdx int
}

func historyOf(rows []story.Row) []prompt.HistoryMessage {
	history := make([]prompt.HistoryMessage, len(rows))
	for i, row := range rows {
		history[i] = prompt.HistoryMessage{ID: row.ID, Role: chatRoleOf(row.Kind), Text: row.Text}
	}
	return history
}

func loadedForCall(callKind jobspec.CallKind, spec narratorSpec, w world.World, rows []story.Row) story.LoadedEntries {
	var scanText string
	switch {
	case spec.impersonate && spec.action != "":
		scanText = spec.action
	case callKind != jobspec.CallRetry && spec.callKind == story.CallNarration && spec.action != "":
		scanText = spec.action
	case spec.guide != "":
		scanText = spec.guide
	}
	loaded := story.CloneSwipeState(spec.state).LoadedEntries
	if strings.TrimSpace(scanText) == "" {
		return loaded
	}
	var anchor ident.MessageID
	if len(spec.history) > 0 {
		anchor = spec.history[len(spec.history)-1].ID
	} else if len(rows) > 0 {
		anchor = rows[len(rows)-1].ID
	}
	loaded.RecordMatchesAt(w.Lorebook, w.Characters, scanText, anchor)
	return loaded
}

func previousInput(rows []story.Row) string {
	if len(rows) == 0 {
		return ""
	}
	last := rows[len(rows)-1]
	if !story.IsNarrationKind(last.Kind) {
		return last.Text
	}
	return ""
}

func cutFloorOf(keptFrom int, hist []prompt.HistoryMessage, savedCount int, hasPendingInput bool) jobspec.CutFloor {
	if keptFrom == 0 {
		return jobspec.CutFloor{NoCut: true}
	}
	if keptFrom < savedCount && keptFrom < len(hist) {
		return jobspec.CutFloor{Message: hist[keptFrom].ID}
	}
	if hasPendingInput && keptFrom == savedCount {
		return jobspec.CutFloor{UsePendingInput: true}
	}
	return jobspec.CutFloor{UseCurrent: true}
}

func planNarrator(call jobspec.Call, msgs []story.Message) (narratorSpec, error) {
	rows := story.Rows(msgs)
	last := msgs[len(msgs)-1]
	if last.ActiveSwipeIndex < 0 || last.ActiveSwipeIndex >= len(last.Swipes) {
		return narratorSpec{}, errors.New("active swipe index out of range")
	}
	lastActive := last.Swipes[last.ActiveSwipeIndex]
	spec := narratorSpec{
		recRole:    failure.Narrator,
		callKind:   story.CallNarration,
		presetType: preset.System,
		state:      lastActive.State,
		savedCount: len(rows),
	}
	switch call.Kind {
	case jobspec.CallEvent, jobspec.CallRetrigger:
		spec.recRole = failure.Trigger
		spec.callKind = story.CallEvent
		if call.Kind == jobspec.CallRetrigger && call.MessageKind == jobspec.KindEvent {
			start, ok := story.StartStateOf(msgs)
			if !ok {
				return narratorSpec{}, errors.New("the Game has no valid start state")
			}
			if lastActive.EventRecord == nil {
				return narratorSpec{}, errors.New("the event Narration has no stored event record")
			}
			prior := rows[:len(rows)-1]
			spec.state = start
			spec.history = historyOf(prior)
			spec.savedCount = len(prior)
			spec.eventDir = lastActive.EventRecord.Direction
			spec.eventTrigger = lastActive.EventRecord.TriggerKey
			return spec, nil
		}
		var evRecord *story.EventRecord
		if lastActive.State.EventRecord != nil {
			evRecord = lastActive.State.EventRecord
		} else if lastActive.EventRecord != nil {
			evRecord = lastActive.EventRecord
		}
		dir := ""
		switch {
		case call.Fired != nil:
			dir = call.Fired.Text
		case evRecord != nil:
			dir = evRecord.Direction
		default:
			return narratorSpec{}, errors.New("the Message has no stored event record")
		}
		spec.history = historyOf(rows)
		spec.eventDir = dir
		if call.Fired != nil && call.Fired.TriggerKey != "" {
			spec.eventTrigger = call.Fired.TriggerKey
		} else if evRecord != nil {
			spec.eventTrigger = evRecord.TriggerKey
		}
		return spec, nil
	case jobspec.CallRetry:
		start, ok := story.StartStateOf(msgs)
		if !ok {
			return narratorSpec{}, errors.New("the Game has no valid start state")
		}
		spec.state = start
		var prior []story.Row
		if len(msgs) > 1 {
			prior = rows[:len(rows)-1]
		}
		spec.history = historyOf(prior)
		spec.savedCount = len(prior)
		switch last.Kind {
		case story.MessageOpeningNarration:
			return spec, nil
		case story.MessageNarration:
			spec.guide = lastActive.GuideDirection
			spec.action = previousInput(prior)
			return spec, nil
		case story.MessageImpersonateInput:
			spec.presetType = preset.Impersonate
			spec.impersonate = true
			spec.callKind = story.CallImpersonate
			spec.action = lastActive.ImpersonateDirection
			return spec, nil
		case story.MessageEventNarration:
			if lastActive.EventRecord == nil {
				return narratorSpec{}, errors.New("the event Narration has no stored event record")
			}
			spec.recRole = failure.Trigger
			spec.callKind = story.CallEvent
			spec.eventDir = lastActive.EventRecord.Direction
			spec.eventTrigger = lastActive.EventRecord.TriggerKey
			return spec, nil
		case story.MessageTypedInput:
			return narratorSpec{}, errors.New("only a Message that the model wrote has a Retry")
		default:
			return narratorSpec{}, errors.New("only a Message that the model wrote has a Retry")
		}
	case jobspec.CallImpersonate:
		spec.presetType = preset.Impersonate
		spec.impersonate = true
		spec.callKind = story.CallImpersonate
		spec.history = historyOf(rows)
		spec.action = call.Action.Text
		spec.meta = jobspec.WriteMeta{Impersonate: call.Action.Text}
		return spec, nil
	case jobspec.CallDraft:
		start, ok := story.StartStateOf(msgs)
		if !ok {
			return narratorSpec{}, errors.New("the Game has no valid start state")
		}
		var prior []story.Row
		if len(msgs) > 1 {
			prior = rows[:len(rows)-1]
		}
		of := story.DraftOfKind(last.Kind)
		spec.state = start
		spec.history = historyOf(prior)
		spec.savedCount = len(prior)
		spec.callKind = story.CallRewrite
		spec.presetType = of.PresetType()
		spec.impersonate = of == story.DraftOfInput
		spec.rewriteOf = of
		spec.currentText = lastActive.Text
		spec.lastMsgID = last.ID
		spec.lastSwipeIdx = last.ActiveSwipeIndex
		return spec, nil
	case jobspec.CallNarration, jobspec.CallQuantifier, jobspec.CallObjectiveCheck, jobspec.CallTrigger, jobspec.CallOptions, jobspec.CallMemory:
		spec.history = historyOf(rows)
		switch call.Action.Kind {
		case jobspec.Typed:
			spec.action = call.Action.Text
			var nextID ident.MessageID = 1
			if len(rows) > 0 {
				nextID = rows[len(rows)-1].ID + 1
			}
			spec.history = append(spec.history, prompt.HistoryMessage{ID: nextID, Role: ports.RoleUser, Text: spec.action})
		case jobspec.Guide:
			spec.guide = call.Action.Text
			spec.meta = jobspec.WriteMeta{Guide: call.Action.Text}
		case jobspec.Continue, jobspec.Impersonate, jobspec.Options:
		}
		return spec, nil
	default:
		spec.history = historyOf(rows)
		return spec, nil
	}
}

func skipNarrator(err error) (jobspec.NarratorResult, error) {
	return jobspec.NarratorResult{Log: jobspec.CallLog{Skip: true}}, err
}

func (m *modelAdapter) Narrator(ctx context.Context, call jobspec.Call) (jobspec.NarratorResult, error) {
	gid := call.Game
	collected, err := m.b.collectPrompt(ctx, call)
	if err != nil {
		return skipNarrator(err)
	}
	spec, conn, narration := collected.spec, collected.conn, collected.narration
	w, chosenPreset := narration.World, narration.Preset
	reserved, cutFloor := collected.reserve(call)
	assembled, err := prompt.AssembleWithCut(narration, prompt.BudgetOf(conn), reserved)
	if err != nil {
		return skipNarrator(toCallError(err))
	}
	var prompted map[world.LoadedEntryKey]bool
	if len(assembled.PromptedEntries) > 0 {
		prompted = make(map[world.LoadedEntryKey]bool, len(assembled.PromptedEntries))
		for _, k := range assembled.PromptedEntries {
			prompted[k] = true
		}
	}
	trackUnprompted := spec.callKind == story.CallNarration || spec.callKind == story.CallEvent
	params := chosenPreset.Parameters.Clone()
	rec, sink := m.newRecorder()
	answer, err := rec.Complete(ctx, calls.Call{
		Role: spec.recRole, Kind: string(spec.callKind), Game: gid, Job: call.JobID,
		Connection: conn, Messages: assembled.Messages, Parts: assembled.Parts, MaxTokens: assembled.MaxTokens,
		Temperature: params.Temperature, TopP: params.TopP, Custom: params.Custom,
		Annotate: func(a calls.Answer, row *story.LLMMessage) {
			if trackUnprompted {
				row.UnpromptedEntries = encodeUnpromptedEntries(w.Lorebook.UnpromptedEntries(w.Characters, a.Text, prompted))
			}
		},
	}, nil)
	if err != nil {
		return jobspec.NarratorResult{Log: sink.log()}, toCallError(err)
	}
	res := jobspec.NarratorResult{Text: answer.Text, Log: sink.log()}
	if strings.TrimSpace(answer.Text) != "" {
		res.Meta = spec.meta
		res.CutFloor = cutFloor
		res.World = w
	}
	return res, nil
}

func agentOn(cfg settings.Settings, agentType string) bool {
	return slices.ContainsFunc(cfg.Agents, func(a settings.Agent) bool { return a.AgentType == agentType && a.Enabled })
}

func skipQuantifier(record jobspec.Record, err error) (jobspec.QuantifierResult, error) {
	return jobspec.QuantifierResult{Log: jobspec.CallLog{Skip: true}}, &jobspec.ReadError{Record: record, Err: err}
}

type quantifierAsk struct {
	preset      preset.Preset
	conn        settings.Connection
	input       quantifier.Input
	state       story.SwipeState
	world       world.World
	persona     world.Persona
	perspective world.Perspective
	tense       world.Tense
	nudges      story.NudgesMode
	events      story.EventsMode
	known       []ident.CharacterID
}

func quantifierResult(
	applied rules.QuantifierResult,
	w world.World,
	persona world.Persona,
	perspective world.Perspective,
	tense world.Tense,
	nudges story.NudgesMode,
	events story.EventsMode,
	log jobspec.CallLog,
) jobspec.QuantifierResult {
	present := make([]string, len(applied.Present))
	for i, id := range applied.Present {
		present[i] = string(id)
	}
	return jobspec.QuantifierResult{
		Room:    ident.RoomID(applied.Destination),
		Present: present,
		State:   stashedReading{result: applied, world: w, persona: persona, perspective: perspective, tense: tense, nudges: nudges, events: events},
		Log:     log,
	}
}

func (m *modelAdapter) askQuantifier(ctx context.Context, call jobspec.Call, ask quantifierAsk) (jobspec.QuantifierResult, error) {
	fallback := func(log jobspec.CallLog) jobspec.QuantifierResult {
		return quantifierResult(rules.Keeping(ask.state), ask.world, ask.persona, ask.perspective, ask.tense, ask.nudges, ask.events, log)
	}
	promptMsgs := ask.input.Messages()
	schema := quantifier.AnswerSchema(ask.known)
	sent := []string{promptMsgs[0].Text, promptMsgs[1].Text}
	if ask.conn.StructuredAnswers {
		sent = append(sent, string(schema.Schema)) // Providers count the schema as prompt.
	}
	maxTokens, err := prompt.ClampedMaxTokens(ask.conn, sent...)
	if err != nil {
		return fallback(jobspec.CallLog{Skip: true}), toCallError(err)
	}
	qParams := ask.preset.Parameters.Clone()
	rec, sink := m.newRecorder()
	parsed, err := calls.CompleteAndRead(ctx, rec, calls.Call{
		Role: failure.Quantifier, Kind: string(story.CallQuantifier), Game: call.Game, Job: call.JobID,
		Connection: ask.conn, Messages: promptMsgs, MaxTokens: maxTokens,
		Temperature: qParams.Temperature, TopP: qParams.TopP, Custom: qParams.Custom,
		Schema: schema,
	}, func(a calls.Answer) (rules.QuantifierResult, error) {
		return quantifier.Read(a.Text, a.StoppedAtLimit, a.RawResponse, ask.known)
	})
	if err != nil {
		return fallback(sink.log()), toCallError(err)
	}
	return quantifierResult(parsed, ask.world, ask.persona, ask.perspective, ask.tense, ask.nudges, ask.events, sink.log()), nil
}

func (m *modelAdapter) Quantifier(ctx context.Context, call jobspec.Call) (jobspec.QuantifierResult, error) {
	gid := call.Game
	g, err := m.b.store.Game(ctx, gid)
	if err != nil {
		return skipQuantifier(jobspec.RecordGame, err)
	}
	cfg, err := m.b.store.Settings(ctx)
	if err != nil {
		return skipQuantifier(jobspec.RecordSettings, err)
	}
	w, err := loadWorld(ctx, m.b.store, g.WorldKey)
	if err != nil {
		return skipQuantifier(jobspec.RecordWorld, err)
	}
	persona, err := loadPersona(ctx, m.b.store, g.PersonaKey)
	if err != nil {
		return skipQuantifier(jobspec.RecordWorld, err)
	}
	// Read the preset and Connection before checking agentOn so missing config still errors when disabled.
	qPresetID := call.Settings.Presets.Quantifier
	qPreset, err := m.b.store.Preset(ctx, qPresetID)
	if err != nil {
		return jobspec.QuantifierResult{Log: jobspec.CallLog{Skip: true}}, presetReadError(qPresetID, err)
	}
	conn, ok := cfg.SlotConnection(preset.Quantifier)
	if !ok {
		return skipQuantifier(jobspec.RecordSettings, errNoConnection)
	}
	msgs, err := m.b.store.Story(ctx, gid)
	if err == nil && len(msgs) == 0 {
		err = errors.New("the Game has no Message")
	}
	if err != nil {
		return skipQuantifier(jobspec.RecordStory, err)
	}
	rows := story.Rows(msgs)
	idx := len(rows) - 1
	if call.Message != 0 {
		for i, r := range rows {
			if r.ID == call.Message {
				idx = i
				break
			}
		}
	}
	latest := rows[idx].Text
	state, ok := activeSwipeState(msgs[idx])
	if !ok {
		return skipQuantifier(jobspec.RecordStartState, errors.New("active swipe index out of range"))
	}
	cardChanges, err := m.b.store.CardChanges(ctx, gid)
	if err != nil {
		return skipQuantifier(jobspec.RecordStory, err)
	}
	playerChanges, err := m.b.store.PlayerChanges(ctx, gid)
	if err != nil {
		return skipQuantifier(jobspec.RecordStory, err)
	}
	overlaid := overlayCards(w.Characters, persona, cardChanges, playerChanges, nil)
	if !agentOn(cfg, "quantifier") {
		return quantifierResult(rules.Keeping(state), w, overlaid.Persona, world.Perspective(call.Settings.Perspective), world.Tense(call.Settings.Tense), call.Settings.Nudges, call.Settings.Events, jobspec.CallLog{Skip: true}), nil
	}
	room, _ := state.Room(w.Map)
	recent := rows[:idx]
	if len(recent) > agentHistoryWindow {
		recent = recent[len(recent)-agentHistoryWindow:]
	}
	added := make([]world.Room, 0, len(state.AddedRooms))
	for _, rm := range state.AddedRooms {
		added = append(added, world.Room{ID: rm.ID, Name: rm.Name, Description: rm.Description, RegionID: rm.RegionID})
	}
	startPremise := ""
	if idx == 0 || (len(recent) > 0 && recent[0].ID == rows[0].ID) {
		startPremise = openingStartPremise(msgs)
	}
	overlaidWorld := w
	overlaidWorld.Characters = overlaid.Characters
	in := quantifier.Input{
		Preset: qPreset, World: overlaidWorld, Persona: overlaid.Persona, Room: room,
		Present: presentChars(overlaidWorld, state.CharactersPresent), AddedRooms: added,
		Recent: recent, Latest: latest, StartPremise: startPremise,
	}
	known := make([]ident.CharacterID, 0, len(w.Characters))
	for _, c := range w.Characters {
		known = append(known, c.ID)
	}
	ask := quantifierAsk{
		preset: qPreset, conn: conn, input: in, state: state, world: w,
		persona: overlaid.Persona, perspective: world.Perspective(call.Settings.Perspective), tense: world.Tense(call.Settings.Tense),
		nudges: call.Settings.Nudges, events: call.Settings.Events, known: known,
	}
	return m.askQuantifier(ctx, call, ask)
}

func (m *modelAdapter) Draft(ctx context.Context, call jobspec.Call) (jobspec.NarratorResult, error) {
	gid := call.Game
	collected, err := m.b.collectPrompt(ctx, call)
	if err != nil {
		return skipNarrator(err)
	}
	conn, chosenPreset := collected.conn, collected.narration.Preset
	reserved, _ := collected.reserve(call)
	assembled, err := prompt.AssembleWithCut(collected.narration, prompt.BudgetOf(conn), reserved)
	if err != nil {
		return skipNarrator(toCallError(err))
	}
	params := chosenPreset.Parameters.Clone()
	rec, sink := m.newRecorder()
	answer, err := rec.Complete(ctx, calls.Call{
		Role: failure.Narrator, Kind: string(story.CallRewrite), Game: gid, Job: call.JobID,
		Connection: conn, Messages: assembled.Messages, Parts: assembled.Parts, MaxTokens: assembled.MaxTokens,
		Temperature: params.Temperature, TopP: params.TopP, Custom: params.Custom,
	}, nil)
	if err != nil {
		return jobspec.NarratorResult{Log: sink.log()}, toCallError(err)
	}
	return jobspec.NarratorResult{Text: answer.Text, Log: sink.log()}, nil
}

func skipOptions(err error) (jobspec.OptionsResult, error) {
	return jobspec.OptionsResult{Log: jobspec.CallLog{Skip: true}}, err
}

func (m *modelAdapter) Options(ctx context.Context, call jobspec.Call) (jobspec.OptionsResult, error) {
	gid := call.Game
	g, err := m.b.store.Game(ctx, gid)
	if err != nil {
		return skipOptions(&jobspec.ReadError{Record: jobspec.RecordGame, Err: err})
	}
	cfg, err := m.b.store.Settings(ctx)
	if err != nil {
		return skipOptions(&jobspec.ReadError{Record: jobspec.RecordSettings, Err: err})
	}
	optPresetID := call.Settings.Presets.Options
	optPreset, err := m.b.store.Preset(ctx, optPresetID)
	if err != nil {
		return skipOptions(presetReadError(optPresetID, err))
	}
	conn, ok := cfg.SlotConnection(preset.Options)
	if !ok {
		return skipOptions(&jobspec.ReadError{
			Record: jobspec.RecordSettings,
			Err:    fmt.Errorf("the options connection %q is not in the list of connections", cfg.Slots.Options),
		})
	}
	if !agentOn(cfg, "options") {
		return skipOptions(jobspec.ErrNoOptionsAgent)
	}
	w, err := loadWorld(ctx, m.b.store, g.WorldKey)
	if err != nil {
		return skipOptions(&jobspec.ReadError{Record: jobspec.RecordWorld, Err: err})
	}
	msgs, err := m.b.store.Story(ctx, gid)
	if err != nil || len(msgs) == 0 {
		if err == nil {
			err = errors.New("the Game has no Message")
		}
		return skipOptions(&jobspec.ReadError{Record: jobspec.RecordStory, Err: err})
	}
	view, err := m.readStoryView(ctx, g, call.Settings, w, msgs)
	if err != nil {
		return skipOptions(err)
	}
	direction := ""
	if call.Action.Kind == jobspec.Options {
		direction = call.Action.Text
	}
	count := options.Count(optPreset)
	narration := view.narration()
	narration.Options = &prompt.Options{Direction: direction, Count: count}
	narration.Preset = optPreset
	assembled, err := view.assemble(narration, conn)
	if err != nil {
		return skipOptions(toCallError(err))
	}
	optParams := optPreset.Parameters.Clone()
	rec, sink := m.newRecorder()
	items, err := calls.CompleteAndRead(ctx, rec, calls.Call{
		Role: failure.Options, Kind: string(story.CallOptions), Game: gid, Job: call.JobID,
		Connection: conn, Messages: assembled.Messages, Parts: assembled.Parts, MaxTokens: assembled.MaxTokens,
		Temperature: optParams.Temperature, TopP: optParams.TopP, Custom: optParams.Custom,
	}, func(a calls.Answer) ([]string, error) {
		return options.Read(a.Text, a.StoppedAtLimit, a.RawResponse, count)
	})
	if err != nil {
		return jobspec.OptionsResult{Log: sink.log()}, toCallError(err)
	}
	return jobspec.OptionsResult{Items: items, Log: sink.log()}, nil
}

func (m *modelAdapter) Trigger(ctx context.Context, call jobspec.Call) (jobspec.TriggerResult, error) {
	skip := jobspec.TriggerResult{Log: jobspec.CallLog{Skip: true}}
	stashed, ok := call.Reading.State.(stashedReading)
	if !ok {
		return skip, nil
	}
	gid, mid := call.Game, call.Message
	msgs, err := m.b.store.Story(ctx, gid)
	if err != nil {
		return skip, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	var current story.SwipeState
	var msgKind story.MessageKind
	found := false
	for _, msg := range msgs {
		if msg.ID == mid {
			state, valid := activeSwipeState(msg)
			if !valid {
				return skip, nil
			}
			current = state
			msgKind = msg.Kind
			found = true
			break
		}
	}
	if !found {
		return skip, nil
	}
	outcome, err := rules.Apply(rulesKindOf(msgKind), current, stashed.result, call.Reading.Done, "", stashed.world, stashed.persona, stashed.perspective, stashed.tense, stashed.nudges, stashed.events, mid, resolveCutFloor(call.CutFloor, mid))
	if err != nil || outcome.Fired == nil {
		return skip, nil //nolint:nilerr // SaveQuantifierResult reports contradictions without moving RoleTrigger health
	}
	skip.Fired = &jobspec.Fired{Text: outcome.Fired.Direction}
	return skip, nil
}

func rulesKindOf(k story.MessageKind) rules.Kind {
	switch k {
	case story.MessageImpersonateInput:
		return rules.KindImpersonate
	case story.MessageEventNarration:
		return rules.KindEvent
	case story.MessageOpeningNarration, story.MessageTypedInput, story.MessageNarration:
		return rules.KindNarration
	default:
		return rules.KindNarration
	}
}

func chatRoleOf(k story.MessageKind) ports.ChatRole {
	if story.IsNarrationKind(k) {
		return ports.RoleAssistant
	}
	return ports.RoleUser
}

func presentChars(w world.World, ids []ident.CharacterID) []world.Character {
	var out []world.Character
	for _, id := range ids {
		if c, ok := w.Character(id); ok {
			out = append(out, c)
		}
	}
	return out
}

func toCallError(err error) *jobspec.CallError {
	var missing *ports.MissingKeyError
	if errors.As(err, &missing) {
		return &jobspec.CallError{
			Failure: jobspec.CallMissingKey, Detail: missing.Detail,
			Connection: missing.Connection, EnvVar: missing.EnvVar,
		}
	}
	var overflow *prompt.OverflowError
	if errors.As(err, &overflow) {
		return &jobspec.CallError{Failure: jobspec.CallPromptTooLong, Detail: err.Error()}
	}
	var model *ports.ModelError
	if !errors.As(err, &model) {
		return &jobspec.CallError{Failure: jobspec.CallOther, Detail: err.Error()}
	}
	ce := &jobspec.CallError{
		Status:    model.Status,
		Transient: calls.IsTransientFailure(err),
		Detail:    "LLM error: " + model.Error(),
	}
	switch model.Kind {
	case ports.ErrHTTP:
		if model.DemoLimit {
			ce.Failure = jobspec.CallDemoLimitReached
			return ce
		}
		switch model.Status {
		case 401, 403:
			ce.Failure = jobspec.CallKeyRefused
		case 402:
			ce.Failure = jobspec.CallNoCredit
		case 429:
			ce.Failure = jobspec.CallRateLimited
		default:
			ce.Failure = jobspec.CallOther
		}
	case ports.ErrTimeout:
		ce.Failure = jobspec.CallTimedOut
	case ports.ErrEmpty:
		ce.Failure = jobspec.CallEmpty
	case ports.ErrParse:
		ce.Failure = jobspec.CallUnreadable
	case ports.ErrBudgetSpent:
		ce.Failure = jobspec.CallBudgetSpent
	case ports.ErrTooLong:
		ce.Failure = jobspec.CallTooLong
	case ports.ErrNetwork:
		ce.Failure = jobspec.CallOther
	default:
		ce.Failure = jobspec.CallOther
	}
	return ce
}

func dueNudgeTexts(state story.SwipeState, w world.World, mode story.NudgesMode) []string {
	triggers := rules.DueNudges(state, w, mode)
	if len(triggers) == 0 {
		return nil
	}
	out := make([]string, len(triggers))
	for i, tr := range triggers {
		out[i] = tr.Nudge
	}
	return out
}
