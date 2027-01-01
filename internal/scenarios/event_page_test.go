package scenarios_test

import (
	"net/url"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// [docs/specs/triggers.md] SCENARIO: 21
func TestEventPageSavesEachConditionAndSaysWhenItComes(t *testing.T) {
	t.Parallel()
	a := appWithTriggerWorld(t, []world.Trigger{
		{Key: "bell", Narration: &world.TriggerNarration{Name: "The bell", Direction: "It tolls."}},
		{Key: "crowd", CharacterID: "aria", Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 3},
			Narration: &world.TriggerNarration{Name: "Crowd", Direction: "People gather."}},
		{Key: "quiet_hum", Nudge: "A low hum."},
	}, false)
	page := func(key string) string { return getHTML(t, a, editURI("keep", "trigger/"+key)) }
	save := func(key, name string, values ...string) {
		t.Helper()
		form := url.Values{name: values}
		if rec := a.Post("/worlds/keep/events/"+key, form); rec.Code != 200 {
			t.Fatalf("save %s=%v: %d %s", name, values, rec.Code, rec.Body)
		}
	}
	stored := func(key string) world.Trigger {
		for _, tr := range storedWorld(t, a, "keep").Triggers {
			if string(tr.Key) == key {
				return tr
			}
		}
		t.Fatalf("no Trigger %s", key)
		return world.Trigger{}
	}

	contains(t, page("bell"), "Comes: At once, with the first Narration of the Game.", "Add a condition below to make it wait.", "Place condition</summary>", "Meeting condition</summary>")
	contains(t, page("quiet_hum"), `value="" placeholder="Quiet hum"`)

	save("bell", "place", "hall")
	save("bell", "after", "4")
	contains(t, page("bell"), "After 4 Narrations of the Game, in Great Hall.", "It happens once.")
	save("bell", "character", "bram")
	save("bell", "meets", "not_met")
	if got := stored("bell").Requirement; got == nil || got.Operator != world.OperatorEq || got.Threshold != 0 {
		t.Fatalf("meeting = %+v, want not met yet", got)
	}
	contains(t, page("bell"), "when the player has not met Bram yet")
	save("bell", "character", "")
	save("bell", "place", "")
	save("bell", "after", "")
	if got := stored("bell"); got.Requirement != nil || got.CharacterID != "" || got.Place() != "" || got.After != nil {
		t.Fatalf("conditions are kept: %+v", got)
	}

	// A stored condition that the page cannot make is shown and kept by other edits.
	contains(t, page("crowd"), "the player has met Aria at least 3 times", "This page cannot make this condition.")
	save("crowd", "name", "A crowd")
	save("crowd", "repeat", "false", "true")
	if got := stored("crowd"); got.Requirement == nil || got.Requirement.Threshold != 3 || !got.Repeat {
		t.Fatalf("stored = %+v", got)
	}

	note := a.Post("/worlds/keep/events/crowd", url.Values{"kind": {"nudge"}}).Body.String()
	contains(t, note, "is now a Nudge", "It no longer repeats.")
	save("crowd", "every", "2")
	contains(t, page("crowd"), "then every 2 Narrations", "Only you see it.")
	if rec := a.Post("/worlds/keep/events/crowd", url.Values{"after": {"soon"}}); rec.Code != 400 {
		t.Fatalf("after=soon: %d %s", rec.Code, rec.Body)
	}
}
