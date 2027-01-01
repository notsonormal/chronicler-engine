package scenarios_test

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/settings.md] SCENARIO: 1
func TestSettingsPanelRendersConnectionsAndTextCheckSubTabs(t *testing.T) {
	t.Parallel()
	cfg := defaultPlusSettings([]settings.Connection{{
		ID:       "openrouter-gpt-4o-mini",
		Name:     "openrouter-gpt-4o-mini",
		Provider: settings.ProviderOpenRouter,
		Model:    "openai/gpt-4o-mini",
	}}, "openrouter-gpt-4o-mini", "openrouter-gpt-4o-mini")
	a := appWithSettings(t, cfg, harness.NoGame())

	body := settingsPanel(t, a)
	for _, forbidden := range []string{
		"settings-panel", "connection-editor", "editor-slot", "connection-test-slot",
		"settings-subtab active", "settings-subtab-panel active",
		"Set as Narrator", "Set as Quantifier", `id="conn_name"`,
	} {
		if strings.Contains(body, forbidden) {
			t.Errorf("panel unexpectedly contains %q: %s", forbidden, body)
		}
	}
	for _, want := range []string{
		`role="tablist"`,
		`id="subtab-connections" aria-controls="settings-connections" aria-selected="true" data-keep="aria-selected"`,
		`id="subtab-text-check" aria-controls="settings-text-check" aria-selected="false" data-keep="aria-selected"`,
		`id="subtab-prompt-storage" aria-controls="settings-prompt-storage" aria-selected="false" data-keep="aria-selected"`,
		`id="settings-connections" role="tabpanel" aria-labelledby="subtab-connections" data-keep="hidden"`,
		`id="settings-text-check" role="tabpanel" aria-labelledby="subtab-text-check" hidden data-keep="hidden"`,
		`id="settings-prompt-storage" role="tabpanel" aria-labelledby="subtab-prompt-storage" hidden data-keep="hidden"`,
		`id="role-row-narrator"`, `id="role-row-quantifier"`,
		`id="role-select-narrator"`, `id="role-select-quantifier"`,
		`<div class="connection-row" id="connection-openrouter-gpt-4o-mini"`,
		`<span class="connection-name">openrouter-gpt-4o-mini</span>`,
		`OpenRouter - openai/gpt-4o-mini`,
		`>Edit</button>`, `>Test</button>`, `>Delete</button>`,
		`id="connection-add-open"`, `>Add Connection</button>`,
		`id="text-check-card"`, `id="check_mode"`,
		`class="text-check-status saved-flag" id="text-check-status" data-keep="data-saved"`,
		`id="prompt-storage-card"`, `id="stop-storing-prompts-switch"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("panel missing %q: %s", want, body)
		}
	}
}

// [docs/specs/settings.md] SCENARIO: 2
func TestRoleRowsConnectionRowsAndTextCheckCardHoldNoErrorSlot(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	body := settingsPanel(t, a)
	if !strings.Contains(body, "connection-c1") || !strings.Contains(body, "role-select-narrator") {
		t.Fatalf("panel missing rows: %s", body)
	}
	if strings.Contains(body, "data-error-slot") {
		t.Fatalf("settings panel must hold no data-error-slot: %s", body)
	}
}

// [docs/specs/settings.md] SCENARIO: 3
func TestSettingsControlsSwapNothingIntoPanel(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	body := settingsPanel(t, a)
	for _, want := range []string{
		`hx-trigger="change" hx-swap="none"`,
		`hx-get="/fragment/connections/new" hx-target="#edit-dialog-body"`,
		`hx-get="/fragment/connections/c1/edit" hx-target="#edit-dialog-body"`,
		`hx-post="/connections/c1/test" hx-target="#edit-dialog-body"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, `hx-target=".settings-panel"`) {
		t.Fatalf("a control targets .settings-panel: %s", body)
	}
}

// [docs/specs/settings.md] SCENARIO: 4
func TestRoleRowsReportEachRolesHealth(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()

	initial := settingsPanel(t, a)
	if strings.Count(initial, "No calls yet") != 3 || strings.Contains(initial, "subtab-degraded-marker") {
		t.Fatalf("expected three No calls yet cells and no degraded marker: %s", initial)
	}

	if _, err := a.Store.RecordCall(ctx, story.LLMMessage{
		Role:     failure.Narrator,
		Kind:     story.CallNarration,
		Provider: "Mock",
		Model:    "mock",
		Error:    "connection refused",
		At:       harness.Now.Add(-10 * time.Second),
	}); err != nil {
		t.Fatal(err)
	}
	degraded := settingsPanel(t, a)
	for _, want := range []string{
		"Degraded",
		"Last call failed at ",
		"— Mock mock",
		`<pre class="error-detail-raw">connection refused</pre>`,
		"subtab-degraded-marker",
		`<use href="#i-triangle-alert"`,
		`title="A role is degraded (engine-wide role health)"`,
	} {
		if !strings.Contains(degraded, want) {
			t.Errorf("degraded panel missing %q: %s", want, degraded)
		}
	}
	if strings.Contains(degraded, "no narration was written") || strings.Contains(degraded, "Clear") {
		t.Fatalf("role health leaked story effect or Clear control: %s", degraded)
	}

	if _, err := a.Store.RecordCall(ctx, story.LLMMessage{
		Role:       failure.Narrator,
		Kind:       story.CallNarration,
		Provider:   "Mock",
		Model:      "mock",
		ParsedText: "ok",
		At:         harness.Now,
	}); err != nil {
		t.Fatal(err)
	}
	healed := settingsPanel(t, a)
	if !strings.Contains(healed, "Healthy") || strings.Contains(healed, "subtab-degraded-marker") {
		t.Fatalf("expected Healthy and no degraded marker: %s", healed)
	}
}

// [docs/specs/settings.md] SCENARIO: 5
func TestPanelWarnsAboutSlotConnectionWithNoAPIKey(t *testing.T) {
	t.Parallel()
	cfg := defaultPlusSettings([]settings.Connection{
		{
			ID:       "keyless-go",
			Name:     "Keyless Go",
			Provider: settings.ProviderOpenCodeGo,
			Model:    "keyless-model",
			BaseURL:  "http://127.0.0.1:9/v1",
		},
		mockConn("mock-conn", "Mock Conn", "mock-model"),
	}, "keyless-go", "mock-conn")
	a := appWithSettings(t, cfg, harness.NoGame())

	panel := settingsPanel(t, a)
	if count := strings.Count(panel, `<p class="settings-key-warning">`); count != 1 {
		t.Fatalf("expected 1 warning, got %d: %s", count, panel)
	}
	if !strings.Contains(panel, "Keyless Go") || !strings.Contains(panel, "set one on the connection in Settings") {
		t.Fatalf("warning missing connection name or instruction: %s", panel)
	}
	if !strings.Contains(connectionRow(t, panel, "keyless-go"), "No API key") {
		t.Fatalf("keyless row missing No API key badge: %s", panel)
	}
	if strings.Contains(connectionRow(t, panel, "mock-conn"), "No API key") {
		t.Fatalf("mock row unexpectedly carries No API key badge: %s", panel)
	}

	postExpectEmpty200(t, a, "/connections/keyless-go/edit", connForm(
		"Keyless Go", "opencode-go", "keyless-model",
		"conn_api_key", "sk-typed",
		"conn_base_url", "http://127.0.0.1:9/v1",
	))
	after := settingsPanel(t, a)
	if strings.Contains(after, "settings-key-warning") || strings.Contains(after, "No API key") {
		t.Fatalf("keyed connection still warned: %s", after)
	}
}

// [docs/specs/settings.md] SCENARIO: 6
func TestConnectionsListPlacesNarrationAndQuantifierFirst(t *testing.T) {
	t.Parallel()
	cfg := defaultPlusSettings([]settings.Connection{
		mockConn("alpha", "Alpha", "mock-a"),
		mockConn("beta", "Beta", "mock-b"),
		mockConn("gamma", "Gamma", "mock-g"),
		mockConn("delta", "Delta", "mock-d"),
	}, "delta", "beta")
	a := appWithSettings(t, cfg, harness.NoGame())

	got := strings.Join(connectionIDsInOrder(settingsPanel(t, a)), ",")
	if got != "delta,beta,alpha,gamma" {
		t.Fatalf("order = %q, want delta,beta,alpha,gamma", got)
	}

	postExpectEmpty200(t, a, "/connections/set-quantifier", url.Values{"connection_id": {"delta"}})
	gotAfter := strings.Join(connectionIDsInOrder(settingsPanel(t, a)), ",")
	if gotAfter != "delta,alpha,beta,gamma" {
		t.Fatalf("order after switch = %q, want delta,alpha,beta,gamma", gotAfter)
	}
}

// [docs/specs/settings.md] SCENARIO: 7
func TestDeleteControlDisabledWithReasonInTitle(t *testing.T) {
	t.Parallel()
	cfg := defaultPlusSettings([]settings.Connection{
		mockConn("mock-a", "A", "mock-model-a"),
		mockConn("mock-b", "B", "mock-model-b"),
		mockConn("mock-c", "C", "mock-model-c"),
	}, "mock-a", "mock-b")
	a := appWithSettings(t, cfg, harness.NoGame())

	panel := settingsPanel(t, a)
	delA := deleteButtonOf(t, panel, "mock-a")
	if !strings.Contains(delA, " disabled") || !strings.Contains(delA, `title="Narrator uses this connection. Change the Narrator role above before deleting it."`) {
		t.Fatalf("Narrator delete button wrong: %s", delA)
	}
	delB := deleteButtonOf(t, panel, "mock-b")
	if !strings.Contains(delB, " disabled") || !strings.Contains(delB, `title="Quantifier uses this connection. Change the Quantifier role above before deleting it."`) {
		t.Fatalf("Quantifier delete button wrong: %s", delB)
	}
	delC := deleteButtonOf(t, panel, "mock-c")
	if strings.Contains(delC, " disabled") || strings.Contains(delC, " title=") {
		t.Fatalf("unused delete button wrong: %s", delC)
	}

	postExpectEmpty200(t, a, "/connections/set-quantifier", url.Values{"connection_id": {"mock-a"}})
	panelAfter := settingsPanel(t, a)
	shared := deleteButtonOf(t, panelAfter, "mock-a")
	if !strings.Contains(shared, " disabled") || !strings.Contains(shared, `title="Narrator and Quantifier use this connection. Change those roles above before deleting it."`) {
		t.Fatalf("shared delete button wrong: %s", shared)
	}
	freed := deleteButtonOf(t, panelAfter, "mock-b")
	if strings.Contains(freed, " disabled") || strings.Contains(freed, " title=") {
		t.Fatalf("freed delete button wrong: %s", freed)
	}

	single := appWithSettings(t, singleConnSettings("only-one", "Only", "only-model"), harness.NoGame())
	lastDel := deleteButtonOf(t, settingsPanel(t, single), "only-one")
	if !strings.Contains(lastDel, " disabled") || !strings.Contains(lastDel, `title="Cannot delete the last connection"`) {
		t.Fatalf("last delete button wrong: %s", lastDel)
	}
}

// [docs/specs/settings.md] SCENARIO: 8
func TestTextCheckAutosaveStoresModeAndRefusesInvalid(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	postExpectEmpty200(t, a, "/settings/text-check", url.Values{"check_mode": {"spell"}})
	panel := settingsPanel(t, a)
	if !strings.Contains(panel, `<option value="spell" selected>`) {
		t.Fatalf("spell not selected: %s", panel)
	}

	errBody := postExpect400(t, a, "/settings/text-check", url.Values{"check_mode": {"bogus"}})
	if !strings.Contains(errBody, "Unknown text check mode") {
		t.Fatalf("invalid text check error = %q", errBody)
	}
	if storedSettings(t, a).TextCheck.Mode != settings.TextCheckSpell {
		t.Fatalf("invalid save mutated stored mode")
	}
}

// [docs/specs/settings.md] SCENARIO: 9
func TestSettingNarratorFromRoleRowAppliesAtOnce(t *testing.T) {
	t.Parallel()
	cfg := defaultPlusSettings([]settings.Connection{
		mockConn("mock-a", "Mock A", "mock-model-a"),
		mockConn("mock-b", "Mock B", "mock-model-b"),
	}, "mock-a", "mock-a")
	a := appWithSettings(t, cfg, harness.NoGame())

	if b, m := debugBackend(t, a); b != "Mock" || m != "mock-model-a" {
		t.Fatalf("initial backend = (%q, %q)", b, m)
	}
	postExpectEmpty200(t, a, "/connections/set-narrator", url.Values{"connection_id": {"mock-b"}})
	narratorRow := roleRowSection(t, settingsPanel(t, a), "narrator")
	if !strings.Contains(narratorRow, `<option value="mock-b" selected>`) {
		t.Fatalf("narrator row did not select mock-b: %s", narratorRow)
	}
	if b, m := debugBackend(t, a); b != "Mock" || m != "mock-model-b" {
		t.Fatalf("updated backend = (%q, %q), want (Mock, mock-model-b)", b, m)
	}
}

// [docs/specs/settings.md] SCENARIO: 10
func TestSettingQuantifierFromRoleRowAppliesAtOnce(t *testing.T) {
	t.Parallel()
	cfg := defaultPlusSettings([]settings.Connection{
		mockConn("mock-a", "Mock A", "mock-model-a"),
		mockConn("mock-b", "Mock B", "mock-model-b"),
	}, "mock-a", "mock-a")
	a := appWithSettings(t, cfg)

	postExpectEmpty200(t, a, "/connections/set-quantifier", url.Values{"connection_id": {"mock-b"}})
	quantRow := roleRowSection(t, settingsPanel(t, a), "quantifier")
	if !strings.Contains(quantRow, `<option value="mock-b" selected>`) {
		t.Fatalf("quantifier row did not select mock-b: %s", quantRow)
	}
	if got := storedSettings(t, a).Slots.Quantifier; got != "mock-b" {
		t.Fatalf("stored Quantifier slot = %q, want mock-b", got)
	}
	a.Run("look")
	foundQuantifier := false
	for _, c := range a.Calls() {
		if c.Role == failure.Quantifier {
			foundQuantifier = true
			if c.Model != "mock-model-b" {
				t.Fatalf("Quantifier call model = %q, want mock-model-b", c.Model)
			}
		}
	}
	if !foundQuantifier {
		t.Fatalf("no quantifier call recorded")
	}
}

// [docs/specs/settings.md] SCENARIO: 11
func TestDeletingConnectionUsedByRoleAnswers400(t *testing.T) {
	t.Parallel()
	cfg := defaultPlusSettings([]settings.Connection{
		mockConn("mock-a", "Mock A", "mock-model-a"),
		mockConn("mock-b", "Mock B", "mock-model-b"),
		mockConn("mock-c", "Mock C", "mock-model-c"),
	}, "mock-a", "mock-b")
	a := appWithSettings(t, cfg, harness.NoGame())

	errA := postExpect400(t, a, "/connections/mock-a/delete", nil)
	if !strings.Contains(errA, "Narrator uses this connection") || !strings.Contains(errA, "role above") {
		t.Fatalf("narrator delete error = %q", errA)
	}
	if !strings.Contains(settingsPanel(t, a), `hx-get="/fragment/connections/mock-a/edit"`) {
		t.Fatalf("mock-a disappeared after refused delete")
	}

	errB := postExpect400(t, a, "/connections/mock-b/delete", nil)
	if !strings.Contains(errB, "Quantifier uses this connection") {
		t.Fatalf("quantifier delete error = %q", errB)
	}

	postExpectEmpty200(t, a, "/connections/mock-c/delete", nil)
	if strings.Contains(settingsPanel(t, a), `hx-get="/fragment/connections/mock-c/edit"`) {
		t.Fatalf("mock-c remained after delete")
	}
}

// [docs/specs/settings.md] SCENARIO: 12
func TestDeleteKeepsOrEmptiesOptionalSlots(t *testing.T) {
	t.Parallel()
	cfg := defaultPlusSettings([]settings.Connection{
		mockConn("mock-a", "Mock A", "mock-model-a"),
		mockConn("mock-b", "Mock B", "mock-model-b"),
	}, "mock-a", "mock-a")
	cfg.Slots.Options = "mock-a"
	cfg.Slots.Impersonate = "mock-b"
	a := appWithSettings(t, cfg, harness.NoGame())

	postExpect400(t, a, "/connections/mock-a/delete", nil)
	if got := storedSettings(t, a).Slots.Options; got != "mock-a" {
		t.Fatalf("refused delete changed Options slot to %q", got)
	}

	postExpectEmpty200(t, a, "/connections/mock-b/delete", nil)
	after := storedSettings(t, a)
	if after.Slots.Impersonate != "" {
		t.Fatalf("Impersonate slot = %q, want empty", after.Slots.Impersonate)
	}
	resolved, ok := after.SlotConnection(preset.Impersonate)
	if !ok || resolved.ID != ident.ConnectionID("mock-a") {
		t.Fatalf("fallback Impersonate connection = (%v, %v), want mock-a", resolved.ID, ok)
	}
}

// [docs/specs/settings.md] SCENARIO: 13
func TestOptionsSlotDecidesModelOfOptionsCall(t *testing.T) {
	t.Parallel()
	cfg := defaultPlusSettings([]settings.Connection{
		mockConn("mock-a", "Mock A", "mock-model-a"),
		mockConn("slot-conn", "Slot Conn", "slot-model"),
	}, "mock-a", "mock-a")
	cfg.Slots.Options = "slot-conn"
	a := appWithSettings(t, cfg, harness.NoGame())

	if rec := a.Post("/games", harness.CreateForm(t, a, "tower", "amy")); rec.Code != 200 {
		t.Fatalf("POST /games = %d: %s", rec.Code, rec.Body)
	}
	initial, ok, _ := a.Games.Initial(context.Background())
	if !ok {
		t.Fatal("expected initial Game")
	}
	a.Game = initial
	a.Run("look")
	a.Run("/options")

	found := false
	for _, c := range a.Calls() {
		if c.Role == failure.Options {
			found = true
			if c.Model != "slot-model" {
				t.Fatalf("Options model = %q, want slot-model", c.Model)
			}
		}
	}
	if !found {
		t.Fatal("no Options LLM message recorded for /options")
	}
}

// [docs/specs/settings.md] SCENARIO: 14
func TestImpersonateSlotDecidesModelOfImpersonateCall(t *testing.T) {
	t.Parallel()
	cfg := defaultPlusSettings([]settings.Connection{
		mockConn("mock-a", "Mock A", "mock-model-a"),
		mockConn("slot-conn", "Slot Conn", "slot-model"),
	}, "mock-a", "mock-a")
	cfg.Slots.Impersonate = "slot-conn"
	a := appWithSettings(t, cfg, harness.NoGame())

	if rec := a.Post("/games", harness.CreateForm(t, a, "tower", "amy")); rec.Code != 200 {
		t.Fatalf("POST /games = %d: %s", rec.Code, rec.Body)
	}
	initial, ok, _ := a.Games.Initial(context.Background())
	if !ok {
		t.Fatal("expected initial Game")
	}
	a.Game = initial
	a.Run("/impersonate hello")

	for _, c := range a.Calls() {
		if c.Role == failure.Narrator {
			if c.Model != "slot-model" {
				t.Fatalf("Impersonate Narrator model = %q, want slot-model", c.Model)
			}
			return
		}
	}
	t.Fatal("no Narrator LLM message recorded for /impersonate")
}

// [docs/specs/settings.md] SCENARIO: 49
func TestSettingObjectiveCheckFromRoleRowStoresOrClearsTheConnection(t *testing.T) {
	t.Parallel()
	t.Run("stores and clears connection", func(t *testing.T) {
		t.Parallel()
		cfg := defaultPlusSettings([]settings.Connection{
			mockConn("mock-n", "Mock N", "mock-model-n"),
			mockConn("mock-a", "Mock A", "mock-model-a"),
			mockConn("mock-b", "Mock B", "mock-model-b"),
		}, "mock-n", "mock-a")
		a := appWithSettings(t, cfg, harness.NoGame())
		const sameAsQuantifier = `<option value="" selected>Same as Quantifier</option>`

		row := roleRowSection(t, settingsPanel(t, a), "objective_check")
		if !strings.Contains(row, sameAsQuantifier) {
			t.Fatalf("Objective check row of an empty slot: %s", row)
		}

		postExpectEmpty200(t, a, "/connections/set-objective-check", url.Values{"connection_id": {" mock-b "}})
		row = roleRowSection(t, settingsPanel(t, a), "objective_check")
		if !strings.Contains(row, `<option value="mock-b" selected>`) {
			t.Fatalf("Objective check row did not select mock-b: %s", row)
		}
		if got := storedSettings(t, a).Slots.ObjectiveCheck; got != "mock-b" {
			t.Fatalf("stored Objective check slot = %q, want mock-b", got)
		}

		postExpectEmpty200(t, a, "/connections/set-objective-check", url.Values{"connection_id": {"  "}})
		row = roleRowSection(t, settingsPanel(t, a), "objective_check")
		if !strings.Contains(row, sameAsQuantifier) {
			t.Fatalf("Objective check row after clearing: %s", row)
		}
		if got := storedSettings(t, a).Slots.ObjectiveCheck; got != "" {
			t.Fatalf("stored Objective check slot = %q, want empty", got)
		}
	})

	// An empty connection_id empties the slot, so a form that does not send the field at all must
	// not count as empty.
	t.Run("missing field keeps slot", func(t *testing.T) {
		t.Parallel()
		cfg := defaultPlusSettings([]settings.Connection{
			mockConn("mock-n", "Mock N", "mock-model-n"),
			mockConn("mock-a", "Mock A", "mock-model-a"),
		}, "mock-n", "mock-n")
		cfg.Slots.ObjectiveCheck = "mock-a"
		a := appWithSettings(t, cfg, harness.NoGame())

		body := postExpect400(t, a, "/connections/set-objective-check", nil)
		if want := "The Objective check was not changed: connection_id is missing."; !strings.Contains(body, want) {
			t.Errorf("answer = %s, want %q", body, want)
		}

		if got := storedSettings(t, a).Slots.ObjectiveCheck; got != "mock-a" {
			t.Fatalf("stored Objective check slot = %q, want mock-a", got)
		}
	})
}
