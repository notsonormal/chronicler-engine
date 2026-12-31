package scenarios_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func httpFailure(status int, detail string) mock.Reply {
	return mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: status, Detail: detail}}
}

// [docs/specs/failure_display.md] SCENARIO: 5
func TestAGenerationErrorClampsToOneLineWithTheRawTextInTheDisclosure(t *testing.T) {
	t.Parallel()
	t.Run("network error clamped", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		a.Model.Queue("narration", mock.Reply{Err: &ports.ModelError{
			Kind: ports.ErrNetwork, URL: "http://127.0.0.1:9/chat/completions", Detail: "dial tcp: connection refused"}})
		a.Run("look")
		d := harness.CheckFailed(t, a.Status(), "The language model could not be reached.", "dial tcp: connection refused")
		if strings.Contains(d.Outside, "connection refused") {
			t.Errorf("the raw text is outside the disclosure: %s", d.Outside)
		}
	})

	t.Run("no internal kind", func(t *testing.T) {
		t.Parallel()
		cases := map[string]struct {
			err  *ports.ModelError
			line string
			raw  string
			// The first try and its retries.
			tries int
		}{
			"an HTTP failure": {
				&ports.ModelError{Kind: ports.ErrHTTP, Status: 503, Detail: "overloaded"},
				"The language model could not be reached.",
				"LLM error: LLM API returned HTTP 503: overloaded",
				4,
			},
			"an unreadable answer": {
				&ports.ModelError{Kind: ports.ErrParse, ExpectedFormat: "a text", Detail: "no text in it"},
				"The language model's answer could not be read.",
				"LLM error: Failed to parse LLM response as a text: no text in it",
				1,
			},
		}
		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					a := harness.New(t)
					a.Model.Queue("narration", slices.Repeat([]mock.Reply{{Err: tc.err}}, tc.tries)...)
					a.Run("look")
					d := harness.ReadDisclosure(a.Status())
					if d.Line != tc.line || d.Raw != tc.raw {
						t.Errorf("the status shows %q with %q, want %q with %q", d.Line, d.Raw, tc.line, tc.raw)
					}
				})
			})
		}
	})
}

// [docs/specs/failure_display.md] SCENARIO: 6
func TestAMissingPresetPicksTheMissingDataLineThatNamesIt(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithPresetsOfNovel("preset_that_is_gone", "quantifier_default"))
	a.Run("look")
	body := a.Status()
	d := harness.ReadDisclosure(body)
	if d.Line != "The data for this request is missing: the preset preset_that_is_gone." {
		t.Errorf("the line is %q", d.Line)
	}
	if d.Line == failure.Of(failure.Other, "").Line {
		t.Error("the line is the one of an unnamed failure")
	}
	if !strings.Contains(d.Raw, "preset_that_is_gone") || !strings.Contains(d.Raw, "not found") {
		t.Errorf("the disclosure does not name the missing preset: %q", d.Raw)
	}
	if strings.Contains(d.Outside, d.Raw) {
		t.Errorf("the raw text is outside the disclosure: %s", d.Outside)
	}
}

// [docs/specs/failure_display.md] SCENARIO: 7
func TestASpentTokenBudgetClampsToItsOwnLineWithTheCountsInTheDisclosure(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Err: &ports.ModelError{
		Kind: ports.ErrBudgetSpent, Detail: " (completion tokens: 4096, reasoning tokens: 4096)"}})
	a.Run("look")
	line := "The model spent its whole token budget on reasoning and wrote no answer."
	d := harness.CheckFailed(t, a.Status(), line, "completion tokens: 4096, reasoning tokens: 4096")
	if d.Line == failure.Of(failure.UnreadableAnswer, "").Line || d.Line == failure.Of(failure.Other, "").Line {
		t.Errorf("the line is not its own: %q", d.Line)
	}
	for _, instruction := range []string{"Check", "Settings", "increase", "raise", "Try"} {
		if strings.Contains(d.Line, instruction) {
			t.Errorf("the line gives an instruction (%q): %q", instruction, d.Line)
		}
	}
}

// [docs/specs/failure_display.md] SCENARIO: 8
func TestAnEmptyAnswerKeepsItsOwnLineAndSavesNoText(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := harness.New(t)
		a.Model.Queue("narration", mock.Reply{Text: ""}, mock.Reply{Text: ""}, mock.Reply{Text: ""}, mock.Reply{Text: ""})
		a.Run("look")
		d := harness.CheckFailed(t, a.Status(), "The language model gave an empty answer.", "LLM returned an empty response")
		if d.Line == failure.Of(failure.UnreadableAnswer, "").Line {
			t.Error("the line is the one of an unreadable answer")
		}
		if a.Narrations() != 1 || a.Inputs() != 0 {
			t.Errorf("the story log holds %d Narrations and %d Inputs", a.Narrations(), a.Inputs())
		}
		narrator := a.CallsOf(failure.Narrator)
		if len(narrator) != 1 || !strings.Contains(narrator[0].Error, "LLM returned an empty response") {
			t.Fatalf("the recorded Narrator call: %+v", narrator)
		}
		settings := a.Screen("settings")
		if !strings.Contains(settings, `<span class="role-health-slot" id="role-health-narrator"><span class="role-health degraded">Degraded</span>`) ||
			!strings.Contains(settings, "LLM returned an empty response") ||
			!strings.Contains(settings, `<span class="subtab-marker-slot" id="subtab-connections-marker"><span class="subtab-degraded-marker"`) {
			t.Errorf("settings Narrator role row not degraded with empty-answer error: %s", settings)
		}
		banner := a.Screen("failure-banner")
		if harness.BannerLines(banner) != 1 || !strings.Contains(banner, `data-role="narrator"`) {
			t.Errorf("the banner does not name the Narrator: %s", banner)
		}
		rows := harness.BannerRoles(banner)
		if len(rows) == 0 || rows[0].Name != "Narrator" || !rows[0].Degraded() ||
			!strings.Contains(rows[0].Body, "LLM returned an empty response") {
			t.Errorf("the Narrator row: %+v", rows)
		}
	})
}

// [docs/specs/failure_display.md] SCENARIO: 9
func TestAContradictionAfterTheTextKeepsTheTextAndNamesItsOwnLine(t *testing.T) {
	t.Parallel()
	var log bytes.Buffer
	a := harness.New(t, harness.WithLog(slog.New(slog.NewTextHandler(&log, nil))))
	a.Model.Queue("narration", mock.Reply{Text: "You look around the roof."})
	a.RunIntoUnknownRoom("look", "nowhere")
	raw := "current_room_id 'nowhere' not found in map or added_rooms"
	body := a.Status()
	harness.CheckFailed(t, body, "The text was saved, but the game state could not be updated.", raw)
	if n := strings.Count(strings.ReplaceAll(body, "&#39;", "'"), raw); n != 1 {
		t.Errorf("the raw message appears %d times, want once: %s", n, body)
	}
	rows := a.Rows()
	if got := rows[len(rows)-1]; got.Text != "You look around the roof." || a.Inputs() != 1 {
		t.Errorf("the story log: %+v", rows)
	}
	// The raw text of a contradiction can hold story text.
	if out := log.String(); !strings.Contains(out, "failure=Contradiction") || strings.Contains(out, "nowhere") {
		t.Errorf("the log of the failed write: %s", out)
	}
}

// [docs/specs/failure_display.md] SCENARIO: 10
func TestAFailedSaveKeepsItsOwnLineAndSavesNothingOfTheAction(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	release := a.Held("look", mock.Reply{Text: "You look around."})
	a.Faults.Fail("SaveText", errors.New("disk is full"))
	release()
	a.Done()
	d := harness.CheckFailed(t, a.Status(), "The new text could not be saved.", "disk is full")
	if d.Line == failure.Of(failure.Other, "").Line {
		t.Error("the line is the one of an unnamed failure")
	}
	if a.Inputs() != 0 || a.Narrations() != 1 || len(a.Rows()) != 1 {
		t.Errorf("the story log holds more than the opening: %+v", a.Rows())
	}
}

// [docs/specs/failure_display.md] SCENARIO: 11
func TestAPromptTooLongForTheConnectionKeepsItsOwnLine(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithConnection(func(c *settings.Connection) { c.MaxContextTokens = 700 }))
	a.Run("look")
	d := harness.CheckFailed(t, a.Status(), "The story was too long for the language model.", "Context overflow")
	if d.Line == failure.Of(failure.Other, "").Line {
		t.Error("the line is the one of an unnamed failure")
	}
	if a.Narrations() != 1 || a.Inputs() != 0 {
		t.Errorf("the story log: %+v", a.Rows())
	}
	if len(a.Model.Requests()) != 0 {
		t.Error("a prompt that cannot fit reached the model")
	}
}

// [docs/specs/failure_display.md] SCENARIO: 12
func TestANarrationConnectionWithNoAPIKeyShowsTheMissingKeyLine(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		edit    func(*settings.Connection)
		line    string
		rawTail string
	}{
		{"another address than the default", func(c *settings.Connection) { c.BaseURL = "http://127.0.0.1:1/v1" },
			"No key: c1 (set in Settings).", "OPENCODE_GO_API_KEY goes only to the default address"},
		{"the default address of the provider", func(c *settings.Connection) {},
			"No key: c1 (export OPENCODE_GO_API_KEY).", "or export OPENCODE_GO_API_KEY"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t, harness.WithConnection(func(c *settings.Connection) {
				c.Provider = settings.ProviderOpenCodeGo
				tc.edit(c)
			}))
			a.Run("look")
			d := harness.CheckFailed(t, a.Status(), tc.line, "has no API key: set one on the connection in Settings")
			if !strings.Contains(d.Raw, tc.rawTail) {
				t.Errorf("the disclosure %q lacks %q", d.Raw, tc.rawTail)
			}
			if d.Line == failure.Of(failure.Other, "").Line || len(a.Model.Requests()) != 0 {
				t.Errorf("the line %q, requests %d", d.Line, len(a.Model.Requests()))
			}
		})
	}
}

// [docs/specs/failure_display.md] SCENARIO: 20
func TestProviderAnswers401402403And429ShowCauseSpecificFailureLines(t *testing.T) {
	t.Parallel()
	cases := []struct {
		status int
		line   string
		tries  int
	}{
		{401, "The API key was refused. Check it in Settings.", 1},
		{403, "The API key was refused. Check it in Settings.", 1},
		{402, "The provider reports no credit left.", 1},
		{429, "Too many requests. Wait a moment and try again.", 4},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := harness.New(t)
				detail := fmt.Sprintf(`{"error":"provider detail %d"}`, tc.status)
				fail := httpFailure(tc.status, detail)
				a.Model.Queue("narration", slices.Repeat([]mock.Reply{fail}, tc.tries)...)
				a.Run("look")
				d := harness.CheckFailed(t, a.Status(), tc.line, detail)
				if strings.Contains(d.Line, "not sent") {
					t.Errorf("the line says not sent: %q", d.Line)
				}
				if a.Inputs() != 0 || a.Narrations() != 1 {
					t.Errorf("the story log: %+v", a.Rows())
				}
			})
		})
	}
}

// [docs/specs/failure_display.md] SCENARIO: 24
func TestAFailedCallRecordWriteKeepsTheOriginalFailureLine(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		reply mock.Reply
		line  string
	}{
		{"the call fails", httpFailure(429, "slow down"), "Too many requests. Wait a moment and try again."},
		{"the call returns empty text", mock.Reply{Text: ""}, "The language model gave an empty answer."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := harness.New(t)
				a.Faults.Fail("RecordCall", errors.New("the call row is refused"))
				a.Model.Queue("narration", tc.reply, tc.reply, tc.reply, tc.reply)
				a.Run("look")
				d := harness.CheckFailed(t, a.Status(), tc.line, "")
				if strings.Contains(d.Raw, "the call row is refused") || strings.Contains(d.Line, "record") {
					t.Errorf("the record failure took the place of the call failure: %q / %q", d.Line, d.Raw)
				}
				if len(a.Calls()) != 0 {
					t.Errorf("a refused row was stored: %+v", a.Calls())
				}
			})
		})
	}
}

// [docs/specs/failure_display.md] SCENARIO: 34
func TestARefusedTurnWithNoConnectionNamesSettings(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, zeroConnectionSettings())
	rec := a.Post("/action", harness.Command("look"))
	if rec.Code != 200 {
		t.Fatalf("POST /action = %d: %s", rec.Code, rec.Body)
	}
	a.Done()
	harness.CheckFailed(t, a.Status(), failure.LineNoConnection, "")
	if !strings.Contains(failure.LineNoConnection, "Settings") {
		t.Fatalf("line does not name Settings: %q", failure.LineNoConnection)
	}
}
