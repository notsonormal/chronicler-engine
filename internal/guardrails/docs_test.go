package guardrails_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

var docTree = []string{"internal/adapters/http/server", "internal/guardrails", ".agents/skills/s/scripts/run.ts", "README.md", "docs/reference/a.md", "docs/reference/b.md", "internal/domain/rules", "scripts/gate.py", "tests/browser"}

func docExists(path string) bool { return slices.Contains(docTree, path) }

func TestDocRules(t *testing.T) {
	t.Parallel()
	const ref, why, spec, root = "docs/reference/a.md", "docs/explanation/a.md", "docs/specs/a.md", "README.md"
	cases := map[string]struct {
		file, text string
		want       []string
	}{
		"a link before the references":  {ref, "See [b](b.md#locks).", []string{ref + ":1: the link to b.md belongs under"}},
		"a definition of a link":        {ref, "[b]: b.md", []string{"the link to b.md belongs under"}},
		"a path before the references":  {ref, "See `b.md`.", []string{"`b.md` belongs under"}},
		"a long path":                   {ref, "See `docs/reference/b.md`.", []string{"`docs/reference/b.md` belongs under"}},
		"a section of a doc":            {ref, "See b.md §Locks.", []string{"§Section mention"}},
		"references at the bottom":      {ref, "Text.\n\n## Document References\n\n- [b](b.md)\n- `docs/reference/b.md §Locks`", nil},
		"a section of this doc":         {ref, "See §Locks below.", nil},
		"a family of docs":              {ref, "Each `models/*/spec.md` and `docs/reference/<topic>.md`.", nil},
		"a doc path in a fence":         {ref, "```\nsee [b](gone.md), `b.md`, x.go:3, Scenario 2\n```", nil},
		"a fence in a longer fence":     {ref, "````\n```\n[x](gone.md)\n```\n````\n~~~\n[x](gone.md)\n~~~", nil},
		"a link in a code span":         {root, "Write `[text](gone.md)` for a link.", nil},
		"a fence in a list and a quote": {root, "- ```\n  [x](gone.md)\n  ```\n1. ~~~\n   [x](gone.md)\n   ~~~\n> ```\n> [x](gone.md)\n> ```\n[y](lost.md)", []string{"README.md:10: the link to lost.md is dead"}},
		"a list item closes no fence":   {root, "```\n- ```\n[x](gone.md)\n```", nil},
		"an open fence":                 {root, "Text.\n- ```\n[x](gone.md)", []string{":2: no line closes the code block"}},
		"a dead link":                   {root, "[x](docs/gone.md)", []string{"the link to docs/gone.md is dead"}},
		"a dead link with code text":    {spec, "[`x`](../gone.md)", []string{"the link to ../gone.md is dead"}},
		"a link out of the repo":        {root, "[x](../other/a.md)", []string{"is dead"}},
		"links that are not checked":    {root, "[x](https://a.example/b.md) [y](#top) [z](gone.png) [w](docs/<topic>.md)", nil},
		"a link from the folder":        {spec, "[x](../reference/a.md)", nil},
		"a dead path":                   {root, "Run `python3 scripts/gone.py --x` now.", []string{"`scripts/gone.py` does not exist"}},
		"a dead asset":                  {root, "In `assets/gone.js`.", []string{"`assets/gone.js` does not exist"}},
		"a dead folder":                 {spec, "In `./internal/gone/`.", []string{"`internal/gone/` does not exist"}},
		"paths that exist":              {root, "`scripts/gate.py`, `tests/browser/`, `internal/domain/rules.Apply`, `./scripts/gate.py`.", nil},
		"symbols of a package":          {root, "`internal/adapters/http/server.Server.Routes`, `internal/guardrails.Repo.Markdown`, `internal/domain/rules.apply`.", nil},
		"a symbol of no package":        {root, "`internal/gone.Thing`", []string{"`internal/gone.Thing` does not exist"}},
		"a missing file of a package":   {root, "`internal/guardrails.go`", []string{"`internal/guardrails.go` does not exist"}},
		"a path from the folder":        {".agents/skills/s/SKILL.md", "Run `scripts/run.ts`.", nil},
		"that path from another folder": {root, "Run `scripts/run.ts`.", []string{"`scripts/run.ts` does not exist"}},
		"patterns and placeholders":     {root, "`internal/<package>`, `./internal/scripts/...`, `docs/specs/*.md`, `scripts/gone_`, `docs/{a,b}.md`, `data/…`.", nil},
		"paths that are not repo paths": {root, "`/data/images/x.png`, `models.dev/x`, `.claude/scripts/x`, `text/html`.", nil},
		"a line citation":               {ref, "See `jobs.go:42` and `./a/b.py:1-9`.", []string{"`jobs.go:42` cites a line", "`./a/b.py:1-9` cites a line"}},
		"a citation of a module":        {ref, "See `view.mjs:66`.", []string{"cites a line"}},
		"a line citation at the root":   {root, "See `a.toml:3`.", []string{"cites a line"}},
		"a line citation in a spec":     {spec, "See `a.go:3`.", nil},
		"a scenario number":             {why, "As Scenario 3 and scenarios 4 say.", []string{`"Scenario 3" cites`, `"scenarios 4" cites`}},
		"a scenario of a World":         {why, "A Scenario holds 2 Rooms.", nil},
		"a scenario number in a spec":   {spec, "#### Scenario 3: x", nil},
		"a why heading":                 {why, "## Why one lock", []string{"is a defence"}},
		"a question heading":            {why, "### One lock?", []string{"is a defence"}},
		"headings that explain":         {why, "## How one lock works\n## Whyte\n```\n## Why?\n```", nil},
		"a why heading in a reference":  {ref, "## Why one lock", nil},
	}
	for name, c := range cases {
		got := guardrails.CheckDocs(map[string]string{c.file: c.text}, docExists)
		if len(got) != len(c.want) {
			t.Errorf("%s: want %d problem(s), got %v", name, len(c.want), got)
			continue
		}
		for i, want := range c.want {
			if !strings.Contains(got[i], want) {
				t.Errorf("%s: want %q in %q", name, want, got[i])
			}
		}
	}
}

func TestDocRouteRule(t *testing.T) {
	t.Parallel()
	routes := []string{
		"GET /{$}", "GET /{file...}", "GET /assets/{file...}", "GET /data/images/", "GET /images/{hash}",
		"GET /screen", "GET /games/{id}/export", "POST /action", "POST /games/{id}/switch",
		"POST /message/{id}/swipe/{index}", "POST /history/delete", "POST /history/{id}",
	}
	check := func(text string) []string {
		return guardrails.CheckDocRoutes(map[string]string{"docs/a.md": text}, routes)
	}
	for _, clean := range []string{
		"POST /action, then `GET /screen?parts=<names>&game=<id>`.",
		"POST /games/:id/switch and POST /games/{id2}/switch and POST /games/99999999/switch",
		"POST /message/:id/swipe/new, `POST /history/{id}`, `/history/delete`",
		"HEAD /screen, GET /, GET /data/images/Redmist%20Estate.png, GET /assets/a/b.css",
		"GET /robots.txt, GET /styles.css.",
		"`/images/<hash>` and `/images/` and `/games/*` and `/games/…` and `/games/...` and GET /data/*",
		"GET /games/... is a family, GET /<file> and GET /message/<the last id>/room",
		"POST /games/{Game id}/switch",
		"`/options` and `/guide <text>` are slash commands",
		"a `text/html` or `application/json` body, and/or `models/d1`",
		"(GET /screen) and GET /screen: the parts, \"POST /action\"",
		"the path /gone with no verb, `/v1/chat`",
	} {
		if got := check(clean); len(got) != 0 {
			t.Errorf("%q: %v", clean, got)
		}
	}
	for text, want := range map[string]string{
		"{ call: \"POST /stop\" }":         "POST /stop",
		"GET /action":                      "GET /action",
		"POST /screen?parts=a":             "POST /screen",
		"GET /gone":                        "GET /gone",
		"The `/games/{id}/gone` route":     "/games/{id}/gone",
		"- /screen/gone":                   "/screen/gone",
		"```gherkin\nWhen POST /stop\n```": "POST /stop",
		"POST /history/{id}/more.":         "POST /history/{id}/more",
		"GET /images/a/b":                  "GET /images/a/b",
		"- the list (/screen/gone) stays":  "/screen/gone",
	} {
		got := check(text)
		if len(got) != 1 || !strings.HasSuffix(got[0], "no route "+want) {
			t.Errorf("%q: want %q, got %v", text, want, got)
		}
	}
	listed := "POST /swipe/new, /rewrite/gone, /history/:id/gone and /autoplay"
	routes = []string{"POST /swipe/new", "POST /rewrite", "POST /history/{id}", "POST /autoplay"}
	if got := check(listed); len(got) != 2 {
		t.Errorf("%q: want the two gone routes, got %v", listed, got)
	}
}

func TestTheDocFilesLeaveOutLocalAndPrivateFiles(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for _, name := range []string{"a.md", "docs/b.md", "tmp/c.md", "tests/browser/node_modules/d.md", "data/_mine/e.md", "data/worlds/_f.md", "docs/g.txt"} {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	repo := guardrails.Repo{Root: root}
	files, err := repo.Markdown()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || files["a.md"] == "" || files["docs/b.md"] == "" {
		t.Fatal(files)
	}
	routed, err := repo.RouteDocs()
	if err != nil || len(routed) != 1 || routed["docs/b.md"] == "" {
		t.Fatal(routed, err)
	}
}

func TestTheDocsNameOnlyRoutesOfTheServer(t *testing.T) {
	t.Parallel()
	repo, err := guardrails.FindRepo()
	if err != nil {
		t.Fatal(err)
	}
	files, err := repo.RouteDocs()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no docs found: the check would read nothing")
	}
	routes, err := repo.ServerRoutes()
	if err != nil {
		t.Fatal(err)
	}
	fail(t, guardrails.CheckDocRoutes(files, routes))
}

func TestExtractRoutesParsesStaticServerAndBrowserStorageAndRejectsUnknownShapes(t *testing.T) {
	t.Parallel()
	valid := map[string][]byte{
		"internal/adapters/http/server/static.go": []byte(`package server
import "net/http"
func (a *assetServer) routes() []routeEntry {
	return []routeEntry{{RouteInfo: RouteInfo{Method: http.MethodGet, Pattern: "/health"}}}
}
`),
		"internal/adapters/http/server/routes.go": []byte(`package server
func (s *server) routeTable() []routeEntry {
	gameRoute := func(m, p string) routeEntry { return routeEntry{} }
	globalFunc := func(m, p string) routeEntry { return routeEntry{} }
	dialogFunc := func(m, p string) routeEntry { return routeEntry{} }
	routes := append([]routeEntry{}, s.assets.routes()...)
	routes = append(routes, gameRoute("POST", "/action"), globalFunc("GET", "/screen"), dialogFunc("POST", "/games"))
	if !s.Policy.Demo.Enabled {
		routes = append(routes, gameRoute("GET", "/debug/is_busy"))
	}
	return routes
}
`),
		"internal/adapters/http/browserstorage/browserstorage.go": []byte(`package browserstorage
import "net/http"
func (h *handler) routeTable() []routeEntry {
	return []routeEntry{{Route: Route{Method: http.MethodPost, Pattern: "/browser-storage/restore"}}}
}
`),
	}
	got, err := guardrails.ExtractRoutes(valid)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"GET /health", "POST /action", "GET /screen", "POST /games", "GET /debug/is_busy", "POST /browser-storage/restore"}
	if !slices.Equal(got, want) {
		t.Fatalf("ExtractRoutes = %v, want %v", got, want)
	}

	bad := maps.Clone(valid)
	bad["internal/adapters/http/server/routes.go"] = []byte(`package server
func (s *server) routeTable() []routeEntry {
	routes := append([]routeEntry{}, s.assets.routes()...)
	routes = append(routes, dynamicRoute())
	return routes
}
`)
	if _, err := guardrails.ExtractRoutes(bad); err == nil {
		t.Fatal("expected ExtractRoutes to reject unrecognized route helper")
	}

	badIf := maps.Clone(valid)
	badIf["internal/adapters/http/server/routes.go"] = []byte(`package server
func (s *server) routeTable() []routeEntry {
	globalFunc := func(m, p string) routeEntry { return routeEntry{} }
	routes := append([]routeEntry{}, s.assets.routes()...)
	if s.Policy.Demo.Enabled {
		routes = append(routes, globalFunc("GET", "/demo-only"))
	}
	return routes
}
`)
	if _, err := guardrails.ExtractRoutes(badIf); err == nil {
		t.Fatal("expected ExtractRoutes to reject if s.Policy.Demo.Enabled branch")
	}

	badSelector := maps.Clone(valid)
	badSelector["internal/adapters/http/server/routes.go"] = []byte(`package server
func (s *server) routeTable() []routeEntry {
	globalFunc := func(m, p string) routeEntry { return routeEntry{} }
	routes := append([]routeEntry{}, s.assets.routes()...)
	if !s.Policy.BrowserStorageMode {
		routes = append(routes, globalFunc("GET", "/debug/is_busy"))
	}
	return routes
}
`)
	if _, err := guardrails.ExtractRoutes(badSelector); err == nil {
		t.Fatal("expected ExtractRoutes to reject if !s.Policy.BrowserStorageMode branch")
	}

	badInit := maps.Clone(valid)
	badInit["internal/adapters/http/server/routes.go"] = []byte(`package server
func (s *server) routeTable() []routeEntry {
	routes := append([]routeEntry{{}}, s.assets.routes()...)
	return routes
}
`)
	if _, err := guardrails.ExtractRoutes(badInit); err == nil {
		t.Fatal("expected ExtractRoutes to reject non-empty slice literal in routes initialization")
	}
}
