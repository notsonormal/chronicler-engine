package scenarios_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func twoScenarioSeed(s *ports.Shipped) {
	harness.TwoRoomsSeed(false)(s)
	w := &s.Worlds[0]
	w.Characters = append(w.Characters, world.Character{
		ID:        "bob",
		CardSheet: world.CardSheet{Name: "Bob", Inventory: []string{}},
	})
	w.DefaultScenarioID = "s1"
	w.Scenarios = []world.Scenario{
		{ID: "s1", Name: "One", Text: "Scenario one opening.", StartingRoomID: "room_1", Characters: []ident.CharacterID{"ann"}},
		{ID: "s2", Name: "Two", Text: "Scenario two opening.", StartingRoomID: "room2", Characters: []ident.CharacterID{"bob"}},
	}
}

func TestRapidSwipeAndStoryEditSequenceInvariants(t *testing.T) {
	t.Parallel()
	gate.FullRapid(t)
	var totalOps int
	rapid.Check(t, func(rt *rapid.T) {
		a := harness.New(t, harness.WithSeed(twoScenarioSeed))
		defer a.Engine.Close()

		ctx := context.Background()
		storyHistoryAll := func() []views.StoryHistoryEntry {
			var all []views.StoryHistoryEntry
			for page := 1; ; page++ {
				hist, err := a.Reader.StoryHistory(ctx, a.Game, page)
				if err != nil {
					rt.Fatal(err)
				}
				all = append(all, hist.Entries...)
				if !hist.HasNext {
					return all
				}
			}
		}

		initEntries := storyHistoryAll()
		openingID := initEntries[0].ID
		lastRev := a.Ledger.Revision()

		checkInvariants := func() {
			// A reply that no call took would answer a later call in place of its own reply.
			if n := a.Model.Queued(); n != 0 {
				rt.Fatalf("%d queued model replies were not taken", n)
			}

			rev := a.Ledger.Revision()
			if rev < lastRev {
				rt.Fatalf("revision fell from %d to %d", lastRev, rev)
			}
			lastRev = rev

			entries := storyHistoryAll()
			if len(entries) == 0 {
				rt.Fatal("story became empty")
			}
			if entries[0].ID != openingID {
				rt.Fatalf("opening message changed from %d to %d", openingID, entries[0].ID)
			}
			if entries[0].SwipeCount < 2 {
				rt.Fatalf("opening swipes dropped to %d", entries[0].SwipeCount)
			}
			openingSwipes := a.OpeningSwipeTexts()
			if len(openingSwipes) < 2 || openingSwipes[0] != "Scenario one opening." || openingSwipes[1] != "Scenario two opening." {
				rt.Fatalf("opening scenario swipes mutated: %+v", openingSwipes)
			}
			for _, e := range entries {
				if e.SwipeCount == 0 {
					rt.Fatalf("message %d has 0 swipes", e.ID)
				}
				if e.ActiveSwipeIndex < 0 || e.ActiveSwipeIndex >= e.SwipeCount {
					rt.Fatalf("message %d active swipe %d out of bounds [0,%d)", e.ID, e.ActiveSwipeIndex, e.SwipeCount)
				}
			}
			if rec := a.Get("/screen?parts=story-log,status-display"); rec.Code != 200 {
				rt.Fatalf("screen failed: %d %s", rec.Code, rec.Body)
			}
		}

		checkInvariants()

		ops := []string{
			"action_typed",
			"action_continue",
			"action_guide",
			"action_guide_blank",
			"action_impersonate",
			"retry",
			"guided_retry",
			"switch_swipe",
			"edit_valid",
			"edit_empty",
			"delete",
			"held_stop",
		}
		steps := rapid.IntRange(8, 20).Draw(rt, "steps")
		stops := 0
		for range steps {
			op := rapid.SampledFrom(ops).Draw(rt, "op")
			entries := storyHistoryAll()
			lastMsg := entries[len(entries)-1]

			switch op {
			case "action_typed":
				text := rapid.SampledFrom([]string{"look around", "{{user}} checks the door"}).Draw(rt, "typed")
				a.Model.Queue("narration", mock.Reply{Text: "Typed narration."})
				if rec := a.Post("/action", harness.Command(text)); rec.Code == 200 {
					totalOps++
				}
				a.Done()
			case "action_continue":
				a.Model.Queue("narration", mock.Reply{Text: "Continued narration."})
				if rec := a.Post("/action", harness.Command("")); rec.Code == 200 {
					totalOps++
				}
				a.Done()
			case "action_guide":
				a.Model.Queue("narration", mock.Reply{Text: "Guided narration."})
				if rec := a.Post("/action", harness.Command("/guide focus on the wind")); rec.Code == 200 {
					totalOps++
				}
				a.Done()
			case "action_guide_blank":
				revBefore := a.Ledger.Revision()
				rec := a.Post("/action", harness.Command("/guide   "))
				if rec.Code != 400 {
					rt.Fatalf("blank /guide = %d %s", rec.Code, rec.Body)
				}
				if a.Ledger.Revision() != revBefore {
					rt.Fatalf("blank /guide moved revision %d -> %d", revBefore, a.Ledger.Revision())
				}
			case "action_impersonate":
				cmd := rapid.SampledFrom([]string{"/impersonate", "/impersonate I test the handle."}).Draw(rt, "imp")
				a.Model.Queue("narration", mock.Reply{Text: "Impersonated line."})
				if rec := a.Post("/action", harness.Command(cmd)); rec.Code == 200 {
					totalOps++
				}
				a.Done()
			case "retry":
				// A typed Input has no Retry, so no call would take a reply.
				if lastMsg.Kind != story.MessageTypedInput {
					a.Model.Queue("narration", mock.Reply{Text: "Retried text."})
				}
				rec := a.Post("/swipe/new", url.Values{"message": {fmt.Sprint(lastMsg.ID)}})
				if lastMsg.Kind == story.MessageTypedInput {
					if rec.Code != 400 {
						rt.Fatalf("retry typed input = %d %s", rec.Code, rec.Body)
					}
				} else if rec.Code == 200 {
					totalOps++
				}
				a.Done()
			case "guided_retry":
				a.Model.Queue("narration", mock.Reply{Text: "Guided first."}, mock.Reply{Text: "Guided retried."})
				a.Run("/guide inspect the floor")
				entriesNow := storyHistoryAll()
				guided := entriesNow[len(entriesNow)-1]
				seenReqs := len(a.Model.Requests())
				if rec := a.Post("/swipe/new", url.Values{"message": {fmt.Sprint(guided.ID)}}); rec.Code != 200 {
					rt.Fatalf("guided retry = %d %s", rec.Code, rec.Body)
				}
				a.Done()
				entriesAfter := storyHistoryAll()
				retried := entriesAfter[len(entriesAfter)-1]
				if retried.SwipeCount < 2 {
					rt.Fatalf("guided retry did not add swipe: %+v", retried)
				}
				var retryNarr string
				for _, req := range a.Model.Requests()[seenReqs:] {
					if mock.KindOf(req) == "narration" {
						retryNarr = harness.RequestText(req)
					}
				}
				if !strings.Contains(retryNarr, "<Guide>") || !strings.Contains(retryNarr, "inspect the floor") {
					rt.Fatalf("guided retry did not send <Guide> direction to model:\n%s", retryNarr)
				}
				totalOps++
			case "switch_swipe":
				if lastMsg.SwipeCount >= 2 && rapid.Bool().Draw(rt, "valid_idx") {
					idx := rapid.IntRange(0, lastMsg.SwipeCount-1).Draw(rt, "idx")
					rec := a.Post(fmt.Sprintf("/message/%d/swipe/%d", lastMsg.ID, idx), url.Values{})
					if rec.Code != 200 {
						rt.Fatalf("valid switch %d/%d = %d %s", lastMsg.ID, idx, rec.Code, rec.Body)
					}
					totalOps++
				} else {
					oob := lastMsg.SwipeCount
					rec := a.Post(fmt.Sprintf("/message/%d/swipe/%d", lastMsg.ID, oob), url.Values{})
					if rec.Code != 400 {
						rt.Fatalf("oob switch %d/%d = %d %s", lastMsg.ID, oob, rec.Code, rec.Body)
					}
				}
			case "edit_valid":
				targetIdx := rapid.IntRange(0, len(entries)-1).Draw(rt, "edit_msg")
				target := entries[targetIdx]
				// Preserve the two seeded scenario opening swipes (indices 0 and 1).
				if target.ID == openingID && target.ActiveSwipeIndex < 2 {
					continue
				}
				// Seed offered options when editing the last Narration so we prove Edit clears them.
				if target.ID == lastMsg.ID && story.IsNarrationKind(target.Kind) {
					if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
						return tx.SetDock(story.Dock{Offered: []string{"opt A", "opt B"}})
					}); err != nil {
						rt.Fatal(err)
					}
					lastRev = a.Ledger.Revision()
				}
				newText := rapid.SampledFrom([]string{"Edited line.", "{{user}} adjusts the lamp."}).Draw(rt, "edit_text")
				wantText := strings.ReplaceAll(newText, "{{user}}", "Amy")
				rec := a.Post(fmt.Sprintf("/history/%d", target.ID), url.Values{"text": {newText}})
				if rec.Code != 200 {
					rt.Fatalf("valid edit = %d %s", rec.Code, rec.Body)
				}
				after := storyHistoryAll()
				if got := after[targetIdx].Text; got != wantText {
					rt.Fatalf("edit saved %q, want %q", got, wantText)
				}
				if target.ID == lastMsg.ID && story.IsNarrationKind(target.Kind) {
					dock, err := a.Reader.OptionsDock(ctx, a.Game)
					if err != nil {
						rt.Fatal(err)
					}
					if len(dock.Options) != 0 {
						rt.Fatalf("edit on last narration left options %v", dock.Options)
					}
				}
				totalOps++
			case "edit_empty":
				targetIdx := rapid.IntRange(0, len(entries)-1).Draw(rt, "empty_msg")
				target := entries[targetIdx]
				beforeText := target.Text
				revBefore := a.Ledger.Revision()
				blank := rapid.SampledFrom([]string{"", "   ", "\t\n"}).Draw(rt, "blank")
				rec := a.Post(fmt.Sprintf("/history/%d", target.ID), url.Values{"text": {blank}})
				if rec.Code != 400 {
					rt.Fatalf("empty edit = %d %s", rec.Code, rec.Body)
				}
				if a.Ledger.Revision() != revBefore {
					rt.Fatalf("empty edit moved revision %d -> %d", revBefore, a.Ledger.Revision())
				}
				after := storyHistoryAll()
				if got := after[targetIdx].Text; got != beforeText {
					rt.Fatalf("empty edit changed text %q -> %q", beforeText, got)
				}
			case "delete":
				rec := a.Post("/history/delete", url.Values{"message": {fmt.Sprint(lastMsg.ID)}})
				switch {
				case len(entries) == 1:
					if rec.Code != 400 || !strings.Contains(rec.Body.String(), "The story keeps its last message") {
						rt.Fatalf("delete opening = %d %s", rec.Code, rec.Body)
					}
				case rec.Code != 200:
					rt.Fatalf("delete last = %d %s", rec.Code, rec.Body)
				default:
					totalOps++
				}
			case "held_stop":
				release := a.Held("held look", mock.Reply{Text: "Stopped answer."})
				stopRec := a.Post("/status/reset-busy", url.Values{})
				release()
				if stopRec.Code != 200 || stopRec.Body.String() != "reset" {
					rt.Fatalf("stop = %d %s", stopRec.Code, stopRec.Body)
				}
				stops++
				a.WaitLate(stops)
				totalOps++
			}

			checkInvariants()
		}
	})
	if totalOps == 0 {
		t.Fatal("rapid sequence executed 0 accepted operations")
	}
}
