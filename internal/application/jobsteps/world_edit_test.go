package jobsteps_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func TestWorldEditBetweenJobsIsSeenBySecondJob(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	rig := newTriggerRig(t, nil)

	rig.model.Queue("narration", mock.Reply{Text: "First scene."}).
		Queue("quantifier", mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`})
	if rep := rig.engine.Send(ctx, rig.ref(), jobspec.Action{Kind: jobspec.Typed, Text: "Look around."}); rep.Refusal != nil {
		t.Fatalf("first Action refused: %+v", rep.Refusal)
	}
	rig.done()

	// Edit a Character and a Trigger between two Jobs of the same Game.
	const updatedCharDesc = "Retired captain carrying an iron compass."
	alec, err := rig.store.Character(ctx, "alpha", "alec")
	memstore.WantOK(t, "Character", err)
	alec.Description = updatedCharDesc
	memstore.WantOK(t, "SaveCharacter", rig.store.SaveCharacter(ctx, alec))

	memstore.WantOK(t, "SaveTriggers", rig.store.SaveTriggers(ctx, "alpha", []world.Trigger{{
		Key:       "post_edit_event",
		Repeat:    false,
		Narration: &world.TriggerNarration{Name: "PostEdit", Direction: "A violet flare rises over the harbor."},
	}}))

	rig.model.Queue("narration",
		mock.Reply{Text: "Second scene."},
		mock.Reply{Text: "The flare lights the clouds."},
	).Queue("quantifier",
		mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`},
		mock.Reply{Text: `{"characters_present":["alec"],"movement":{"destination":null}}`},
	)
	if rep := rig.engine.Send(ctx, rig.ref(), jobspec.Action{Kind: jobspec.Typed, Text: "Watch the sky."}); rep.Refusal != nil {
		t.Fatalf("second Action refused: %+v", rep.Refusal)
	}
	rig.done()

	reqs := rig.model.Requests()
	var secondNarrPrompt string
	narrSeen := 0
	for _, req := range reqs {
		if mock.KindOf(req) != "narration" {
			continue
		}
		narrSeen++
		if narrSeen == 2 {
			for _, m := range req.Messages {
				secondNarrPrompt += m.Text + "\n"
			}
			break
		}
	}
	if !strings.Contains(secondNarrPrompt, updatedCharDesc) {
		t.Fatalf("second Job narration prompt missed edited Character description:\n%s", secondNarrPrompt)
	}

	msgs, err := rig.store.Story(ctx, rig.game)
	memstore.WantOK(t, "Story", err)
	last := msgs[len(msgs)-1]
	if last.Kind != story.MessageEventNarration || last.Swipes[0].EventRecord == nil || last.Swipes[0].EventRecord.TriggerKey != "post_edit_event" {
		t.Fatalf("second Job did not evaluate edited Trigger: last=%+v", last)
	}
}
