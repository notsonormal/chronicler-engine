package scenarios_test

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

var entryTag = regexp.MustCompile(`<div class="log-entry[^"]*" id="entry-(\d+)"`)

func entries(body string) []string {
	at := entryTag.FindAllStringIndex(body, -1)
	out := make([]string, len(at))
	for i, loc := range at {
		end := len(body)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		out[i] = body[loc[0]:end]
	}
	return out
}

func storyLogHTML(a *harness.App) string { return a.Screen("story-log") }

const images = "![local](data/images/a.png)\n\n![remote](https://example.com/b.png)"

func worldWithImages() harness.Option {
	return harness.WithSeed(func(s *ports.Shipped) {
		w := &s.Worlds[0]
		w.Description = "A tall tower for {{user}}.\n\n" + images + "\n\n- first\n- second"
		w.Scenarios[0].Text = "You stand on the roof.\n\n" + images + "\n\nThe wind howls."
	})
}

// [docs/specs/story_log.md] SCENARIO: 5
func TestTheStoryLogFragmentDeclaresNoLogContainer(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Run("look")
	body := storyLogHTML(a)
	if len(entries(body)) < 2 || !strings.Contains(body, `class="log-entry`) {
		t.Fatalf("no .log-entry markup: %s", body)
	}
	for _, banned := range []string{`id="story-log"`, `class="story-log"`} {
		if strings.Contains(body, banned) {
			t.Errorf("the fragment declares %s", banned)
		}
	}
}

// [docs/specs/story_log.md] SCENARIO: 10
func TestTheStoryLogOfALongStoryEndsAtTheLastMessage(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	enableRoomChange(t, a)
	a.StoryOf(53)
	got := entries(storyLogHTML(a))
	if len(got) != 50 {
		t.Fatalf("%d entries", len(got))
	}
	if !strings.Contains(got[0], "Message 4") || strings.Contains(got[0], "Message 3<") {
		t.Errorf("the first entry is not the fourth Message: %s", got[0])
	}
	last := got[49]
	if !strings.Contains(last, "Message 53") {
		t.Errorf("the last entry is not the last Message: %s", last)
	}
	for i, e := range got {
		if !strings.Contains(e, "edit-btn") {
			t.Errorf("entry %d lacks edit-btn", i)
		}
		isLast := i == len(got)-1
		if strings.Contains(e, "delete-btn") != isLast {
			t.Errorf("entry %d delete-btn = %v, want %v", i, strings.Contains(e, "delete-btn"), isLast)
		}
		if strings.Contains(e, `hx-post="/swipe/new"`) != isLast {
			t.Errorf("entry %d retry = %v, want %v", i, strings.Contains(e, `hx-post="/swipe/new"`), isLast)
		}
		if strings.Contains(e, "room-btn") != isLast {
			t.Errorf("entry %d room-btn = %v, want %v", i, strings.Contains(e, "room-btn"), isLast)
		}
		if strings.Contains(e, "rewrite-btn") != isLast {
			t.Errorf("entry %d rewrite-btn = %v, want %v", i, strings.Contains(e, "rewrite-btn"), isLast)
		}
		if strings.Contains(e, "retrigger-btn") {
			t.Errorf("entry %d carries retrigger-btn", i)
		}
	}
}

// [docs/specs/story_log.md] SCENARIO: 12
func TestInALongStoryTheOldestEntryOfTheStoryLogShowsItsRoom(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Map.Regions[0].Rooms[0].Name = "Test Room"
	}))
	a.StoryOf(53)
	got := entries(storyLogHTML(a))
	if len(got) != 50 {
		t.Fatalf("%d entries", len(got))
	}
	if !strings.Contains(got[0], `class="location-header">Test Room<`) {
		t.Errorf("the oldest entry shows no room: %s", got[0])
	}
	for i, e := range got[1:] {
		if strings.Contains(e, "location-header") {
			t.Errorf("entry %d shows a room: %s", i+1, e)
		}
	}
}

// [docs/specs/story_log.md] SCENARIO: 7
func TestTheStoryLogShowsTheTextWhileTheAnalysisHoldsTheJob(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gate := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Text: "The door creaks open."})
	a.Model.Queue("quantifier", mock.Reply{Text: `{"characters_present":["ann"],"movement":{"destination":null}}`, Gate: gate})
	a.Act("open the door")
	<-a.Model.Started()
	<-a.Model.Started()
	defer func() { close(gate); a.Done() }()
	got := entries(storyLogHTML(a))
	if len(got) != 3 || !strings.Contains(got[2], "The door creaks open.") {
		t.Fatalf("the log does not hold the Narration: %v", got)
	}
	status := a.Status()
	if !strings.Contains(status, `data-status="thinking"`) || !strings.Contains(status, "Quantifying…") {
		t.Errorf("status: %s", status)
	}
}

// [docs/specs/story_log.md] SCENARIO: 17
func TestANewGameShowsTheWorldDescriptionAboveTheOpeningAndThePromptDoesNotChange(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Description = "A tall tower for {{user}}.\n\n- first\n- second"
	}))
	body := storyLogHTML(a)
	block := strings.Index(body, `class="world-description"`)
	first := strings.Index(body, `class="log-entry`)
	if block < 0 || first < 0 || block > first {
		t.Fatalf("the description block is not above the first entry: %s", body)
	}
	if !regexp.MustCompile(`<details class="world-description"[^>]* open`).MatchString(body) {
		t.Errorf("the block is not open: %s", body)
	}
	for _, want := range []string{"A tall tower for Amy.", "<ul>", "<li>first</li>"} {
		if !strings.Contains(body[block:first], want) {
			t.Errorf("the block lacks %q: %s", want, body[block:first])
		}
	}
	if strings.Contains(body, "{{user}}") {
		t.Error("the variable stays in the log")
	}
	if rows := a.Rows(); len(rows) != 1 {
		t.Fatalf("the story holds %d Messages, want the opening only", len(rows))
	}

	a.Run("look")
	narrator := a.Model.Requests()[0]
	var prompt string
	for _, m := range narrator.Messages {
		prompt += m.Text + "\n"
	}
	lore := regexp.MustCompile(`(?s)<WorldLore>(.*?)</WorldLore>`).FindStringSubmatch(prompt)
	if lore == nil || strings.Count(prompt, "A tall tower for Amy.") != 1 || !strings.Contains(lore[1], "A tall tower for Amy.") {
		t.Errorf("the description is not once in <WorldLore>: %s", prompt)
	}
	// The history is the opening Narration and the Action: the Action is the last Message,
	// so it shows as <LatestMessage> and no <PlayerInput> block repeats it.
	history := regexp.MustCompile(`(?s)<ConversationHistory>\n(.*?)\n</ConversationHistory>`).FindStringSubmatch(prompt)
	last := regexp.MustCompile(`(?s)<LatestMessage>\n(.*?)\n</LatestMessage>`).FindStringSubmatch(prompt)
	if history == nil || strings.TrimSpace(history[1]) != "You stand on the roof." || last == nil || last[1] != "look" ||
		strings.Contains(prompt, "<PlayerInput>") {
		t.Errorf("the history is not the opening and the Input: %s", prompt)
	}
	if strings.Contains(history[1], "A tall tower") {
		t.Errorf("the history holds the description: %s", prompt)
	}
}

// [docs/specs/story_log.md] SCENARIO: 18
func TestAWorldWithAnEmptyDescriptionShowsNoDescriptionBlock(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) { s.Worlds[0].Description = "  \n" }))
	body := storyLogHTML(a)
	if !strings.Contains(body, "You stand on the roof.") || strings.Contains(body, "world-description") {
		t.Fatalf("%s", body)
	}
}

// [docs/specs/story_log.md] SCENARIO: 20
func TestTheOpeningNarrationAndTheWorldDescriptionShowEveryImageLocalOrRemote(t *testing.T) {
	t.Parallel()
	a := harness.New(t, worldWithImages())
	body := storyLogHTML(a)
	block := body[strings.Index(body, `class="world-description"`):strings.Index(body, `class="log-entry`)]
	opening := entries(body)[0]
	for name, part := range map[string]string{"description": block, "opening": opening} {
		for _, want := range []string{`src="data/images/a.png"`, `alt="local"`, `src="https://example.com/b.png"`, `alt="remote"`} {
			if !strings.Contains(part, want) {
				t.Errorf("the %s lacks %s: %s", name, want, part)
			}
		}
	}
}

// [docs/specs/story_log.md] SCENARIO: 22
func TestNoImageLineOfTheOpeningNarrationOrTheDescriptionReachesAPrompt(t *testing.T) {
	t.Parallel()
	a := harness.New(t, worldWithImages())
	if opening := a.Rows()[0].Text; !strings.Contains(opening, "![remote](https://example.com/b.png)") {
		t.Fatalf("the stored opening holds no image line: %s", opening)
	}
	a.Run("look")
	requests := a.Model.Requests()
	if len(requests) != 2 {
		t.Fatalf("%d model calls, want the Narrator and the Quantifier", len(requests))
	}
	for i, req := range requests {
		for _, m := range req.Messages {
			if strings.Contains(m.Text, "![") || strings.Contains(m.Text, "example.com/b.png") || strings.Contains(m.Text, "data/images/a.png") {
				t.Errorf("call %d holds an image line: %s", i, m.Text)
			}
		}
	}
	var narrator string
	for _, m := range requests[0].Messages {
		narrator += m.Text
	}
	if !strings.Contains(narrator, "A tall tower for Amy.") || !strings.Contains(narrator, "- first") ||
		!strings.Contains(narrator, "You stand on the roof.") || !strings.Contains(narrator, "The wind howls.") {
		t.Errorf("the text around the images is missing: %s", narrator)
	}
	calls := a.Calls()
	if len(calls) != 2 {
		t.Fatalf("%d call records", len(calls))
	}
	for _, c := range calls {
		if strings.Contains(string(c.RawRequest), "![") || strings.Contains(string(c.RawRequest), "example.com/b.png") {
			t.Errorf("the record of the %s call holds an image line: %s", c.Role, c.RawRequest)
		}
	}
}

// [docs/specs/story_log.md] SCENARIO: 23
func TestANarrationShowsALinkOnlyToAWebAddress(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "Read [the sign](javascript:alert(document.domain)) and [the notice](https://example.com/notice)."})
	a.Run("look")
	last := entries(storyLogHTML(a))
	got := last[len(last)-1]
	// data-raw-text keeps the source for the edit form; the shown text is the span.
	if !strings.Contains(got, "[the sign](javascript:alert(document.domain)) and [the notice](https://example.com/notice)") {
		t.Errorf("the edit form does not get the raw Markdown: %s", got)
	}
	_, got, _ = strings.Cut(got, `<span class="text">`)
	got, _, _ = strings.Cut(got, "</span>")
	if strings.Contains(got, "javascript:") || strings.Contains(got, "<a href=\"javascript") {
		t.Errorf("the unsafe link shows: %s", got)
	}
	if !strings.Contains(got, "Read the sign and ") {
		t.Errorf("the words of the first link are missing: %s", got)
	}
	if !strings.Contains(got, `<a href="https://example.com/notice">the notice</a>`) {
		t.Errorf("the web link is missing: %s", got)
	}
}

// [docs/specs/story_log.md] SCENARIO: 26
func TestANarrationParagraphThatStartsWithSpacesShowsAsPlainStoryTextNotACodeBlock(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "The first paragraph.\n\n    The indented paragraph.\n\nThe last paragraph."})
	a.Run("look")
	all := entries(storyLogHTML(a))
	got := all[len(all)-1]
	if strings.Contains(got, "<pre") || strings.Contains(got, "<code") {
		t.Errorf("the Narration holds a code block: %s", got)
	}
	if !strings.Contains(got, "<p>The indented paragraph.</p>") {
		t.Errorf("the paragraph is not plain story text: %s", got)
	}
}

var (
	buttonRe    = regexp.MustCompile(`<button\b([^>]*)>(.*?)</button>`)
	svgRe       = regexp.MustCompile(`<svg\b[^>]*>`)
	htmlTagRe   = regexp.MustCompile(`<[^>]*>`)
	storyAttrRe = regexp.MustCompile(`([a-z-]+)="([^"]*)"`)
)

func attrsOf(tag string) map[string]string {
	out := map[string]string{}
	for _, m := range storyAttrRe.FindAllStringSubmatch(tag, -1) {
		out[m[1]] = m[2]
	}
	return out
}

// [docs/specs/story_log.md] SCENARIO: 6
func TestEveryIconOnlyControlInStoryLogHasAccessibleName(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "You look around."})
	a.Run("look")
	appendMessageWithEvent(t, a, story.MessageNarration, "The bell is near.",
		&story.EventRecord{TriggerKey: "omen", Name: "Omen", Direction: "The bell rings."})

	body := storyLogHTML(a)
	for _, control := range []string{"edit-btn", "delete-btn", "retrigger-btn", "swipe-btn"} {
		if !strings.Contains(body, control) {
			t.Fatalf("story log lacks %s: %s", control, body)
		}
	}
	for _, m := range buttonRe.FindAllStringSubmatch(body, -1) {
		attrs := attrsOf(m[1])
		name := attrs["aria-label"]
		if name == "" {
			name = strings.TrimSpace(htmlTagRe.ReplaceAllString(m[2], ""))
		}
		if strings.TrimSpace(name) == "" {
			t.Errorf("a button has no accessible name: %s", m[0])
		}
		if title := attrs["title"]; title != "" && name != title {
			t.Errorf("button title %q != accessible name %q: %s", title, name, m[0])
		}
	}
	svgs := svgRe.FindAllString(body, -1)
	if len(svgs) == 0 {
		t.Fatalf("expected svg icons in story log: %s", body)
	}
	for _, svg := range svgs {
		if !strings.Contains(svg, `aria-hidden="true"`) {
			t.Errorf("svg not hidden from assistive technology: %s", svg)
		}
	}
}

// [docs/specs/story_log.md] SCENARIO: 15
func TestStoryLogSendsRequestsThroughHtmxAndRendersEditControls(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First."})
	a.Run("look")
	appendMessageWithEvent(t, a, story.MessageImpersonateInput, "I listen.",
		&story.EventRecord{TriggerKey: "omen", Name: "Omen", Direction: "The bell rings."})

	body := storyLogHTML(a)
	all := entries(body)
	if len(all) < 2 {
		t.Fatalf("entries = %d", len(all))
	}
	rows := a.Rows()
	for i, entry := range all {
		id := rows[i].ID
		wantSave := fmt.Sprintf(`hx-post="/history/%d"`, id)
		if !strings.Contains(entry, wantSave) || !strings.Contains(entry, `hx-include="#edit-textarea"`) {
			t.Errorf("entry %d save control: %s", id, entry)
		}
		if !strings.Contains(entry, `class="cancel-btn"`) || !strings.Contains(entry, `aria-label="Cancel"`) {
			t.Errorf("entry %d cancel control: %s", id, entry)
		}
		if got := strings.Count(entry, "data-error-slot="); got != 1 ||
			!strings.Contains(entry, fmt.Sprintf(`data-error-slot="edit-%d" hidden></div></div>`, id)) {
			t.Errorf("entry %d edit error slot: %s", id, entry)
		}
	}

	lastID := rows[len(rows)-1].ID
	last := all[len(all)-1]
	wantVals := fmt.Sprintf(`hx-vals='{"message": %d}'`, lastID)
	for _, uri := range []string{"/history/delete", "/retrigger", "/swipe/new"} {
		if button := buttonWith(last, `hx-post="`+uri+`"`); !strings.Contains(button, wantVals) {
			t.Errorf("the control of %s does not name the last Message: %q in %s", uri, button, last)
		}
	}
	if del := buttonWith(last, `hx-post="/history/delete"`); !strings.Contains(del, `hx-confirm="Delete this message?"`) || !strings.Contains(del, "delete-btn") {
		t.Errorf("delete control: %s", del)
	}
	if !strings.Contains(buttonWith(last, `hx-post="/retrigger"`), "retrigger-btn") {
		t.Errorf("retrigger control: %s", last)
	}
	checkButtonsHTMX(t, body)

	if rec := a.Post("/swipe/new", msgForm(lastID)); rec.Code != 200 {
		t.Fatalf("retry = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	if got := a.Last().SwipeCount; got != 2 {
		t.Fatalf("the last Message has %d Swipes after a retry", got)
	}
	second := storyLogHTML(a)
	if !strings.Contains(second, fmt.Sprintf(`hx-post="/message/%d/swipe/0"`, lastID)) {
		t.Errorf("previous swipe control missing: %s", second)
	}
	checkButtonsHTMX(t, second)

	if rec := a.Post(fmt.Sprintf("/message/%d/swipe/0", lastID), url.Values{}); rec.Code != 200 {
		t.Fatalf("switch = %d %s", rec.Code, rec.Body)
	}
	first := storyLogHTML(a)
	if !strings.Contains(first, fmt.Sprintf(`hx-post="/message/%d/swipe/1"`, lastID)) {
		t.Errorf("next swipe control missing: %s", first)
	}
	checkButtonsHTMX(t, first)
}

func buttonWith(html, attr string) string {
	for _, m := range buttonRe.FindAllStringSubmatch(html, -1) {
		if strings.Contains(m[1], attr) {
			return m[1]
		}
	}
	return ""
}

func checkButtonsHTMX(t *testing.T, fragment string) {
	t.Helper()
	matches := buttonRe.FindAllStringSubmatch(fragment, -1)
	if len(matches) == 0 {
		t.Fatalf("fragment renders no buttons: %s", fragment)
	}
	for _, m := range matches {
		tag := m[1]
		sendsNothing := strings.Contains(tag, `onclick="showEditForm(`) ||
			strings.Contains(tag, `onclick="cancelEdit()"`) ||
			strings.Contains(tag, `onclick="openRewrite(`) ||
			strings.Contains(tag, "disabled")
		sendsHTMX := strings.Contains(tag, "hx-post=") || strings.Contains(tag, "hx-get=")
		if !sendsHTMX && !sendsNothing {
			t.Errorf("button neither uses htmx nor is local-only/disabled: %s", m[0])
		}
		if sendsHTMX && strings.Contains(tag, "onclick") {
			t.Errorf("htmx button also carries onclick: %s", m[0])
		}
	}
}

// [docs/specs/story_log.md] SCENARIO: 24
func TestRewriteControlShowsOnLastMessageOnly(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "The corridor stretches ahead."})
	a.Run("walk forward")

	all := entries(storyLogHTML(a))
	if len(all) != 3 {
		t.Fatalf("entries = %d, want 3", len(all))
	}
	for i, entry := range all {
		isLast := i == len(all)-1
		if strings.Contains(entry, "rewrite-btn") != isLast {
			t.Errorf("entry %d rewrite-btn = %v, want %v: %s", i, strings.Contains(entry, "rewrite-btn"), isLast, entry)
		}
	}

	if rec := a.Post("/history/delete", msgForm(a.Last().ID)); rec.Code != 200 {
		t.Fatalf("POST /history/delete = %d %s", rec.Code, rec.Body)
	}
	afterDel := entries(storyLogHTML(a))
	if len(afterDel) != 2 {
		t.Fatalf("entries after delete = %d, want 2", len(afterDel))
	}
	if strings.Contains(afterDel[0], "rewrite-btn") {
		t.Errorf("opening entry unexpectedly carries rewrite-btn: %s", afterDel[0])
	}
	if !strings.Contains(afterDel[1], `class="log-entry input`) || !strings.Contains(afterDel[1], "rewrite-btn") {
		t.Errorf("last typed Input entry missing rewrite-btn: %s", afterDel[1])
	}
}
