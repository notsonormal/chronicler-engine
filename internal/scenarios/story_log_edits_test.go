package scenarios_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func msgForm(id any) url.Values {
	return url.Values{"message": {fmt.Sprint(id)}}
}

// [docs/specs/story_log.md] SCENARIO: 1
func TestDeleteLastBetweenActionsKeepsDeletedNarrationAbsent(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "Narration A"}, mock.Reply{Text: "Narration B"})
	a.Run("examine room")
	rows := a.Rows()
	if rec := a.Post("/history/delete", msgForm(rows[len(rows)-1].ID)); rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	a.Run("look around")
	rows = a.Rows()
	var inputs int
	for _, r := range rows {
		if !story.IsNarrationKind(r.Kind) {
			inputs++
		}
		if story.IsNarrationKind(r.Kind) && r.Text == "Narration A" {
			t.Fatalf("deleted narration A still present: %+v", rows)
		}
	}
	if inputs != 2 || rows[len(rows)-1].Text != "Narration B" {
		t.Fatalf("inputs=%d rows=%+v", inputs, rows)
	}
}

// [docs/specs/story_log.md] SCENARIO: 2
func TestDeleteMidSequenceRemovesTargetedNarration(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "Narration A"}, mock.Reply{Text: "Narration B"}, mock.Reply{Text: "Narration C"})
	a.Run("examine room")
	a.Run("look around")
	rows := a.Rows()
	if rec := a.Post("/history/delete", msgForm(rows[len(rows)-1].ID)); rec.Code != 200 {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	a.Run("check door")
	rows = a.Rows()
	var inputs int
	for _, r := range rows {
		if !story.IsNarrationKind(r.Kind) {
			inputs++
		}
		if story.IsNarrationKind(r.Kind) && r.Text == "Narration B" {
			t.Fatalf("deleted narration B still present: %+v", rows)
		}
	}
	if inputs != 3 {
		t.Fatalf("inputs=%d want 3", inputs)
	}
}

// [docs/specs/story_log.md] SCENARIO: 3
func TestDeletingNarrationLeavesTypedInputThatRefusesRetry(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "Narration A"})
	a.Run("examine room")
	rows := a.Rows()
	if rec := a.Post("/history/delete", msgForm(rows[len(rows)-1].ID)); rec.Code != 200 {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	rows = a.Rows()
	last := rows[len(rows)-1]
	if last.Kind != story.MessageTypedInput {
		t.Fatalf("last = %+v", last)
	}
	rec := a.Post("/swipe/new", msgForm(last.ID))
	if rec.Code != 400 {
		t.Fatalf("retry typed input = %d %s", rec.Code, rec.Body)
	}
	if a.Get("/debug/is_busy").Body.String() != "false" {
		t.Fatal("still busy")
	}
}

// [docs/specs/story_log.md] SCENARIO: 4
func TestDeleteLastRemovesRenderedLogEntry(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "Narration A"})
	a.Run("examine room")
	before := entries(storyLogHTML(a))
	if len(before) < 2 {
		t.Fatalf("entries = %d", len(before))
	}
	rows := a.Rows()
	rec := a.Post("/history/delete", msgForm(rows[len(rows)-1].ID))
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("delete: %d %q", rec.Code, rec.Body)
	}
	after := entries(storyLogHTML(a))
	if len(after) != len(before)-1 {
		t.Fatalf("before=%d after=%d", len(before), len(after))
	}
}

// [docs/specs/story_log.md] SCENARIO: 8
func TestEditMissingMessageAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	before := a.Rows()
	rec := a.Post("/history/999999", url.Values{"text": {"new text"}})
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "Message not found") {
		t.Fatalf("edit missing = %d %s", rec.Code, rec.Body)
	}
	after := a.Rows()
	if len(after) != len(before) || after[0].Text != before[0].Text {
		t.Fatalf("story changed: %+v vs %+v", before, after)
	}
}

// [docs/specs/story_log.md] SCENARIO: 9
func TestDeleteOnOpeningAloneAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	opening := a.Rows()
	rec := a.Post("/history/delete", msgForm(opening[0].ID))
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "The story keeps its last message") {
		t.Fatalf("delete opening = %d %s", rec.Code, rec.Body)
	}
	if got := a.Rows(); len(got) != 1 || got[0].ID != opening[0].ID {
		t.Fatalf("rows = %+v", got)
	}
}

// [docs/specs/story_log.md] SCENARIO: 11
func TestDeleteLastInLongStoryRemovesRenderedEntry(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.StoryOf(53)
	before := entries(storyLogHTML(a))
	if len(before) != 50 {
		t.Fatalf("entries = %d", len(before))
	}
	rows := a.Rows()
	fourthID := rows[3].ID
	if fromBefore := entries(a.Get(fmt.Sprintf("/screen?parts=story-log&story_from=%d", fourthID)).Body.String()); len(fromBefore) != 50 {
		t.Fatalf("fromBefore = %d", len(fromBefore))
	}
	deletedID := rows[len(rows)-1].ID
	rec := a.Post("/history/delete", msgForm(deletedID))
	if rec.Code != 200 {
		t.Fatalf("delete = %d %s", rec.Code, rec.Body)
	}
	after := entries(storyLogHTML(a))
	if len(after) != 50 {
		t.Fatalf("after entries = %d", len(after))
	}
	if !strings.Contains(after[0], "Message 3<") {
		t.Errorf("first entry is not Message 3: %s", after[0])
	}
	if !strings.Contains(after[49], "Message 52") {
		t.Errorf("last entry is not Message 52: %s", after[49])
	}
	for _, e := range after {
		if strings.Contains(e, "Message 53") {
			t.Errorf("deleted message still shown: %s", e)
		}
	}

	fromAfter := entries(a.Get(fmt.Sprintf("/screen?parts=story-log&story_from=%d", fourthID)).Body.String())
	if len(fromAfter) != 49 {
		t.Fatalf("fromAfter = %d, want 49", len(fromAfter))
	}
	if !strings.Contains(fromAfter[0], "Message 4<") || !strings.Contains(fromAfter[48], "Message 52") {
		t.Errorf("fromAfter slice = first:%s last:%s", fromAfter[0], fromAfter[48])
	}
}

// [docs/specs/story_log.md] SCENARIO: 14
func TestEditAnswersEmptyAndStoryLogShowsNewText(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "Initial text."})
	a.Run("look")
	rows := a.Rows()
	last := rows[len(rows)-1]
	rec := a.Post(fmt.Sprintf("/history/%d", last.ID), url.Values{"text": {"Edited text."}})
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("edit = %d %q", rec.Code, rec.Body)
	}
	got := entries(storyLogHTML(a))
	if !strings.Contains(got[len(got)-1], "Edited text.") {
		t.Errorf("story log does not show edited text: %s", got[len(got)-1])
	}
}

// [docs/specs/story_log.md] SCENARIO: 16
func TestEditingMessageReplacesUserPlaceholder(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.PersonaSeed("Julian", "A courier.")))
	a.Model.Queue("narration", mock.Reply{Text: "Original."})
	a.Run("look")
	rows := a.Rows()
	last := rows[len(rows)-1]
	rec := a.Post(fmt.Sprintf("/history/%d", last.ID), url.Values{"text": {"{{user}} steps past {{persona_background}}."}})
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("edit = %d %q", rec.Code, rec.Body)
	}
	want := "Julian steps past {{persona_background}}."
	rows = a.Rows()
	if rows[len(rows)-1].Text != want {
		t.Fatalf("saved text = %q, want %q", rows[len(rows)-1].Text, want)
	}
	got := entries(storyLogHTML(a))
	if !strings.Contains(got[len(got)-1], want) {
		t.Errorf("rendered entry missing %q: %s", want, got[len(got)-1])
	}
}

// [docs/specs/story_log.md] SCENARIO: 19
func TestWorldDescriptionLeavesStoryLogWithOpeningNarration(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Description = "A tall tower."
	}))
	a.StoryOf(53)
	body := storyLogHTML(a)
	if len(entries(body)) != 50 {
		t.Fatalf("entries = %d", len(entries(body)))
	}
	if strings.Contains(body, "world-description") {
		t.Errorf("world description still shown: %s", body)
	}

	openingID := a.Rows()[0].ID
	full := a.Get(fmt.Sprintf("/screen?parts=story-log&story_from=%d", openingID)).Body.String()
	if len(entries(full)) != 53 {
		t.Fatalf("full entries = %d, want 53", len(entries(full)))
	}
	if strings.Contains(full, "load-earlier-btn") {
		t.Errorf("load-earlier-btn still shown at opening: %s", full)
	}
	if !strings.Contains(full, "world-description") || !strings.Contains(full, "A tall tower.") {
		t.Errorf("world description missing at opening: %s", full)
	}
}

// [docs/specs/story_log.md] SCENARIO: 21
func TestNarrationInputAndOpeningRetryShowNoImage(t *testing.T) {
	t.Parallel()
	t.Run("narration input and opening retry", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		opening := a.Rows()[0]
		a.Model.Queue("narration", mock.Reply{Text: "Retry opening.\n\n" + images + "\n\nAfter."})
		if rec := a.Post("/swipe/new", msgForm(opening.ID)); rec.Code != 200 {
			t.Fatalf("retry opening = %d %s", rec.Code, rec.Body)
		}
		a.Done()
		openingHTML := entries(storyLogHTML(a))[0]
		if strings.Contains(openingHTML, "<img") {
			t.Errorf("opening retry rendered image: %s", openingHTML)
		}

		a.Model.Queue("narration", mock.Reply{Text: "Narrated.\n\n" + images + "\n\nEnd."})
		a.Run("Look.\n\n" + images)
		got := entries(storyLogHTML(a))
		for _, idx := range []int{1, 2} {
			if strings.Contains(got[idx], "<img") || strings.Contains(got[idx], "<p></p>") {
				t.Errorf("entry %d rendered image or empty paragraph: %s", idx, got[idx])
			}
		}
	})

	t.Run("opening retry after world gains a scenario", func(t *testing.T) {
		t.Parallel()
		ctx := context.Background()
		a := harness.New(t)
		a.Model.Queue("narration", mock.Reply{Text: "Retry opening.\n\n" + images})
		if rec := a.Post("/swipe/new", msgForm(a.Rows()[0].ID)); rec.Code != 200 {
			t.Fatalf("retry opening = %d %s", rec.Code, rec.Body)
		}
		a.Done()

		game, err := a.Store.Game(ctx, a.Game)
		if err != nil {
			t.Fatal(err)
		}
		if err := a.Store.UpdateWorld(ctx, game.WorldKey, storetest.OnWorld(func(w *world.World) error {
			added := w.Scenarios[0]
			added.ID = "added_later"
			w.Scenarios = append(w.Scenarios, added)
			return nil
		})); err != nil {
			t.Fatal(err)
		}
		if opening := entries(storyLogHTML(a))[0]; strings.Contains(opening, "<img") {
			t.Errorf("the Retry of the opening shows an image: %s", opening)
		}
	})
}

// [docs/specs/story_log.md] SCENARIO: 27
func TestDeleteLastMessageClearsFailureLineOptionsFailureAndOfferedSet(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Run("look")
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		if err := tx.SetFailure(&failure.Failure{Line: "Narrator failed", Raw: "down"}); err != nil {
			return err
		}
		return tx.SetDock(story.Dock{Offered: []string{"Search the desk"}})
	}); err != nil {
		t.Fatal(err)
	}
	if st := a.Status(); !strings.Contains(st, `data-status="failed"`) {
		t.Fatalf("status before delete = %s", st)
	}
	if dock := a.Screen("options-dock"); !strings.Contains(dock, "Search the desk") {
		t.Fatalf("dock before delete = %s", dock)
	}

	rows := a.Rows()
	if rec := a.Post("/history/delete", msgForm(rows[len(rows)-1].ID)); rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("delete = %d %q", rec.Code, rec.Body)
	}
	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) {
		t.Fatalf("status after delete = %s", st)
	}
	if dock := a.Screen("options-dock"); strings.Contains(dock, "options-strip") || strings.Contains(dock, "options-notice") {
		t.Fatalf("dock after delete = %s", dock)
	}

	b := harness.New(t)
	b.Model.Queue("narration", mock.Reply{Text: "You listen."})
	b.Run("listen")
	if err := b.Store.Update(ctx, b.Game, func(tx ports.GameTx) error {
		return tx.SetDock(story.Dock{Failure: &failure.Failure{Line: "Options failed", Raw: "bad output"}})
	}); err != nil {
		t.Fatal(err)
	}
	if dock := b.Screen("options-dock"); !strings.Contains(dock, "options-notice") {
		t.Fatalf("dock before second delete = %s", dock)
	}

	rows = b.Rows()
	if rec := b.Post("/history/delete", msgForm(rows[len(rows)-1].ID)); rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("second delete = %d %q", rec.Code, rec.Body)
	}
	if dock := b.Screen("options-dock"); strings.Contains(dock, "options-notice") || strings.Contains(dock, "options-strip") {
		t.Fatalf("dock after second delete = %s", dock)
	}
}
