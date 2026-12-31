package jobsteps

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/memory"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/storyview"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func (b *Steps) StoryMemory() jobspec.StoryMemory { return &storyMemoryAdapter{b: b} }

type cutState struct {
	reserved prompt.ReservedCut
	cutFloor jobspec.CutFloor
	chunks   []story.LeavingMessages
}

func (s cutState) LeavingChunks() []story.LeavingMessages { return s.chunks }

type writeAheadState struct {
	firstKept *ident.MessageID
	chunks    []story.LeavingMessages
	preset    preset.Preset
	budget    prompt.Budget
	standIn   bool
}

func (s writeAheadState) LeavingChunks() []story.LeavingMessages { return s.chunks }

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

func (s *storyMemoryAdapter) Cut(ctx context.Context, call jobspec.Call, _ jobspec.Story) (jobspec.MemoryPlan, error) {
	collected, err := s.b.collectPrompt(ctx, call)
	if err != nil {
		return jobspec.MemoryPlan{}, err
	}
	spec, cfg, narration := collected.spec, collected.cfg, collected.narration
	w, persona, allMem, allChanges, allPlayers := narration.World, narration.Persona, narration.MemoryEntries, narration.CardChanges, narration.PlayerChanges
	var landAt *jobspec.MemoryTarget
	if call.Kind == jobspec.CallDraft {
		landAt = &jobspec.MemoryTarget{Message: spec.lastMsgID, SwipeIndex: spec.lastSwipeIdx}
	}
	reserved, cutFloor := collected.reserve(call)
	var leavingCalls []story.LeavingMessages
	if call.MemoryState != nil {
		leavingCalls = call.MemoryState.LeavingChunks()
	} else {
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
	overlaid := overlayCards(w.Characters, persona, allChanges, allPlayers, firstKept)
	chars, per := overlaid.Characters, overlaid.Persona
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
		Writer: &jobspec.MemoryWriterPlan{
			Input:     memoryWriterInput(w, prev, chars, per, leavingStartPremise(collected.rows, narration.StartPremise, leaving), leaving),
			Conn:      memConn,
			LandAt:    landAt,
			Narration: narration,
			Budget:    prompt.BudgetOf(collected.conn),
		},
	}, nil
}

func (s *storyMemoryAdapter) WriteAhead(ctx context.Context, call jobspec.Call, _ jobspec.Story) (jobspec.MemoryPlan, error) {
	gid := call.Game
	g, err := s.b.store.Game(ctx, gid)
	if err != nil {
		return jobspec.MemoryPlan{}, &jobspec.ReadError{Record: jobspec.RecordGame, Err: err}
	}
	cfg, err := s.b.store.Settings(ctx)
	if err != nil {
		return jobspec.MemoryPlan{}, &jobspec.ReadError{Record: jobspec.RecordSettings, Err: err}
	}
	w, err := storyview.LoadWorld(ctx, s.b.store, g.WorldKey)
	if err != nil {
		return jobspec.MemoryPlan{}, &jobspec.ReadError{Record: jobspec.RecordWorld, Err: err}
	}
	persona, err := loadPersona(ctx, s.b.store, g.PersonaKey)
	if err != nil {
		return jobspec.MemoryPlan{}, &jobspec.ReadError{Record: jobspec.RecordPersona, Err: err}
	}
	outline, err := s.b.store.StoryOutline(ctx, gid)
	if err != nil || len(outline) == 0 {
		if err == nil {
			err = errors.New("the Game has no Message")
		}
		return jobspec.MemoryPlan{}, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}
	last := outline[len(outline)-1]
	room, ok := last.State.Room(w.Map)
	if !ok {
		return jobspec.MemoryPlan{}, fmt.Errorf("%s: %w", last.State.CurrentRoomID, jobspec.ErrNoRoom)
	}
	memEntries, cardChanges, playerChanges, err := storyview.LoadStoryAnnotations(ctx, s.b.store, gid)
	if err != nil {
		return jobspec.MemoryPlan{}, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
	}

	var firstKept *ident.MessageID
	var leavingCalls []story.LeavingMessages
	var chosenPreset preset.Preset
	var chosenBudget prompt.Budget
	var usedStandIn bool
	var rows []story.Row
	var startPremise string
	var narration prompt.Narration

	if ws, pinned := call.MemoryState.(writeAheadState); pinned {
		firstKept = ws.firstKept
		leavingCalls = ws.chunks
		chosenPreset = ws.preset
		chosenBudget = ws.budget
		usedStandIn = ws.standIn
		if len(leavingCalls) == 0 {
			return jobspec.MemoryPlan{}, nil
		}
		fromIdx := indexOfOutlineID(outline, leavingCalls[0].Oldest())
		var history []prompt.HistoryMessage
		rows, history, startPremise, _, err = storyview.LoadWindowedRows(ctx, s.b.store, gid, outline, fromIdx)
		if err != nil {
			return jobspec.MemoryPlan{}, &jobspec.ReadError{Record: jobspec.RecordStory, Err: err}
		}
		narration = storyView{
			world: w, persona: persona, settings: call.Settings, room: room, state: last.State,
			startPremise: startPremise,
			history:      history, memory: memEntries, cards: cardChanges, players: playerChanges,
		}.narration()
		narration.Preset = chosenPreset
		if usedStandIn {
			narration.Action = storyview.StandInActionText()
			narration.History = append(slices.Clip(history), prompt.HistoryMessage{
				ID: last.ID + 1, Role: ports.RoleUser, Text: narration.Action,
			})
		}
	} else {
		plan := storyview.PlanNextStep(last.Kind)
		candidates := make([]storyview.CutCandidate, 0, len(plan.Kinds))
		for _, kind := range plan.Kinds {
			presetID := call.Settings.Presets.Preset(kind)
			p, err := s.b.store.Preset(ctx, presetID)
			if err != nil {
				return jobspec.MemoryPlan{}, storyview.PresetReadError(presetID, err)
			}
			conn, err := cfg.RequiredSlotConnection(kind)
			if err != nil {
				return jobspec.MemoryPlan{}, err
			}
			candidates = append(candidates, storyview.CutCandidate{
				Kind:        kind,
				Preset:      p,
				Connection:  conn,
				Impersonate: kind == preset.Impersonate,
				UseStandIn:  plan.NeedsStandIn && kind == preset.System,
			})
		}
		planned, err := storyview.PlanWindowedCuts(ctx, s.b.store, storyview.CutInput{
			GameID:        gid,
			GameSettings:  call.Settings,
			World:         w,
			Persona:       persona,
			Room:          room,
			State:         last.State,
			Outline:       outline,
			MemoryEntries: memEntries,
			CardChanges:   cardChanges,
			PlayerChanges: playerChanges,
		}, candidates)
		if err != nil {
			return jobspec.MemoryPlan{}, err
		}
		var best *storyview.CutCandidateResult
		for i := range planned.Results {
			res := &planned.Results[i]
			if best == nil || res.Reserved.Cut().KeptFrom() > best.Reserved.Cut().KeptFrom() {
				best = res
			}
		}
		if best == nil {
			return jobspec.MemoryPlan{}, nil
		}
		keptFrom := min(best.Reserved.Cut().KeptFrom(), len(planned.Rows))
		firstUncovered := story.FirstUncovered(memEntries, planned.Rows[:keptFrom])
		if firstUncovered >= keptFrom {
			return jobspec.MemoryPlan{}, nil
		}
		if err := planned.EnsureRowsFrom(ctx, s.b.store, gid, firstUncovered); err != nil {
			return jobspec.MemoryPlan{}, err
		}
		rows = planned.Rows
		startPremise = planned.StartPremise
		leavingCalls = story.WriterCalls(rows, best.Reserved.EntryTokens()[:len(rows)], best.Reserved.Cut(), memEntries, prompt.MemoryWriterCallTokens)
		firstKept = best.FirstKeptID
		chosenPreset = best.Candidate.Preset
		chosenBudget = best.Budget
		usedStandIn = best.Candidate.UseStandIn
		narration = best.Narration
	}

	if len(leavingCalls) == 0 {
		return jobspec.MemoryPlan{}, nil
	}
	memConn, ok := cfg.SlotConnection(preset.System)
	if !ok {
		return jobspec.MemoryPlan{}, nil
	}
	overlaid := overlayCards(w.Characters, persona, cardChanges, playerChanges, firstKept)
	chars, per := overlaid.Characters, overlaid.Persona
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
		State: writeAheadState{
			firstKept: firstKept,
			chunks:    leavingCalls[1:],
			preset:    chosenPreset,
			budget:    chosenBudget,
			standIn:   usedStandIn,
		},
		Writer: &jobspec.MemoryWriterPlan{
			Input:     memoryWriterInput(w, prev, chars, per, leavingStartPremise(rows, startPremise, leaving), leaving),
			Conn:      memConn,
			LandAt:    landAt,
			Narration: narration,
			Budget:    chosenBudget,
		},
	}, nil
}

func indexOfOutlineID(outline []story.OutlineRow, id ident.MessageID) int {
	for i, row := range outline {
		if row.ID >= id {
			return i
		}
	}
	return 0
}

func (m *modelAdapter) MemoryWriter(ctx context.Context, call jobspec.Call) (jobspec.MemoryWriteResult, error) {
	plan := call.Writer
	if plan == nil {
		return jobspec.MemoryWriteResult{Log: jobspec.CallLog{Skip: true}}, &jobspec.CallError{Failure: jobspec.CallOther, Detail: "no story memory plan"}
	}
	rec, sink := m.newRecorder()
	writer := memory.New(rec, m.b.log)
	write, err := writer.RunAttempt(ctx, call.Game, plan.Conn, plan.Input, call.FinalAttempt)
	if err != nil {
		return jobspec.MemoryWriteResult{Log: sink.log()}, toCallError(err)
	}
	newMems := make([]story.MemoryEntry, len(write.Entries))
	for i, e := range write.Entries {
		newMems[i] = story.MemoryEntry{
			FirstMessageID: e.FirstMessageID,
			LastMessageID:  e.LastMessageID,
			StoryTime:      e.StoryTime,
			Place:          e.Place,
			TookPart:       e.TookPart,
			Others:         e.Others,
			WhatHappened:   e.WhatHappened,
			Position:       e.Position,
		}
	}
	droppedLore, droppedChars := prompt.DroppedByCut(
		plan.Narration,
		plan.Budget,
		plan.Input.Leaving.Oldest(),
		plan.Input.Leaving.Newest(),
		newMems,
	)
	return jobspec.MemoryWriteResult{
		Chunk: jobspec.MemoryChunk{
			Entries:     write.Entries,
			CardChanges: write.CardChanges,
			HistoryCuts: []story.NewHistoryCutRecord{{
				FirstLeftMessageID:  plan.Input.Leaving.Oldest(),
				LastLeftMessageID:   plan.Input.Leaving.Newest(),
				DroppedLoreIDs:      droppedLore,
				DroppedCharacterIDs: droppedChars,
			}},
			LandAt: plan.LandAt,
		},
		Log: sink.log(),
	}, nil
}

func flattenStagedMemory(chunks []jobspec.MemoryChunk) ([]story.NewMemoryEntry, []story.NewCardChange, []story.NewHistoryCutRecord) {
	var entries []story.NewMemoryEntry
	var changes []story.NewCardChange
	var cuts []story.NewHistoryCutRecord
	for _, chunk := range chunks {
		basePos := len(entries)
		for i, e := range chunk.Entries {
			e.Position = basePos + i
			entries = append(entries, e)
		}
		changes = append(changes, chunk.CardChanges...)
		cuts = append(cuts, chunk.HistoryCuts...)
	}
	return entries, changes, cuts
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
