package guardrails_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func readRepoFile(t *testing.T, root, rel string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func readDirStrings(t *testing.T, root, relDir, suffix string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, relDir))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), suffix) {
			continue
		}
		rel := filepath.ToSlash(filepath.Join(relDir, entry.Name()))
		out[rel] = string(readRepoFile(t, root, rel))
	}
	return out
}

func readDirGoProd(t *testing.T, root, relDir string) map[string][]byte {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, relDir))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		rel := filepath.ToSlash(filepath.Join(relDir, name))
		out[rel] = readRepoFile(t, root, rel)
	}
	return out
}

func TestSlashCommandPaletteMatchesDomainAction(t *testing.T) {
	t.Parallel()
	repo, err := guardrails.FindRepo()
	if err != nil {
		t.Fatal(err)
	}
	slashJS := string(readRepoFile(t, repo.Root, "assets/dashboard-slash-menu.js"))
	indexHTML := string(readRepoFile(t, repo.Root, "assets/index.html"))
	fail(t, guardrails.CheckSlashCommandParity(slashJS, indexHTML))
}

func TestFormFieldNamesMatchHandlers(t *testing.T) {
	t.Parallel()
	repo, err := guardrails.FindRepo()
	if err != nil {
		t.Fatal(err)
	}
	htmlFiles := readDirStrings(t, repo.Root, "assets", ".html")
	for k, v := range readDirStrings(t, repo.Root, "internal/adapters/http/render/templates", ".html") {
		htmlFiles[k] = v
	}
	in := guardrails.FormContractInput{
		HTMLFiles: htmlFiles,
		JSFiles:   readDirStrings(t, repo.Root, "assets", ".js"),
		ServerGo:  readDirGoProd(t, repo.Root, "internal/adapters/http/server"),
		ViewsGo:   readDirGoProd(t, repo.Root, "internal/application/views"),
		RenderGo:  readDirGoProd(t, repo.Root, "internal/adapters/http/render"),
	}
	fail(t, guardrails.CheckFormFieldContracts(in))
}

func TestFormFieldContractRejectsUnregisteredForm(t *testing.T) {
	t.Parallel()
	in := guardrails.FormContractInput{
		HTMLFiles: map[string]string{
			"templates/extra.html": `<form hx-post="/unregistered"><input name="x"></form>`,
		},
		ServerGo:  map[string][]byte{},
		ViewsGo:   map[string][]byte{},
		Contracts: []guardrails.FormContract{},
	}
	got := strings.Join(guardrails.CheckFormFieldContracts(in), "\n")
	if !strings.Contains(got, "unregistered posting <form>") || !strings.Contains(got, "templates/extra.html") || !strings.Contains(got, "/unregistered") {
		t.Fatalf("expected unregistered form error naming file and form, got:\n%s", got)
	}
}

func TestFormFieldContractRejectsMissingAndExtraFields(t *testing.T) {
	t.Parallel()
	serverSrc := []byte(`package server
import "net/http"
type server struct{}
func (s *server) save(w http.ResponseWriter, r *http.Request) {
	_ = r.PostFormValue("expected")
	_ = r.FormValue("missing_from_form")
	_, _, _ = r.FormFile("upload")
}
`)
	in := guardrails.FormContractInput{
		HTMLFiles: map[string]string{
			"templates/item.html": `{{define "item-part"}}<input name="expected"><input type="file" name="upload">{{end}}
<textarea id="note" name="extra_from_include"></textarea>
<form hx-post="/item" hx-include="#note">{{template "item-part" .}}</form>`,
		},
		ServerGo: map[string][]byte{"internal/adapters/http/server/item.go": serverSrc},
		ViewsGo:  map[string][]byte{},
		Contracts: []guardrails.FormContract{
			{
				File:     "templates/item.html",
				Marker:   `hx-post="/item"`,
				Handlers: []guardrails.HandlerContract{{Func: "save"}},
			},
		},
	}
	got := strings.Join(guardrails.CheckFormFieldContracts(in), "\n")
	if !strings.Contains(got, `form submits "extra_from_include" but handler does not read it`) {
		t.Errorf("expected extra field error, got:\n%s", got)
	}
	if !strings.Contains(got, `handler reads "missing_from_form" but form does not submit it`) {
		t.Errorf("expected missing field error, got:\n%s", got)
	}
	if strings.Contains(got, `"expected"`) || strings.Contains(got, `"upload"`) {
		t.Errorf("expected matching template and file fields to pass, got:\n%s", got)
	}
}

func TestFormFieldContractRejectsStaleExceptions(t *testing.T) {
	t.Parallel()
	serverSrc := []byte(`package server
import "net/http"
type server struct{}
func (s *server) save(w http.ResponseWriter, r *http.Request) {
	_ = r.PostForm.Get("a")
}
`)
	in := guardrails.FormContractInput{
		HTMLFiles: map[string]string{
			"templates/item.html": `<form hx-post="/item"><input name="a"></form>`,
		},
		ServerGo: map[string][]byte{"internal/adapters/http/server/item.go": serverSrc},
		ViewsGo:  map[string][]byte{},
		Contracts: []guardrails.FormContract{
			{
				File:   "templates/item.html",
				Marker: `hx-post="/item"`,
				Handlers: []guardrails.HandlerContract{
					{
						Func:                  "save",
						IgnoredFormFields:     []string{"a"},
						OptionalHandlerFields: []string{"b"},
					},
				},
			},
		},
	}
	got := strings.Join(guardrails.CheckFormFieldContracts(in), "\n")
	if !strings.Contains(got, `IgnoredFormFields entry "a" is stale`) {
		t.Errorf("expected stale IgnoredFormFields error, got:\n%s", got)
	}
	if !strings.Contains(got, `OptionalHandlerFields entry "b" is stale`) {
		t.Errorf("expected stale OptionalHandlerFields error, got:\n%s", got)
	}
}

func TestFormFieldContractTemplateFieldSource(t *testing.T) {
	t.Parallel()
	viewsSrc := []byte(`package views
const uploadConst = "portrait_upload"
type CardSheetFields struct{ KeyFieldName string }
type CardPortraitSlot struct{ FieldName, UploadFieldName string }
func BuildCard() {
	_ = CardSheetFields{KeyFieldName: "title"}
	slot := func(field, upload string) CardPortraitSlot {
		return CardPortraitSlot{FieldName: field, UploadFieldName: upload}
	}
	_ = slot("portrait_url", uploadConst)
}
`)
	serverSrc := []byte(`package server
import "net/http"
type server struct{}
func (s *server) save(w http.ResponseWriter, r *http.Request) {
	_ = r.PostForm.Get("title")
	_ = r.PostForm.Get("portrait_url")
}
`)
	formHTML := `<form hx-post="/card">
<input name="{{.KeyFieldName}}">
<input name="{{.FieldName}}">
<input type="file" name="{{.UploadFieldName}}">
</form>`
	tf := map[string]guardrails.TemplateFieldSource{
		"KeyFieldName":    {ViewFunc: "BuildCard", Struct: "CardSheetFields", Field: "KeyFieldName"},
		"FieldName":       {ViewFunc: "BuildCard", Struct: "CardPortraitSlot", Field: "FieldName"},
		"UploadFieldName": {ViewFunc: "BuildCard", Struct: "CardPortraitSlot", Field: "UploadFieldName"},
	}
	in := guardrails.FormContractInput{
		HTMLFiles: map[string]string{"templates/card.html": formHTML},
		ServerGo:  map[string][]byte{"internal/adapters/http/server/card.go": serverSrc},
		ViewsGo:   map[string][]byte{"internal/application/views/card.go": viewsSrc},
		Contracts: []guardrails.FormContract{
			{
				File:           "templates/card.html",
				Marker:         `hx-post="/card"`,
				Handlers:       []guardrails.HandlerContract{{Func: "save"}},
				TemplateFields: tf,
			},
		},
	}
	got := strings.Join(guardrails.CheckFormFieldContracts(in), "\n")
	if !strings.Contains(got, `form submits "portrait_upload" but handler does not read it`) {
		t.Errorf("expected mismatch for resolved UploadFieldName, got:\n%s", got)
	}
	if strings.Contains(got, `"title"`) || strings.Contains(got, `"portrait_url"`) {
		t.Errorf("expected matching TemplateFieldSource fields to pass, got:\n%s", got)
	}

	inMissing := guardrails.FormContractInput{
		HTMLFiles: map[string]string{
			"templates/card.html": `<form hx-post="/card"><input name="{{.Unmapped}}"><input name="{{.Empty}}"></form>`,
		},
		ServerGo: map[string][]byte{"internal/adapters/http/server/card.go": serverSrc},
		ViewsGo:  map[string][]byte{"internal/application/views/card.go": viewsSrc},
		Contracts: []guardrails.FormContract{
			{
				File:     "templates/card.html",
				Marker:   `hx-post="/card"`,
				Handlers: []guardrails.HandlerContract{{Func: "save"}},
				TemplateFields: map[string]guardrails.TemplateFieldSource{
					"Empty": {ViewFunc: "MissingViewFunc", Struct: "CardSheetFields", Field: "KeyFieldName"},
				},
			},
		},
	}
	gotMissing := strings.Join(guardrails.CheckFormFieldContracts(inMissing), "\n")
	if !strings.Contains(gotMissing, `dynamic field name "{{.Unmapped}}" has no TemplateFieldSource mapping`) {
		t.Errorf("expected missing TemplateFieldSource mapping error, got:\n%s", gotMissing)
	}
	if !strings.Contains(gotMissing, `TemplateFieldSource CardSheetFields.KeyFieldName in MissingViewFunc resolved no field names`) {
		t.Errorf("expected empty TemplateFieldSource resolution error, got:\n%s", gotMissing)
	}
}

func TestFormFieldContractCardSubmissionAndFormNameSwitch(t *testing.T) {
	t.Parallel()
	serverSrc := []byte(`package server
import (
	"mime/multipart"
	"net/http"
)
const (
	uploadConst   = "avatar_upload"
	shadowedConst = "should_not_resolve"
)
type server struct{}
type cardSubmission struct {
	fields map[string]string
}
func (s *server) readCardSubmission(r *http.Request) (cardSubmission, bool) {
	var fields = map[string]string{}
	mr, _ := r.MultipartReader()
	p, _ := mr.NextPart()
	readPart(p, fields, "ignored_local")
	return cardSubmission{fields: fields}, true
}
func readPart(part *multipart.Part, fields map[string]string, shadowedConst string) {
	var partName = part.FormName()
	switch partName {
	case uploadConst:
	case "missing_switch_field":
	case shadowedConst:
	}
	switch part.FormName() {
	case "direct_switch_field":
	}
}
func (s *server) saveCard(w http.ResponseWriter, r *http.Request) {
	var sub, _ = s.readCardSubmission(r)
	_ = sub.fields["title"]
}
`)
	in := guardrails.FormContractInput{
		HTMLFiles: map[string]string{
			"templates/card.html": `<form hx-post="/card">
<input name="title">
<input type="file" name="avatar_upload">
<input name="direct_switch_field">
<input name="unhandled_form_field">
</form>`,
		},
		ServerGo: map[string][]byte{"internal/adapters/http/server/card.go": serverSrc},
		ViewsGo:  map[string][]byte{},
		Contracts: []guardrails.FormContract{
			{
				File:     "templates/card.html",
				Marker:   `hx-post="/card"`,
				Handlers: []guardrails.HandlerContract{{Func: "saveCard"}},
			},
		},
	}
	got := strings.Join(guardrails.CheckFormFieldContracts(in), "\n")
	if !strings.Contains(got, `form submits "unhandled_form_field" but handler does not read it`) {
		t.Errorf("expected unhandled form field error, got:\n%s", got)
	}
	if !strings.Contains(got, `handler reads "missing_switch_field" but form does not submit it`) {
		t.Errorf("expected missing switch field error, got:\n%s", got)
	}
	if strings.Contains(got, `"title"`) || strings.Contains(got, `"avatar_upload"`) || strings.Contains(got, `"direct_switch_field"`) {
		t.Errorf("expected cardSubmission and FormName switch fields to match, got:\n%s", got)
	}
	if strings.Contains(got, `"should_not_resolve"`) {
		t.Errorf("expected local parameter shadowing constant not to resolve in switch, got:\n%s", got)
	}
}

func TestFormFieldContractForwardedParamsAndLocalHelpers(t *testing.T) {
	t.Parallel()
	serverSrc := []byte(`package server
import (
	"net/http"
	"net/url"
)
type server struct{}
func readField(form url.Values, key string) string {
	return form.Get(key)
}
func (s *server) readPair(form url.Values, k1, k2 string) {
	_ = readField(form, k1)
	_ = form[k2]
}
func (s *server) save(w http.ResponseWriter, r *http.Request) {
	var form = r.PostForm
	leaf := func(k string) string {
		return form.Get(k)
	}
	wrapper := func(k string) string {
		return leaf(k)
	}
	s.readPair(form, "alpha", "beta")
	_ = wrapper("gamma")
	_ = wrapper("missing_delta")
}
`)
	in := guardrails.FormContractInput{
		HTMLFiles: map[string]string{
			"templates/item.html": `<form hx-post="/item"><input name="alpha"><input name="beta"><input name="gamma"></form>`,
		},
		ServerGo: map[string][]byte{"internal/adapters/http/server/item.go": serverSrc},
		ViewsGo:  map[string][]byte{},
		Contracts: []guardrails.FormContract{
			{
				File:     "templates/item.html",
				Marker:   `hx-post="/item"`,
				Handlers: []guardrails.HandlerContract{{Func: "save"}},
			},
		},
	}
	got := strings.Join(guardrails.CheckFormFieldContracts(in), "\n")
	if !strings.Contains(got, `handler reads "missing_delta" but form does not submit it`) {
		t.Errorf("expected missing_delta error via chained localHelpers, got:\n%s", got)
	}
	for _, okField := range []string{`"alpha"`, `"beta"`, `"gamma"`} {
		if strings.Contains(got, okField) {
			t.Errorf("expected %s to be tracked across helper calls, got:\n%s", okField, got)
		}
	}
}

func TestFormFieldContractJSAndRenderGo(t *testing.T) {
	t.Parallel()
	serverSrc := []byte(`package server
import "net/http"
type server struct{}
func (s *server) actionCheck(w http.ResponseWriter, r *http.Request) {
	_ = r.PostForm.Get("command")
}
func (s *server) createGame(w http.ResponseWriter, r *http.Request) {
	_ = r.PostForm.Get("title")
}
`)
	in := guardrails.FormContractInput{
		HTMLFiles: map[string]string{
			"assets/index.html": `<form id="command-form" hx-post="/action/check"><input name="command"></form>`,
			"internal/adapters/http/render/templates/new_game_form.html": `<form hx-post="/games"><input name="title"></form>`,
		},
		JSFiles: map[string]string{
			"assets/dashboard-action-area.js":   `const v = e.detail.requestConfig.parameters.ghost_cmd;`,
			"assets/dashboard-game-settings.js": `const x = form.elements.ghost_setting;`,
		},
		RenderGo: map[string][]byte{
			"internal/adapters/http/render/games.go": []byte(`package render
type settingsFields struct {
	Title string ` + "`json:\"title,omitempty\"`" + `
	Ghost string ` + "`json:\"ghost_json_tag,omitempty\"`" + `
}
`),
		},
		ServerGo: map[string][]byte{"internal/adapters/http/server/handlers.go": serverSrc},
		ViewsGo:  map[string][]byte{},
		Contracts: []guardrails.FormContract{
			{File: "assets/index.html", Marker: `id="command-form"`, Handlers: []guardrails.HandlerContract{{Func: "actionCheck"}}},
			{File: "internal/adapters/http/render/templates/new_game_form.html", Marker: `hx-post="/games"`, Handlers: []guardrails.HandlerContract{{Func: "createGame"}}},
		},
	}
	got := strings.Join(guardrails.CheckFormFieldContracts(in), "\n")
	if !strings.Contains(got, `assets/dashboard-action-area.js reads parameter "ghost_cmd" absent from #command-form`) {
		t.Errorf("expected requestConfig.parameters mismatch, got:\n%s", got)
	}
	if !strings.Contains(got, `assets/dashboard-game-settings.js accesses form.elements.ghost_setting absent from new_game_form.html`) {
		t.Errorf("expected form.elements mismatch, got:\n%s", got)
	}
	if !strings.Contains(got, `render settingsFields json tag "ghost_json_tag" absent from new_game_form.html`) {
		t.Errorf("expected render settingsFields mismatch, got:\n%s", got)
	}
	if strings.Contains(got, `"title"`) {
		t.Errorf("expected matching json tag with ,omitempty to pass, got:\n%s", got)
	}

	inMissing := guardrails.FormContractInput{
		HTMLFiles: map[string]string{},
		JSFiles: map[string]string{
			"assets/dashboard-action-area.js":   "   ",
			"assets/dashboard-game-settings.js": "",
		},
		RenderGo: nil,
		ServerGo: map[string][]byte{},
		ViewsGo:  map[string][]byte{},
	}
	gotMissing := strings.Join(guardrails.CheckFormFieldContracts(inMissing), "\n")
	for _, want := range []string{
		"assets/dashboard-action-area.js is missing or empty",
		"assets/dashboard-game-settings.js is missing or empty",
		"internal/adapters/http/render has no Go files",
	} {
		if !strings.Contains(gotMissing, want) {
			t.Errorf("expected %q when default inputs are missing, got:\n%s", want, gotMissing)
		}
	}
}

func TestFormFieldContractDuplicateAndUnmatchedContracts(t *testing.T) {
	t.Parallel()
	serverSrc := []byte(`package server
import "net/http"
type server struct{}
func (s *server) save(w http.ResponseWriter, r *http.Request) {
	_ = r.PostForm.Get("x")
}
`)
	in := guardrails.FormContractInput{
		HTMLFiles: map[string]string{
			"templates/item.html": `<form id="f1" hx-post="/item"><input name="x"></form>`,
		},
		ServerGo: map[string][]byte{"internal/adapters/http/server/item.go": serverSrc},
		ViewsGo:  map[string][]byte{},
		Contracts: []guardrails.FormContract{
			{File: "templates/item.html", Marker: `hx-post="/item"`, Handlers: []guardrails.HandlerContract{{Func: "save"}}},
			{File: "templates/item.html", Marker: `id="f1"`, Handlers: []guardrails.HandlerContract{{Func: "save"}}},
			{File: "templates/item.html", Marker: `hx-post="/missing"`, Handlers: []guardrails.HandlerContract{{Func: "save"}}},
		},
	}
	got := strings.Join(guardrails.CheckFormFieldContracts(in), "\n")
	if !strings.Contains(got, `ambiguous posting <form> in templates/item.html`) {
		t.Errorf("expected ambiguous form error, got:\n%s", got)
	}
	if !strings.Contains(got, `contract for templates/item.html (hx-post="/missing") matched no posting <form>`) {
		t.Errorf("expected unmatched contract error, got:\n%s", got)
	}
}

func TestFormFieldContractGetFormUnclosedFormInertTemplateAndHxInclude(t *testing.T) {
	t.Parallel()
	serverSrc := []byte(`package server
import "net/http"
type server struct{}
func (s *server) save(w http.ResponseWriter, r *http.Request) {
	_ = r.PostForm.Get("real")
	_ = r.PostForm.Get("included")
}
`)
	inValid := guardrails.FormContractInput{
		HTMLFiles: map[string]string{
			"templates/part.html": `{{define "extra-input"}}<input id="inc" name="included">{{end}}`,
			"templates/page.html": `
<form action="/search"><input name="q"></form>
<form method="get" action="/search2"><input name="q2"></form>
{{template "extra-input" .}}
<form hx-post="/save" hx-include="#inc">
  <input name="real">
  <template data-row><input name="inert_only"><template><input name="nested_inert"></template></template>
</form>`,
		},
		ServerGo: map[string][]byte{"internal/adapters/http/server/save.go": serverSrc},
		ViewsGo:  map[string][]byte{},
		Contracts: []guardrails.FormContract{
			{File: "templates/page.html", Marker: `hx-post="/save"`, Handlers: []guardrails.HandlerContract{{Func: "save"}}},
		},
	}
	if probs := guardrails.CheckFormFieldContracts(inValid); len(probs) != 0 {
		t.Errorf("expected GET form, inert <template>, and templated hx-include to pass, got:\n%s", strings.Join(probs, "\n"))
	}

	inBroken := guardrails.FormContractInput{
		HTMLFiles: map[string]string{
			"templates/unclosed.html":     `<form hx-post="/u"><input name="a">`,
			"templates/unterminated.html": `<form hx-post="/t"`,
			"templates/badtag.html":       `<form hx-post="/b" hx-include="closest form"><input name="real"</form>`,
		},
		ServerGo: map[string][]byte{"internal/adapters/http/server/save.go": serverSrc},
		ViewsGo:  map[string][]byte{},
		Contracts: []guardrails.FormContract{
			{File: "templates/badtag.html", Marker: `hx-post="/b"`, Handlers: []guardrails.HandlerContract{{Func: "save"}}},
		},
	}
	gotBroken := strings.Join(guardrails.CheckFormFieldContracts(inBroken), "\n")
	if !strings.Contains(gotBroken, `unclosed <form> element`) {
		t.Errorf("expected unclosed <form> error, got:\n%s", gotBroken)
	}
	if !strings.Contains(gotBroken, `unterminated <form> start tag`) {
		t.Errorf("expected unterminated <form> start tag error, got:\n%s", gotBroken)
	}
	if !strings.Contains(gotBroken, `unterminated HTML tag`) {
		t.Errorf("expected unterminated HTML tag error, got:\n%s", gotBroken)
	}
	if !strings.Contains(gotBroken, `unsupported hx-include selector "closest form"`) {
		t.Errorf("expected unsupported hx-include selector error, got:\n%s", gotBroken)
	}
}

func TestScreenPartsMatchAssetsAndSpec(t *testing.T) {
	t.Parallel()
	repo, err := guardrails.FindRepo()
	if err != nil {
		t.Fatal(err)
	}
	const partsRel = "internal/adapters/http/render/parts.go"
	knownParts, err := guardrails.KnownPartsFromGo(partsRel, readRepoFile(t, repo.Root, partsRel))
	if err != nil {
		t.Fatal(err)
	}
	indexHTML := string(readRepoFile(t, repo.Root, "assets/index.html"))
	screenSpec := string(readRepoFile(t, repo.Root, "docs/specs/screen.md"))
	jsFiles := readDirStrings(t, repo.Root, "assets", ".js")
	fail(t, guardrails.CheckScreenPartParity(knownParts, indexHTML, jsFiles, screenSpec))
}

func TestCheckScreenPartParityRejectsDriftAndBadGoSource(t *testing.T) {
	t.Parallel()
	if _, err := guardrails.KnownPartsFromGo("parts.go", []byte("package render\nvar Other = 1\n")); err == nil {
		t.Fatal("expected error when KnownParts is missing")
	}
	if _, err := guardrails.KnownPartsFromGo("parts.go", []byte("package render\nvar KnownParts = []string{x}\n")); err == nil {
		t.Fatal("expected error when KnownParts has non-literal element")
	}
	parts, err := guardrails.KnownPartsFromGo("parts.go", []byte("package render\nvar KnownParts = []string{\"b\", \"a\"}\n"))
	if err != nil {
		t.Fatal(err)
	}
	cleanSpec := "And the part names are:\n| b |\n| a |\n"
	if probs := guardrails.CheckScreenPartParity(parts, `<div data-part="a"></div><div data-part="b"></div>`, map[string]string{"assets/a.js": `q('[data-part="a"]')`}, cleanSpec); len(probs) != 0 {
		t.Fatalf("clean inputs failed: %v", probs)
	}
	probs := guardrails.CheckScreenPartParity(parts, `<div data-part="a"></div>`, map[string]string{"assets/a.js": `q('[data-part="unknown"]')`}, "And the part names are:\n| a |\n| b |\n")
	if len(probs) != 3 {
		t.Fatalf("expected 3 drift problems (html, js, spec order), got %d: %v", len(probs), probs)
	}
}
