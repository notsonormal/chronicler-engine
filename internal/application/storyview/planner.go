package storyview

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type NextStepPlan struct {
	NeedsStandIn bool
	Kinds        []preset.Type
}

func PlanNextStep(lastKind story.MessageKind) NextStepPlan {
	// After an Input, only the Narration can come next. Otherwise the next one answers a new
	// Player Input, which the Stand-in Input stands for, or an Impersonate writes it.
	standIn := lastKind != story.MessageTypedInput && lastKind != story.MessageImpersonateInput
	kinds := []preset.Type{preset.System}
	if standIn {
		kinds = append(kinds, preset.Impersonate)
	}
	return NextStepPlan{NeedsStandIn: standIn, Kinds: kinds}
}

func StandInActionText() string {
	return strings.Repeat("x", prompt.StandInInputTokens*4)
}

type CutCandidate struct {
	Kind        preset.Type
	Preset      preset.Preset
	Connection  settings.Connection
	Impersonate bool
	Action      string
	UseStandIn  bool
}

type CutInput struct {
	GameID        ident.GameID
	GameSettings  jobspec.Settings
	World         world.World
	Persona       world.Persona
	Room          world.Room
	State         story.SwipeState
	Outline       []story.OutlineRow
	MemoryEntries []story.MemoryEntry
	CardChanges   []story.CardChange
	PlayerChanges []story.PlayerChange
	LoadedEntries *story.LoadedEntries
}

type CutCandidateResult struct {
	Candidate   CutCandidate
	Budget      prompt.Budget
	Narration   prompt.Narration
	Reserved    prompt.ReservedCut
	FirstKeptID *ident.MessageID
}

type WindowedCutPlan struct {
	Rows         []story.Row
	WindowStart  int
	StartPremise string
	History      []prompt.HistoryMessage
	Results      []CutCandidateResult
}

func SettingsSnapshotOf(g story.Game) jobspec.Settings {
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

func LoadWorld(ctx context.Context, st ports.Store, key ident.WorldKey) (world.World, error) {
	w, err := st.World(ctx, key)
	if err != nil {
		return world.World{}, err
	}
	chars, err := st.Characters(ctx, key)
	if err != nil {
		return world.World{}, err
	}
	w.Characters = chars
	return w, nil
}

func LoadStoryAnnotations(ctx context.Context, st ports.Store, gid ident.GameID) ([]story.MemoryEntry, []story.CardChange, []story.PlayerChange, error) {
	mem, err := st.MemoryEntries(ctx, gid)
	if err != nil {
		return nil, nil, nil, err
	}
	cards, err := st.CardChanges(ctx, gid)
	if err != nil {
		return nil, nil, nil, err
	}
	players, err := st.PlayerChanges(ctx, gid)
	if err != nil {
		return nil, nil, nil, err
	}
	return mem, cards, players, nil
}

func PresetReadError(id ident.PresetID, err error) error {
	return &jobspec.ReadError{
		Record: jobspec.Record("preset " + string(id)),
		Err:    fmt.Errorf("the preset %s is not in the library: %w", id, err),
	}
}

func RowsFromOutline(outline []story.OutlineRow) []story.Row {
	rows := make([]story.Row, len(outline))
	for i, o := range outline {
		var eventHeader string
		if o.Kind == story.MessageEventNarration && o.EventRecord != nil {
			eventHeader = o.EventRecord.Name
		}
		rows[i] = story.Row{
			ID:               o.ID,
			Kind:             o.Kind,
			EventHeader:      eventHeader,
			State:            o.State,
			ActiveSwipeIndex: o.ActiveSwipeIndex,
		}
	}
	return rows
}

func chatRoleOf(k story.MessageKind) ports.ChatRole {
	if story.IsNarrationKind(k) {
		return ports.RoleAssistant
	}
	return ports.RoleUser
}

func stubHistoryFromOutline(outline []story.OutlineRow) []prompt.HistoryMessage {
	history := make([]prompt.HistoryMessage, len(outline))
	for i, o := range outline {
		history[i] = prompt.HistoryMessage{
			ID:    o.ID,
			Role:  chatRoleOf(o.Kind),
			Runes: o.TextRunes,
		}
	}
	return history
}

func PresentChars(w world.World, ids []ident.CharacterID) []world.Character {
	var out []world.Character
	for _, id := range ids {
		if c, ok := w.Character(id); ok {
			out = append(out, c)
		}
	}
	return out
}

func TriggerByKey(triggers []world.Trigger, key ident.TriggerKey) (world.Trigger, bool) {
	for _, tr := range triggers {
		if tr.Key == key {
			return tr, true
		}
	}
	return world.Trigger{}, false
}

func DueNudgeTexts(state story.SwipeState, w world.World, mode story.NudgesMode) []string {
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

func OpeningStartPremise(msgs []story.Message) string {
	if len(msgs) == 0 {
		return ""
	}
	open := msgs[0]
	if open.ActiveSwipeIndex < 0 || open.ActiveSwipeIndex >= len(open.Swipes) {
		return ""
	}
	return open.Swipes[open.ActiveSwipeIndex].StartPremise
}

type NarrationInput struct {
	GameSettings  jobspec.Settings
	World         world.World
	Persona       world.Persona
	Room          world.Room
	State         story.SwipeState
	StartPremise  string
	History       []prompt.HistoryMessage
	MemoryEntries []story.MemoryEntry
	CardChanges   []story.CardChange
	PlayerChanges []story.PlayerChange
	LoadedEntries *story.LoadedEntries
	Event         *prompt.Event
}

func (in NarrationInput) Build() prompt.Narration {
	loaded := in.State.LoadedEntries
	if in.LoadedEntries != nil {
		loaded = *in.LoadedEntries
	}
	return prompt.Narration{
		World:                   in.World,
		Persona:                 in.Persona,
		Perspective:             in.GameSettings.Perspective,
		Tense:                   in.GameSettings.Tense,
		Room:                    in.Room,
		Present:                 PresentChars(in.World, in.State.CharactersPresent),
		StartPremise:            in.StartPremise,
		History:                 in.History,
		AuthorsNote:             in.GameSettings.AuthorsNote,
		ObjectiveProgress:       in.State.Objectives,
		Nudges:                  DueNudgeTexts(in.State, in.World, in.GameSettings.Nudges),
		MemoryEntries:           in.MemoryEntries,
		CardChanges:             in.CardChanges,
		PlayerChanges:           in.PlayerChanges,
		LoadedEntries:           loaded,
		HeldByRepeatingTriggers: in.State.HeldByRepeatingTriggers,
		Event:                   in.Event,
	}
}

func (in CutInput) baseNarration(startPremise string, history []prompt.HistoryMessage) prompt.Narration {
	return NarrationInput{
		GameSettings:  in.GameSettings,
		World:         in.World,
		Persona:       in.Persona,
		Room:          in.Room,
		State:         in.State,
		StartPremise:  startPremise,
		History:       history,
		MemoryEntries: in.MemoryEntries,
		CardChanges:   in.CardChanges,
		PlayerChanges: in.PlayerChanges,
		LoadedEntries: in.LoadedEntries,
	}.Build()
}

func applyCandidateAction(n prompt.Narration, cand CutCandidate, lastID ident.MessageID) prompt.Narration {
	action := cand.Action
	if cand.UseStandIn && action == "" {
		action = StandInActionText()
	}
	n.Impersonate = cand.Impersonate
	n.Preset = cand.Preset
	n.Action = action
	if action != "" {
		n.History = append(slices.Clip(n.History), prompt.HistoryMessage{
			ID:   lastID + 1,
			Role: ports.RoleUser,
			Text: action,
		})
	}
	return n
}

// Loads opening and [windowStart..end] in full, leaving [1..windowStart-1] as outline stubs (0-based).
func LoadWindowedRows(
	ctx context.Context,
	store ports.Store,
	gid ident.GameID,
	outline []story.OutlineRow,
	windowStart int,
) ([]story.Row, []prompt.HistoryMessage, string, int, error) {
	if len(outline) == 0 {
		return nil, nil, "", 0, nil
	}
	openWin, err := store.StoryWindow(ctx, gid, ports.StoryWindowQuery{FromID: outline[0].ID, Limit: 1})
	if err != nil {
		return nil, nil, "", 0, err
	}
	return loadWindowedRowsWithOpening(ctx, store, gid, outline, openWin.Messages, windowStart)
}

func loadWindowedRowsWithOpening(
	ctx context.Context,
	store ports.Store,
	gid ident.GameID,
	outline []story.OutlineRow,
	openingMsgs []story.Message,
	windowStart int,
) ([]story.Row, []prompt.HistoryMessage, string, int, error) {
	if len(outline) == 0 {
		return nil, nil, "", 0, nil
	}
	windowStart = max(0, min(windowStart, len(outline)))
	rows := RowsFromOutline(outline)
	history := stubHistoryFromOutline(outline)
	idToIdx := make(map[ident.MessageID]int, len(outline))
	for i, o := range outline {
		idToIdx[o.ID] = i
	}

	applyLoaded := func(msgs []story.Message) {
		loadedRows := story.Rows(msgs)
		for i, m := range msgs {
			idx, ok := idToIdx[m.ID]
			if !ok {
				continue
			}
			rows[idx] = loadedRows[i]
			history[idx] = prompt.HistoryMessage{
				ID:   loadedRows[i].ID,
				Role: chatRoleOf(loadedRows[i].Kind),
				Text: loadedRows[i].Text,
			}
		}
	}

	startPremise := OpeningStartPremise(openingMsgs)
	applyLoaded(openingMsgs)

	tailStart := max(windowStart, 1)
	if tailStart < len(outline) {
		tailWin, err := store.StoryWindow(ctx, gid, ports.StoryWindowQuery{FromID: outline[tailStart].ID})
		if err != nil {
			return nil, nil, "", 0, err
		}
		applyLoaded(tailWin.Messages)
	}
	return rows, history, startPremise, windowStart, nil
}

// PlanWindowedCuts computes exact narrator History cuts across candidates without calling Store.Story.
func PlanWindowedCuts(
	ctx context.Context,
	store ports.Store,
	in CutInput,
	candidates []CutCandidate,
) (WindowedCutPlan, error) {
	if len(in.Outline) == 0 {
		return WindowedCutPlan{}, errors.New("the Game has no Message")
	}
	if len(candidates) == 0 {
		return WindowedCutPlan{}, errors.New("storyview: at least one cut candidate is required")
	}
	// Load the opening Message before computing LowerBoundKeptFrom so StartPremise is
	// identical between the lower-bound pass and ReserveCut.
	openWin, err := store.StoryWindow(ctx, in.GameID, ports.StoryWindowQuery{FromID: in.Outline[0].ID, Limit: 1})
	if err != nil {
		return WindowedCutPlan{}, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	startPremise := OpeningStartPremise(openWin.Messages)

	lastID := in.Outline[len(in.Outline)-1].ID
	stubHistory := stubHistoryFromOutline(in.Outline)
	if len(openWin.Messages) > 0 {
		openRow := story.Rows(openWin.Messages)[0]
		stubHistory[0] = prompt.HistoryMessage{
			ID:   openRow.ID,
			Role: chatRoleOf(openRow.Kind),
			Text: openRow.Text,
		}
	}
	stubBase := in.baseNarration(startPremise, stubHistory)

	minKept := len(in.Outline)
	for _, cand := range candidates {
		candNarration := applyCandidateAction(stubBase, cand, lastID)
		lb := prompt.LowerBoundKeptFrom(candNarration, prompt.BudgetOf(cand.Connection))
		if lb < minKept {
			minKept = lb
		}
	}

	rows, history, startPremise, windowStart, err := loadWindowedRowsWithOpening(ctx, store, in.GameID, in.Outline, openWin.Messages, minKept)
	if err != nil {
		return WindowedCutPlan{}, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}

	plan := WindowedCutPlan{
		Rows:         rows,
		WindowStart:  windowStart,
		StartPremise: startPremise,
		History:      history,
	}
	runCandidates := func() []CutCandidateResult {
		base := in.baseNarration(startPremise, plan.History)
		results := make([]CutCandidateResult, len(candidates))
		for i, cand := range candidates {
			budget := prompt.BudgetOf(cand.Connection)
			narration := applyCandidateAction(base, cand, lastID)
			reserved := prompt.ReserveCut(narration, budget)
			var firstKeptID *ident.MessageID
			if k := reserved.Cut().KeptFrom(); k < len(narration.History) {
				id := narration.History[k].ID
				firstKeptID = &id
			}
			results[i] = CutCandidateResult{
				Candidate:   cand,
				Budget:      budget,
				Narration:   narration,
				Reserved:    reserved,
				FirstKeptID: firstKeptID,
			}
		}
		return results
	}

	plan.Results = runCandidates()
	earliestKept := plan.WindowStart
	for _, res := range plan.Results {
		if k := res.Reserved.Cut().KeptFrom(); k < earliestKept {
			earliestKept = k
		}
	}
	if earliestKept < plan.WindowStart {
		if err := plan.EnsureRowsFrom(ctx, store, in.GameID, earliestKept); err != nil {
			return WindowedCutPlan{}, err
		}
		plan.Results = runCandidates()
	}
	return plan, nil
}

// Loads [fromIdx, WindowStart) so callers inspecting dropped Messages have full row and History text.
func (p *WindowedCutPlan) EnsureRowsFrom(ctx context.Context, store ports.Store, gid ident.GameID, fromIdx int) error {
	if len(p.Rows) == 0 {
		return nil
	}
	fromIdx = max(0, fromIdx)
	if fromIdx == 0 {
		fromIdx = 1
	}
	if fromIdx >= p.WindowStart {
		return nil
	}
	query := ports.StoryWindowQuery{FromID: p.Rows[fromIdx].ID}
	if p.WindowStart < len(p.Rows) {
		query.BeforeID = p.Rows[p.WindowStart].ID
	}
	win, err := store.StoryWindow(ctx, gid, query)
	if err != nil {
		return &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	idToIdx := make(map[ident.MessageID]int, p.WindowStart-fromIdx)
	for i := fromIdx; i < p.WindowStart && i < len(p.Rows); i++ {
		idToIdx[p.Rows[i].ID] = i
	}
	loadedRows := story.Rows(win.Messages)
	for i, m := range win.Messages {
		idx, ok := idToIdx[m.ID]
		if !ok {
			continue
		}
		p.Rows[idx] = loadedRows[i]
		hm := prompt.HistoryMessage{
			ID:   loadedRows[i].ID,
			Role: chatRoleOf(loadedRows[i].Kind),
			Text: loadedRows[i].Text,
		}
		p.History[idx] = hm
		for ri := range p.Results {
			if idx < len(p.Results[ri].Narration.History) {
				p.Results[ri].Narration.History[idx] = hm
			}
		}
	}
	p.WindowStart = fromIdx
	return nil
}
