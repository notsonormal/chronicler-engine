package scenarios_test

import (
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/pages"
	"github.com/notsonormal/chronicler-engine/internal/testkit/shippeddata"
)

// savedFields gives what a browser posts for each form of the page that posts to saveURL, with the
// line breaks of a textarea as CRLF.
func savedFields(page, saveURL string) []url.Values {
	var out []url.Values
	var form url.Values
	var textarea, typed, selectName string
	for _, token := range pages.Tokens(page) {
		name, _ := token.Attr("name")
		value, _ := token.Attr("value")
		switch kind := token.Type.String(); {
		case kind == "Text" && textarea != "":
			typed = strings.ReplaceAll(strings.TrimPrefix(token.Data, "\n"), "\n", "\r\n")
		case kind == "EndTag" && token.Data == "textarea" && textarea != "":
			form.Add(textarea, typed)
			textarea, typed = "", ""
		case kind == "EndTag" && token.Data == "form" && form != nil:
			out, form = append(out, form), nil
		case kind != "StartTag" && kind != "SelfClosingTag":
		case token.Data == "form":
			if posts, _ := token.Attr("hx-post"); posts == saveURL {
				form = url.Values{}
			}
		case form == nil:
		case token.Data == "textarea":
			textarea = name
		case token.Data == "select":
			selectName = name
		case token.Data == "option":
			if _, selected := token.Attr("selected"); selected {
				form.Add(selectName, value)
			}
		case token.Data == "input":
			inputType, _ := token.Attr("type")
			if _, checked := token.Attr("checked"); name != "" && (inputType != "checkbox" || checked) {
				form.Add(name, value)
			}
		}
	}
	return out
}

// [docs/specs/worlds.md] SCENARIO: 39
func TestEveryFieldOfTheWorldSettingsPostsBackUnchanged(t *testing.T) {
	t.Parallel()
	shipped := shippeddata.LoadShipped(t, "../../data")
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) { *s = shipped }))

	for _, w := range shipped.Worlds {
		before := storedWorld(t, a, w.Key)
		saveURL := "/worlds/" + url.PathEscape(string(w.Key)) + "/settings"
		forms := savedFields(getHTML(t, a, editURI(string(w.Key))), saveURL)
		if len(forms) != 8 {
			t.Fatalf("%s: %d forms post to %s, want 8", w.Key, len(forms), saveURL)
		}
		for _, form := range forms {
			postExpectEmpty200(t, a, saveURL, form)
		}
		if after := storedWorld(t, a, w.Key); !reflect.DeepEqual(after, before) {
			t.Errorf("%s changed:\n%+v\nwant\n%+v", w.Key, after.WorldMeta, before.WorldMeta)
		}
	}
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
