package scenarios_test

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

var (
	connRowIDRe      = regexp.MustCompile(`<div class="connection-row" id="connection-([^"]+)"`)
	connOpenEditIDRe = regexp.MustCompile(`hx-get="/fragment/connections/([^/]+)/edit"`)
)

func mockConn(id ident.ConnectionID, name, model string) settings.Connection {
	return settings.Connection{
		ID:       id,
		Name:     name,
		Provider: settings.ProviderMock,
		Model:    model,
	}
}

func appWithSettings(t *testing.T, cfg settings.Settings, extraOpts ...harness.Option) *harness.App {
	t.Helper()
	opts := append([]harness.Option{
		harness.WithSeed(func(s *ports.Shipped) {
			s.DefaultSettings = cfg
		}),
	}, extraOpts...)
	return harness.New(t, opts...)
}

func singleConnSettings(id ident.ConnectionID, name, model string) settings.Settings {
	base := harness.SampleShipped().DefaultSettings
	base.Connections = []settings.Connection{mockConn(id, name, model)}
	base.Slots = settings.ConnectionSlots{Narration: id, Quantifier: id}
	return base
}

func defaultPlusSettings(conns []settings.Connection, narration, quantifier ident.ConnectionID) settings.Settings {
	base := harness.SampleShipped().DefaultSettings
	base.Connections = conns
	base.Slots = settings.ConnectionSlots{Narration: narration, Quantifier: quantifier}
	return base
}

func settingsPanel(t *testing.T, a *harness.App) string {
	t.Helper()
	return a.Screen("settings")
}

func getHTML(t *testing.T, a *harness.App, path string) string {
	t.Helper()
	rec := a.Get(path)
	if rec.Code != 200 {
		t.Fatalf("GET %s = %d: %s", path, rec.Code, rec.Body)
	}
	return rec.Body.String()
}

func postExpectEmpty200(t *testing.T, a *harness.App, path string, form url.Values) {
	t.Helper()
	rec := a.Post(path, form)
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("POST %s = %d body=%q, want 200 empty", path, rec.Code, rec.Body.String())
	}
}

func postExpect400(t *testing.T, a *harness.App, path string, form url.Values) string {
	t.Helper()
	rec := a.Post(path, form)
	if rec.Code != 400 {
		t.Fatalf("POST %s = %d, want 400: %s", path, rec.Code, rec.Body)
	}
	return html.UnescapeString(rec.Body.String())
}

func storedSettings(t *testing.T, a *harness.App) settings.Settings {
	t.Helper()
	cfg, err := a.Settings.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func storedConnection(t *testing.T, a *harness.App, id ident.ConnectionID) settings.Connection {
	t.Helper()
	cfg := storedSettings(t, a)
	c, ok := cfg.Connection(id)
	if !ok {
		t.Fatalf("connection %q not found", id)
	}
	return c
}

func connectionIDsInOrder(panel string) []string {
	matches := connRowIDRe.FindAllStringSubmatch(panel, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m[1])
	}
	return out
}

func addedConnectionID(t *testing.T, panel string, known ...string) ident.ConnectionID {
	t.Helper()
	skip := map[string]bool{}
	for _, k := range known {
		skip[k] = true
	}
	for _, m := range connOpenEditIDRe.FindAllStringSubmatch(panel, -1) {
		if !skip[m[1]] {
			return ident.ConnectionID(m[1])
		}
	}
	t.Fatalf("no newly added connection id found in panel: %s", panel)
	return ""
}

func connectionRow(t *testing.T, panel string, id ident.ConnectionID) string {
	t.Helper()
	marker := fmt.Sprintf(`<div class="connection-row" id="connection-%s">`, id)
	_, rest, ok := strings.Cut(panel, marker)
	if !ok {
		t.Fatalf("connection row %q not found in panel: %s", id, panel)
	}
	for _, stop := range []string{`<div class="connection-row"`, `<div class="connection-add">`} {
		if before, _, found := strings.Cut(rest, stop); found {
			rest = before
		}
	}
	return marker + rest
}

func deleteButtonOf(t *testing.T, panel string, id ident.ConnectionID) string {
	t.Helper()
	row := connectionRow(t, panel, id)
	before, _, ok := strings.Cut(row, ">Delete</button>")
	if !ok {
		t.Fatalf("Delete button not found in row %q: %s", id, row)
	}
	idx := strings.LastIndex(before, "<button")
	if idx < 0 {
		t.Fatalf("Delete button opening not found: %s", row)
	}
	return before[idx:] + ">Delete</button>"
}

func roleRowSection(t *testing.T, panel, role string) string {
	t.Helper()
	marker := fmt.Sprintf(`id="role-row-%s"`, role)
	_, rest, ok := strings.Cut(panel, marker)
	if !ok {
		t.Fatalf("role row %q not found: %s", role, panel)
	}
	for _, stop := range []string{`id="role-row-`, `<h3 class="section-heading">Connections</h3>`} {
		if before, _, found := strings.Cut(rest, stop); found {
			rest = before
		}
	}
	return rest
}

func connForm(name, provider, model string, extra ...string) url.Values {
	v := url.Values{
		"conn_name":     {name},
		"conn_provider": {provider},
		"conn_model":    {model},
		"conn_api_key":  {""},
		"conn_base_url": {""},
	}
	for i := 0; i+1 < len(extra); i += 2 {
		v.Set(extra[i], extra[i+1])
	}
	return v
}

func debugBackend(t *testing.T, a *harness.App) (backend, model string) {
	t.Helper()
	rec := a.Get("/debug/backend")
	if rec.Code != 200 {
		t.Fatalf("GET /debug/backend = %d: %s", rec.Code, rec.Body)
	}
	var out struct {
		BackendName string `json:"backend_name"`
		ModelName   string `json:"model_name"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.BackendName, out.ModelName
}

func seedLongStory(t *testing.T, maxContextTokens int) *harness.App {
	t.Helper()
	conn := mockConn("narration-conn", "Default", "mock-model")
	conn.MaxContextTokens = maxContextTokens
	cfg := singleConnSettings("narration-conn", "Default", "mock-model")
	cfg.Connections = []settings.Connection{conn}
	a := appWithSettings(t, cfg)

	ctx := context.Background()
	rows := a.Rows()
	startState := rows[len(rows)-1].State
	padding := strings.Repeat("x", 160)
	entries := make([]story.NewMessage, 0, 200)
	for i := range 200 {
		kind := story.MessageTypedInput
		if i%2 == 1 {
			kind = story.MessageNarration
		}
		entries = append(entries, story.NewMessage{
			Kind:      kind,
			Timestamp: harness.Now,
			Swipe: story.NewSwipe{
				Text:  fmt.Sprintf("Story entry %d: %s", i, padding),
				State: startState,
			},
		})
	}
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(entries...)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return a
}

func narratorPrompts(t *testing.T, a *harness.App) []string {
	t.Helper()
	var prompts []string
	for _, msg := range a.Calls() {
		if msg.Role != "narrator" {
			continue
		}
		var req struct {
			Messages []ports.Message `json:"messages"`
		}
		if err := json.Unmarshal(msg.RawRequest, &req); err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for _, part := range req.Messages {
			if part.Role != ports.RoleSystem {
				b.WriteString(part.Text)
			}
		}
		prompts = append(prompts, b.String())
	}
	return prompts
}
