package jobsteps

import (
	"context"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/objectivecheck"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/application/storyview"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func messageIDAt(rows []story.Row, idx int) *ident.MessageID {
	if idx < 0 || idx >= len(rows) {
		return nil
	}
	id := rows[idx].ID
	return &id
}

func equalMessageIDPtr(a, b *ident.MessageID) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func skipObjectiveCheck(err error) (jobspec.ObjectiveCheckResult, error) {
	return jobspec.ObjectiveCheckResult{Log: jobspec.CallLog{Skip: true}}, err
}

// ObjectiveCheck reads the story as it stands with the Narration of call, and the state saved
// with it, before the Quantifier's reading. With no Objective to ask about, or with the Agent
// off, it makes no call and reads no preset and no Connection that could fail it.
func (m *modelAdapter) ObjectiveCheck(ctx context.Context, call jobspec.Call) (jobspec.ObjectiveCheckResult, error) {
	g, err := m.b.store.Game(ctx, call.Game)
	if err != nil {
		return skipObjectiveCheck(&jobspec.ReadError{Record: jobspec.RecordGame, Err: err})
	}
	msgs, err := m.b.store.Story(ctx, call.Game)
	if err != nil {
		return skipObjectiveCheck(&jobspec.ReadError{Record: jobspec.RecordStory, Err: err})
	}
	last := slices.IndexFunc(msgs, func(msg story.Message) bool { return msg.ID == call.Message })
	if last < 0 {
		return skipObjectiveCheck(&jobspec.CallError{Failure: jobspec.CallOther, Detail: "the Message of the Job is not in the story"})
	}
	msgs = msgs[:last+1]
	state, ok := activeSwipeState(msgs[last])
	if !ok {
		return skipObjectiveCheck(&jobspec.CallError{Failure: jobspec.CallOther, Detail: "active swipe index out of range"})
	}
	w, err := storyview.LoadWorld(ctx, m.b.store, g.WorldKey)
	if err != nil {
		return skipObjectiveCheck(&jobspec.ReadError{Record: jobspec.RecordWorld, Err: err})
	}
	asked := objectivecheck.Askable(w.Objectives, state.Objectives)
	if len(asked) == 0 {
		return skipObjectiveCheck(nil)
	}
	cfg, err := m.b.store.Settings(ctx)
	if err != nil {
		return skipObjectiveCheck(&jobspec.ReadError{Record: jobspec.RecordSettings, Err: err})
	}
	if !agentOn(cfg, "objective_check") {
		return skipObjectiveCheck(nil)
	}
	presetID := call.Settings.Presets.ObjectiveCheck
	chosen, err := m.b.store.Preset(ctx, presetID)
	if err != nil {
		return skipObjectiveCheck(storyview.PresetReadError(presetID, err))
	}
	conn, err := cfg.RequiredSlotConnection(preset.ObjectiveCheck)
	if err != nil {
		return skipObjectiveCheck(&jobspec.ReadError{Record: jobspec.RecordSettings, Err: err})
	}
	view, err := m.readStoryView(ctx, g, call.Settings, w, msgs)
	if err != nil {
		return skipObjectiveCheck(err)
	}
	narration := view.narration()
	narration.Preset = chosen
	budget := prompt.BudgetOf(conn)
	maxKept := story.FirstUncovered(view.memory, view.rows)
	firstUncovered := messageIDAt(view.rows, maxKept)
	narration.ObjectiveCheck = objectivecheck.Question(asked, view.varsAt(firstUncovered))
	reserved := prompt.ReserveCutWithin(narration, budget, maxKept)
	firstKept := messageIDAt(view.rows, reserved.Cut().KeptFrom())
	if !equalMessageIDPtr(firstKept, firstUncovered) {
		narration.ObjectiveCheck = objectivecheck.Question(asked, view.varsAt(firstKept))
		reserved = prompt.ReserveCutWithin(narration, budget, maxKept)
		if nextKept := messageIDAt(view.rows, reserved.Cut().KeptFrom()); !equalMessageIDPtr(nextKept, firstKept) {
			narration.ObjectiveCheck = objectivecheck.Question(asked, view.varsAt(nextKept))
		}
	}
	assembled, err := prompt.AssembleWithCut(narration, budget, reserved)
	if err != nil {
		return skipObjectiveCheck(toCallError(err))
	}
	params := chosen.Parameters.Clone()
	rec, sink := m.newRecorder()
	done, err := calls.CompleteAndRead(ctx, rec, calls.Call{
		Role: failure.ObjectiveCheck, Kind: string(story.CallObjectiveCheck), Game: call.Game, Job: call.JobID,
		Connection: conn, Messages: assembled.Messages, Parts: assembled.Parts, MaxTokens: assembled.MaxTokens,
		Temperature: params.Temperature, TopP: params.TopP, Custom: params.Custom,
	}, func(a calls.Answer) ([]story.CompletedObjective, error) {
		return objectivecheck.Read(a.Text, a.StoppedAtLimit, a.RawResponse, asked)
	})
	if err != nil {
		return jobspec.ObjectiveCheckResult{Log: sink.log()}, toCallError(err)
	}
	return jobspec.ObjectiveCheckResult{Done: done, Log: sink.log()}, nil
}
