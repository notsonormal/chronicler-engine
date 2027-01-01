package scenarios_test

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/pages"
	"github.com/notsonormal/chronicler-engine/internal/testkit/shippeddata"
)

// pageForm is a form of a page that saves on its own, as a browser reads it.
type pageForm struct {
	id, url string
	// values are what a browser posts, with the line breaks of a textarea as CRLF.
	values url.Values
	// choices are the values that a select, a radio group, a checkbox or an image slot can take.
	choices   map[string][]string
	texts     []string
	multipart bool
	// adds is a form that adds an entry to a list, and holds no stored value.
	adds bool
}

func (f pageForm) post(t *testing.T, a *harness.App, values url.Values) {
	t.Helper()
	if !f.multipart {
		postExpectEmpty200(t, a, f.url, values)
		return
	}
	fields := map[string]string{}
	for name := range values {
		fields[name] = values.Get(name)
	}
	if rec := postMultipart(t, a, f.url, fields); rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST %s %v = %d %q, want empty 200", f.url, fields, rec.Code, rec.Body)
	}
}

// pageForms gives the forms of the page that post to base or under it.
func pageForms(page, base string) []pageForm {
	var out []pageForm
	var form *pageForm
	var textarea, typed, selectName string
	offer := func(name, value string) {
		if value != "" && !slices.Contains(form.choices[name], value) {
			form.choices[name] = append(form.choices[name], value)
		}
	}
	// The image slot is a hidden field with a button for each picture that it can take.
	slot := ""
	for _, token := range pages.Tokens(page) {
		name, _ := token.Attr("name")
		value, _ := token.Attr("value")
		kind := token.Type.String()
		switch {
		case kind == "Text" && textarea != "":
			typed = strings.ReplaceAll(strings.TrimPrefix(token.Data, "\n"), "\n", "\r\n")
		case kind == "EndTag" && token.Data == "textarea" && textarea != "":
			form.values.Add(textarea, typed)
			form.texts = append(form.texts, textarea)
			textarea, typed = "", ""
		case kind == "EndTag" && token.Data == "form" && form != nil:
			out, form, slot = append(out, *form), nil, ""
		case kind != "StartTag" && kind != "SelfClosingTag":
		case token.Data == "form":
			posts, _ := token.Attr("hx-post")
			if posts != base && !strings.HasPrefix(posts, base+"/") {
				continue
			}
			id, _ := token.Attr("id")
			encoding, _ := token.Attr("hx-encoding")
			_, adds := token.Attr("data-adds")
			form = &pageForm{id: id, url: posts, values: url.Values{}, choices: map[string][]string{}, adds: adds,
				multipart: encoding == "multipart/form-data"}
		case form == nil:
		case token.Data == "textarea":
			textarea = name
		case token.Data == "select":
			selectName = name
		case token.Data == "option":
			offer(selectName, value)
			if _, selected := token.Attr("selected"); selected {
				form.values.Add(selectName, value)
			}
		case token.Data == "button":
			if path, ok := token.Attr("data-path"); ok {
				offer(slot, path)
			}
		case token.Data == "input" && name != "":
			switch inputType, _ := token.Attr("type"); inputType {
			case "file":
			case "checkbox", "radio":
				offer(name, value)
				if _, checked := token.Attr("checked"); checked {
					form.values.Set(name, value)
				}
			case "hidden":
				if form.multipart {
					slot = name
				}
				if !form.values.Has(name) {
					form.values.Add(name, value)
				}
			default:
				form.values.Add(name, value)
				form.texts = append(form.texts, name)
			}
		}
	}
	return out
}

// changeEveryField changes each field of each form that holds a stored value, reads the change back
// from the page, and puts the stored value back.
func changeEveryField(t *testing.T, a *harness.App, page, base string, forms []pageForm) {
	t.Helper()
	read := func(id string) url.Values {
		for _, f := range pageForms(getHTML(t, a, page), base) {
			if f.id == id {
				return f.values
			}
		}
		t.Fatalf("%s: no form %q", page, id)
		return nil
	}
	for _, f := range forms {
		if f.adds {
			continue
		}
		for name := range f.values {
			changed := ""
			switch {
			case slices.Contains(f.texts, name):
				changed = strings.TrimSpace(f.values.Get(name) + " changed")
			case len(f.choices[name]) > 0:
				others := slices.DeleteFunc(slices.Clone(f.choices[name]), func(c string) bool { return c == f.values.Get(name) })
				if len(others) == 0 {
					continue
				}
				changed = others[0]
			default:
				// A hidden field says which entry the form edits.
				continue
			}
			values := url.Values{}
			for other := range f.values {
				values.Set(other, f.values.Get(other))
			}
			values.Set(name, changed)
			f.post(t, a, values)
			if got := read(f.id).Get(name); got != changed {
				t.Errorf("%s: %s of %s = %q after the change to %q", page, name, f.id, got, changed)
			}
			f.post(t, a, f.values)
		}
	}
}

// storedParts is what the store holds of a World and its cards.
func storedParts(t *testing.T, a *harness.App, key ident.WorldKey) (world.World, []world.Character, []world.Persona) {
	t.Helper()
	characters, err := a.Store.Characters(context.Background(), key)
	if err != nil {
		t.Fatalf("Characters(%q): %v", key, err)
	}
	personas, err := a.Store.Personas(context.Background())
	if err != nil {
		t.Fatalf("Personas: %v", err)
	}
	personas = slices.DeleteFunc(personas, func(p world.Persona) bool { return !p.BelongsToWorld(key) })
	return storedWorld(t, a, key), characters, personas
}

// [docs/specs/worlds.md] SCENARIO: 43
func TestEveryFieldOfEveryShippedPartIsReadAndChanged(t *testing.T) {
	t.Parallel()
	shipped := shippeddata.LoadShipped(t, "../../data")
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) { *s = shipped }))

	checked := map[string]int{}
	for _, w := range shipped.Worlds {
		stored, characters, personas := storedParts(t, a, w.Key)
		check := func(kind, collection, part string) {
			page := editURI(string(w.Key), kind+"/"+part)
			base := "/worlds/" + url.PathEscape(string(w.Key)) + "/" + collection + "/" + url.PathEscape(part)
			forms := pageForms(getHTML(t, a, page), base)
			if len(forms) == 0 {
				t.Fatalf("%s has no forms", page)
			}
			for _, form := range forms {
				if !form.adds {
					form.post(t, a, form.values)
				}
			}
			changeEveryField(t, a, page, base, forms)
			checked[kind]++
		}
		for _, s := range stored.Scenarios {
			check("scenario", "scenarios", string(s.ID))
		}
		for _, c := range characters {
			check("character", "characters", string(c.ID))
		}
		for _, p := range personas {
			check("persona", "personas", string(p.Key))
		}
		for _, e := range stored.Lorebook.Entries {
			check("lore", "lore", string(e.Key))
		}
		after, afterCharacters, afterPersonas := storedParts(t, a, w.Key)
		if !reflect.DeepEqual(after, stored) {
			t.Errorf("%s changed:\n%+v\nwant\n%+v", w.Key, after, stored)
		}
		if !reflect.DeepEqual(afterCharacters, characters) {
			t.Errorf("%s: Characters changed:\n%+v\nwant\n%+v", w.Key, afterCharacters, characters)
		}
		if !reflect.DeepEqual(afterPersonas, personas) {
			t.Errorf("%s: World Personas changed:\n%+v\nwant\n%+v", w.Key, afterPersonas, personas)
		}
	}
	t.Logf("checked %v", checked)
}
