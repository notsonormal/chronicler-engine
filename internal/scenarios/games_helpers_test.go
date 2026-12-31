package scenarios_test

import (
	"context"
	"encoding/json"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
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

func activeGame(t *testing.T, a *harness.App) ident.GameID {
	t.Helper()
	id, ok, _ := a.Games.Initial(context.Background())
	if !ok {
		t.Fatal("no Game is active")
	}
	return id
}

func rowsOf(t *testing.T, a *harness.App, id ident.GameID) []story.Row {
	t.Helper()
	msgs, err := a.Store.Story(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return story.Rows(msgs)
}

func contains(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
}
