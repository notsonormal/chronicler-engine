package scenarios_test

import (
	"archive/zip"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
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
	choices map[string][]string
	texts   []string
	numbers []string
	// checks are the names of the checkboxes. An unticked box posts nothing of its own.
	checks    []string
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
		fields[name] = last(values[name])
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
			case "checkbox":
				offer(name, value)
				form.checks = append(form.checks, name)
				// A browser posts the hidden field of the box and then the box.
				if _, checked := token.Attr("checked"); checked {
					form.values.Add(name, value)
				}
			case "radio":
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
				if inputType == "number" {
					form.numbers = append(form.numbers, name)
				} else {
					form.texts = append(form.texts, name)
				}
			}
		}
	}
	return out
}

func last(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[len(values)-1]
}

// fieldNames gives the names of the fields of a form, also of the boxes that post nothing now.
func (f pageForm) fieldNames() []string {
	return slices.Compact(slices.Sorted(slices.Values(append(slices.Collect(maps.Keys(f.values)), f.checks...))))
}

// ticked gives what a browser posts for the box after a click on it.
func (f pageForm) ticked(name string) []string {
	box := f.choices[name][0]
	values := slices.Clone(f.values[name])
	if slices.Contains(values, box) {
		return slices.DeleteFunc(values, func(v string) bool { return v == box })
	}
	return append(values, box)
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
		for _, name := range f.fieldNames() {
			var changed []string
			switch {
			case slices.Contains(f.checks, name):
				changed = f.ticked(name)
			case slices.Contains(f.numbers, name):
				n, _ := strconv.Atoi(f.values.Get(name))
				changed = []string{strconv.Itoa(n + 1)}
			case slices.Contains(f.texts, name):
				changed = []string{strings.TrimSpace(f.values.Get(name) + " changed")}
			case len(f.choices[name]) > 0:
				others := slices.DeleteFunc(slices.Clone(f.choices[name]), func(c string) bool { return c == f.values.Get(name) })
				if len(others) == 0 {
					continue
				}
				changed = []string{others[0]}
			default:
				// A hidden field says which entry the form edits.
				continue
			}
			values := url.Values(maps.Clone(f.values))
			values[name] = changed
			// A change may also change something else, which the answer then says.
			if f.multipart {
				f.post(t, a, values)
			} else if rec := a.Post(f.url, values); strings.Contains(rec.Body.String(), "ends the Objective") {
				// An Event that ends an Objective stays an Event of that Objective.
				continue
			} else if rec.Code != http.StatusOK {
				t.Fatalf("POST %s %v = %d %q", f.url, values, rec.Code, rec.Body)
			}
			if got := read(f.id)[name]; !slices.Equal(got, changed) {
				t.Errorf("%s: %s of %s = %q after the change to %q", page, name, f.id, got, changed)
			}
			if strings.HasPrefix(name, "exit_") || name == "region" {
				// A new exit gets its way back, and a Room that changes its Region goes to the end of
				// the new one, so only Undo puts both back as they were.
				if rec := a.Post(base[:strings.LastIndex(base, "/rooms/")]+"/undo", nil); rec.Code != http.StatusOK {
					t.Fatalf("Undo = %d %q", rec.Code, rec.Body)
				}
			} else if f.multipart {
				f.post(t, a, f.values)
			} else if rec := a.Post(f.url, f.values); rec.Code != http.StatusOK {
				t.Fatalf("POST %s %v = %d %q", f.url, f.values, rec.Code, rec.Body)
			}
			if name == "repeat" {
				// A Nudge that stops repeating forgets its count, which its own field gives back.
				for _, other := range forms {
					if other.values.Has("every") {
						other.post(t, a, other.values)
					}
				}
			}
		}
	}
}

// exportedWorld gives the files of the World file of a World: all that the World and its cards store.
func exportedWorld(t *testing.T, a *harness.App, key ident.WorldKey) map[string]string {
	t.Helper()
	body := getHTML(t, a, "/worlds/"+url.PathEscape(string(key))+"/export")
	archive, err := zip.NewReader(strings.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("World file of %s: %v", key, err)
	}
	files := map[string]string{}
	for _, f := range archive.File {
		r, err := f.Open()
		if err != nil {
			t.Fatalf("%s of %s: %v", f.Name, key, err)
		}
		content, err := io.ReadAll(r)
		if err != nil {
			t.Fatalf("%s of %s: %v", f.Name, key, err)
		}
		files[f.Name] = string(content)
	}
	return files
}

// [docs/specs/worlds.md] SCENARIO: 43
func TestEveryFieldOfEveryShippedPartIsReadAndChanged(t *testing.T) {
	t.Parallel()
	shipped := shippeddata.LoadShipped(t, "../../data")
	// Not every World has each of these, so the test asks it of all together.
	var lore, objectives, triggers int
	for _, w := range shipped.Worlds {
		lore, objectives, triggers = lore+len(w.Lorebook.Entries), objectives+len(w.Objectives), triggers+len(w.Triggers)
	}
	if lore == 0 || objectives == 0 || triggers == 0 {
		t.Fatalf("shipped data has %d lore entries, %d Objectives, %d Triggers", lore, objectives, triggers)
	}
	for _, w := range shipped.Worlds {
		t.Run(string(w.Key), func(t *testing.T) {
			t.Parallel()
			everyFieldOfOneWorld(t, w.Key)
		})
	}
}

// pageShape says which fields the forms of a page have, and which of its checkboxes are set. A page
// with the shape of another one has no field of its own to change.
func pageShape(forms []pageForm) string {
	var shapes []string
	for _, f := range forms {
		var fields []string
		for name := range f.values {
			switch value := last(f.values[name]); value {
			case "true", "false":
				fields = append(fields, name+"="+value)
			default:
				fields = append(fields, name)
			}
		}
		slices.Sort(fields)
		shapes = append(shapes, strings.Join(fields, ","))
	}
	slices.Sort(shapes)
	return strings.Join(slices.Compact(shapes), ";")
}

// everyFieldOfOneWorld posts every form of every page of a World unchanged, changes the fields of
// one page of each kind and shape, and compares the World file before and after.
func everyFieldOfOneWorld(t *testing.T, key ident.WorldKey) {
	t.Helper()
	shipped := shippeddata.LoadShipped(t, "../../data")
	a := harness.New(t, harness.NoGame(), harness.WithDataDir("../../data"),
		harness.WithSeed(func(s *ports.Shipped) { *s = shipped }))
	w := shipped.Worlds[slices.IndexFunc(shipped.Worlds, func(other world.World) bool { return other.Key == key })]

	checked := map[string]int{}
	before := exportedWorld(t, a, w.Key)
	shapes := map[string]bool{}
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
		checked[kind]++
		if shape := kind + " " + pageShape(forms); !shapes[shape] {
			shapes[shape] = true
			changeEveryField(t, a, page, base, forms)
		}
	}
	for _, region := range w.Map.Regions {
		check("region", "regions", string(region.ID))
		for _, room := range region.Rooms {
			check("room", "rooms", string(room.ID))
		}
	}
	for _, s := range w.Scenarios {
		check("scenario", "scenarios", string(s.ID))
	}
	for _, c := range shipped.Characters {
		if c.WorldKey == w.Key {
			check("character", "characters", string(c.ID))
		}
	}
	for _, p := range shipped.Personas {
		if p.BelongsToWorld(w.Key) {
			check("persona", "personas", string(p.Key))
		}
	}
	for _, e := range w.Lorebook.Entries {
		check("lore", "lore", string(e.Key))
	}
	for _, o := range w.Objectives {
		check("objective", "objectives", string(o.Key))
	}
	for _, tr := range w.Triggers {
		check("trigger", "events", string(tr.Key))
	}
	after := exportedWorld(t, a, w.Key)
	for name := range maps.Keys(before) {
		// A count of 0 Narrations and no count mean the same, and a changed and restored field stores none.
		if strings.ReplaceAll(after[name], `"after": 0`, `"after": null`) != strings.ReplaceAll(before[name], `"after": 0`, `"after": null`) {
			t.Errorf("%s: %s changed:\n%s\nwant\n%s", w.Key, name, after[name], before[name])
		}
	}
	if len(after) != len(before) {
		t.Errorf("%s: %d files after, %d before", w.Key, len(after), len(before))
	}
	t.Logf("pages: %v, of which changed: %d", checked, len(shapes))
	for _, kind := range []string{"region", "room", "scenario", "character", "persona"} {
		if checked[kind] == 0 {
			t.Errorf("no %s was checked", kind)
		}
	}
}
