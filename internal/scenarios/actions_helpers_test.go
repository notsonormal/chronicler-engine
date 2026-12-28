package scenarios_test

import (
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// logEntry is one `.log-entry` of the story-log part.
type logEntry struct {
	Class    string // "input", "narration", ... without "location"
	Location string // the text of the room header, empty for none
	Event    string // the text of the event header, empty for none
	Text     string
}

var (
	storyEntryRe = regexp.MustCompile(`(?s)<div class="log-entry ([^"]*)"[^>]*>(.*?)<span class="text">(.*?)</span>`)
	locationRe   = regexp.MustCompile(`<span class="location-header">(.*?)</span>`)
	eventRe      = regexp.MustCompile(`<span class="event-header"><span class="visually-hidden">Event: </span>(.*?)</span>`)
)

// logEntries reads the entries of a `story-log` answer, oldest first.
func logEntries(body string) []logEntry {
	var out []logEntry
	for _, m := range storyEntryRe.FindAllStringSubmatch(body, -1) {
		e := logEntry{Class: strings.TrimSpace(strings.ReplaceAll(m[1], "location", "")), Text: html.UnescapeString(m[3])}
		if loc := locationRe.FindStringSubmatch(m[2]); loc != nil {
			e.Location = html.UnescapeString(loc[1])
		}
		if ev := eventRe.FindStringSubmatch(m[2]); ev != nil {
			e.Event = html.UnescapeString(ev[1])
		}
		out = append(out, e)
	}
	return out
}

// storyLogEntries is the entries that the story-log part shows now.
func storyLogEntries(a *harness.App) []logEntry { return logEntries(a.Screen("story-log")) }

// requireIdle fails the test unless the Game is free and the status display reads Idle.
func requireIdle(t *testing.T, a *harness.App) {
	t.Helper()
	if body := a.Get("/debug/is_busy").Body.String(); body != "false" {
		t.Errorf("the Game is still busy: %q", body)
	}
	if body := a.Status(); !strings.Contains(body, `data-status="idle"`) {
		t.Errorf("the status is not Idle: %s", body)
	}
}

// requireKinds fails unless the story holds these kinds of Messages, oldest first.
func requireKinds(t *testing.T, a *harness.App, want ...story.MessageKind) []story.Row {
	t.Helper()
	rows := a.Rows()
	if len(rows) != len(want) {
		t.Fatalf("the story holds %d Messages, want %d: %+v", len(rows), len(want), rows)
	}
	for i, row := range rows {
		if row.Kind != want[i] {
			t.Fatalf("Message %d is %s, want %s: %+v", i, row.Kind, want[i], rows)
		}
	}
	return rows
}
