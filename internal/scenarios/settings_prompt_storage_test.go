package scenarios_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/settings.md] SCENARIO: 50
func TestPromptStorageSubTabRendersSwitchOffByDefault(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	panel := settingsPanel(t, a)
	for _, want := range []string{
		`id="subtab-prompt-storage" aria-controls="settings-prompt-storage" aria-selected="false" data-keep="aria-selected"`,
		`id="settings-prompt-storage" role="tabpanel" aria-labelledby="subtab-prompt-storage" hidden data-keep="hidden"`,
		`id="prompt-storage-card"`,
		`id="stop-storing-prompts-switch"`,
		`aria-checked="false"`,
		`hx-get="/fragment/settings/prompt-storage/enable"`,
	} {
		if !strings.Contains(panel, want) {
			t.Errorf("settings panel missing %q: %s", want, panel)
		}
	}
	if strings.Contains(panel, "data-error-slot") {
		t.Fatalf("settings panel must hold no data-error-slot: %s", panel)
	}

	dlg := getHTML(t, a, "/fragment/settings/prompt-storage/enable")
	for _, want := range []string{
		"data-dialog-form",
		`<h2 id="edit-dialog-title">Stop storing prompts?</h2>`,
		`hx-post="/settings/prompt-storage"`,
		`id="prompt-storage-confirm-purge"`,
		`id="prompt-storage-confirm-keep"`,
		"data-close-dialog",
	} {
		if !strings.Contains(dlg, want) {
			t.Errorf("enable dialog missing %q: %s", want, dlg)
		}
	}
}

// [docs/specs/settings.md] SCENARIO: 51
func TestTurningStopStoringPromptsOnWithoutPurgeKeepsExistingPrompts(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gid := a.Game
	id, err := a.Store.RecordCall(context.Background(), story.LLMMessage{
		GameID:      &gid,
		Role:        failure.Narrator,
		Kind:        story.CallNarration,
		Provider:    "Mock",
		Model:       "m",
		RawRequest:  []byte(`{"messages":[{"role":"user","content":"KEEP-OLD-PROMPT"}]}`),
		RawResponse: []byte(`{"reply":"KEEP-OLD-REPLY"}`),
		ParsedText:  "KEEP-OLD-REPLY",
		At:          harness.Now,
	})
	if err != nil {
		t.Fatal(err)
	}

	postExpectEmpty200(t, a, "/settings/prompt-storage", url.Values{
		"stop_storing_prompts": {"true"},
		"purge":                {"false"},
	})
	if !storedSettings(t, a).StopStoringPrompts {
		t.Fatal("StopStoringPrompts = false, want true")
	}
	if panel := settingsPanel(t, a); !strings.Contains(panel, `aria-checked="true"`) {
		t.Fatalf("settings panel switch not on: %s", panel)
	}
	got, err := a.Reader.LLMMessageRecord(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.RawRequestJSON, "KEEP-OLD-PROMPT") || got.ParsedResponse != "KEEP-OLD-REPLY" {
		t.Fatalf("existing call lost prompts when purge=false: %+v", got)
	}
	detail := getHTML(t, a, fmt.Sprintf("/fragment/llm-messages/%d", id))
	if !strings.Contains(detail, "KEEP-OLD-PROMPT") || !strings.Contains(detail, "KEEP-OLD-REPLY") {
		t.Fatalf("existing call dialog lost prompts when purge=false: %s", detail)
	}
}

// [docs/specs/settings.md] SCENARIO: 52
func TestTurningStopStoringPromptsOnWithPurgeClearsStoredPromptsAndSanitizesErrors(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gid := a.Game
	const (
		promptSecret = "OLD-PROMPT-SECRET-441"
		replySecret  = "OLD-REPLY-SECRET-442"
		errSecret    = "OLD-ERROR-ECHO-443"
	)
	ids := seedCalls(t, a,
		story.LLMMessage{
			GameID:         &gid,
			Role:           failure.Narrator,
			Kind:           story.CallNarration,
			ConnectionName: "Main",
			Provider:       "Mock",
			Model:          "mock-a",
			RawRequest:     []byte(`{"messages":[{"role":"user","content":"` + promptSecret + `"}]}`),
			RawResponse:    []byte(`{"text":"` + replySecret + `"}`),
			ParsedText:     replySecret,
			At:             harness.Now,
		},
		story.LLMMessage{
			GameID:         &gid,
			Role:           failure.Quantifier,
			Kind:           story.CallQuantifier,
			ConnectionName: "Main",
			Provider:       "Mock",
			Model:          "mock-q",
			RawRequest:     []byte(`{"messages":[{"role":"user","content":"` + promptSecret + `"}]}`),
			Error:          "LLM Error: LLM API returned HTTP 400: bad input echoing " + errSecret,
			At:             harness.Now,
		},
	)

	postExpectEmpty200(t, a, "/settings/prompt-storage", url.Values{
		"stop_storing_prompts": {"true"},
		"purge":                {"true"},
	})
	if !storedSettings(t, a).StopStoringPrompts {
		t.Fatal("StopStoringPrompts = false, want true")
	}
	if panel := settingsPanel(t, a); !strings.Contains(panel, `aria-checked="true"`) {
		t.Fatalf("settings panel switch not on: %s", panel)
	}

	for _, id := range ids {
		msg, err := a.Reader.LLMMessageRecord(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		if len(msg.SentParts) != 0 || msg.RawRequestJSON != "" || msg.RawResponseJSON != "" || msg.ParsedResponse != "" {
			t.Fatalf("purged message %d still has prompt/reply: %+v", id, msg)
		}
		for _, secret := range []string{promptSecret, replySecret, errSecret} {
			if strings.Contains(msg.ErrorMessage, secret) {
				t.Fatalf("purged message %d Error leaked %q: %q", id, secret, msg.ErrorMessage)
			}
		}
		if msg.BackendName != "Mock" || msg.ModelName == "" || msg.Timestamp == "" {
			t.Fatalf("purged message %d lost metadata: %+v", id, msg)
		}
		detail := getHTML(t, a, fmt.Sprintf("/fragment/llm-messages/%d", id))
		if !strings.Contains(detail, "No prompt or reply is stored for this call.") {
			t.Fatalf("purged message %d dialog unexpected: %s", id, detail)
		}
		for _, secret := range []string{promptSecret, replySecret, errSecret} {
			if strings.Contains(detail, secret) {
				t.Fatalf("purged message %d dialog leaked %q: %s", id, secret, detail)
			}
		}
	}
	failed, err := a.Reader.LLMMessageRecord(context.Background(), ids[1])
	if err != nil {
		t.Fatal(err)
	}
	if failed.ErrorMessage != "LLM API returned HTTP 400" {
		t.Fatalf("failed Error = %q, want LLM API returned HTTP 400", failed.ErrorMessage)
	}

	banner := a.Screen("failure-banner")
	if !strings.Contains(banner, "Quantifier failed") || !strings.Contains(banner, "LLM API returned HTTP 400") {
		t.Fatalf("failure banner after purge = %s", banner)
	}
	if strings.Contains(banner, errSecret) {
		t.Fatalf("failure banner leaked secret: %s", banner)
	}
}

// [docs/specs/settings.md] SCENARIO: 53
func TestPurgeStoredPromptsEndpointClearsExistingPrompts(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	postExpectEmpty200(t, a, "/settings/prompt-storage", url.Values{
		"stop_storing_prompts": {"true"},
		"purge":                {"false"},
	})
	gid := a.Game
	id, err := a.Store.RecordCall(context.Background(), story.LLMMessage{
		GameID:         &gid,
		Role:           failure.Options,
		Kind:           story.CallOptions,
		ConnectionName: "Main",
		Provider:       "Mock",
		Model:          "mock-o",
		RawRequest:     []byte(`{"prompt":"PURGE-ME-PROMPT"}`),
		RawResponse:    []byte(`{"reply":"PURGE-ME-REPLY"}`),
		ParsedText:     "PURGE-ME-REPLY",
		At:             harness.Now,
	})
	if err != nil {
		t.Fatal(err)
	}

	dlg := getHTML(t, a, "/fragment/settings/prompt-storage/purge")
	if !strings.Contains(dlg, "data-dialog-form") || !strings.Contains(dlg, `hx-post="/settings/prompt-storage/purge"`) {
		t.Fatalf("bad purge dialog: %s", dlg)
	}

	postExpectEmpty200(t, a, "/settings/prompt-storage/purge", nil)
	got, err := a.Reader.LLMMessageRecord(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.SentParts) != 0 || got.RawRequestJSON != "" || got.RawResponseJSON != "" || got.ParsedResponse != "" {
		t.Fatalf("after purge = %+v", got)
	}
	if got.RoleName != failure.Options.Label() || got.CallKind != story.CallOptions.Label() || got.BackendName != "Mock" || got.ModelName != "mock-o" {
		t.Fatalf("after purge metadata = %+v", got)
	}
	detail := getHTML(t, a, fmt.Sprintf("/fragment/llm-messages/%d", id))
	if !strings.Contains(detail, "No prompt or reply is stored for this call.") {
		t.Fatalf("after purge dialog = %s", detail)
	}
}

// [docs/specs/settings.md] SCENARIO: 54
func TestTurningStopStoringPromptsOffResumesStoringPrompts(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	postExpectEmpty200(t, a, "/settings/prompt-storage", url.Values{
		"stop_storing_prompts": {"true"},
		"purge":                {"true"},
	})
	postExpectEmpty200(t, a, "/settings/prompt-storage", url.Values{
		"stop_storing_prompts": {"false"},
	})
	if storedSettings(t, a).StopStoringPrompts {
		t.Fatal("StopStoringPrompts = true, want false")
	}
	if panel := settingsPanel(t, a); !strings.Contains(panel, `aria-checked="false"`) {
		t.Fatalf("settings panel switch not off: %s", panel)
	}

	a.Model.Queue("narration", mock.Reply{Text: "RESUMED-NARRATION-TEXT"})
	a.Run("resume-action")

	narrators := a.CallsOf(failure.Narrator)
	if len(narrators) == 0 {
		t.Fatal("expected narration call")
	}
	last := narrators[len(narrators)-1]
	if !strings.Contains(string(last.RawRequest), "resume-action") || last.ParsedText != "RESUMED-NARRATION-TEXT" ||
		!strings.Contains(string(last.RawResponse), "RESUMED-NARRATION-TEXT") {
		t.Fatalf("resumed call did not store prompt/reply: %+v", last)
	}
	detail := getHTML(t, a, fmt.Sprintf("/fragment/llm-messages/%d", last.ID))
	if !strings.Contains(detail, "RESUMED-NARRATION-TEXT") || !strings.Contains(detail, "Raw Request JSON") {
		t.Fatalf("resumed record dialog missing prompt/reply: %s", detail)
	}
}

// [docs/specs/settings.md] SCENARIO: 55
func TestInvalidPromptStorageFormAnswers400AndKeepsSetting(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	for _, form := range []url.Values{
		nil,
		{"stop_storing_prompts": {"maybe"}},
		{"stop_storing_prompts": {"true"}, "purge": {"maybe"}},
	} {
		_ = postExpect400(t, a, "/settings/prompt-storage", form)
		if storedSettings(t, a).StopStoringPrompts {
			t.Fatalf("invalid form %v mutated StopStoringPrompts", form)
		}
	}
}

// [docs/specs/settings.md] SCENARIO: 56
func TestForcedPromptStorageOffDisablesSwitchRefusesEnableAndAllowsPurge(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithStorePrompts(false))
	if storedSettings(t, a).StopStoringPrompts {
		t.Fatal("expected DB StopStoringPrompts to remain false")
	}

	gid := a.Game
	id, err := a.Store.RecordCall(context.Background(), story.LLMMessage{
		GameID:      &gid,
		Role:        failure.Narrator,
		Kind:        story.CallNarration,
		Provider:    "Mock",
		Model:       "m",
		RawRequest:  []byte(`{"prompt":"PRE-EXISTING-PROMPT"}`),
		RawResponse: []byte(`{"reply":"PRE-EXISTING-REPLY"}`),
		ParsedText:  "PRE-EXISTING-REPLY",
		At:          harness.Now,
	})
	if err != nil {
		t.Fatal(err)
	}

	panel := settingsPanel(t, a)
	for _, want := range []string{
		`id="stop-storing-prompts-switch"`,
		`aria-checked="true"`,
		` disabled`,
		`id="prompt-storage-forced-note"`,
		`Prompt storage is forced off by the server config.`,
		`id="purge-stored-prompts-open"`,
	} {
		if !strings.Contains(panel, want) {
			t.Errorf("forced settings panel missing %q: %s", want, panel)
		}
	}
	if strings.Contains(panel, `hx-get="/fragment/settings/prompt-storage/enable"`) || strings.Contains(panel, `class="prompt-storage-form"`) {
		t.Fatalf("forced settings panel unexpectedly allows toggling switch: %s", panel)
	}

	enableRec := a.Get("/fragment/settings/prompt-storage/enable")
	if enableRec.Code != 400 || !strings.Contains(enableRec.Body.String(), "forced off by the server config") {
		t.Fatalf("GET /fragment/settings/prompt-storage/enable = (%d, %q), want 400 with server config message", enableRec.Code, enableRec.Body.String())
	}

	for _, form := range []url.Values{
		{"stop_storing_prompts": {"false"}},
		{"stop_storing_prompts": {"true"}, "purge": {"false"}},
		{"stop_storing_prompts": {"true"}, "purge": {"true"}},
	} {
		errBody := postExpect400(t, a, "/settings/prompt-storage", form)
		if !strings.Contains(errBody, "forced off by the server config") {
			t.Fatalf("form %v refusal body = %q, want server config message", form, errBody)
		}
		if storedSettings(t, a).StopStoringPrompts {
			t.Fatalf("form %v mutated DB StopStoringPrompts to true", form)
		}
	}
	prePurge, err := a.Reader.LLMMessageRecord(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if prePurge.RawRequestJSON == "" || prePurge.ParsedResponse != "PRE-EXISTING-REPLY" {
		t.Fatalf("refused purge mutated pre-existing row: %+v", prePurge)
	}
	if detail := getHTML(t, a, fmt.Sprintf("/fragment/llm-messages/%d", id)); !strings.Contains(detail, "PRE-EXISTING-PROMPT") || !strings.Contains(detail, "PRE-EXISTING-REPLY") {
		t.Fatalf("refused purge dialog missing pre-existing prompt/reply: %s", detail)
	}

	postExpectEmpty200(t, a, "/settings/prompt-storage/purge", nil)
	got, err := a.Reader.LLMMessageRecord(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.SentParts) != 0 || got.RawRequestJSON != "" || got.RawResponseJSON != "" || got.ParsedResponse != "" {
		t.Fatalf("after purge = %+v, want prompts cleared", got)
	}
	if detail := getHTML(t, a, fmt.Sprintf("/fragment/llm-messages/%d", id)); !strings.Contains(detail, "No prompt or reply is stored for this call.") {
		t.Fatalf("after purge dialog = %s", detail)
	}
}
