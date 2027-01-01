package scenarios_test

import (
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/shippeddata"
)

// [docs/specs/worlds.md] SCENARIO: 39
func TestEveryFieldOfTheWorldSettingsIsReadAndChanged(t *testing.T) {
	t.Parallel()
	shipped := shippeddata.LoadShipped(t, "../../data")
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) { *s = shipped }))

	for _, w := range shipped.Worlds {
		before := storedWorld(t, a, w.Key)
		base := "/worlds/" + url.PathEscape(string(w.Key)) + "/settings"
		page := editURI(string(w.Key))
		forms := pageForms(getHTML(t, a, page), base)
		if len(forms) != 10 {
			t.Fatalf("%s: %d forms post to %s, want the 9 fields and the Default Room Image", w.Key, len(forms), base)
		}
		for _, form := range forms {
			form.post(t, a, form.values)
		}
		if after := storedWorld(t, a, w.Key); !reflect.DeepEqual(after, before) {
			t.Errorf("%s changed:\n%+v\nwant\n%+v", w.Key, after.WorldMeta, before.WorldMeta)
		}
		changeEveryField(t, a, page, base, forms)
	}
}

// [docs/specs/worlds.md] SCENARIO: 44
func TestANarratorModeThatTheEngineDoesNotKnowShowsAsItIs(t *testing.T) {
	t.Parallel()
	a := appWithSingleWorld(t, seedWorld("w1", "First World", "saga", "third"))

	page := getHTML(t, a, editURI("w1"))

	contains(t, page, `<option value="saga" selected>saga (unknown)</option>`)
}

// [docs/specs/worlds.md] SCENARIO: 40
func TestFindShowsThePartsThatHaveTheWords(t *testing.T) {
	t.Parallel()
	shipped := shippeddata.LoadShipped(t, "../../data")
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) { *s = shipped }))
	find := func(words string) string {
		return getHTML(t, a, editURI("the_pk_girl")+"&world_find="+url.QueryEscape(words))
	}

	contains(t, find("katryn"), "<h3>Characters</h3>", "<mark>", `href="#world/the_pk_girl/edit/character/`)
	contains(t, find("no such words here"), "Nothing in this World has “no such words here” in its name or text.")
}

// [docs/specs/worlds.md] SCENARIO: 41
func TestARefusedSettingSaysWhyAndChangesNothing(t *testing.T) {
	t.Parallel()
	a := appWithSingleWorld(t, seedWorld("w1", "First World", "novel", "third"))
	before := storedWorld(t, a, "w1")

	rec := a.Post("/worlds/w1/settings", url.Values{"name": {"  "}})

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("blank name = %d, want 400", rec.Code)
	}
	contains(t, rec.Body.String(), "was not saved")
	if after := storedWorld(t, a, "w1"); !reflect.DeepEqual(after, before) {
		t.Errorf("a refused save changed the World: %+v", after.WorldMeta)
	}
}

// [docs/specs/worlds.md] SCENARIO: 42
func TestASelectionOfTheFormerTreeOpensThePageOrThePart(t *testing.T) {
	t.Parallel()
	w := seedWorld("w:1", "First World", "novel", "third")
	a := appWithSingleWorld(t, w)

	for old, now := range map[string]string{
		"world:w%3A1":                   "world/w:1",
		"world:w%3A1:characters":        "world/w:1/edit",
		"world:w%3A1:story":             "world/w:1/story",
		"world:w%3A1:objective:missing": "world/w:1/edit",
		"world:missing":                 "worlds",
		"free:persona:nobody":           "worlds",
	} {
		contains(t, getHTML(t, a, worldScreenURI(old)), `data-world-address="`+now+`"`)
	}
}
