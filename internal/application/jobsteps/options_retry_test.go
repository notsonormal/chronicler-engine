package jobsteps_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func TestOptionsCutThenCompleteRetriesAndSucceeds(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		alwaysOn bool
		action   jobspec.Action
	}{
		{
			name:     "on_demand",
			alwaysOn: false,
			action:   jobspec.Action{Kind: jobspec.Options},
		},
		{
			name:     "always_on_tail",
			alwaysOn: true,
			action:   jobspec.Action{Kind: jobspec.Typed, Text: "look"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := newDockEnv(t, t, tc.alwaysOn)
			defer func() {
				env.eng.Close()
				_ = env.store.Close()
			}()

			if tc.alwaysOn {
				env.model.Queue("narration", mock.Reply{Text: "You look around the yard."})
				env.model.Queue("quantifier", mock.Reply{Text: `{"characters_present":[],"movement":{"destination":null}}`})
			}
			env.model.Queue("options",
				mock.Reply{Text: "<Option>Cut A</Option><Option>Cut", Cut: true},
				mock.Reply{Text: "<Option>Inspect the lock</Option>\n<Option>Listen at the door</Option>"},
			)

			ctx := context.Background()
			if r := env.eng.Send(ctx, env.ref, tc.action); r.Refusal != nil {
				t.Fatalf("Send refused: %+v", r.Refusal)
			}
			env.waitIdle(t)

			if got := env.countCalls("options"); got != 2 {
				t.Fatalf("options model calls = %d, want 2", got)
			}
			wantOffered := []string{"Inspect the lock", "Listen at the door"}
			dock, err := env.store.Dock(ctx, env.gid)
			if err != nil {
				t.Fatalf("Dock: %v", err)
			}
			if !slices.Equal(dock.Offered, wantOffered) || dock.Failure != nil {
				t.Fatalf("dock = %+v, want Offered=%v and Failure=nil", dock, wantOffered)
			}

			msgs, err := env.store.ListAllLLMMessages(ctx)
			if err != nil {
				t.Fatalf("ListAllLLMMessages: %v", err)
			}
			var optRows []story.LLMMessage
			for _, m := range msgs {
				if m.Role == failure.Options {
					optRows = append(optRows, m)
				}
			}
			if len(optRows) != 2 {
				t.Fatalf("recorded Options rows = %d, want 2 (%+v)", len(optRows), optRows)
			}
			if !strings.Contains(optRows[0].Error, "longer than its size limit") {
				t.Errorf("first Options row Error = %q, want size-limit error", optRows[0].Error)
			}
			if optRows[1].Error != "" {
				t.Errorf("second Options row Error = %q, want empty", optRows[1].Error)
			}

			newest, err := env.store.NewestPerRole(ctx)
			if err != nil {
				t.Fatalf("NewestPerRole: %v", err)
			}
			if newest[failure.Options].Error != "" {
				t.Errorf("Options role health Error = %q, want empty", newest[failure.Options].Error)
			}
		})
	}
}

func TestOptionsEmptyStoryReturnsReadError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	env := newBridgeEnv(t, func(s *settings.Settings) {
		s.Agents = append(s.Agents, settings.Agent{Name: "options-agent", AgentType: "options", Enabled: true})
	})
	steps := newSteps(env, &faultStore{Store: env.store, emptyStory: true}, env.clock, nil)

	_, err := steps.Model().Options(ctx, jobspec.Call{
		Game: env.gameID, Settings: env.settings(), JobID: 1, Kind: jobspec.CallOptions,
	})
	var re *jobspec.ReadError
	if !errors.As(err, &re) || re.Record != jobspec.RecordStory {
		t.Fatalf("Options(empty story) err = %v, want ReadError(RecordStory)", err)
	}
}
