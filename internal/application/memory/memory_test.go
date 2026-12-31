package memory_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/memory"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type fixedClock struct{}

func (fixedClock) Now() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }

type captureStore struct{ rows []story.LLMMessage }

func (s *captureStore) Settings(context.Context) (settings.Settings, error) {
	return settings.Settings{}, ports.ErrMissingSettings
}

func (s *captureStore) RecordCall(_ context.Context, msg story.LLMMessage) (int64, error) {
	s.rows = append(s.rows, msg)
	return int64(len(s.rows)), nil
}

func sampleInput(t *testing.T) memory.Input {
	t.Helper()
	leaving, ok := story.NewLeavingMessages([]story.Row{
		{ID: 1, Kind: story.MessageNarration, Text: "Opening scene."},
		{ID: 4, Kind: story.MessageTypedInput, Text: "I meet Aria."},
		{ID: 7, Kind: story.MessageNarration, Text: "Aria drops her mask and trusts Leon."},
	})
	if !ok {
		t.Fatal("failed to build leaving messages")
	}
	return memory.Input{
		Characters: []world.Character{
			{
				ID: "aria",
				CardSheet: world.CardSheet{
					Name:        "Aria",
					Description: "Royal spy. Appearance: Dark coat.",
					Scenario:    "Watches {{user}}.",
					Secrets:     "Hides a seal.",
				},
			},
			{
				ID: "bram",
				CardSheet: world.CardSheet{
					Name:        "Bram",
					Description: "Guard. Appearance: Iron helm.",
					Scenario:    "Guards the gate.",
				},
			},
		},
		Persona: world.Persona{
			CardSheet: world.CardSheet{
				Name:        "Leon",
				Description: "Noble. Appearance: Signet.",
			},
		},
		Leaving: leaving,
	}
}

func TestReadCorrectsContiguousRangesAcrossIDGapsAndDropsAbsentCharacterChange(t *testing.T) {
	t.Parallel()
	in := sampleInput(t)
	raw := `{"entries":[
		{"from":99,"to":2,"time":"Day 1, morning","place":"Hall","took_part":["Leon","Aria"],"others":[],"what_happened":"They met."},
		{"from":7,"to":999,"time":"Day 1, noon","place":"Court","took_part":["Leon","Aria"],"others":["Guard"],"what_happened":"She trusted him."}
	],"card_changes":[
		{"card":"Bram","field":"scenario","replaces":"Guards the gate.","text":"Left the gate.","message":7},
		{"card":"Aria","field":"role","replaces":"Hides a seal.","text":"Carries the seal openly.","message":7}
	]}`
	res, err := memory.Read(calls.Answer{Text: raw}, in)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if len(res.Write.Entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(res.Write.Entries))
	}
	if res.Write.Entries[0].FirstMessageID != 1 || res.Write.Entries[0].LastMessageID != 4 {
		t.Fatalf("entry 0 range = %d..%d, want 1..4", res.Write.Entries[0].FirstMessageID, res.Write.Entries[0].LastMessageID)
	}
	if res.Write.Entries[1].FirstMessageID != 7 || res.Write.Entries[1].LastMessageID != 7 {
		t.Fatalf("entry 1 range = %d..%d, want 7..7", res.Write.Entries[1].FirstMessageID, res.Write.Entries[1].LastMessageID)
	}
	if len(res.Write.CardChanges) != 1 {
		t.Fatalf("card_changes = %+v, want only Aria", res.Write.CardChanges)
	}
	cc := res.Write.CardChanges[0]
	if cc.TargetID != "aria" || cc.Field != story.FieldSecrets {
		t.Fatalf("card change = %+v, want aria/secrets (re-aimed)", cc)
	}
}

func TestReadRejectsBadSceneStartAndCutOffAnswer(t *testing.T) {
	t.Parallel()
	in := sampleInput(t)
	if _, err := memory.Read(calls.Answer{Text: `{"entries":[]}`, StoppedAtLimit: true}, in); err == nil {
		t.Fatal("want error for cut-off answer")
	} else {
		var me *ports.ModelError
		if !errors.As(err, &me) || me.Kind != ports.ErrTooLong {
			t.Fatalf("err = %v, want ErrTooLong", err)
		}
	}
	badStart := `{"entries":[
		{"from":1,"to":2,"time":"D1","place":"Hall","took_part":["Leon"],"others":[],"what_happened":"A."},
		{"from":5,"to":7,"time":"D1","place":"Hall","took_part":["Leon"],"others":[],"what_happened":"B."}
	]}`
	res, err := memory.Read(calls.Answer{Text: badStart}, in)
	if err == nil || res.IsCardRefusal {
		t.Fatalf("badStart = (%+v, %v), want non-card refusal", res, err)
	}
}

func TestTheLastAttemptKeepsTheEntriesOfAnAnswerWhoseCardChangesAreRefused(t *testing.T) {
	t.Parallel()
	in := sampleInput(t)
	badCard := `{"entries":[
		{"from":1,"to":7,"time":"Day 1","place":"Hall","took_part":["Leon","Aria"],"others":[],"what_happened":"They spoke."}
	],"card_changes":[
		{"card":"Unknown","field":"scenario","replaces":"x","text":"y","message":7}
	]}`
	m := mock.New()
	m.Queue("memory", mock.Reply{Text: badCard}, mock.Reply{Text: badCard})
	store := &captureStore{}
	rec := calls.New(func(settings.Connection) (ports.Model, error) { return m, nil }, store, fixedClock{}, func(string) string { return "" }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	writer := memory.New(rec, nil)
	conn := settings.Connection{ID: "c1", Provider: settings.ProviderMock, Model: "mock", MaxContextTokens: 8192, MaxOutputTokens: 700}

	if _, err := writer.RunAttempt(t.Context(), 1, conn, in, false); err == nil {
		t.Fatal("the first attempt keeps nothing of a refused answer")
	}
	got, err := writer.RunAttempt(t.Context(), 1, conn, in, true)
	if err != nil {
		t.Fatalf("the last attempt failed: %v", err)
	}
	if len(got.Entries) != 1 || len(got.CardChanges) != 0 {
		t.Fatalf("got = %+v, want 1 entry and 0 card changes", got)
	}
	if len(m.Requests()) != 2 {
		t.Fatalf("requests = %d, want 2", len(m.Requests()))
	}
	if m.Requests()[0].MaxTokens != 700 {
		t.Fatalf("max_tokens = %d, want 700", m.Requests()[0].MaxTokens)
	}
	if len(store.rows) != 2 || store.rows[1].Error == "" {
		t.Fatalf("recorded rows = %+v, want 2 rows with refusal on try 2", store.rows)
	}
}

func TestAnAttemptRecordsItsCallWhetherOrNotTheAnswerCanBeRead(t *testing.T) {
	t.Parallel()
	in := sampleInput(t)
	good := `{"entries":[{"from":1,"to":7,"time":"Day 1","place":"Hall","took_part":["Leon"],"others":[],"what_happened":"Quiet hall."}],"card_changes":[]}`
	m := mock.New()
	m.Queue("memory", mock.Reply{Text: "not json"}, mock.Reply{Text: good})
	store := &captureStore{}
	rec := calls.New(func(settings.Connection) (ports.Model, error) { return m, nil }, store, fixedClock{}, func(string) string { return "" }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	writer := memory.New(rec, nil)
	conn := settings.Connection{ID: "c1", Provider: settings.ProviderMock, Model: "mock", MaxContextTokens: 65536}

	if _, err := writer.RunAttempt(t.Context(), 1, conn, in, false); err == nil {
		t.Fatal("the first attempt keeps nothing of a refused answer")
	}
	got, err := writer.RunAttempt(t.Context(), 1, conn, in, true)
	if err != nil {
		t.Fatalf("the last attempt failed: %v", err)
	}
	if len(got.Entries) != 1 || got.Entries[0].FirstMessageID != 1 || got.Entries[0].LastMessageID != 7 {
		t.Fatalf("entries = %+v", got.Entries)
	}
	if m.Requests()[0].MaxTokens != 32768 {
		t.Fatalf("default max_tokens = %d, want 32768", m.Requests()[0].MaxTokens)
	}
	if len(store.rows) != 2 || store.rows[0].Error == "" || store.rows[1].Error != "" {
		t.Fatalf("recorded rows = %+v, want fail then pass", store.rows)
	}
}

func TestTheWriterAsksForNoReasoningWhateverTheConnectionNames(t *testing.T) {
	t.Parallel()
	in := sampleInput(t)
	good := `{"entries":[{"from":1,"to":7,"time":"Day 1","place":"Hall","took_part":["Leon"],"others":[],"what_happened":"Quiet hall."}],"card_changes":[]}`
	for _, effort := range []string{"", "high"} {
		m := mock.New()
		m.Queue("memory", mock.Reply{Text: good})
		store := &captureStore{}
		rec := calls.New(func(settings.Connection) (ports.Model, error) { return m, nil }, store, fixedClock{}, func(string) string { return "" }, slog.New(slog.DiscardHandler))
		conn := settings.Connection{
			ID: "c1", Name: "Scribe", Provider: settings.ProviderMock, Model: "mock", MaxContextTokens: 65536,
			ReasoningEffort: effort,
		}

		if _, err := memory.New(rec, nil).RunAttempt(t.Context(), 1, conn, in, false); err != nil {
			t.Fatalf("effort %q: %v", effort, err)
		}

		if got := m.Requests()[0].Connection.ReasoningEffort; got != settings.EffortOff {
			t.Errorf("effort %q: the call asks for %q, want %q", effort, got, settings.EffortOff)
		}
		if got := store.rows[0].ConnectionName; got != "Scribe" {
			t.Errorf("effort %q: the call is recorded under %q, want Scribe", effort, got)
		}
	}
}

func TestReadSetsRegisteredExpectedFormatOnParseFailures(t *testing.T) {
	t.Parallel()
	in := sampleInput(t)
	cases := []struct {
		name       string
		reply      string
		wantFormat string
	}{
		{
			name:       "invalid_json_for_memory_entries",
			reply:      "not json",
			wantFormat: ports.ParseFormatMemoryEntries,
		},
		{
			name:       "bad_scene_starts",
			reply:      `{"entries":[{"from":1,"to":2,"time":"D1","place":"Hall","took_part":["Leon"],"others":[],"what_happened":"A."},{"from":5,"to":7,"time":"D1","place":"Hall","took_part":["Leon"],"others":[],"what_happened":"B."}]}`,
			wantFormat: ports.ParseFormatSceneStarts,
		},
		{
			name:       "bad_card_changes",
			reply:      `{"entries":[{"from":1,"to":7,"time":"D1","place":"Hall","took_part":["Leon"],"others":[],"what_happened":"A."}],"card_changes":[{"card":"Unknown","field":"scenario","replaces":"x","text":"y","message":7}]}`,
			wantFormat: ports.ParseFormatCardChanges,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := memory.Read(calls.Answer{Text: tc.reply}, in)
			var me *ports.ModelError
			if !errors.As(err, &me) {
				t.Fatalf("err = %v, want *ports.ModelError", err)
			}
			if me.Kind != ports.ErrParse {
				t.Fatalf("Kind = %v, want ErrParse", me.Kind)
			}
			if me.ExpectedFormat != tc.wantFormat {
				t.Fatalf("ExpectedFormat = %q, want %q", me.ExpectedFormat, tc.wantFormat)
			}
			if !ports.IsKnownParseFormat(me.ExpectedFormat) {
				t.Fatalf("ExpectedFormat %q is not registered in ports.KnownParseFormats()", me.ExpectedFormat)
			}
			if strings.Contains(me.Error(), "as :") {
				t.Fatalf("malformed ModelError string: %q", me.Error())
			}
			wantSafe := "Failed to parse LLM response as " + tc.wantFormat
			if got := calls.SafeError(err); got != wantSafe {
				t.Fatalf("SafeError = %q, want %q", got, wantSafe)
			}
			if got := calls.SafeErrorText("LLM Error: " + me.Error()); got != wantSafe {
				t.Fatalf("SafeErrorText = %q, want %q", got, wantSafe)
			}
		})
	}
}
