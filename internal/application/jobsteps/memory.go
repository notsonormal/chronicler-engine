package jobsteps

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/memory"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func (b *Steps) StoryMemory() jobspec.StoryMemory { return &storyMemoryAdapter{b: b} }

type cutState struct {
	reserved prompt.ReservedCut
	cutFloor jobspec.CutFloor
	chunks   []story.LeavingMessages
}

type writeAheadState struct {
	firstKept *ident.MessageID
	chunks    []story.LeavingMessages
}

type memoryWriterPlan struct {
	input  memory.Input
	conn   settings.Connection
	landAt *jobspec.MemoryTarget
}

func memoryWriterInput(w world.World, prev *story.MemoryEntry, chars []world.Character, per world.Persona, startPremise string, leaving story.LeavingMessages) memory.Input {
	return memory.Input{
		PreviousEntry: prev,
		Characters:    chars,
		Persona:       per,
		StoryFrame:    w.StoryFrame,
		WritingStyle:  w.WritingStyle,
		StartPremise:  startPremise,
		Leaving:       leaving,
	}
}

func leavingStartPremise(rows []story.Row, startPremise string, leaving story.LeavingMessages) string {
	if startPremise == "" || len(rows) == 0 || leaving.Oldest() != rows[0].ID {
		return ""
	}
	return startPremise
}

type storyMemoryAdapter struct{ b *Steps }

// WriteAheadDue reports whether a write-ahead check should run after a Job saves text.
// A Job with no failure always inspects the next planned cut after save because the Narration
// text size is unknown at accept time.
func (s *storyMemoryAdapter) WriteAheadDue(context.Context, jobspec.GameID, jobspec.Story, int, int, jobspec.Settings) (bool, error) {
	return true, nil
}

// Cut plans the next uncovered story-memory chunk dropped by call's reserved cut.
func (s *storyMemoryAdapter) Cut(ctx context.Context, call jobspec.Call, _ jobspec.Story) (jobspec.MemoryPlan, error) {
	collected, err := s.b.collectPrompt(ctx, call)
	if err != nil {
		return jobspec.MemoryPlan{}, err
	}
	spec, cfg, narration := collected.spec, collected.cfg, collected.narration
	w, persona, allMem, allChanges := narration.World, narration.Persona, narration.MemoryEntries, narration.CardChanges
	var landAt *jobspec.MemoryTarget
	if call.Kind == jobspec.CallDraft {
		landAt = &jobspec.MemoryTarget{Message: spec.lastMsgID, SwipeIndex: spec.lastSwipeIdx}
	}
	reserved, cutFloor := collected.reserve(call)
	pinnedState, pinned := call.MemoryState.(cutState)
	leavingCalls := pinnedState.chunks
	if !pinned {
		savedRows := collected.rows[:spec.savedCount]
		leavingCalls = story.WriterCalls(savedRows, reserved.EntryTokens()[:spec.savedCount], reserved.Cut(), allMem, prompt.MemoryWriterCallTokens)
	}
	state := cutState{reserved: reserved, cutFloor: cutFloor}
	if len(leavingCalls) == 0 {
		return jobspec.MemoryPlan{State: state}, nil
	}
	memConn, ok := cfg.SlotConnection(preset.System)
	if !ok {
		return jobspec.MemoryPlan{State: state}, nil
	}
	var firstKept *ident.MessageID
	if k := reserved.Cut().KeptFrom(); k < len(spec.history) {
		id := spec.history[k].ID
		firstKept = &id
	}
	initialChanges := story.CardChangesShownBefore(allChanges, firstKept)
	chars, per, _ := story.ApplyCardChanges(w.Characters, persona, initialChanges)
	var prev *story.MemoryEntry
	if len(allMem) > 0 {
		last := allMem[len(allMem)-1]
		prev = &last
	}
	leaving := leavingCalls[0]
	state.chunks = leavingCalls[1:]
	return jobspec.MemoryPlan{
		Due:      true,
		Messages: messageIDsOf(leaving),
		State:    state,
		Writer: memoryWriterPlan{
			input:  memoryWriterInput(w, prev, chars, per, leavingStartPremise(collected.rows, narration.StartPremise, leaving), leaving),
			conn:   memConn,
			landAt: landAt,
		},
	}, nil
}

// WriteAhead plans the next uncovered chunk that the next Narration or Impersonate call
// would drop, using the Stand-in Input for a new Player Input.
func (s *storyMemoryAdapter) WriteAhead(ctx context.Context, call jobspec.Call, _ jobspec.Story) (jobspec.MemoryPlan, error) {
	gid := call.Game
	g, err := s.b.store.Game(ctx, gid)
	if err != nil {
		return jobspec.MemoryPlan{}, err
	}
	cfg, err := s.b.store.Settings(ctx)
	if err != nil {
		return jobspec.MemoryPlan{}, err
	}
	w, err := loadWorld(ctx, s.b.store, g.WorldKey)
	if err != nil {
		return jobspec.MemoryPlan{}, err
	}
	persona, err := s.b.store.Persona(ctx, g.PersonaKey)
	if err != nil {
		return jobspec.MemoryPlan{}, err
	}
	msgs, err := s.b.store.Story(ctx, gid)
	if err != nil || len(msgs) == 0 {
		if err == nil {
			err = errors.New("the Game has no Message")
		}
		return jobspec.MemoryPlan{}, err
	}
	last := msgs[len(msgs)-1]
	state, ok := activeSwipeState(last)
	if !ok {
		return jobspec.MemoryPlan{}, errors.New("active swipe index out of range")
	}
	room, ok := state.Room(w.Map)
	if !ok {
		return jobspec.MemoryPlan{}, fmt.Errorf("%s: %w", state.CurrentRoomID, jobspec.ErrNoRoom)
	}
	rows := story.Rows(msgs)
	memEntries, err := s.b.store.MemoryEntries(ctx, gid)
	if err != nil {
		return jobspec.MemoryPlan{}, err
	}
	cardChanges, err := s.b.store.CardChanges(ctx, gid)
	if err != nil {
		return jobspec.MemoryPlan{}, err
	}
	var firstKept *ident.MessageID
	var leavingCalls []story.LeavingMessages
	startPremise := openingStartPremise(msgs)
	if ws, pinned := call.MemoryState.(writeAheadState); pinned {
		firstKept = ws.firstKept
		leavingCalls = ws.chunks
	} else {
		view := storyView{
			world: w, persona: persona, settings: call.Settings, room: room, state: state,
			startPremise: startPremise,
			history:      historyOf(rows), memory: memEntries, cards: cardChanges,
		}
		reserved, fk, found, err := planWriteAheadCut(ctx, s.b.store, cfg, view, last)
		if err != nil {
			return jobspec.MemoryPlan{}, err
		}
		if !found {
			return jobspec.MemoryPlan{}, nil
		}
		firstKept = fk
		leavingCalls = story.WriterCalls(rows, reserved.EntryTokens()[:len(rows)], reserved.Cut(), memEntries, prompt.MemoryWriterCallTokens)
	}
	if len(leavingCalls) == 0 {
		return jobspec.MemoryPlan{}, nil
	}
	memConn, ok := cfg.SlotConnection(preset.System)
	if !ok {
		return jobspec.MemoryPlan{}, nil
	}
	initialChanges := story.CardChangesShownBefore(cardChanges, firstKept)
	chars, per, _ := story.ApplyCardChanges(w.Characters, persona, initialChanges)
	var prev *story.MemoryEntry
	if len(memEntries) > 0 {
		entry := memEntries[len(memEntries)-1]
		prev = &entry
	}
	leaving := leavingCalls[0]
	landAt := &jobspec.MemoryTarget{Message: last.ID, SwipeIndex: last.ActiveSwipeIndex}
	return jobspec.MemoryPlan{
		Due:      true,
		Messages: messageIDsOf(leaving),
		State:    writeAheadState{firstKept: firstKept, chunks: leavingCalls[1:]},
		Writer: memoryWriterPlan{
			input:  memoryWriterInput(w, prev, chars, per, leavingStartPremise(rows, startPremise, leaving), leaving),
			conn:   memConn,
			landAt: landAt,
		},
	}, nil
}

// planWriteAheadCut plans the cut of the calls that can come next and gives the one that keeps
// the least history.
func planWriteAheadCut(
	ctx context.Context,
	store ports.Store,
	cfg settings.Settings,
	view storyView,
	last story.Message,
) (prompt.ReservedCut, *ident.MessageID, bool, error) {
	// After an Input, only the Narration can come next. Otherwise the next one answers a new
	// Player Input, which the Stand-in Input stands for, or an Impersonate writes it.
	kinds := []preset.Type{preset.System}
	standIn := last.Kind != story.MessageTypedInput && last.Kind != story.MessageImpersonateInput
	if standIn {
		kinds = append(kinds, preset.Impersonate)
	}
	var best prompt.ReservedCut
	var bestFirstKept *ident.MessageID
	found := false
	for _, kind := range kinds {
		p, err := store.Preset(ctx, view.settings.Presets.Preset(kind))
		if err != nil {
			return prompt.ReservedCut{}, nil, false, err
		}
		conn, ok := cfg.SlotConnection(kind)
		if !ok {
			return prompt.ReservedCut{}, nil, false, errNoConnection
		}
		narration := view.narration()
		narration.Impersonate, narration.Preset = kind == preset.Impersonate, p
		if standIn && kind == preset.System {
			narration.Action = strings.Repeat("x", prompt.StandInInputTokens*4)
			narration.History = append(slices.Clip(view.history), prompt.HistoryMessage{
				ID: last.ID + 1, Role: ports.RoleUser, Text: narration.Action,
			})
		}
		res := prompt.ReserveCut(narration, prompt.BudgetOf(conn))
		if !found || res.Cut().KeptFrom() > best.Cut().KeptFrom() {
			best = res
			if k := res.Cut().KeptFrom(); k < len(narration.History) {
				id := narration.History[k].ID
				bestFirstKept = &id
			} else {
				bestFirstKept = nil
			}
			found = true
		}
	}
	return best, bestFirstKept, found, nil
}

func (m *modelAdapter) MemoryWriter(ctx context.Context, call jobspec.Call) (jobspec.MemoryWriteResult, error) {
	plan, ok := call.Writer.(memoryWriterPlan)
	if !ok {
		return jobspec.MemoryWriteResult{Log: jobspec.CallLog{Skip: true}}, &jobspec.CallError{Failure: jobspec.CallOther, Detail: "no story memory plan"}
	}
	rec, sink := m.newRecorder()
	writer := memory.New(rec, m.b.log)
	write, err := writer.RunAttempt(ctx, call.Game, plan.conn, plan.input, call.FinalAttempt)
	if err != nil {
		return jobspec.MemoryWriteResult{Log: sink.log()}, toCallError(err)
	}
	return jobspec.MemoryWriteResult{
		Chunk: jobspec.MemoryChunk{
			Entries:     write.Entries,
			CardChanges: write.CardChanges,
			LandAt:      plan.landAt,
		},
		Log: sink.log(),
	}, nil
}

func flattenStagedMemory(chunks []jobspec.MemoryChunk) ([]story.NewMemoryEntry, []story.NewCardChange) {
	var entries []story.NewMemoryEntry
	var changes []story.NewCardChange
	for _, chunk := range chunks {
		basePos := len(entries)
		for i, e := range chunk.Entries {
			e.Position = basePos + i
			entries = append(entries, e)
		}
		changes = append(changes, chunk.CardChanges...)
	}
	return entries, changes
}

func messageIDsOf(leaving story.LeavingMessages) []jobspec.MessageID {
	rows := leaving.Rows()
	ids := make([]jobspec.MessageID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	return ids
}

func (b *Steps) loadRewriteBlock(ctx context.Context, gid ident.GameID, spec narratorSpec) (prompt.Rewrite, error) {
	chats, err := b.store.RewriteChats(ctx, gid)
	if err != nil {
		return prompt.Rewrite{}, err
	}
	return prompt.Rewrite{
		Of:          spec.rewriteOf,
		CurrentText: spec.currentText,
		Chat:        chats[spec.lastMsgID].SoFar(),
	}, nil
}

func memoryEntriesBefore(entries []story.MemoryEntry, before *ident.MessageID) []story.MemoryEntry {
	if before == nil {
		return entries
	}
	var out []story.MemoryEntry
	for _, e := range entries {
		if e.OwningMessageID < *before {
			out = append(out, e)
		}
	}
	return out
}

func cardChangesBefore(changes []story.CardChange, before *ident.MessageID) []story.CardChange {
	if before == nil {
		return changes
	}
	var out []story.CardChange
	for _, c := range changes {
		if c.OwningMessageID == nil || *c.OwningMessageID < *before {
			out = append(out, c)
		}
	}
	return out
}

func appendMemoryEntries(existing []story.MemoryEntry, staged []story.NewMemoryEntry) []story.MemoryEntry {
	if len(staged) == 0 {
		return existing
	}
	out := append([]story.MemoryEntry(nil), existing...)
	for _, e := range staged {
		out = append(out, story.MemoryEntry{
			FirstMessageID: e.FirstMessageID,
			LastMessageID:  e.LastMessageID,
			StoryTime:      e.StoryTime,
			Place:          e.Place,
			TookPart:       e.TookPart,
			Others:         e.Others,
			WhatHappened:   e.WhatHappened,
			Position:       e.Position,
		})
	}
	return out
}

func appendCardChanges(existing []story.CardChange, staged []story.NewCardChange) []story.CardChange {
	if len(staged) == 0 {
		return existing
	}
	out := append([]story.CardChange(nil), existing...)
	for _, c := range staged {
		out = append(out, story.CardChange{
			Origin:          c.Origin,
			SourceMessageID: c.SourceMessageID,
			TargetKind:      c.TargetKind,
			TargetID:        c.TargetID,
			TargetName:      c.TargetName,
			Field:           c.Field,
			PartnerKind:     c.PartnerKind,
			PartnerID:       c.PartnerID,
			PartnerName:     c.PartnerName,
			ReplacedText:    c.ReplacedText,
			NewText:         c.NewText,
		})
	}
	return out
}

func encodeUnpromptedEntries(entries []world.UnpromptedEntry) []string {
	if len(entries) == 0 {
		return nil
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		raw, err := json.Marshal(struct {
			Kind string `json:"kind"`
			Key  string `json:"key"`
			Name string `json:"name"`
		}{Kind: string(e.Kind), Key: e.Key, Name: e.Name})
		if err == nil {
			out = append(out, string(raw))
		}
	}
	return out
}

func uncoveredEntriesAndChanges(existing []story.MemoryEntry, entries []story.NewMemoryEntry, changes []story.NewCardChange, target jobspec.MemoryTarget) ([]story.NewMemoryEntry, []story.NewCardChange) {
	var uncovered []story.NewMemoryEntry
	nextPos := 0
	for _, ex := range existing {
		if ex.OwningMessageID == target.Message && ex.OwningSwipeIndex == target.SwipeIndex && ex.Position >= nextPos {
			nextPos = ex.Position + 1
		}
	}
	for _, entry := range entries {
		overlaps := false
		for _, ex := range existing {
			if ex.FirstMessageID <= entry.LastMessageID && ex.LastMessageID >= entry.FirstMessageID {
				overlaps = true
				break
			}
		}
		if overlaps {
			continue
		}
		entry.Position = nextPos
		nextPos++
		uncovered = append(uncovered, entry)
	}
	if len(uncovered) == 0 {
		return nil, nil
	}
	var uncoveredChanges []story.NewCardChange
	for _, ch := range changes {
		if ch.SourceMessageID == 0 {
			continue
		}
		for _, entry := range uncovered {
			if entry.FirstMessageID <= ch.SourceMessageID && ch.SourceMessageID <= entry.LastMessageID {
				uncoveredChanges = append(uncoveredChanges, ch)
				break
			}
		}
	}
	return uncovered, uncoveredChanges
}
