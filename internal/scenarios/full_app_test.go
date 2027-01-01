package scenarios_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/assets"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

// fullApp holds a record of each kind that has a dialog, so the screen shows every control that
// opens one. Its story ends on an Impersonate Input that offers Retrigger.
type fullApp struct {
	*harness.App
	second ident.GameID   // saved, not active
	preset ident.PresetID // a custom System Prompt preset

	connection ident.ConnectionID // no Agent uses it
}

func newFullApp(t *testing.T, opts ...harness.Option) fullApp {
	t.Helper()
	a := fullApp{App: harness.New(t, append([]harness.Option{harness.WithAssets(assets.Files)}, opts...)...)}
	active, err := a.Games.Create(t.Context(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	a.second, a.Game = a.Game, active
	for _, seed := range []struct {
		path string
		form url.Values
	}{
		{"/prompt-presets", url.Values{"name": {"Custom"}, "preset_type": {"system"}}},
		{"/connections/add", url.Values{"conn_name": {"Second"}, "conn_provider": {"mock"}, "conn_model": {"m2"}}},
		{"/worlds", worldFormValues("spare", "Spare")},
	} {
		if rec := a.Post(seed.path, seed.form); rec.Code != 200 {
			t.Fatalf("%s = %d %s", seed.path, rec.Code, rec.Body)
		}
	}
	presets, err := a.Store.Presets(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range presets {
		if p.Name == "Custom" {
			a.preset = p.ID
		}
	}
	cfg, err := a.Settings.Get(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cfg.Connections {
		if c.Name == "Second" {
			a.connection = c.ID
		}
	}
	spare := world.CardSheet{Name: "Cara", Description: "A guard."}
	if err := errors.Join(
		storetest.SaveCharacter(t.Context(), a.Store, world.Character{WorldKey: "spare", ID: "cara", CardSheet: spare}),
		storetest.SavePersona(t.Context(), a.Store, world.Persona{WorldKey: "spare", Key: "dora", CardSheet: spare}),
		storetest.SavePersona(t.Context(), a.Store, world.Persona{Key: "free", CardSheet: spare}),
		a.Store.UpdateWorld(t.Context(), "spare", storetest.OnWorld(func(w *world.World) error {
			w.Objectives = []world.Objective{{Key: "lake", Name: "Lake", DoneWhen: "The player swims."}}
			w.Triggers = []world.Trigger{{
				Key: "omen", CharacterID: "cara",
				Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
				Narration:   &world.TriggerNarration{Name: "Omen", Direction: "The bell rings."},
			}}
			return nil
		})),
	); err != nil {
		t.Fatal(err)
	}
	// The export of a Game reads the images of its World.
	for _, image := range []string{"tower.png", "ann.png", "hall.png"} {
		if err := os.WriteFile(filepath.Join(a.DataDirs[0], "images", image), testPNGBytes, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	enableRoomChange(t, a.App)
	a.Model.Queue("narration", mock.Reply{Text: "You look."})
	a.Run("look")
	appendMessageWithEvent(t, a.App, story.MessageImpersonateInput, "I listen.",
		&story.EventRecord{TriggerKey: "omen", Name: "Omen", Direction: "The bell rings."})
	return a
}

func (a fullApp) partURI(name string) string {
	if name == "rewrite-panel" {
		return fmt.Sprintf("/screen?parts=%s&rewrite_message=%d", name, a.Last().ID)
	}
	return "/screen?parts=" + name
}

func (a fullApp) eachPart() map[string]string {
	a.T.Helper()
	parts := map[string]string{}
	for _, name := range render.KnownParts {
		rec := a.Get(a.partURI(name))
		if rec.Code != 200 {
			a.T.Fatalf("part %s = %d %s", name, rec.Code, rec.Body)
		}
		parts[name] = rec.Body.String()
	}
	return parts
}

var (
	dialogOpenerTagRe = regexp.MustCompile(`<[^>]*hx-target="#edit-dialog-body"[^>]*>`)
	worldsSelectionRe = regexp.MustCompile(`data-worlds-sel="([^"]*)"`)
	worldLinkRe       = regexp.MustCompile(`href="#world/([^"/]+)"`)
	hxRequestRe       = regexp.MustCompile(`hx-(get|post)="([^"]*)"`)
)

// selectionURI shows selection where it is edited. A Free Persona is on the list of Worlds.
func selectionURI(selection string) string {
	if strings.HasPrefix(selection, "world:") {
		return editURI(selection)
	}
	return "/screen?parts=worlds&worlds_selection=" + url.QueryEscape(selection)
}

func (a fullApp) eachWorldsSelection() map[string]string {
	a.T.Helper()
	views := map[string]string{}
	var visit func(html string)
	visit = func(html string) {
		for _, m := range worldsSelectionRe.FindAllStringSubmatch(html, -1) {
			if _, seen := views[m[1]]; seen {
				continue
			}
			rec := a.Get(selectionURI(m[1]))
			if rec.Code != 200 {
				a.T.Fatalf("Worlds selection %s = %d %s", m[1], rec.Code, rec.Body)
			}
			views[m[1]] = rec.Body.String()
			visit(views[m[1]])
		}
	}
	list := a.Get("/screen?parts=worlds").Body.String()
	visit(list)
	for _, m := range worldLinkRe.FindAllStringSubmatch(list, -1) {
		visit(a.Get("/screen?parts=worlds&world_address=world/" + m[1] + "/edit").Body.String())
	}
	return views
}

type screenRequest struct{ method, uri string }

func (a fullApp) send(r screenRequest) *httptest.ResponseRecorder {
	if r.method == http.MethodPost {
		return a.Post(r.uri, nil)
	}
	return a.Get(r.uri)
}

func (a fullApp) eachDialog() map[screenRequest]string {
	a.T.Helper()
	dialogs := map[screenRequest]string{}
	open := func(html string) {
		for _, tag := range dialogOpenerTagRe.FindAllString(html, -1) {
			opener := hxRequestRe.FindStringSubmatch(tag)
			if opener == nil {
				a.T.Fatalf("the control opens the dialog with no request: %s", tag)
			}
			request := screenRequest{strings.ToUpper(opener[1]), strings.ReplaceAll(opener[2], "&amp;", "&")}
			if _, seen := dialogs[request]; seen {
				continue
			}
			rec := a.send(request)
			if rec.Code != 200 {
				a.T.Fatalf("dialog %v = %d %s", request, rec.Code, rec.Body)
			}
			dialogs[request] = rec.Body.String()
		}
	}
	for _, html := range a.eachPart() {
		open(html)
	}
	for _, html := range a.eachWorldsSelection() {
		open(html)
	}
	return dialogs
}
