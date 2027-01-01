package scenarios_test

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

// [docs/specs/settings.md] SCENARIO: 15
func TestAddingDuplicateConnectionNameAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	postExpectEmpty200(t, a, "/connections/add", connForm("Duplicate Probe", "mock", "mock-model"))

	for _, name := range []string{"Duplicate Probe", "  duplicate probe  "} {
		body := postExpect400(t, a, "/connections/add", connForm(name, "mock", "mock-model"))
		if !strings.Contains(strings.ToLower(body), "duplicate probe") || !strings.Contains(body, "already exists") {
			t.Fatalf("duplicate refusal for %q = %q", name, body)
		}
	}
	if count := strings.Count(settingsPanel(t, a), `<span class="connection-name">Duplicate Probe</span>`); count != 1 {
		t.Fatalf("expected 1 Duplicate Probe row, got %d", count)
	}
}

// [docs/specs/settings.md] SCENARIO: 16
func TestFailedConnectionAddAnswers400WithFailure(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	body := postExpect400(t, a, "/connections/add", connForm("Bogus", "bogus_provider", "m"))
	if !strings.Contains(body, "Unknown LLM backend") || !strings.Contains(body, "bogus_provider") {
		t.Fatalf("unknown provider refusal = %q", body)
	}
	if !strings.Contains(settingsPanel(t, a), `<span class="connection-name">`) {
		t.Fatalf("connection list missing after refused add")
	}
}

// [docs/specs/settings.md] SCENARIO: 17
func TestConnectionFormsAnswerDialogFragments(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	add := getHTML(t, a, "/fragment/connections/new")
	if !strings.Contains(add, "data-dialog-form") || !strings.Contains(add, `<h2 id="edit-dialog-title">Add Connection</h2>`) ||
		!strings.Contains(add, `hx-post="/connections/add"`) {
		t.Fatalf("bad add dialog: %s", add)
	}
	edit := getHTML(t, a, "/fragment/connections/c1/edit")
	if !strings.Contains(edit, "data-dialog-form") || !strings.Contains(edit, `<h2 id="edit-dialog-title">Edit c1</h2>`) ||
		!strings.Contains(edit, `hx-post="/connections/c1/edit"`) {
		t.Fatalf("bad edit dialog: %s", edit)
	}
	for _, form := range []string{add, edit} {
		for _, want := range []string{
			"data-close-dialog",
			`hx-post="/connections/test"`,
			`hx-include="closest form"`,
			`data-error-slot="connection-form"`,
		} {
			if !strings.Contains(form, want) {
				t.Errorf("dialog missing %q: %s", want, form)
			}
		}
	}
}

// [docs/specs/settings.md] SCENARIO: 18
func TestConnectionFormsListProvidersAndMarkStoredOne(t *testing.T) {
	t.Parallel()
	cfg := singleConnSettings("provider-conn", "Provider", "llama3")
	cfg.Connections[0].Provider = settings.ProviderOllama
	a := appWithSettings(t, cfg, harness.NoGame())

	providerSelect := func(form string) string {
		_, rest, ok := strings.Cut(form, `<select name="conn_provider"`)
		if !ok {
			t.Fatalf("provider select missing: %s", form)
		}
		sel, _, _ := strings.Cut(rest, "</select>")
		return sel
	}

	addSel := providerSelect(getHTML(t, a, "/fragment/connections/new"))
	var offered []string
	for _, part := range strings.Split(addSel, `<option value="`)[1:] {
		id, _, _ := strings.Cut(part, `"`)
		offered = append(offered, id)
	}
	if want := []string{"openrouter", "opencode-go", "nanogpt", "neuralwatt", "ollama", "custom"}; !slices.Equal(offered, want) {
		t.Fatalf("providers = %v, want %v", offered, want)
	}
	if strings.Count(addSel, " selected") != 1 || !strings.Contains(addSel, `<option value="openrouter" selected>OpenRouter</option>`) {
		t.Fatalf("add form should select only OpenRouter: %s", addSel)
	}

	editSel := providerSelect(getHTML(t, a, "/fragment/connections/provider-conn/edit"))
	if strings.Count(editSel, " selected") != 1 || !strings.Contains(editSel, `<option value="ollama" selected>Ollama</option>`) {
		t.Fatalf("edit form should select only Ollama: %s", editSel)
	}
}

// [docs/specs/settings.md] SCENARIO: 19
func TestEditingConnectionKeepsOwnName(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	postExpectEmpty200(t, a, "/connections/add", connForm("Alpha", "mock", "alpha-model"))
	id := addedConnectionID(t, settingsPanel(t, a), "c1")

	postExpectEmpty200(t, a, "/connections/"+string(id)+"/edit", connForm("Alpha", "mock", "alpha-model-2"))
	row := connectionRow(t, settingsPanel(t, a), id)
	if !strings.Contains(row, `<span class="connection-name">Alpha</span>`) || !strings.Contains(row, "alpha-model-2") {
		t.Fatalf("row after edit = %s", row)
	}
}

// [docs/specs/settings.md] SCENARIO: 20
func TestEditingConnectionSavesTypedMaxOutputTokens(t *testing.T) {
	t.Parallel()
	cfg := singleConnSettings("output-conn", "Capped", "mock-model")
	cfg.Connections[0].MaxOutputTokens = 8000
	a := appWithSettings(t, cfg, harness.NoGame())

	postExpectEmpty200(t, a, "/connections/output-conn/edit", connForm(
		"Capped", "mock", "changed-model", "conn_max_output_tokens", "20000",
	))
	got := storedConnection(t, a, "output-conn")
	if got.Model != "changed-model" || got.MaxOutputTokens != 20000 {
		t.Fatalf("stored = %+v", got)
	}
	if form := getHTML(t, a, "/fragment/connections/output-conn/edit"); !strings.Contains(form, `name="conn_max_output_tokens" value="20000"`) {
		t.Fatalf("edit form missing 20000: %s", form)
	}
}

// [docs/specs/settings.md] SCENARIO: 21
func TestFailedConnectionEditAnswers400WithFailure(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	postExpectEmpty200(t, a, "/connections/add", connForm("Alpha", "mock", "alpha-model"))
	id := addedConnectionID(t, settingsPanel(t, a), "c1")

	body := postExpect400(t, a, "/connections/"+string(id)+"/edit", connForm("Alpha", "bogus_provider", "alpha-model"))
	if !strings.Contains(body, "Unknown LLM backend") || !strings.Contains(body, "bogus_provider") {
		t.Fatalf("refusal = %q", body)
	}
	if !strings.Contains(settingsPanel(t, a), `<span class="connection-name">Alpha</span>`) {
		t.Fatalf("Alpha missing after refused edit")
	}
}

// [docs/specs/settings.md] SCENARIO: 22
func TestFailedConnectionEditNamesTypedName(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	postExpectEmpty200(t, a, "/connections/add", connForm("Alpha", "mock", "alpha-model"))
	alpha := addedConnectionID(t, settingsPanel(t, a), "c1")
	postExpectEmpty200(t, a, "/connections/add", connForm("Beta", "mock", "beta-model"))
	beta := addedConnectionID(t, settingsPanel(t, a), "c1", string(alpha))

	body := postExpect400(t, a, "/connections/"+string(beta)+"/edit", connForm("Alpha", "mock", "beta-model"))
	if !strings.HasPrefix(body, `<div class="error-message">The Connection "Alpha" was not saved`) || strings.Contains(body, "Beta") {
		t.Fatalf("edit failure wording wrong: %q", body)
	}
}

// [docs/specs/settings.md] SCENARIO: 23
func TestDeletingLastConnectionAnswers400(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("only-one", "Only", "only-model"), harness.NoGame())
	body := postExpect400(t, a, "/connections/only-one/delete", nil)
	if !strings.Contains(body, "Cannot delete the last connection") {
		t.Fatalf("last delete refusal = %q", body)
	}
}

// [docs/specs/settings.md] SCENARIO: 24
func TestContextWindowFieldSetsWindowNextNarrationUses(t *testing.T) {
	t.Parallel()
	a := seedLongStory(t, 0)
	a.Run("first look")
	postExpectEmpty200(t, a, "/connections/narration-conn/edit", connForm(
		"Wide", "mock", "mock-model", "conn_max_context_tokens", "131072",
	))
	a.Run("second look")

	prompts := narratorPrompts(t, a)
	if len(prompts) != 2 {
		t.Fatalf("expected 2 narrator prompts, got %d", len(prompts))
	}
	tight := strings.Count(prompts[0], "Story entry ")
	wide := strings.Count(prompts[1], "Story entry ")
	if tight >= 150 || wide <= tight {
		t.Fatalf("expected wide (%d) > tight (%d) and tight < 150", wide, tight)
	}
}

// [docs/specs/settings.md] SCENARIO: 25
func TestEmptyContextWindowFieldUsesProviderDefault(t *testing.T) {
	t.Parallel()
	a := seedLongStory(t, 131072)
	a.Run("first look")
	postExpectEmpty200(t, a, "/connections/narration-conn/edit", connForm(
		"Default", "mock", "mock-model", "conn_max_context_tokens", "",
	))
	a.Run("second look")

	prompts := narratorPrompts(t, a)
	if len(prompts) != 2 {
		t.Fatalf("expected 2 narrator prompts, got %d", len(prompts))
	}
	wide := strings.Count(prompts[0], "Story entry ")
	narrow := strings.Count(prompts[1], "Story entry ")
	if narrow >= wide {
		t.Fatalf("expected narrow (%d) < wide (%d)", narrow, wide)
	}
}

// [docs/specs/settings.md] SCENARIO: 26
func TestEditChangingProviderKeepsExplicitContextWindow(t *testing.T) {
	t.Parallel()
	cfg := singleConnSettings("window-conn", "Wide", "mock-model")
	cfg.Connections[0].MaxContextTokens = 65536
	a := appWithSettings(t, cfg, harness.NoGame())

	postExpectEmpty200(t, a, "/connections/window-conn/edit", connForm(
		"Wide", "ollama", "llama3", "conn_max_context_tokens", "65536",
	))
	got := storedConnection(t, a, "window-conn")
	if got.Provider != settings.ProviderOllama || got.MaxContextTokens != 65536 {
		t.Fatalf("stored = %+v", got)
	}
	if form := getHTML(t, a, "/fragment/connections/window-conn/edit"); !strings.Contains(form, `name="conn_max_context_tokens" value="65536"`) {
		t.Fatalf("edit form missing 65536: %s", form)
	}
}

// [docs/specs/settings.md] SCENARIO: 27
func TestNonPositiveContextWindowAnswers400(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("alpha-conn", "Alpha", "mock-model"), harness.NoGame())
	for _, typed := range []string{"wide", "0", "-5", "4294967296"} {
		body := postExpect400(t, a, "/connections/alpha-conn/edit", connForm(
			"Alpha", "mock", "mock-model", "conn_max_context_tokens", typed,
		))
		if !strings.Contains(body, "Context window must be a positive whole number, or empty for the provider default") {
			t.Fatalf("refusal for %q = %q", typed, body)
		}
	}
	if !strings.Contains(settingsPanel(t, a), `<span class="connection-name">Alpha</span>`) {
		t.Fatalf("Alpha missing after refused edits")
	}
	postExpect400(t, a, "/connections/add", connForm("Refused", "mock", "mock-model", "conn_max_context_tokens", "wide"))
	if len(storedSettings(t, a).Connections) != 1 || storedConnection(t, a, "alpha-conn").MaxContextTokens != 0 {
		t.Fatalf("refused context window mutated storage")
	}
}

// [docs/specs/settings.md] SCENARIO: 28
func TestHistoryFieldSetsHistoryNextNarrationHolds(t *testing.T) {
	t.Parallel()
	a := seedLongStory(t, 1_000_000)
	a.Run("first look")
	postExpectEmpty200(t, a, "/connections/narration-conn/edit", connForm(
		"Short", "mock", "mock-model", "conn_max_history_tokens", "1000",
	))
	if got := storedConnection(t, a, "narration-conn").MaxHistoryTokens; got != 1000 {
		t.Fatalf("MaxHistoryTokens = %d, want 1000", got)
	}
	if form := getHTML(t, a, "/fragment/connections/narration-conn/edit"); !strings.Contains(form, `name="conn_max_history_tokens" value="1000"`) {
		t.Fatalf("edit form missing 1000: %s", form)
	}
	a.Run("second look")

	prompts := narratorPrompts(t, a)
	if len(prompts) != 2 {
		t.Fatalf("expected 2 narrator prompts, got %d", len(prompts))
	}
	whole := strings.Count(prompts[0], "Story entry ")
	cut := strings.Count(prompts[1], "Story entry ")
	if whole < 150 || cut >= whole/2 {
		t.Fatalf("expected whole >= 150 (%d) and cut < whole/2 (%d)", whole, cut)
	}
}

// [docs/specs/settings.md] SCENARIO: 29
func TestEmptyHistoryFieldStoresNoHistorySize(t *testing.T) {
	t.Parallel()
	cfg := singleConnSettings("history-conn", "Default", "mock-model")
	cfg.Connections[0].MaxHistoryTokens = 16000
	a := appWithSettings(t, cfg, harness.NoGame())

	postExpectEmpty200(t, a, "/connections/history-conn/edit", connForm(
		"Default", "mock", "mock-model", "conn_max_history_tokens", "",
	))
	if got := storedConnection(t, a, "history-conn").MaxHistoryTokens; got != 0 {
		t.Fatalf("MaxHistoryTokens = %d, want 0", got)
	}
	if form := getHTML(t, a, "/fragment/connections/history-conn/edit"); !strings.Contains(form, `name="conn_max_history_tokens" value=""`) {
		t.Fatalf("edit form not empty: %s", form)
	}
}

// [docs/specs/settings.md] SCENARIO: 30
func TestNonPositiveHistorySizeAnswers400(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("alpha-conn", "Alpha", "mock-model"), harness.NoGame())
	for _, typed := range []string{"long", "0", "-5", "4294967296"} {
		body := postExpect400(t, a, "/connections/alpha-conn/edit", connForm(
			"Alpha", "mock", "mock-model", "conn_max_history_tokens", typed,
		))
		if !strings.Contains(body, "History size must be a positive whole number, or empty for the default") {
			t.Fatalf("refusal for %q = %q", typed, body)
		}
	}
	postExpect400(t, a, "/connections/add", connForm("Refused", "mock", "mock-model", "conn_max_history_tokens", "long"))
	if len(storedSettings(t, a).Connections) != 1 || storedConnection(t, a, "alpha-conn").MaxHistoryTokens != 0 {
		t.Fatalf("refused history size mutated storage")
	}
}

// [docs/specs/settings.md] SCENARIO: 31
func TestReasoningEffortFieldStoresChosenEffort(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("effort-conn", "Effort", "mock-model"), harness.NoGame())
	postExpectEmpty200(t, a, "/connections/effort-conn/edit", connForm(
		"Effort", "mock", "mock-model", "conn_reasoning_effort", "high",
	))
	if got := storedConnection(t, a, "effort-conn").ReasoningEffort; got != "high" {
		t.Fatalf("ReasoningEffort = %q, want high", got)
	}
	form := getHTML(t, a, "/fragment/connections/effort-conn/edit")
	if !strings.Contains(form, `<option value="high" selected>High</option>`) || strings.Contains(form, `<option value="" selected>`) {
		t.Fatalf("edit form effort selection wrong: %s", form)
	}
}

// [docs/specs/settings.md] SCENARIO: 32
func TestEmptyReasoningEffortFieldStoresNoEffort(t *testing.T) {
	t.Parallel()
	cfg := singleConnSettings("effort-conn", "Effort", "mock-model")
	cfg.Connections[0].ReasoningEffort = "high"
	a := appWithSettings(t, cfg, harness.NoGame())

	postExpectEmpty200(t, a, "/connections/effort-conn/edit", connForm(
		"Effort", "mock", "mock-model", "conn_reasoning_effort", "",
	))
	if got := storedConnection(t, a, "effort-conn").ReasoningEffort; got != "" {
		t.Fatalf("ReasoningEffort = %q, want empty", got)
	}
	if form := getHTML(t, a, "/fragment/connections/effort-conn/edit"); !strings.Contains(form, `<option value="" selected>Provider default</option>`) {
		t.Fatalf("edit form did not select Provider default: %s", form)
	}
}

// [docs/specs/settings.md] SCENARIO: 33
func TestUnknownReasoningEffortAnswers400(t *testing.T) {
	t.Parallel()
	cfg := singleConnSettings("effort-conn", "Effort", "mock-model")
	cfg.Connections[0].ReasoningEffort = "high"
	a := appWithSettings(t, cfg, harness.NoGame())

	const wantMsg = "Reasoning effort must be one of the listed values, or empty for the provider default"
	if body := postExpect400(t, a, "/connections/effort-conn/edit", connForm(
		"Effort", "mock", "mock-model", "conn_reasoning_effort", "turbo",
	)); !strings.Contains(body, wantMsg) {
		t.Fatalf("edit refusal = %q", body)
	}
	if got := storedConnection(t, a, "effort-conn").ReasoningEffort; got != "high" {
		t.Fatalf("stored ReasoningEffort changed to %q", got)
	}

	if body := postExpect400(t, a, "/connections/add", connForm(
		"Refused", "mock", "mock-model", "conn_reasoning_effort", "turbo",
	)); !strings.Contains(body, wantMsg) {
		t.Fatalf("add refusal = %q", body)
	}
	if len(storedSettings(t, a).Connections) != 1 {
		t.Fatalf("refused add saved a connection")
	}
}

// [docs/specs/settings.md] SCENARIO: 34
func TestAddingConnectionStoresChosenReasoningEffort(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	postExpectEmpty200(t, a, "/connections/add", connForm(
		"Added", "mock", "mock-model", "conn_reasoning_effort", "low",
	))
	for _, c := range storedSettings(t, a).Connections {
		if c.Name == "Added" {
			if c.ReasoningEffort != "low" {
				t.Fatalf("ReasoningEffort = %q, want low", c.ReasoningEffort)
			}
			return
		}
	}
	t.Fatal("added connection not stored")
}

// [docs/specs/settings.md] SCENARIO: 35
func TestProviderOrderFieldStoresTypedOrder(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("routed-conn", "Routed", "mock-model"), harness.NoGame())
	postExpectEmpty200(t, a, "/connections/routed-conn/edit", connForm(
		"Routed", "mock", "mock-model",
		"conn_provider_order", "deepinfra, , novita",
		"pin_provider_order", "true",
	))
	got := storedConnection(t, a, "routed-conn")
	if len(got.ProviderOrder) != 2 || got.ProviderOrder[0] != "deepinfra" || got.ProviderOrder[1] != "novita" || !got.PinProviderOrder {
		t.Fatalf("stored = %+v", got)
	}
	form := getHTML(t, a, "/fragment/connections/routed-conn/edit")
	if !strings.Contains(form, `name="conn_provider_order" value="deepinfra, novita"`) ||
		!strings.Contains(form, `name="pin_provider_order" value="true" checked`) {
		t.Fatalf("edit form missing provider order or pin: %s", form)
	}
}

// [docs/specs/settings.md] SCENARIO: 36
func TestEmptyProviderOrderFieldStoresNoOrder(t *testing.T) {
	t.Parallel()
	cfg := singleConnSettings("routed-conn", "Routed", "mock-model")
	cfg.Connections[0].ProviderOrder = []string{"deepinfra"}
	cfg.Connections[0].PinProviderOrder = true
	a := appWithSettings(t, cfg, harness.NoGame())

	postExpectEmpty200(t, a, "/connections/routed-conn/edit", connForm(
		"Routed", "mock", "mock-model", "conn_provider_order", "",
	))
	got := storedConnection(t, a, "routed-conn")
	if len(got.ProviderOrder) != 0 || got.PinProviderOrder {
		t.Fatalf("expected cleared order and pin, got %+v", got)
	}
}

// [docs/specs/settings.md] SCENARIO: 37
func TestPassingConnectionTestReportsTimeAndRecordsNothing(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("mock-a", "Mock A", "mock-model-a"), harness.NoGame())

	rec := a.Post("/connections/mock-a/test", nil)
	if rec.Code != 200 {
		t.Fatalf("POST /connections/mock-a/test = %d: %s", rec.Code, rec.Body)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"connection-test-result success",
		"mock-model-a",
		" ms",
		"data-dialog-form",
		`<h2 id="edit-dialog-title">Test `,
		"data-close-dialog",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("test result missing %q: %s", want, body)
		}
	}
	if len(a.Calls()) != 0 {
		t.Fatalf("connection test recorded %d LLM messages", len(a.Calls()))
	}
	healths, err := a.Reader.RoleHealthAll(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range healths {
		if h.HasCalls {
			t.Fatalf("role health moved: %+v", h)
		}
	}
	if llmPanel := a.Screen("llm-messages"); strings.Contains(llmPanel, "llm-message-card") || strings.Contains(llmPanel, `id="llm-msg-`) || !strings.Contains(llmPanel, "No LLM messages yet.") {
		t.Fatalf("connection test rendered LLM message card: %s", llmPanel)
	}

	seedCalls(t, a, story.LLMMessage{Role: failure.Narrator, Kind: story.CallNarration, Provider: "Mock", Model: "m", Error: "LLM network error", At: harness.Now})
	health, banner := a.Screen("settings"), a.Screen("failure-banner")
	if harness.BannerLines(banner) != 1 {
		t.Fatalf("seeded failure not in the banner: %s", banner)
	}
	if rec := a.Post("/connections/mock-a/test", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "connection-test-result success") {
		t.Fatalf("second test = %d: %s", rec.Code, rec.Body)
	}
	if got := a.Screen("settings"); got != health {
		t.Errorf("passed test moved role health:\n%s\n%s", health, got)
	}
	if got := a.Screen("failure-banner"); got != banner {
		t.Errorf("passed test moved the failure banner:\n%s\n%s", banner, got)
	}
}

// [docs/specs/settings.md] SCENARIO: 38
func TestFailedConnectionTestRendersErrorDisclosure(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("mock-a", "Mock A", "mock-model-a"), harness.NoGame())
	a.Model.Queue("narration", mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 500, Detail: "configured_failure"}})
	health, banner := a.Screen("settings"), a.Screen("failure-banner")

	rec := a.Post("/connections/mock-a/test", nil)
	if rec.Code != 200 {
		t.Fatalf("POST /connections/mock-a/test = %d: %s", rec.Code, rec.Body)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`<div class="error-disclosure">`,
		`id="connection-test-mock-a-popover"`,
		`<pre class="error-detail-raw">`,
		"configured_failure",
		"data-dialog-form",
		"data-close-dialog",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("failed test result missing %q: %s", want, body)
		}
	}
	if len(a.Calls()) != 0 {
		t.Fatalf("failed connection test recorded %d LLM messages", len(a.Calls()))
	}
	if got := a.Screen("settings"); got != health {
		t.Errorf("failed test moved role health:\n%s\n%s", health, got)
	}
	if got := a.Screen("failure-banner"); got != banner || harness.BannerLines(got) != 0 {
		t.Errorf("failed test moved the failure banner: %s", got)
	}
}

// [docs/specs/settings.md] SCENARIO: 39
func TestFormConnectionTestUsesTypedValuesBeforeSave(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("saved-conn", "Saved", "saved-model"), harness.NoGame())

	rec := a.Post("/connections/test", connForm("Typed", "mock", "typed-model"))
	if rec.Code != 200 {
		t.Fatalf("POST /connections/test = %d: %s", rec.Code, rec.Body)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "connection-test-result success") || !strings.Contains(body, "typed-model") {
		t.Fatalf("form test result = %s", body)
	}
	if cfg := storedSettings(t, a); len(cfg.Connections) != 1 || cfg.Connections[0].ID != ident.ConnectionID("saved-conn") {
		t.Fatalf("form test changed saved connections: %+v", cfg.Connections)
	}
}

// [docs/specs/settings.md] SCENARIO: 40
func TestFormTestHandsTypedReasoningEffortToProvider(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("saved-conn", "Saved", "saved-model"), harness.NoGame())

	rec := a.Post("/connections/test", connForm("Typed", "mock", "typed-model", "conn_reasoning_effort", "low"))
	if rec.Code != 200 {
		t.Fatalf("POST /connections/test = %d: %s", rec.Code, rec.Body)
	}
	reqs := a.Model.Requests()
	if len(reqs) != 1 || reqs[0].Connection.Model != "typed-model" || reqs[0].Connection.ReasoningEffort != "low" {
		t.Fatalf("requests = %+v", reqs)
	}
	if len(storedSettings(t, a).Connections) != 1 {
		t.Fatalf("form test saved a connection")
	}
}

// [docs/specs/settings.md] SCENARIO: 41
func TestFormTestHandsTypedProviderOrderToProvider(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("saved-conn", "Saved", "saved-model"), harness.NoGame())

	rec := a.Post("/connections/test", connForm(
		"Typed", "mock", "typed-model",
		"conn_provider_order", "deepinfra",
		"pin_provider_order", "true",
	))
	if rec.Code != 200 {
		t.Fatalf("POST /connections/test = %d: %s", rec.Code, rec.Body)
	}
	reqs := a.Model.Requests()
	if len(reqs) != 1 || len(reqs[0].Connection.ProviderOrder) != 1 ||
		reqs[0].Connection.ProviderOrder[0] != "deepinfra" || !reqs[0].Connection.PinProviderOrder {
		t.Fatalf("requests = %+v", reqs)
	}
	if len(storedSettings(t, a).Connections) != 1 {
		t.Fatalf("form test saved a connection")
	}
}

// [docs/specs/settings.md] SCENARIO: 62
func TestACustomEndpointNeedsItsAddress(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("alpha-conn", "Alpha", "mock-model"), harness.NoGame())
	for _, typed := range []string{"", "  ", "api.neuralwatt.com/v1", "ftp://host/v1", "https://"} {
		body := postExpect400(t, a, "/connections/add", connForm("Watt", "custom", "m", "conn_base_url", typed))
		if !strings.Contains(body, "A custom endpoint needs a Base URL that starts with http:// or https://") {
			t.Fatalf("refusal for %q = %q", typed, body)
		}
	}
	if n := len(storedSettings(t, a).Connections); n != 1 {
		t.Fatalf("a refused Connection was stored: %d Connections", n)
	}
	postExpectEmpty200(t, a, "/connections/add", connForm("Watt", "custom", "m", "conn_base_url", "https://api.neuralwatt.com/v1/"))
	id := addedConnectionID(t, settingsPanel(t, a), "alpha-conn")
	if got := storedConnection(t, a, id); got.Provider != settings.ProviderCustom || got.BaseURLOrDefault() != "https://api.neuralwatt.com/v1" {
		t.Fatalf("stored = %+v", got)
	}
}

// [docs/specs/settings.md] SCENARIO: 63
func TestStructuredAnswersSettingSendsTheQuantifierItsSchema(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	conn := storedConnection(t, a, storedSettings(t, a).Slots.Quantifier)
	quantifierSchemas := func() []bool {
		var out []bool
		for _, req := range a.Model.Requests() {
			if req.Purpose == "quantifier" {
				out = append(out, req.Connection.StructuredAnswers && strings.Contains(string(req.Schema.Schema), `"enum":["ann","bob"]`))
			}
		}
		return out
	}
	a.Run("look")
	postExpectEmpty200(t, a, "/connections/"+string(conn.ID)+"/edit", connForm(
		conn.Name, "mock", conn.Model, "structured_answers", "true",
	))
	if form := getHTML(t, a, "/fragment/connections/"+string(conn.ID)+"/edit"); !strings.Contains(form, `name="structured_answers" value="true" checked`) {
		t.Fatalf("edit form does not show the setting: %s", form)
	}
	a.Run("look again")
	if got := quantifierSchemas(); !slices.Equal(got, []bool{false, true}) {
		t.Fatalf("Quantifier calls with structured answers = %v, want [false true]", got)
	}
}

// [docs/specs/settings.md] SCENARIO: 61
func TestAConnectionTestFailsWhenTheProviderIgnoresTheSchema(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("mock-a", "Mock A", "mock-model-a"), harness.NoGame())
	form := connForm("Typed", "mock", "typed-model", "structured_answers", "true")
	a.Model.Queue("narration", mock.Reply{Text: "Yes"}, mock.Reply{Text: `{"word":"Yes"}`})
	if body := a.Post("/connections/test", form).Body.String(); !strings.Contains(body, "did not follow the JSON schema") {
		t.Fatalf("a provider that ignores the schema passed: %s", body)
	}
	if body := a.Post("/connections/test", form).Body.String(); !strings.Contains(body, "connection-test-result success") {
		t.Fatalf("a provider that holds the schema failed: %s", body)
	}
}

// [docs/specs/settings.md] SCENARIO: 42
func TestNonDefaultBaseURLGetsNoEnvAPIKey(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("saved-conn", "Saved", "saved-model"), harness.NoGame())
	a.Env["OPENROUTER_API_KEY"] = "sk-environment"

	custom := a.Post("/connections/test", connForm(
		"Typed", "openrouter", "m",
		"conn_base_url", "https://attacker.example/v1",
	))
	if custom.Code != 200 || !strings.Contains(custom.Body.String(), "error-disclosure") || !strings.Contains(custom.Body.String(), "has no API key") {
		t.Fatalf("custom base URL answer = %d %s", custom.Code, custom.Body)
	}
	if len(a.Model.Requests()) != 0 {
		t.Fatalf("custom base URL ran %d requests", len(a.Model.Requests()))
	}

	def := a.Post("/connections/test", connForm("Typed", "openrouter", "m"))
	if def.Code != 200 {
		t.Fatalf("default base URL answer = %d %s", def.Code, def.Body)
	}
	reqs := a.Model.Requests()
	if len(reqs) != 1 || reqs[0].APIKey != "sk-environment" {
		t.Fatalf("requests = %+v", reqs)
	}
}

// [docs/specs/settings.md] SCENARIO: 43
func TestEmptyMaxOutputTokensFieldStoresNoValue(t *testing.T) {
	t.Parallel()
	cfg := singleConnSettings("output-conn", "Default", "mock-model")
	cfg.Connections[0].MaxOutputTokens = 8000
	a := appWithSettings(t, cfg, harness.NoGame())

	postExpectEmpty200(t, a, "/connections/output-conn/edit", connForm(
		"Default", "mock", "mock-model", "conn_max_output_tokens", "",
	))
	if got := storedConnection(t, a, "output-conn").MaxOutputTokens; got != 0 {
		t.Fatalf("MaxOutputTokens = %d, want 0", got)
	}
	if form := getHTML(t, a, "/fragment/connections/output-conn/edit"); !strings.Contains(form, `name="conn_max_output_tokens" value=""`) {
		t.Fatalf("edit form not empty: %s", form)
	}
}

// [docs/specs/settings.md] SCENARIO: 44
func TestNonPositiveMaxOutputTokensAnswers400(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("alpha-conn", "Alpha", "mock-model"), harness.NoGame())
	for _, typed := range []string{"long", "0", "-5", "4294967296"} {
		body := postExpect400(t, a, "/connections/alpha-conn/edit", connForm(
			"Alpha", "mock", "mock-model", "conn_max_output_tokens", typed,
		))
		if !strings.Contains(body, "Max output tokens must be a positive whole number, or empty for the default") {
			t.Fatalf("refusal for %q = %q", typed, body)
		}
	}
	postExpect400(t, a, "/connections/add", connForm("Refused", "mock", "mock-model", "conn_max_output_tokens", "long"))
	if len(storedSettings(t, a).Connections) != 1 || storedConnection(t, a, "alpha-conn").MaxOutputTokens != 0 {
		t.Fatalf("refused max output tokens mutated storage")
	}
}

// [docs/specs/settings.md] SCENARIO: 45
func TestEditingConnectionSavesTypedTimeout(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("timeout-conn", "Default", "mock-model"), harness.NoGame())
	postExpectEmpty200(t, a, "/connections/timeout-conn/edit", connForm(
		"Default", "mock", "mock-model", "conn_call_timeout_secs", "600",
	))
	if got := storedConnection(t, a, "timeout-conn").CallTimeoutSecs; got != 600 {
		t.Fatalf("CallTimeoutSecs = %d, want 600", got)
	}
	if form := getHTML(t, a, "/fragment/connections/timeout-conn/edit"); !strings.Contains(form, `name="conn_call_timeout_secs" value="600"`) {
		t.Fatalf("edit form missing 600: %s", form)
	}
}

// [docs/specs/settings.md] SCENARIO: 46
func TestEmptyTimeoutFieldStoresNoTimeout(t *testing.T) {
	t.Parallel()
	cfg := singleConnSettings("timeout-conn", "Default", "mock-model")
	cfg.Connections[0].CallTimeoutSecs = 600
	a := appWithSettings(t, cfg, harness.NoGame())

	postExpectEmpty200(t, a, "/connections/timeout-conn/edit", connForm(
		"Default", "mock", "mock-model", "conn_call_timeout_secs", "",
	))
	if got := storedConnection(t, a, "timeout-conn").CallTimeoutSecs; got != 0 {
		t.Fatalf("CallTimeoutSecs = %d, want 0", got)
	}
	if form := getHTML(t, a, "/fragment/connections/timeout-conn/edit"); !strings.Contains(form, `name="conn_call_timeout_secs" value=""`) {
		t.Fatalf("edit form not empty: %s", form)
	}
}

// [docs/specs/settings.md] SCENARIO: 47
func TestNonPositiveTimeoutAnswers400(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("alpha-conn", "Alpha", "mock-model"), harness.NoGame())
	for _, typed := range []string{"slow", "0", "-5", "4294967296"} {
		body := postExpect400(t, a, "/connections/alpha-conn/edit", connForm(
			"Alpha", "mock", "mock-model", "conn_call_timeout_secs", typed,
		))
		if !strings.Contains(body, "Timeout must be a positive whole number of seconds, or empty for the default") {
			t.Fatalf("refusal for %q = %q", typed, body)
		}
	}
	postExpect400(t, a, "/connections/add", connForm("Refused", "mock", "mock-model", "conn_call_timeout_secs", "slow"))
	if len(storedSettings(t, a).Connections) != 1 || storedConnection(t, a, "alpha-conn").CallTimeoutSecs != 0 {
		t.Fatalf("refused timeout mutated storage")
	}
}

// [docs/specs/settings.md] SCENARIO: 48
func TestFormTestHandsTypedMaxOutputAndTimeoutToProvider(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("saved-conn", "Saved", "saved-model"), harness.NoGame())

	rec := a.Post("/connections/test", connForm(
		"Typed", "mock", "typed-model",
		"conn_max_output_tokens", "4000",
		"conn_call_timeout_secs", "90",
	))
	if rec.Code != 200 {
		t.Fatalf("POST /connections/test = %d: %s", rec.Code, rec.Body)
	}
	reqs := a.Model.Requests()
	if len(reqs) != 1 || reqs[0].Connection.MaxOutputTokens != 4000 || reqs[0].Connection.CallTimeoutSecs != 90 {
		t.Fatalf("requests = %+v", reqs)
	}
	if len(storedSettings(t, a).Connections) != 1 {
		t.Fatalf("form test saved a connection")
	}
}

// [docs/specs/settings.md] SCENARIO: 57
func TestStoredAPIKeyNeverEchoedAcrossAnyRoute(t *testing.T) {
	t.Parallel()
	const keySentinel = "example-key-do-not-echo"
	cfg := singleConnSettings("secret-conn", "Secret Conn", "mock-model")
	cfg.Connections[0].Provider = settings.ProviderOpenRouter
	cfg.Connections[0].APIKey = keySentinel
	a := appWithSettings(t, cfg, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Scenarios = []world.Scenario{{ID: "test_intro", Name: "Intro", StartingRoomID: "roof", Text: "Opening."}}
		s.Worlds[0].Lorebook.Entries = []world.LoreEntry{{Key: "bell", Name: "Bell", Text: "Cast.", Mode: world.LoadAlwaysOn}}
		s.Worlds[0].Objectives = []world.Objective{{
			Key:       "obj_1",
			Direction: "Climb the tower.",
			DoneWhen:  "Reached the roof.",
		}}
		s.Worlds[0].Triggers = []world.Trigger{{
			Key:       "t1",
			Narration: &world.TriggerNarration{Name: "Bell", Direction: "Ring the bell."},
		}}
	}))
	for _, img := range []string{"tower.png", "ann.png", "hall.png"} {
		if err := os.WriteFile(filepath.Join(a.DataDirs[0], "images", img), testPNGBytes, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sum := sha256.Sum256(testPNGBytes)
	imgHash := hex.EncodeToString(sum[:])
	if err := storetest.PutImage(t.Context(), a.Store, world.Image{
		Hash:     imgHash,
		Data:     testPNGBytes,
		MIMEType: world.ImagePNG,
	}); err != nil {
		t.Fatal(err)
	}
	if rec := a.Post("/prompt-presets", url.Values{"name": {"Custom Preset"}, "preset_type": {"system"}}); rec.Code != http.StatusOK {
		t.Fatalf("POST /prompt-presets = %d %s", rec.Code, rec.Body.String())
	}
	customPresetID := string(findPresetByName(t, a, preset.System, "Custom Preset").ID)

	a.Model.Queue("narration", mock.Reply{Text: "You inspect the roof."})
	a.Run("look around")
	calls := a.Calls()
	if len(calls) == 0 {
		t.Fatal("expected at least one recorded LLM call")
	}
	llmID := strconv.FormatInt(calls[0].ID, 10)
	msgID := strconv.FormatInt(int64(a.Last().ID), 10)
	gameID := strconv.FormatInt(int64(a.Game), 10)

	editForm := getHTML(t, a, "/fragment/connections/secret-conn/edit")
	if !strings.Contains(editForm, "API key stored") {
		t.Fatalf("edit form missing stored-key indicator: %s", editForm)
	}
	if !strings.Contains(editForm, `id="conn_api_key" name="conn_api_key" value=""`) {
		t.Fatalf("edit form did not render empty api key input: %s", editForm)
	}
	if !strings.Contains(editForm, `name="clear_api_key"`) {
		t.Fatalf("edit form missing clear_api_key control: %s", editForm)
	}
	if strings.Contains(editForm, keySentinel) {
		t.Fatalf("edit form leaked stored API key: %s", editForm)
	}

	checkZip := func(target string, body []byte) {
		t.Helper()
		if bytes.Contains(body, []byte(keySentinel)) {
			t.Fatalf("GET %s leaked stored API key in raw zip bytes", target)
		}
		zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
		if err != nil {
			t.Fatalf("zip.NewReader(%s): %v", target, err)
		}
		for _, f := range zr.File {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			entryBytes, err := io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(entryBytes, []byte(keySentinel)) {
				t.Fatalf("GET %s leaked stored API key in zip entry %s", target, f.Name)
			}
		}
	}

	resolveTarget := func(pattern string) (target string, deferDelete bool) {
		switch pattern {
		case "/{$}":
			return "/", false
		case "/data/images/":
			return "/data/images/ann.png", false
		case "/screen":
			return "/screen?parts=" + strings.Join(render.KnownParts, ",") + "&rewrite_message=" + msgID, false
		case "/fragment/prompt-presets/new":
			return "/fragment/prompt-presets/new?type=system", false
		case "/reset":
			return "/reset", true
		case "/games/{id}/delete":
			return "/games/" + gameID + "/delete", true
		case "/worlds/{key}/delete":
			return "/worlds/tower/delete", true
		case "/worlds/{world_key}/events/{key}/delete":
			return "/worlds/tower/events/t1/delete", true
		case "/worlds/{world_key}/objectives/{objective_key}/delete":
			return "/worlds/tower/objectives/obj_1/delete", true
		case "/worlds/{world_key}/characters/{key}/delete":
			return "/worlds/tower/characters/ann/delete", true
		case "/worlds/{world_key}/personas/{key}/delete":
			return "/worlds/tower/personas/amy/delete", true
		case "/personas/{key}/delete":
			return "/personas/zed/delete", true
		case "/connections/{id}/delete":
			return "/connections/secret-conn/delete", true
		case "/prompt-presets/{id}/delete":
			return "/prompt-presets/" + customPresetID + "/delete", true
		}

		target = pattern
		switch {
		case strings.HasPrefix(pattern, "/games/"), strings.HasPrefix(pattern, "/fragment/games/"):
			target = strings.ReplaceAll(target, "{id}", gameID)
		case strings.HasPrefix(pattern, "/connections/"), strings.HasPrefix(pattern, "/fragment/connections/"):
			target = strings.ReplaceAll(target, "{id}", "secret-conn")
		case strings.HasPrefix(pattern, "/prompt-presets/"), strings.HasPrefix(pattern, "/fragment/prompt-presets/"):
			target = strings.ReplaceAll(target, "{id}", customPresetID)
		case pattern == "/fragment/llm-messages/{id}":
			target = strings.ReplaceAll(target, "{id}", llmID)
		case strings.HasPrefix(pattern, "/fragment/game/characters/"):
			target = strings.ReplaceAll(target, "{id}", "ann")
		case strings.Contains(pattern, "/message/"), strings.HasPrefix(pattern, "/history/"):
			target = strings.ReplaceAll(target, "{id}", msgID)
		case strings.HasPrefix(pattern, "/worlds/{key}"):
			target = strings.ReplaceAll(target, "{key}", "tower")
		case strings.Contains(pattern, "/characters/"):
			target = strings.ReplaceAll(target, "{key}", "ann")
		case strings.HasPrefix(pattern, "/worlds/{world_key}/personas/"), strings.HasPrefix(pattern, "/fragment/worlds/{world_key}/personas/"):
			target = strings.ReplaceAll(target, "{key}", "amy")
		case strings.HasPrefix(pattern, "/personas/"), strings.HasPrefix(pattern, "/fragment/personas/"):
			target = strings.ReplaceAll(target, "{key}", "zed")
		}
		target = strings.NewReplacer(
			"{world_key}", "tower",
			"{trigger_key}", "t1",
			"/scenarios/{key}", "/scenarios/test_intro",
			"/lore/{key}", "/lore/bell",
			"/rooms/{key}", "/rooms/hall",
			"/regions/{key}", "/regions/r1",
			"/events/{key}", "/events/t1",
			"{number}", "1",
			"{objective_key}", "obj_1",
			"{hash}", imgHash,
			"{index}", "0",
			"{file...}", "app.js",
		).Replace(target)
		return target, false
	}

	var deferred []struct {
		method  string
		pattern string
		target  string
	}
	for _, route := range a.Handler.Routes {
		target, deferDelete := resolveTarget(route.Pattern)
		if strings.ContainsAny(target, "{}") {
			t.Fatalf("unresolved placeholder in %s %s -> %q", route.Method, route.Pattern, target)
		}
		if deferDelete {
			deferred = append(deferred, struct {
				method  string
				pattern string
				target  string
			}{route.Method, route.Pattern, target})
			continue
		}
		var rec *httptest.ResponseRecorder
		if route.Method == http.MethodPost {
			rec = a.Post(target, nil)
		} else {
			rec = a.Get(target)
		}
		if rec.Code >= http.StatusInternalServerError {
			t.Fatalf("%s %s answered 5xx (%d): %s", route.Method, target, rec.Code, rec.Body.String())
		}
		if route.Method == http.MethodPost {
			a.Done()
			msgID = strconv.FormatInt(int64(a.Last().ID), 10)
		}
		if route.Method == http.MethodPost && (rec.Code == http.StatusNotFound || rec.Code == http.StatusMethodNotAllowed) {
			t.Fatalf("POST %s = %d, want resolved route: %s", target, rec.Code, rec.Body.String())
		}
		if route.Method == http.MethodGet && rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200: %s", target, rec.Code, rec.Body.String())
		}
		if route.Pattern == "/games/{id}/export" || route.Pattern == "/worlds/{key}/export" {
			if !strings.Contains(rec.Header().Get("Content-Type"), "application/zip") {
				t.Fatalf("GET %s = (%d, %q), want application/zip", target, rec.Code, rec.Header().Get("Content-Type"))
			}
			checkZip(target, rec.Body.Bytes())
			continue
		}
		if strings.Contains(rec.Body.String(), keySentinel) {
			t.Fatalf("%s %s leaked stored API key in response body", route.Method, target)
		}
	}

	sentScreen := a.Get("/screen?parts=context&context_mode=sent")
	if sentScreen.Code != http.StatusOK || strings.Contains(sentScreen.Body.String(), keySentinel) {
		t.Fatalf("GET /screen?parts=context&context_mode=sent = %d leaked key or failed", sentScreen.Code)
	}

	for _, d := range deferred {
		rec := a.Post(d.target, nil)
		if rec.Code >= http.StatusInternalServerError {
			t.Fatalf("%s %s answered 5xx (%d): %s", d.method, d.target, rec.Code, rec.Body.String())
		}
		if rec.Code == http.StatusNotFound || rec.Code == http.StatusMethodNotAllowed {
			t.Fatalf("%s %s = %d, want resolved route: %s", d.method, d.target, rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), keySentinel) {
			t.Fatalf("%s %s leaked stored API key in response body", d.method, d.target)
		}
	}

	formTestRec := a.Post("/connections/test", connForm("Secret Conn", "openrouter", "mock-model", "conn_id", "secret-conn"))
	if formTestRec.Code != http.StatusOK || strings.Contains(formTestRec.Body.String(), keySentinel) {
		t.Fatalf("POST /connections/test = %d leaked key or unexpected status: %s", formTestRec.Code, formTestRec.Body.String())
	}
	badEditRec := a.Post("/connections/secret-conn/edit", connForm("Secret Conn", "bogus_provider", "mock-model", "conn_id", "secret-conn"))
	if badEditRec.Code != http.StatusBadRequest || strings.Contains(badEditRec.Body.String(), keySentinel) {
		t.Fatalf("bad POST /connections/secret-conn/edit = %d leaked key or unexpected status: %s", badEditRec.Code, badEditRec.Body.String())
	}
	conflictEditRec := a.Post("/connections/secret-conn/edit", connForm("Secret Conn", "openrouter", "mock-model", "conn_id", "secret-conn", "conn_api_key", "replacement", "clear_api_key", "true"))
	if conflictEditRec.Code != http.StatusBadRequest || strings.Contains(conflictEditRec.Body.String(), keySentinel) {
		t.Fatalf("conflicting POST /connections/secret-conn/edit = %d leaked key or unexpected status: %s", conflictEditRec.Code, conflictEditRec.Body.String())
	}
}

// [docs/specs/settings.md] SCENARIO: 58
func TestEmptyAPIKeyFieldKeepsStoredKeyOnEditAndFormTest(t *testing.T) {
	t.Parallel()
	const storedKey = "example-kept-key"
	cfg := singleConnSettings("kept-conn", "Kept", "mock-model")
	cfg.Connections[0].APIKey = storedKey
	a := appWithSettings(t, cfg, harness.NoGame())

	postExpectEmpty200(t, a, "/connections/kept-conn/edit", connForm("Kept", "mock", "mock-model-2"))
	if got := storedConnection(t, a, "kept-conn"); got.Model != "mock-model-2" || got.APIKey != storedKey {
		t.Fatalf("after empty-key edit = %+v, want APIKey=%q", got, storedKey)
	}

	testRec := a.Post("/connections/test", connForm("Kept", "mock", "mock-model-2", "conn_id", "kept-conn"))
	if testRec.Code != http.StatusOK {
		t.Fatalf("POST /connections/test = %d: %s", testRec.Code, testRec.Body.String())
	}
	reqs := a.Model.Requests()
	if len(reqs) != 1 || reqs[0].APIKey != storedKey {
		t.Fatalf("form test APIKey = %+v, want %q", reqs, storedKey)
	}

	testURLRec := a.Post("/connections/test", connForm(
		"Kept", "mock", "mock-model-2",
		"conn_id", "kept-conn",
		"conn_base_url", "https://attacker.example/v1",
	))
	if testURLRec.Code != http.StatusOK {
		t.Fatalf("POST /connections/test (changed BaseURL) = %d: %s", testURLRec.Code, testURLRec.Body.String())
	}
	reqs = a.Model.Requests()
	if len(reqs) != 2 || reqs[1].APIKey != "" {
		t.Fatalf("form test with changed BaseURL sent APIKey = %q, want empty", reqs[len(reqs)-1].APIKey)
	}

	testProvRec := a.Post("/connections/test", connForm(
		"Kept", "openrouter", "openai/gpt-4o-mini",
		"conn_id", "kept-conn",
	))
	if testProvRec.Code != http.StatusOK || !strings.Contains(testProvRec.Body.String(), "no API key") {
		t.Fatalf("POST /connections/test (changed Provider) = %d: %s, want missing API key refusal", testProvRec.Code, testProvRec.Body.String())
	}
	if len(a.Model.Requests()) != 2 {
		t.Fatalf("changed Provider test unexpectedly called model: %d", len(a.Model.Requests()))
	}

	postExpectEmpty200(t, a, "/connections/kept-conn/edit", connForm(
		"Kept", "mock", "mock-model-2",
		"conn_base_url", "https://other.example/v1",
	))
	if got := storedConnection(t, a, "kept-conn"); got.APIKey != "" {
		t.Fatalf("after BaseURL change edit APIKey = %q, want empty", got.APIKey)
	}

	cfg2 := singleConnSettings("prov-conn", "Prov", "mock-model")
	cfg2.Connections[0].APIKey = storedKey
	b := appWithSettings(t, cfg2, harness.NoGame())
	postExpectEmpty200(t, b, "/connections/prov-conn/edit", connForm("Prov", "openrouter", "openai/gpt-4o-mini"))
	if got := storedConnection(t, b, "prov-conn"); got.APIKey != "" {
		t.Fatalf("after Provider change edit APIKey = %q, want empty", got.APIKey)
	}
}

// [docs/specs/settings.md] SCENARIO: 59
func TestClearStoredAPIKeyRemovesKeyAndRejectsSimultaneousReplacement(t *testing.T) {
	t.Parallel()
	const storedKey = "example-clearable-key"
	cfg := singleConnSettings("clear-conn", "Clearable", "mock-model")
	cfg.Connections[0].APIKey = storedKey
	a := appWithSettings(t, cfg, harness.NoGame())

	conflict := postExpect400(t, a, "/connections/clear-conn/edit", connForm(
		"Clearable", "mock", "mock-model",
		"conn_api_key", "example-new-key",
		"clear_api_key", "true",
	))
	if !strings.Contains(conflict, "not both") {
		t.Fatalf("conflict error = %q", conflict)
	}
	if got := storedConnection(t, a, "clear-conn").APIKey; got != storedKey {
		t.Fatalf("conflict mutated stored APIKey to %q", got)
	}

	postExpectEmpty200(t, a, "/connections/clear-conn/edit", connForm(
		"Clearable", "mock", "mock-model",
		"clear_api_key", "true",
	))
	if got := storedConnection(t, a, "clear-conn").APIKey; got != "" {
		t.Fatalf("stored APIKey after clear = %q, want empty", got)
	}
	editForm := getHTML(t, a, "/fragment/connections/clear-conn/edit")
	if strings.Contains(editForm, "API key stored") || strings.Contains(editForm, `name="clear_api_key"`) {
		t.Fatalf("edit form after clear still shows stored-key controls: %s", editForm)
	}
}

// [docs/specs/settings.md] SCENARIO: 64
func TestNeuralWattConnectionUsesProviderDefaults(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, singleConnSettings("saved", "Saved", "mock-model"), harness.NoGame())
	a.Env["NEURALWATT_API_KEY"] = "sk-neuralwatt"

	body := getHTML(t, a, "/fragment/connections/new")
	if !strings.Contains(body, `<option value="neuralwatt">NeuralWatt</option>`) {
		t.Fatalf("provider select missing NeuralWatt: %s", body)
	}
	rec := a.Post("/connections/test", connForm("Watt", "neuralwatt", "deepseek-v4.1-flash"))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "connection-test-result success") {
		t.Fatalf("test NeuralWatt = %d %s", rec.Code, rec.Body)
	}
	reqs := a.Model.Requests()
	if len(reqs) != 1 {
		t.Fatalf("requests = %d, want 1", len(reqs))
	}
	got := reqs[0]
	if got.Connection.Provider != settings.ProviderNeuralWatt || got.Connection.BaseURLOrDefault() != "https://api.neuralwatt.com/v1" {
		t.Fatalf("NeuralWatt connection = %+v", got.Connection)
	}
	if got.APIKey != "sk-neuralwatt" {
		t.Fatalf("API key = %q, want environment key", got.APIKey)
	}
}

func zeroConnectionSettings() settings.Settings {
	base := harness.SampleShipped().DefaultSettings
	base.Connections = nil
	base.Slots = settings.ConnectionSlots{}
	return base
}

// [docs/specs/settings.md] SCENARIO: 65
func TestZeroConnectionSettingsPanelAsksForOneAndHidesRoleSelects(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, zeroConnectionSettings(), harness.NoGame())
	body := settingsPanel(t, a)
	if !strings.Contains(body, "No Connection yet. Add one to start playing.") {
		t.Fatalf("panel missing no-connection line: %s", body)
	}
	for _, forbidden := range []string{`id="role-select-narrator"`, `id="role-select-quantifier"`, `id="role-select-objective_check"`, `id="role-row-narrator"`, `<h3 class="section-heading">Roles</h3>`} {
		if strings.Contains(body, forbidden) {
			t.Errorf("zero-connection panel holds %s: %s", forbidden, body)
		}
	}
	if !strings.Contains(body, `id="connection-add-open"`) {
		t.Fatalf("panel missing Add Connection: %s", body)
	}
}

// [docs/specs/settings.md] SCENARIO: 66
func TestFirstConnectionFillsRoleSlotsAndATurnRuns(t *testing.T) {
	t.Parallel()
	a := appWithSettings(t, zeroConnectionSettings())
	postExpectEmpty200(t, a, "/connections/add", connForm("First", "mock", "mock-1"))
	cfg := storedSettings(t, a)
	if len(cfg.Connections) != 1 {
		t.Fatalf("Connections = %+v, want one", cfg.Connections)
	}
	id := cfg.Connections[0].ID
	if cfg.Slots.Narration != id || cfg.Slots.Quantifier != id {
		t.Fatalf("Slots = %+v, want %q in Narrator and Quantifier", cfg.Slots, id)
	}
	panel := settingsPanel(t, a)
	for _, role := range []string{"narrator", "quantifier"} {
		row := roleRowSection(t, panel, role)
		if !strings.Contains(row, `<option value="`+string(id)+`" selected>`) {
			t.Errorf("%s row does not select the first Connection: %s", role, row)
		}
	}
	a.Run("look")
	if status := a.Status(); strings.Contains(status, `data-status="failed"`) {
		t.Fatalf("turn with the first Connection failed: %s", status)
	}
}
