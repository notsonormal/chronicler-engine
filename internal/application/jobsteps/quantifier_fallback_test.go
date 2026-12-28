package jobsteps

import (
	"context"
	"errors"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

var errRefused = errors.New("the read is refused")

// failingStore fails the one read that it names, or changes what that read gives.
type failingStore struct {
	ports.Store
	read string
}

func (s failingStore) refuse(read string) error {
	if s.read == read {
		return errRefused
	}
	return nil
}

func (s failingStore) Game(ctx context.Context, id ident.GameID) (story.Game, error) {
	if err := s.refuse("game"); err != nil {
		return story.Game{}, err
	}
	return s.Store.Game(ctx, id)
}

func (s failingStore) Settings(ctx context.Context) (settings.Settings, error) {
	if err := s.refuse("settings"); err != nil {
		return settings.Settings{}, err
	}
	cfg, err := s.Store.Settings(ctx)
	if s.read == "connection" {
		cfg.Slots.Quantifier = "conn-gone"
	}
	return cfg, err
}

func (s failingStore) World(ctx context.Context, key ident.WorldKey) (world.World, error) {
	if err := s.refuse("world"); err != nil {
		return world.World{}, err
	}
	return s.Store.World(ctx, key)
}

func (s failingStore) Persona(ctx context.Context, key ident.PersonaKey) (world.Persona, error) {
	if err := s.refuse("persona"); err != nil {
		return world.Persona{}, err
	}
	return s.Store.Persona(ctx, key)
}

func (s failingStore) Preset(ctx context.Context, id ident.PresetID) (preset.Preset, error) {
	if err := s.refuse("preset"); err != nil {
		return preset.Preset{}, err
	}
	return s.Store.Preset(ctx, id)
}

func (s failingStore) Story(ctx context.Context, id ident.GameID) ([]story.Message, error) {
	if err := s.refuse("story"); err != nil {
		return nil, err
	}
	msgs, err := s.Store.Story(ctx, id)
	switch s.read {
	case "no story":
		return nil, err
	case "start state":
		msgs[len(msgs)-1].ActiveSwipeIndex = -1
	}
	return msgs, err
}

func (s failingStore) CardChanges(ctx context.Context, id ident.GameID) ([]story.CardChange, error) {
	if err := s.refuse("card changes"); err != nil {
		return nil, err
	}
	return s.Store.CardChanges(ctx, id)
}

// A record that the Quantifier cannot read before its call ends the Job with the line naming it,
// so the call gives an error that carries the record, and no reading.
func TestAReadThatFailsBeforeTheQuantifierCallNamesItsRecord(t *testing.T) {
	t.Parallel()
	cases := []struct {
		read   string
		record jobspec.Record
	}{
		{"game", jobspec.RecordGame},
		{"settings", jobspec.RecordSettings},
		{"world", jobspec.RecordWorld},
		{"persona", jobspec.RecordWorld},
		{"preset", "preset quant-default"},
		{"connection", jobspec.RecordSettings},
		{"story", jobspec.RecordStory},
		{"no story", jobspec.RecordStory},
		{"start state", jobspec.RecordStartState},
		{"card changes", jobspec.RecordStory},
	}
	// The Agent that is off reads the same records.
	for _, agentOn := range []bool{true, false} {
		for _, tc := range cases {
			name := tc.read + ", Agent on"
			if !agentOn {
				name = tc.read + ", Agent off"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				ctx := context.Background()
				env := newBridgeEnv(t, func(s *settings.Settings) {
					if !agentOn {
						s.Agents = nil
					}
				})
				b := New(failingStore{Store: env.store, read: tc.read},
					func(settings.Connection) (ports.Model, error) { return env.mock, nil },
					memstore.NewClock(memstore.BaseTime()), func(string) string { return "test-key" }, nil)

				res, err := b.Model().Quantifier(ctx, jobspec.Call{
					Game: env.gameID, Settings: env.settings(), JobID: 1, Kind: jobspec.CallQuantifier, Message: env.msgID,
				})

				var unread *jobspec.ReadError
				if !errors.As(err, &unread) || unread.Record != tc.record {
					t.Fatalf("Quantifier = %v, want a read error of %q", err, tc.record)
				}
				if res.State != nil || !res.Log.Skip {
					t.Fatalf("Quantifier gave a reading: %+v", res)
				}
				if n := len(env.mock.Requests()); n != 0 {
					t.Fatalf("%d model calls", n)
				}
			})
		}
	}
}

// Without a reading there is nothing to save, and saying nothing would lose the Step.
func TestASaveWithoutAReadingIsAnError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	env := newBridgeEnv(t, nil)

	err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.SaveQuantifierResult(ctx, env.gameID, env.msgID, jobspec.QuantifierResult{}, nil, jobspec.CutFloor{NoCut: true})
	})

	var unread *jobspec.ReadError
	if !errors.As(err, &unread) || unread.Record != jobspec.RecordSavedState {
		t.Fatalf("SaveQuantifierResult = %v, want a read error of the saved state", err)
	}
}
