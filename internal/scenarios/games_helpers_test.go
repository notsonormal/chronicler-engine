package scenarios_test

import (
	"context"
	"encoding/json"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

type option struct {
	Value, Text, Description string
	Worlds                   []string
	Selected, Hidden         bool
}

var (
	optionRe     = regexp.MustCompile(`<option ([^>]*)>(.*?)</option>`)
	optionAttrRe = regexp.MustCompile(`([a-z-]+)(?:="([^"]*)")?`)
)

func selectBody(t *testing.T, form, name string) string {
	t.Helper()
	m := regexp.MustCompile(`<select [^>]*name="` + name + `"[^>]*>(.*?)</select>`).FindStringSubmatch(form)
	if m == nil {
		t.Fatalf("the form has no select %q:\n%s", name, form)
	}
	return m[1]
}

func optionsOf(t *testing.T, form, name string) []option {
	t.Helper()
	return parseOptions(selectBody(t, form, name))
}

func parseOptions(body string) []option {
	var out []option
	for _, m := range optionRe.FindAllStringSubmatch(body, -1) {
		o := option{Text: html.UnescapeString(m[2])}
		for _, a := range optionAttrRe.FindAllStringSubmatch(m[1], -1) {
			switch a[1] {
			case "value":
				o.Value = html.UnescapeString(a[2])
			case "data-worlds":
				_ = json.Unmarshal([]byte(html.UnescapeString(a[2])), &o.Worlds)
			case "data-description":
				o.Description = html.UnescapeString(a[2])
			case "selected":
				o.Selected = true
			case "hidden":
				o.Hidden = true
			}
		}
		out = append(out, o)
	}
	return out
}

func texts(options []option) []string {
	out := make([]string, len(options))
	for i, o := range options {
		out[i] = o.Text
	}
	return out
}

func selected(t *testing.T, form, name string) option {
	t.Helper()
	for _, o := range optionsOf(t, form, name) {
		if o.Selected {
			return o
		}
	}
	t.Fatalf("select %q has no selected option:\n%s", name, form)
	return option{}
}

func openForm(t *testing.T, a *harness.App) string {
	t.Helper()
	rec := a.Get("/fragment/games/new")
	if rec.Code != 200 {
		t.Fatalf("the form answered %d: %s", rec.Code, rec.Body)
	}
	return rec.Body.String()
}

func initialGame(t *testing.T, a *harness.App) ident.GameID {
	t.Helper()
	id, ok, _ := a.Games.Initial(context.Background())
	if !ok {
		t.Fatal("no Game is stored as the Initial Game")
	}
	return id
}

func storyEntriesOf(t *testing.T, a *harness.App, id ident.GameID) []views.Entry {
	t.Helper()
	view, err := a.Reader.StoryLog(context.Background(), id, 0)
	if err != nil {
		t.Fatal(err)
	}
	return view.Entries
}

func storyHistoryEntries(tb fataler, a *harness.App, id ident.GameID) []views.StoryHistoryEntry {
	if h, ok := tb.(interface{ Helper() }); ok {
		h.Helper()
	}
	ctx := context.Background()
	var all []views.StoryHistoryEntry
	for page := 1; ; page++ {
		hist, err := a.Reader.StoryHistory(ctx, id, page)
		if err != nil {
			tb.Fatal(err)
		}
		all = append(all, hist.Entries...)
		if !hist.HasNext {
			return all
		}
	}
}

func seedSampleStaticImages(t *testing.T, a *harness.App) {
	t.Helper()
	dir := filepath.Join(a.DataDirs[0], "images")
	for _, name := range []string{"tower.png", "ann.png", "hall.png"} {
		if err := os.WriteFile(filepath.Join(dir, name), testPNGBytes, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func exportGameFile(t *testing.T, a *harness.App, id ident.GameID) games.GameFile {
	t.Helper()
	rec := a.Get("/games/" + id.String() + "/export")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /games/%s/export = %d %s", id, rec.Code, rec.Body)
	}
	gf, err := (datafiles.GameFileCodec{}).DecodeGameFile(rec.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return gf
}

func contains(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
}
