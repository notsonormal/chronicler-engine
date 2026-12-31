package jobsuite

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// Meta-test double: refuses every request so the suite proves it reports failures without crashing.
func newRefuseStub(jobspec.Deps) jobspec.Engine { return stub{} }

type stub struct{}

func no() jobspec.Reply {
	return jobspec.Reply{Refusal: &jobspec.Refusal{Status: 400, Reason: jobspec.ReasonInvalid, Lines: []string{"stub"}}}
}

func (stub) Send(context.Context, jobspec.GameRef, jobspec.Action) jobspec.Reply { return no() }
func (stub) Retry(context.Context, jobspec.GameRef, jobspec.MessageID) jobspec.Reply {
	return no()
}
func (stub) Retrigger(context.Context, jobspec.GameRef, jobspec.MessageID) jobspec.Reply {
	return no()
}
func (stub) TriggerEvent(context.Context, jobspec.GameRef, jobspec.MessageID, ident.TriggerKey) jobspec.Reply {
	return no()
}
func (stub) Rewrite(context.Context, jobspec.GameRef, jobspec.MessageID, string) jobspec.Reply {
	return no()
}
func (stub) AnotherDraft(context.Context, jobspec.GameRef, jobspec.MessageID) jobspec.Reply {
	return no()
}
func (stub) DraftShow(context.Context, jobspec.GameRef, jobspec.MessageID, jobspec.DraftID) jobspec.Reply {
	return no()
}
func (stub) DraftUse(context.Context, jobspec.GameRef, jobspec.MessageID, jobspec.DraftID) jobspec.Reply {
	return no()
}
func (stub) RemoveChatRequest(context.Context, jobspec.GameRef, jobspec.MessageID, jobspec.RequestID) jobspec.Reply {
	return no()
}
func (stub) Edit(context.Context, jobspec.GameRef, jobspec.MessageID, string) jobspec.Reply {
	return no()
}
func (stub) Delete(context.Context, jobspec.GameRef, jobspec.MessageID) jobspec.Reply {
	return no()
}
func (stub) SwitchSwipe(context.Context, jobspec.GameRef, jobspec.MessageID, int) jobspec.Reply {
	return no()
}
func (stub) ChangeRoom(context.Context, jobspec.GameRef, jobspec.MessageID, rules.RoomChoice) jobspec.Reply {
	return no()
}
func (stub) SaveGameSettings(context.Context, jobspec.GameID, string, story.GameSettings) jobspec.Reply {
	return no()
}
func (stub) SavePlayerChanges(context.Context, jobspec.GameRef, jobspec.PlayerCardEdit) jobspec.Reply {
	return no()
}
func (stub) ResetPlayerField(context.Context, jobspec.GameRef, jobspec.PlayerFieldReset) jobspec.Reply {
	return no()
}
func (stub) SetCardChangeUndone(context.Context, jobspec.GameRef, jobspec.CardChangeUndo) jobspec.Reply {
	return no()
}
func (stub) StartAutoplay(context.Context, jobspec.GameRef, *int) jobspec.Reply { return no() }
func (stub) Stop(context.Context, jobspec.GameRef) jobspec.Reply                { return no() }
func (stub) Reset(context.Context, jobspec.GameRef) (jobspec.Reply, jobspec.GameID) {
	return no(), 0
}
func (stub) HoldGameCreate(create func() (jobspec.GameID, error)) (jobspec.GameID, error) {
	return create()
}
func (stub) SwitchGame(context.Context, jobspec.GameID) jobspec.Reply { return no() }
func (stub) RemoveGame(context.Context, jobspec.GameRef, jobspec.GameID) jobspec.Reply {
	return no()
}

func (stub) Status(context.Context, jobspec.GameID) jobspec.Status {
	return jobspec.Status{State: jobspec.StatusIdle, Label: jobspec.LabelReady}
}
func (stub) Failure(context.Context, jobspec.GameID) (jobspec.FailureLine, bool) {
	return jobspec.FailureLine{}, false
}
func (stub) Pending(context.Context, jobspec.GameID) (string, bool) {
	return "", false
}
func (stub) Snapshot(context.Context, jobspec.GameID) jobspec.GameSnapshot {
	return jobspec.GameSnapshot{Status: jobspec.Status{State: jobspec.StatusIdle, Label: jobspec.LabelReady}}
}
func (stub) Close() {}
