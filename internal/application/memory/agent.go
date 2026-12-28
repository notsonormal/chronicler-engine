package memory

import (
	"context"
	"log/slog"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// Writer runs the Story memory writer Agent over a calls.Recorder.
type Writer struct {
	calls *calls.Recorder
	log   *slog.Logger
}

// New constructs a Writer using recorder and log.
func New(recorder *calls.Recorder, log *slog.Logger) *Writer {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Writer{calls: recorder, log: log}
}

// RunAttempt builds the writer prompt and sends one attempt. When finalAttempt is true and the
// answer fails only on card changes with valid scene entries, it drops the refused card changes
// and returns the scene entries.
func (w *Writer) RunAttempt(ctx context.Context, game ident.GameID, conn settings.Connection, in Input, finalAttempt bool) (Write, error) {
	// The writer only records what happened, so reasoning would spend the output budget that its
	// large Character card prompt leaves.
	conn.ReasoningEffort = settings.EffortOff
	system, user := prompt.BuildStoryMemoryWriterPrompt(in)
	maxTokens, err := prompt.ClampedMaxTokens(conn, system, user)
	if err != nil {
		return Write{}, err
	}
	w.log.Info("calling story memory writer", "model", conn.Model, "from", in.Leaving.Oldest(), "to", in.Leaving.Newest())

	var (
		outcome         Write
		validEntries    []story.NewMemoryEntry
		lastCardRefusal bool
	)
	_, err = w.calls.Complete(ctx, calls.Call{
		Role:       failure.StoryMemory,
		Kind:       string(story.CallStoryMemory),
		Game:       game,
		Connection: conn,
		Messages: []ports.Message{
			{Role: ports.RoleSystem, Text: system},
			{Role: ports.RoleUser, Text: user},
		},
		MaxTokens: maxTokens,
	}, func(a calls.Answer) error {
		validEntries = nil
		lastCardRefusal = false
		res, readErr := Read(a, in)
		if readErr != nil {
			validEntries = res.ValidEntries
			lastCardRefusal = res.IsCardRefusal
			return readErr
		}
		outcome = res.Write
		return nil
	})
	if err != nil {
		// Only recover on the final attempt so try 1 still retries and a Stop cancelling try 2
		// never commits partial state.
		if finalAttempt && lastCardRefusal && len(validEntries) > 0 && ctx.Err() == nil {
			w.log.Warn("dropping refused card changes after retry while keeping scene entries", "error_line", calls.FailureOf(err).Line)
			return Write{Entries: validEntries}, nil
		}
		return Write{}, err
	}
	return outcome, nil
}
