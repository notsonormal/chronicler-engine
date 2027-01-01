package pageaddr_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/testkit/pageaddr"
	"github.com/notsonormal/chronicler-engine/internal/testkit/pages"
)

func routes() pageaddr.Routes {
	return pageaddr.New([]server.RouteInfo{
		{Method: "GET", Pattern: "/{file...}"},
		{Method: "GET", Pattern: "/data/images/"},
		{Method: "GET", Pattern: "/screen"},
		{Method: "GET", Pattern: "/things/{id}/edit"},
		{Method: "POST", Pattern: "/things/{id}"},
	})
}

func TestAnAnswerNamesARouteAndItsMethod(t *testing.T) {
	t.Parallel()
	got := routes().CheckAnswer(`<template data-part="x">
<a hx-get="/things/7/edit" hx-target="#x">ok</a>
<a hx-get="/screen?parts=header">ok</a>
<a hx-get="/things/7">wrong method</a>
<a data-hx-post="/thing/7">wrong path</a>
<a hx-get="/data/images/a.png">a file</a>
<a hx-post="">no address</a>
<p>&lt;a hx-get="/story-text"&gt;</p>
</template>`)
	want := []string{
		`hx-get="/things/7": the server has no GET route for it`,
		`data-hx-post="/thing/7": the server has no POST route for it`,
		`hx-get="/data/images/a.png": the server has no GET route for it`,
		`hx-post="": the server has no POST route for it`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s", strings.Join(got, "\n"))
	}
}

func TestThePageFilesNameRoutes(t *testing.T) {
	t.Parallel()
	got := routes().CheckFiles(pages.Files{
		Templates: map[string]string{"t.html": `{{define "x"}}
<a hx-get="/things/{{.ID}}/edit">ok</a>
<form hx-post="{{.FormAction}}">from Go</form>
<form hx-post="/things/{{.ID}}{{.Query}}">ok</form>
<button {{if .Done}}disabled{{else}}hx-post="/done/{{.ID}}"{{end}}>wrong</button>
<a hx-get="/thing/{{.ID}}/edit">wrong</a>
{{end}}`},
		Scripts: map[string]string{"s.js": `// fetch("/in-a-comment")
fetch("/screen?" + query, { cache: "no-store" });
fetch("/screen", { method: "GET" });
fetch("/gone");
fetch("/things/" + id);
fetch(address);
htmx.ajax("POST", "/screen");
htmx.ajax("POST", save.path, { values: save.values });
`},
	})
	want := []string{
		`t.html:5: hx-post="/done/{{.ID}}": the server has no POST route for it`,
		`t.html:6: hx-get="/thing/{{.ID}}/edit": the server has no GET route for it`,
		`s.js:4: fetch("/gone"): the server has no GET route for it`,
		`s.js:5: fetch("/things/"): the path is built at run time, so the check cannot read it`,
		`s.js:6: fetch: the address is not a literal, so the check cannot read it`,
		`s.js:7: htmx.ajax("/screen"): the server has no POST route for it`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s", strings.Join(got, "\n"))
	}
}

func TestFixedTextWhereARouteTakesAValueIsFound(t *testing.T) {
	t.Parallel()
	table := pageaddr.New([]server.RouteInfo{
		{Method: "GET", Pattern: "/{$}"},
		{Method: "POST", Pattern: "/history/{id}"},
		{Method: "POST", Pattern: "/history/clear"},
	})
	got := table.CheckFiles(pages.Files{
		Templates: map[string]string{"t.html": `<a hx-post="/history/{{.ID}}">ok</a>
<a hx-post="/history/clear">ok</a>
<a hx-post="/history/delte">wrong</a>
<a hx-post="/history/delte{{.Query}}">wrong</a>`},
		Scripts: map[string]string{"s.js": `fetch("/history/delte?x=" + x, { method: "POST" });
fetch("/");`},
	})
	const why = `"delte" is fixed text where POST /history/{id} takes a value, so the route meant may be gone`
	want := []string{
		`t.html:3: hx-post="/history/delte": ` + why,
		`t.html:4: hx-post="/history/delte{{.Query}}": ` + why,
		`s.js:1: fetch("/history/delte?x="): ` + why,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s", strings.Join(got, "\n"))
	}
}

func TestAnAddressWithAnEmptyKeyNamesNoRoute(t *testing.T) {
	t.Parallel()
	table := pageaddr.New([]server.RouteInfo{
		{Method: "POST", Pattern: "/personas/{key}"},
		{Method: "POST", Pattern: "/personas/{key}/delete"},
	})
	got := table.CheckAnswer(`<a hx-post="/personas/bo/delete">ok</a><a hx-post="/personas//delete">no key</a>`)
	want := `hx-post="/personas//delete": the server has no POST route for it`
	if strings.Join(got, "\n") != want {
		t.Fatalf("got:\n%s", strings.Join(got, "\n"))
	}
}

func TestPageFilesWithNoAddressFail(t *testing.T) {
	t.Parallel()
	got := routes().CheckFiles(pages.Files{})
	if len(got) != 2 {
		t.Fatalf("got:\n%s", strings.Join(got, "\n"))
	}
}
