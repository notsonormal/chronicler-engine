package guardrails

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/action"
)

var (
	slashCmdRe          = regexp.MustCompile(`cmd:\s*"([^"]+)"`)
	menuPrefixRe        = regexp.MustCompile(`data-prefix="([^"]+)"`)
	htmlAttrRe          = regexp.MustCompile(`(?is)\b([a-z0-9_:-]+)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	htmlCommentRe       = regexp.MustCompile(`(?s)<!--.*?-->`)
	formElemJSRe        = regexp.MustCompile(`form\.elements\.([a-z0-9_]+)`)
	reqParamJSRe        = regexp.MustCompile(`requestConfig\.parameters\.([a-z0-9_]+)`)
	templateCallRe      = regexp.MustCompile(`\{\{-?\s*template\s+"([^"]+)"[^}]*\}\}`)
	templateFieldExprRe = regexp.MustCompile(`^\{\{-?\s*\.([A-Za-z0-9_]+)\s*-?\}\}$`)
	templateDefineRe    = regexp.MustCompile(`^define\s+"([^"]+)"$`)
	jsonTagRe           = regexp.MustCompile(`json:"([a-z0-9_]+)(?:,[^"]*)?"`)
)

type FormContractInput struct {
	HTMLFiles map[string]string
	JSFiles   map[string]string
	ServerGo  map[string][]byte
	ViewsGo   map[string][]byte
	RenderGo  map[string][]byte
	Contracts []FormContract
}

type FormContract struct {
	File           string
	Marker         string
	Handlers       []HandlerContract
	TemplateFields map[string]TemplateFieldSource
}

type HandlerContract struct {
	Func                  string
	IgnoredFormFields     []string
	OptionalHandlerFields []string
}

type TemplateFieldSource struct {
	Package  string
	ViewFunc string
	Struct   string
	Field    string
}

func DefaultFormContracts() []FormContract {
	const tmpl = "internal/adapters/http/render/templates/"
	cardFields := func(viewFunc string) map[string]TemplateFieldSource {
		return map[string]TemplateFieldSource{
			"KeyFieldName":    {ViewFunc: viewFunc, Struct: "CardSheetFields", Field: "KeyFieldName"},
			"FieldName":       {ViewFunc: "BuildCardPortraitTab", Struct: "CardPortraitSlot", Field: "FieldName"},
			"UploadFieldName": {ViewFunc: "BuildCardPortraitTab", Struct: "CardPortraitSlot", Field: "UploadFieldName"},
		}
	}
	// Each field of the story editor is a form of its own, so it posts a part of what updateObjective reads.
	objectiveField := func(form string, posts ...string) FormContract {
		others := slices.DeleteFunc([]string{"name", "direction", "done_by", "done_when", "place", "add_need", "remove_need", "add_material", "remove_material"},
			func(field string) bool { return slices.Contains(posts, field) })
		return FormContract{
			File:     tmpl + "story_editor.html",
			Marker:   `id="story-` + form + `-{{.Key}}"`,
			Handlers: []HandlerContract{{Func: "updateObjective", OptionalHandlerFields: others}},
		}
	}
	return []FormContract{
		{
			File:     "assets/index.html",
			Marker:   `id="rewrite-form"`,
			Handlers: []HandlerContract{{Func: "rewrite"}},
		},
		{
			File:     "assets/index.html",
			Marker:   `id="autoplay-form"`,
			Handlers: []HandlerContract{{Func: "autoplay"}},
		},
		{
			File:     "assets/index.html",
			Marker:   `id="command-form"`,
			Handlers: []HandlerContract{{Func: "actionCheck"}},
		},
		{
			File:     tmpl + "options_dock.html",
			Marker:   `class="options-regen-form"`,
			Handlers: []HandlerContract{{Func: "actionCheck"}},
		},
		{
			File:     tmpl + "text_check_preview.html",
			Marker:   `hx-swap="none" hx-on::before-request=`,
			Handlers: []HandlerContract{{Func: "action"}},
		},
		{
			File:     tmpl + "text_check_preview.html",
			Marker:   `hx-include="#corrected-textarea"`,
			Handlers: []HandlerContract{{Func: "action"}},
		},
		{
			File:     tmpl + "settings.html",
			Marker:   `class="text-check-form"`,
			Handlers: []HandlerContract{{Func: "saveTextCheck"}},
		},
		{
			File:     tmpl + "settings.html",
			Marker:   `class="prompt-storage-form"`,
			Handlers: []HandlerContract{{Func: "savePromptStorage", OptionalHandlerFields: []string{"purge"}}},
		},
		{
			File:     tmpl + "settings.html",
			Marker:   `class="prompt-storage-enable-form"`,
			Handlers: []HandlerContract{{Func: "savePromptStorage"}},
		},
		{
			File:     tmpl + "settings.html",
			Marker:   `hx-post="/settings/prompt-storage/purge"`,
			Handlers: []HandlerContract{{Func: "purgeStoredPrompts"}},
		},
		{
			File:   tmpl + "settings.html",
			Marker: `hx-post="{{.FormAction}}"`,
			// testFormConnection is triggered by the Test button inside this form via hx-include="closest form".
			Handlers: []HandlerContract{
				{Func: "addConnection"},
				{Func: "editConnection"},
				{Func: "testFormConnection"},
			},
		},
		{
			File:     tmpl + "room_dialog.html",
			Marker:   `data-room-form`,
			Handlers: []HandlerContract{{Func: "setRoom"}},
		},
		{
			File:   tmpl + "new_game_form.html",
			Marker: `hx-post="/games"`,
			// The New Game form omits the Debug Allow changing Room, Nudges, and Events settings; createGame defaults them while accepting them via form POST.
			Handlers: []HandlerContract{{Func: "createGame", OptionalHandlerFields: []string{"allow_room_change", "nudges", "events"}}},
		},
		{
			File:     tmpl + "game_settings_form.html",
			Marker:   `hx-post="/games/{{.GameID}}/settings"`,
			Handlers: []HandlerContract{{Func: "saveGameSettings"}},
		},
		{
			File:           tmpl + "character_form.html",
			Marker:         `data-card-editor-form`,
			Handlers:       []HandlerContract{{Func: "createCharacter"}, {Func: "updateCharacter"}},
			TemplateFields: cardFields("BuildCharacterForm"),
		},
		{
			File:     tmpl + "character_form.html",
			Marker:   `hx-post="{{.DeleteAction}}"`,
			Handlers: []HandlerContract{{Func: "deleteCharacter"}},
		},
		{
			File:   tmpl + "persona_form.html",
			Marker: `data-card-editor-form`,
			Handlers: []HandlerContract{
				{Func: "createWorldPersona"},
				{Func: "createFreePersona"},
				{Func: "updateWorldPersona"},
				{Func: "updateFreePersona"},
			},
			TemplateFields: cardFields("BuildPersonaForm"),
		},
		{
			File:     tmpl + "game_character_form.html",
			Marker:   `data-game-character-form`,
			Handlers: []HandlerContract{{Func: "saveGameCharacterChanges"}},
			TemplateFields: map[string]TemplateFieldSource{
				"InputName":         {Package: "render", ViewFunc: "gameCardScalarSpecs", Struct: "gameCardFieldSpec", Field: "InputName"},
				"StartingInputName": {Package: "render", ViewFunc: "gameCardScalarSpecs", Struct: "gameCardFieldSpec", Field: "StartingInputName"},
				"WorldInputName":    {Package: "render", ViewFunc: "gameCardScalarSpecs", Struct: "gameCardFieldSpec", Field: "WorldInputName"},
			},
		},
		{
			File:   tmpl + "card_editor_shared.html",
			Marker: `data-copy-form`,
			Handlers: []HandlerContract{
				{Func: "copyCharacter"},
				{Func: "copyWorldPersona"},
				{Func: "copyFreePersona"},
			},
		},
		{
			File:   tmpl + "world_form.html",
			Marker: `hx-post="{{.FormAction}}"`,
			// Shared create/edit form keeps key readonly (still submitted); updateWorld reads key from the URL path.
			Handlers: []HandlerContract{
				{Func: "createWorld"},
				{Func: "updateWorld", IgnoredFormFields: []string{"key"}},
			},
		},
		{
			File:     tmpl + "world_import_form.html",
			Marker:   `hx-post="/worlds/import"`,
			Handlers: []HandlerContract{{Func: "importWorld"}},
		},
		{
			File:     tmpl + "game_import_form.html",
			Marker:   `hx-post="/games/import"`,
			Handlers: []HandlerContract{{Func: "importGame"}},
		},
		{
			File:   tmpl + "trigger_form.html",
			Marker: `data-trigger-form`,
			// Shared create/edit form keeps key readonly (still submitted); updateTrigger reads key from the URL path.
			Handlers: []HandlerContract{
				{Func: "createTrigger"},
				{Func: "updateTrigger", IgnoredFormFields: []string{"key"}},
			},
		},
		objectiveField("name", "name"),
		objectiveField("direction", "direction"),
		objectiveField("ending", "done_by"),
		objectiveField("done", "done_when"),
		objectiveField("place", "place"),
		objectiveField("needs", "remove_need"),
		objectiveField("material", "remove_material"),
		objectiveField("add-needs", "add_need"),
		objectiveField("add-material", "add_material"),
		{
			File:     tmpl + "story_editor.html",
			Marker:   `hx-post="{{.FormAction}}"`,
			Handlers: []HandlerContract{{Func: "createObjective"}},
		},
		{
			File:   tmpl + "prompt_presets.html",
			Marker: `hx-post="/prompt-presets"`,
			Handlers: []HandlerContract{
				{Func: "createPreset"},
			},
		},
		{
			File:   tmpl + "prompt_presets.html",
			Marker: `hx-post="/prompt-presets/{{.ID}}"`,
			Handlers: []HandlerContract{
				{Func: "updatePreset", IgnoredFormFields: []string{"preset_type"}},
			},
		},
	}
}

func CheckSlashCommandParity(slashMenuJS, indexHTML string) []string {
	var problems []string
	palette := uniqueMatches(slashCmdRe, slashMenuJS)
	menu := uniqueMatches(menuPrefixRe, indexHTML)

	if len(palette) == 0 {
		problems = append(problems, "assets/dashboard-slash-menu.js declares no SLASH_COMMANDS entries")
	}
	if len(menu) == 0 {
		problems = append(problems, "assets/index.html declares no More actions data-prefix entries")
	}
	for _, cmd := range palette {
		if !action.Parse(cmd).IsEngineCommand() {
			problems = append(problems, fmt.Sprintf("slash palette command %q is not parsed as an engine command by action.Parse", cmd))
		}
	}
	for _, cmd := range menu {
		if !action.Parse(cmd).IsEngineCommand() {
			problems = append(problems, fmt.Sprintf("More actions menu command %q is not parsed as an engine command by action.Parse", cmd))
		}
	}
	for _, cmd := range slices.Sorted(maps.Keys(action.Commands)) {
		cmd = "/" + cmd
		if !slices.Contains(palette, cmd) {
			problems = append(problems, fmt.Sprintf("action command %q is missing from assets/dashboard-slash-menu.js SLASH_COMMANDS", cmd))
		}
		if !slices.Contains(menu, cmd) {
			problems = append(problems, fmt.Sprintf("action command %q is missing from assets/index.html More actions menu", cmd))
		}
	}
	return problems
}

func CheckFormFieldContracts(in FormContractInput) []string {
	var problems []string
	isDefault := in.Contracts == nil
	contracts := in.Contracts
	if isDefault {
		contracts = DefaultFormContracts()
	}

	serverPkg, err := parseServerPackage(in.ServerGo)
	if err != nil {
		return []string{fmt.Sprintf("parse server package: %v", err)}
	}
	viewsPkg, err := parseViewsPackage(in.ViewsGo)
	if err != nil {
		return []string{fmt.Sprintf("parse views package: %v", err)}
	}
	renderPkg, err := parseViewsPackage(in.RenderGo)
	if err != nil {
		return []string{fmt.Sprintf("parse render package: %v", err)}
	}

	htmlNoComments := make(map[string]string, len(in.HTMLFiles))
	var htmlPaths []string
	for p, text := range in.HTMLFiles {
		htmlNoComments[p] = htmlCommentRe.ReplaceAllString(text, "")
		htmlPaths = append(htmlPaths, p)
	}
	sort.Strings(htmlPaths)

	defs := map[string]string{}
	for _, p := range htmlPaths {
		for name, body := range parseTemplateDefs(htmlNoComments[p]) {
			defs[name] = body
		}
	}

	var forms []htmlForm
	for _, p := range htmlPaths {
		scanned, fprobs := scanForms(p, htmlNoComments[p])
		problems = append(problems, fprobs...)
		for _, f := range scanned {
			if f.isPosting() {
				forms = append(forms, f)
			}
		}
	}

	matchedContracts := make([]int, len(contracts))
	formFieldsByKey := map[string][]string{}
	for _, form := range forms {
		var hits []int
		for i, c := range contracts {
			if c.File == form.file && strings.Contains(form.openTag, c.Marker) {
				hits = append(hits, i)
			}
		}
		if len(hits) == 0 {
			problems = append(problems, fmt.Sprintf("unregistered posting <form> in %s (%s): add it to DefaultFormContracts", form.file, form.describe()))
			continue
		}
		if len(hits) > 1 {
			problems = append(problems, fmt.Sprintf("ambiguous posting <form> in %s (%s): matches %d contract entries", form.file, form.describe(), len(hits)))
			continue
		}
		idx := hits[0]
		matchedContracts[idx]++
		c := contracts[idx]

		submitted, fprobs := form.submittedFields(htmlNoComments[form.file], defs, viewsPkg, renderPkg, c.TemplateFields)
		problems = append(problems, fprobs...)
		formFieldsByKey[c.File+"::"+c.Marker] = submitted

		for _, hc := range c.Handlers {
			read, found := serverPkg.fieldsReadBy(hc.Func)
			if !found {
				problems = append(problems, fmt.Sprintf("%s (%s): handler %q not found in server package", c.File, c.Marker, hc.Func))
				continue
			}
			label := fmt.Sprintf("%s (%s) vs %s", c.File, c.Marker, hc.Func)
			problems = append(problems, compareFieldSetsWithExceptions(label, submitted, read, hc.IgnoredFormFields, hc.OptionalHandlerFields)...)
		}
	}

	for i, c := range contracts {
		if matchedContracts[i] == 0 {
			problems = append(problems, fmt.Sprintf("contract for %s (%s) matched no posting <form>", c.File, c.Marker))
		}
	}

	actionJS, hasActionJS := in.JSFiles["assets/dashboard-action-area.js"]
	if isDefault && (!hasActionJS || strings.TrimSpace(actionJS) == "") {
		problems = append(problems, "assets/dashboard-action-area.js is missing or empty")
	} else if hasActionJS {
		cmdFields, found := formFieldsByKey[`assets/index.html::id="command-form"`]
		if !found {
			problems = append(problems, "assets/index.html has no #command-form")
		} else {
			for _, field := range uniqueMatches(reqParamJSRe, actionJS) {
				if !slices.Contains(cmdFields, field) {
					problems = append(problems, fmt.Sprintf("assets/dashboard-action-area.js reads parameter %q absent from #command-form", field))
				}
			}
		}
	}

	settingsJS, hasSettingsJS := in.JSFiles["assets/dashboard-game-settings.js"]
	hasRenderGo := len(in.RenderGo) > 0
	if isDefault && (!hasSettingsJS || strings.TrimSpace(settingsJS) == "") {
		problems = append(problems, "assets/dashboard-game-settings.js is missing or empty")
	}
	if isDefault && !hasRenderGo {
		problems = append(problems, "internal/adapters/http/render has no Go files")
	}
	if hasSettingsJS || hasRenderGo || isDefault {
		gameFields, found := formFieldsByKey[`internal/adapters/http/render/templates/new_game_form.html::hx-post="/games"`]
		if !found {
			problems = append(problems, `new_game_form.html has no hx-post="/games" form`)
		} else {
			if hasSettingsJS && strings.TrimSpace(settingsJS) != "" {
				for _, f := range uniqueMatches(formElemJSRe, settingsJS) {
					if !slices.Contains(gameFields, f) {
						problems = append(problems, fmt.Sprintf("assets/dashboard-game-settings.js accesses form.elements.%s absent from new_game_form.html", f))
					}
				}
			}
			if hasRenderGo {
				var tags []string
				for _, path := range sortedByteMapKeys(in.RenderGo) {
					tags = append(tags, jsonTagsInStruct(string(in.RenderGo[path]), "settingsFields")...)
				}
				if isDefault && len(tags) == 0 {
					problems = append(problems, "internal/adapters/http/render defines no settingsFields json tags")
				}
				for _, tag := range tags {
					if !slices.Contains(gameFields, tag) {
						problems = append(problems, fmt.Sprintf("render settingsFields json tag %q absent from new_game_form.html", tag))
					}
				}
			}
		}
	}

	return problems
}

type htmlForm struct {
	file    string
	openTag string
	attrs   map[string]string
	body    string
}

func (f htmlForm) isPosting() bool {
	return f.attrs["hx-post"] != "" || strings.EqualFold(f.attrs["method"], "post")
}

func (f htmlForm) describe() string {
	var parts []string
	for _, key := range []string{"id", "class", "hx-post", "action", "method"} {
		if v, ok := f.attrs[key]; ok {
			parts = append(parts, fmt.Sprintf("%s=%q", key, v))
		}
	}
	if len(parts) == 0 {
		return f.openTag
	}
	return strings.Join(parts, " ")
}

func (f htmlForm) submittedFields(
	fileHTML string,
	defs map[string]string,
	viewsPkg *viewsPackage,
	renderPkg *viewsPackage,
	templateFields map[string]TemplateFieldSource,
) ([]string, []string) {
	var problems []string
	expanded, tprobs := expandTemplates(f.body, defs, map[string]bool{}, fmt.Sprintf("%s (%s)", f.file, f.describe()))
	problems = append(problems, tprobs...)

	seen := map[string]bool{}
	addName := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		if strings.Contains(raw, "{{") {
			m := templateFieldExprRe.FindStringSubmatch(raw)
			if m == nil {
				problems = append(problems, fmt.Sprintf("%s (%s): unresolved dynamic field name %q", f.file, f.describe(), raw))
				return
			}
			src, ok := templateFields[m[1]]
			if !ok {
				problems = append(problems, fmt.Sprintf("%s (%s): dynamic field name %q has no TemplateFieldSource mapping", f.file, f.describe(), raw))
				return
			}
			pkg := viewsPkg
			if src.Package == "render" {
				pkg = renderPkg
			}
			resolved := pkg.resolveFieldValues(src)
			if len(resolved) == 0 {
				problems = append(problems, fmt.Sprintf("%s (%s): TemplateFieldSource %s.%s in %s resolved no field names", f.file, f.describe(), src.Struct, src.Field, src.ViewFunc))
				return
			}
			for _, name := range resolved {
				seen[name] = true
			}
			return
		}
		seen[raw] = true
	}

	tags, tagProbs := scanStartTags(expanded)
	for _, p := range tagProbs {
		problems = append(problems, fmt.Sprintf("%s (%s): %s", f.file, f.describe(), p))
	}
	for _, tag := range tags {
		if name, ok := parseTagAttrs(tag)["name"]; ok {
			addName(name)
		}
	}

	if include, ok := f.attrs["hx-include"]; ok {
		expandedFile, fileProbs := expandTemplates(fileHTML, defs, map[string]bool{}, fmt.Sprintf("%s (%s)", f.file, f.describe()))
		fileTags, fileTagProbs := scanStartTags(expandedFile)
		for _, p := range fileTagProbs {
			problems = append(problems, fmt.Sprintf("%s (%s): %s", f.file, f.describe(), p))
		}
		reportedFileProbs := false
		for _, sel := range strings.Split(include, ",") {
			sel = strings.TrimSpace(sel)
			if id, isID := strings.CutPrefix(sel, "#"); isID && id != "" {
				names, found := namesByElementIDInTags(fileTags, id)
				if !found {
					if !reportedFileProbs {
						problems = append(problems, fileProbs...)
						reportedFileProbs = true
					}
					problems = append(problems, fmt.Sprintf("%s (%s): hx-include %q matched no element in %s", f.file, f.describe(), sel, f.file))
					continue
				}
				for _, name := range names {
					addName(name)
				}
				continue
			}
			problems = append(problems, fmt.Sprintf("%s (%s): unsupported hx-include selector %q (only #id is supported)", f.file, f.describe(), sel))
		}
	}

	return sortedKeys(seen), problems
}

func scanForms(file, html string) ([]htmlForm, []string) {
	var out []htmlForm
	var problems []string
	lower := strings.ToLower(html)
	pos := 0
	for pos < len(html) {
		idx := strings.IndexByte(html[pos:], '<')
		if idx < 0 {
			break
		}
		start := pos + idx
		if hasTagNameAt(lower, start, "<template") {
			next, prob := skipInertTemplate(html, lower, start)
			if prob != "" {
				problems = append(problems, fmt.Sprintf("%s: %s", file, prob))
				break
			}
			pos = next
			continue
		}
		if !hasTagNameAt(lower, start, "<form") {
			pos = start + 1
			continue
		}
		openEnd := findTagEnd(html, start)
		if openEnd < 0 {
			problems = append(problems, fmt.Sprintf("%s: unterminated <form> start tag", file))
			break
		}
		openTag := html[start : openEnd+1]
		attrs := parseTagAttrs(openTag)
		form := htmlForm{
			file:    file,
			openTag: openTag,
			attrs:   attrs,
		}
		scanPos := openEnd + 1
		bodyEnd := -1
		nextPos := -1
		for scanPos < len(html) {
			nextIdx := strings.IndexByte(html[scanPos:], '<')
			if nextIdx < 0 {
				break
			}
			lt := scanPos + nextIdx
			if hasTagNameAt(lower, lt, "<template") {
				next, prob := skipInertTemplate(html, lower, lt)
				if prob != "" {
					problems = append(problems, fmt.Sprintf("%s (%s): %s", file, form.describe(), prob))
					return out, problems
				}
				scanPos = next
				continue
			}
			if hasTagNameAt(lower, lt, "</form") {
				closeEnd := findTagEnd(html, lt)
				if closeEnd < 0 {
					problems = append(problems, fmt.Sprintf("%s (%s): unterminated </form> end tag", file, form.describe()))
					return out, problems
				}
				bodyEnd = lt
				nextPos = closeEnd + 1
				break
			}
			scanPos = lt + 1
		}
		if bodyEnd < 0 {
			problems = append(problems, fmt.Sprintf("%s (%s): unclosed <form> element", file, form.describe()))
			break
		}
		form.body = html[openEnd+1 : bodyEnd]
		out = append(out, form)
		pos = nextPos
	}
	return out, problems
}

func scanStartTags(html string) ([]string, []string) {
	var tags []string
	var problems []string
	lower := strings.ToLower(html)
	i := 0
	for i < len(html) {
		idx := strings.IndexByte(html[i:], '<')
		if idx < 0 {
			break
		}
		start := i + idx
		if start+1 >= len(html) {
			break
		}
		if html[start+1] == '/' || html[start+1] == '!' || !isASCIIAlpha(html[start+1]) {
			i = start + 1
			continue
		}
		if hasTagNameAt(lower, start, "<template") {
			next, prob := skipInertTemplate(html, lower, start)
			if prob != "" {
				problems = append(problems, prob)
				break
			}
			i = next
			continue
		}
		end := findTagEnd(html, start)
		if end < 0 {
			preview := html[start:]
			if len(preview) > 40 {
				preview = preview[:40]
			}
			problems = append(problems, fmt.Sprintf("unterminated HTML tag starting with %q", preview))
			break
		}
		tags = append(tags, html[start:end+1])
		i = end + 1
	}
	return tags, problems
}

func skipInertTemplate(html, lower string, start int) (int, string) {
	openEnd := findTagEnd(html, start)
	if openEnd < 0 {
		return -1, "unterminated <template> start tag"
	}
	depth := 1
	pos := openEnd + 1
	for pos < len(html) && depth > 0 {
		idx := strings.IndexByte(html[pos:], '<')
		if idx < 0 {
			return -1, "unclosed <template> element"
		}
		lt := pos + idx
		if strings.HasPrefix(html[lt:], "<!--") {
			endComment := strings.Index(html[lt+4:], "-->")
			if endComment < 0 {
				return -1, "unterminated HTML comment inside <template>"
			}
			pos = lt + 4 + endComment + 3
			continue
		}
		if hasTagNameAt(lower, lt, "</template") {
			tagEnd := findTagEnd(html, lt)
			if tagEnd < 0 {
				return -1, "unterminated </template> end tag"
			}
			depth--
			pos = tagEnd + 1
			continue
		}
		if hasTagNameAt(lower, lt, "<template") {
			tagEnd := findTagEnd(html, lt)
			if tagEnd < 0 {
				return -1, "unterminated <template> start tag"
			}
			depth++
			pos = tagEnd + 1
			continue
		}
		pos = lt + 1
	}
	if depth > 0 {
		return -1, "unclosed <template> element"
	}
	return pos, ""
}

func hasTagNameAt(lower string, pos int, tag string) bool {
	if !strings.HasPrefix(lower[pos:], tag) {
		return false
	}
	after := pos + len(tag)
	return after == len(lower) || isHTMLSpace(lower[after]) || lower[after] == '>' || lower[after] == '/'
}

func isASCIIAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func findTagEnd(html string, start int) int {
	var quote byte
	for i := start; i < len(html); i++ {
		c := html[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '>':
			return i
		}
	}
	return -1
}

func isHTMLSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}

func parseTagAttrs(tag string) map[string]string {
	attrs := map[string]string{}
	for _, m := range htmlAttrRe.FindAllStringSubmatch(tag, -1) {
		key := strings.ToLower(m[1])
		val := m[2]
		if val == "" {
			val = m[3]
		}
		attrs[key] = val
	}
	return attrs
}

func namesByElementIDInTags(tags []string, id string) ([]string, bool) {
	var names []string
	found := false
	for _, tag := range tags {
		attrs := parseTagAttrs(tag)
		if attrs["id"] == id {
			found = true
			if name := attrs["name"]; name != "" {
				names = append(names, name)
			}
		}
	}
	return names, found
}

func parseTemplateDefs(text string) map[string]string {
	defs := map[string]string{}
	pos := 0
	for pos < len(text) {
		open := strings.Index(text[pos:], "{{")
		if open < 0 {
			break
		}
		actionStart := pos + open
		closeIdx := strings.Index(text[actionStart+2:], "}}")
		if closeIdx < 0 {
			break
		}
		actionEnd := actionStart + 2 + closeIdx + 2
		action := trimTemplateAction(text[actionStart+2 : actionEnd-2])
		m := templateDefineRe.FindStringSubmatch(action)
		if m == nil {
			pos = actionEnd
			continue
		}
		name := m[1]
		bodyStart := actionEnd
		depth := 1
		scan := bodyStart
		for scan < len(text) && depth > 0 {
			nextOpen := strings.Index(text[scan:], "{{")
			if nextOpen < 0 {
				break
			}
			aStart := scan + nextOpen
			aClose := strings.Index(text[aStart+2:], "}}")
			if aClose < 0 {
				break
			}
			aEnd := aStart + 2 + aClose + 2
			inner := trimTemplateAction(text[aStart+2 : aEnd-2])
			switch firstTemplateWord(inner) {
			case "if", "range", "with", "block", "define":
				depth++
			case "end":
				depth--
				if depth == 0 {
					defs[name] = text[bodyStart:aStart]
				}
			}
			scan = aEnd
		}
		pos = scan
	}
	return defs
}

func trimTemplateAction(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "-")
	raw = strings.TrimSuffix(raw, "-")
	return strings.TrimSpace(raw)
}

func firstTemplateWord(action string) string {
	for i := 0; i < len(action); i++ {
		if isHTMLSpace(action[i]) {
			return action[:i]
		}
	}
	return action
}

func expandTemplates(body string, defs map[string]string, visited map[string]bool, origin string) (string, []string) {
	var problems []string
	var b strings.Builder
	b.WriteString(body)
	for _, m := range templateCallRe.FindAllStringSubmatch(body, -1) {
		name := m[1]
		if visited[name] {
			continue
		}
		def, ok := defs[name]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s: referenced template %q not found", origin, name))
			continue
		}
		visited[name] = true
		sub, subProbs := expandTemplates(def, defs, visited, origin)
		b.WriteByte('\n')
		b.WriteString(sub)
		problems = append(problems, subProbs...)
	}
	return b.String(), problems
}

func compareFieldSetsWithExceptions(label string, submitted, read, ignoredForm, optionalHandler []string) []string {
	var problems []string
	for _, f := range ignoredForm {
		if !slices.Contains(submitted, f) || slices.Contains(read, f) {
			problems = append(problems, fmt.Sprintf("%s: IgnoredFormFields entry %q is stale", label, f))
		}
	}
	for _, f := range optionalHandler {
		if !slices.Contains(read, f) || slices.Contains(submitted, f) {
			problems = append(problems, fmt.Sprintf("%s: OptionalHandlerFields entry %q is stale", label, f))
		}
	}
	for _, f := range submitted {
		if !slices.Contains(read, f) && !slices.Contains(ignoredForm, f) {
			problems = append(problems, fmt.Sprintf("%s: form submits %q but handler does not read it", label, f))
		}
	}
	for _, f := range read {
		if !slices.Contains(submitted, f) && !slices.Contains(optionalHandler, f) {
			problems = append(problems, fmt.Sprintf("%s: handler reads %q but form does not submit it", label, f))
		}
	}
	return problems
}

type serverPackage struct {
	consts           map[string]string
	decls            map[string]*ast.FuncDecl
	firstReturnType  map[string]string
	structFieldsMaps map[string]map[string]bool
	forwardedParams  map[string]map[int]bool
}

func funcKey(recvType, name string) string {
	if recvType == "" {
		return name
	}
	return recvType + "." + name
}

func recvTypeName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	return exprTypeName(fn.Recv.List[0].Type)
}

func exprTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return exprTypeName(t.X)
	case *ast.Ident:
		return t.Name
	}
	return ""
}

func isURLValuesType(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "url" && sel.Sel.Name == "Values"
}

func isMapStringString(expr ast.Expr) bool {
	m, ok := expr.(*ast.MapType)
	if !ok {
		return false
	}
	k, kok := m.Key.(*ast.Ident)
	v, vok := m.Value.(*ast.Ident)
	return kok && vok && k.Name == "string" && v.Name == "string"
}

func parseServerPackage(files map[string][]byte) (*serverPackage, error) {
	pkg := &serverPackage{
		consts:           map[string]string{},
		decls:            map[string]*ast.FuncDecl{},
		firstReturnType:  map[string]string{},
		structFieldsMaps: map[string]map[string]bool{},
		forwardedParams:  map[string]map[int]bool{},
	}
	fset := token.NewFileSet()
	var parsed []*ast.File
	for _, path := range sortedByteMapKeys(files) {
		file, err := parser.ParseFile(fset, path, files[path], parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		parsed = append(parsed, file)
	}
	pkg.consts = collectStringConsts(parsed)
	for _, file := range parsed {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok != token.TYPE {
					continue
				}
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					st, ok := ts.Type.(*ast.StructType)
					if !ok || st.Fields == nil {
						continue
					}
					for _, field := range st.Fields.List {
						if !isMapStringString(field.Type) {
							continue
						}
						for _, name := range field.Names {
							if pkg.structFieldsMaps[ts.Name.Name] == nil {
								pkg.structFieldsMaps[ts.Name.Name] = map[string]bool{}
							}
							pkg.structFieldsMaps[ts.Name.Name][name.Name] = true
						}
					}
				}
			case *ast.FuncDecl:
				key := funcKey(recvTypeName(d), d.Name.Name)
				pkg.decls[key] = d
				if d.Type.Results != nil && len(d.Type.Results.List) > 0 {
					pkg.firstReturnType[key] = exprTypeName(d.Type.Results.List[0].Type)
				}
			}
		}
	}
	pkg.computeForwardedParams()
	return pkg, nil
}

func collectStringConsts(files []*ast.File) map[string]string {
	consts := map[string]string{}
	changed := true
	for changed {
		changed = false
		for _, file := range files {
			for _, decl := range file.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || gd.Tok != token.CONST {
					continue
				}
				for _, spec := range gd.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for i, name := range vs.Names {
						if _, exists := consts[name.Name]; exists || i >= len(vs.Values) {
							continue
						}
						if val, ok := evalStringExpr(vs.Values[i], consts, nil); ok {
							consts[name.Name] = val
							changed = true
						}
					}
				}
			}
		}
	}
	return consts
}

func evalStringExpr(expr ast.Expr, consts map[string]string, locals map[string]bool) (string, bool) {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}
		v, err := strconv.Unquote(e.Value)
		return v, err == nil
	case *ast.Ident:
		if locals[e.Name] {
			return "", false
		}
		v, ok := consts[e.Name]
		return v, ok
	}
	return "", false
}

type funcScope struct {
	pkg          *serverPackage
	varTypes     map[string]string
	urlValues    map[string]bool
	formNameVars map[string]bool
	locals       map[string]bool
	localHelpers map[string]map[int]bool
}

func (p *serverPackage) newScope(fn *ast.FuncDecl) *funcScope {
	sc := &funcScope{
		pkg:          p,
		varTypes:     map[string]string{},
		urlValues:    map[string]bool{},
		formNameVars: map[string]bool{},
		locals:       map[string]bool{},
		localHelpers: map[string]map[int]bool{},
	}
	if fn.Recv != nil {
		for _, f := range fn.Recv.List {
			tn := exprTypeName(f.Type)
			for _, name := range f.Names {
				sc.varTypes[name.Name] = tn
				sc.locals[name.Name] = true
			}
		}
	}
	if fn.Type.Params != nil {
		for _, f := range fn.Type.Params.List {
			isUV := isURLValuesType(f.Type)
			tn := exprTypeName(f.Type)
			for _, name := range f.Names {
				sc.locals[name.Name] = true
				if isUV {
					sc.urlValues[name.Name] = true
				}
				if tn != "" {
					sc.varTypes[name.Name] = tn
				}
			}
		}
	}
	if fn.Body == nil {
		return sc
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range node.Lhs {
				ident, ok := lhs.(*ast.Ident)
				if !ok || ident.Name == "_" {
					continue
				}
				sc.locals[ident.Name] = true
				rhsIdx := i
				if len(node.Rhs) == 1 && len(node.Lhs) > 1 {
					rhsIdx = 0
				}
				if rhsIdx < len(node.Rhs) {
					sc.bindExpr(ident, i == 0 && len(node.Rhs) == 1, node.Rhs[rhsIdx])
				}
			}
		case *ast.ValueSpec:
			isUV := isURLValuesType(node.Type)
			tn := exprTypeName(node.Type)
			for i, name := range node.Names {
				if name.Name == "_" {
					continue
				}
				sc.locals[name.Name] = true
				if isUV {
					sc.urlValues[name.Name] = true
				}
				if tn != "" {
					sc.varTypes[name.Name] = tn
				}
				rhsIdx := i
				if len(node.Values) == 1 && len(node.Names) > 1 {
					rhsIdx = 0
				}
				if rhsIdx < len(node.Values) {
					sc.bindExpr(name, i == 0 && len(node.Values) == 1, node.Values[rhsIdx])
				}
			}
		}
		return true
	})
	return sc
}

func (sc *funcScope) bindExpr(ident *ast.Ident, allowCallReturnType bool, rhs ast.Expr) {
	if allowCallReturnType {
		if call, ok := rhs.(*ast.CallExpr); ok {
			if key, ok := sc.resolveCallKey(call.Fun); ok {
				if rt := sc.pkg.firstReturnType[key]; rt != "" {
					sc.varTypes[ident.Name] = rt
				}
			}
		}
	}
	if sc.isURLValuesExpr(rhs) {
		sc.urlValues[ident.Name] = true
	}
	if isFormNameCall(rhs) {
		sc.formNameVars[ident.Name] = true
	}
	if lit, ok := rhs.(*ast.FuncLit); ok {
		if params := sc.funcLitForwardedParams(lit); len(params) > 0 {
			sc.localHelpers[ident.Name] = params
		}
	}
}

func (sc *funcScope) isURLValuesExpr(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.Ident:
		return sc.urlValues[e.Name]
	case *ast.SelectorExpr:
		return e.Sel.Name == "PostForm" || e.Sel.Name == "Form"
	}
	return false
}

func (sc *funcScope) isMultipartFileMapExpr(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "File" {
		return false
	}
	mp, ok := sel.X.(*ast.SelectorExpr)
	return ok && mp.Sel.Name == "MultipartForm"
}

func (sc *funcScope) isCardFieldsMapExpr(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	recv, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	tn := sc.varTypes[recv.Name]
	return tn != "" && sc.pkg.structFieldsMaps[tn][sel.Sel.Name]
}

func (sc *funcScope) isFormContainerIndex(expr ast.Expr) bool {
	return sc.isURLValuesExpr(expr) || sc.isMultipartFileMapExpr(expr) || sc.isCardFieldsMapExpr(expr)
}

func isFormNameCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "FormName" && len(call.Args) == 0
}

func isDirectFormCall(sel *ast.SelectorExpr) bool {
	return sel.Sel.Name == "FormValue" || sel.Sel.Name == "PostFormValue" || sel.Sel.Name == "FormFile"
}

func (sc *funcScope) resolveCallKey(fun ast.Expr) (string, bool) {
	switch f := fun.(type) {
	case *ast.Ident:
		if _, ok := sc.pkg.decls[f.Name]; ok {
			return f.Name, true
		}
	case *ast.SelectorExpr:
		recv, ok := f.X.(*ast.Ident)
		if !ok {
			return "", false
		}
		tn := sc.varTypes[recv.Name]
		if tn == "" {
			return "", false
		}
		key := funcKey(tn, f.Sel.Name)
		if _, ok := sc.pkg.decls[key]; ok {
			return key, true
		}
	}
	return "", false
}

func paramIndexes(fnType *ast.FuncType) map[string]int {
	params := map[string]int{}
	if fnType.Params == nil {
		return params
	}
	idx := 0
	for _, f := range fnType.Params.List {
		if len(f.Names) == 0 {
			idx++
			continue
		}
		for _, name := range f.Names {
			params[name.Name] = idx
			idx++
		}
	}
	return params
}

func (sc *funcScope) visitFormReads(body ast.Node, onRead func(ast.Expr), onCallee func(string)) {
	if body == nil {
		return
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			if len(node.Args) == 1 {
				if sel, ok := node.Fun.(*ast.SelectorExpr); ok {
					if isDirectFormCall(sel) || ((sel.Sel.Name == "Get" || sel.Sel.Name == "Has") && sc.isURLValuesExpr(sel.X)) {
						onRead(node.Args[0])
					}
				}
			}
			if id, ok := node.Fun.(*ast.Ident); ok {
				for idx := range sc.localHelpers[id.Name] {
					if idx < len(node.Args) {
						onRead(node.Args[idx])
					}
				}
			}
			if calleeKey, ok := sc.resolveCallKey(node.Fun); ok {
				for idx := range sc.pkg.forwardedParams[calleeKey] {
					if idx < len(node.Args) {
						onRead(node.Args[idx])
					}
				}
				if onCallee != nil {
					onCallee(calleeKey)
				}
			}
		case *ast.IndexExpr:
			if sc.isFormContainerIndex(node.X) {
				onRead(node.Index)
			}
		case *ast.SwitchStmt:
			isFormName := isFormNameCall(node.Tag)
			if id, ok := node.Tag.(*ast.Ident); ok && sc.formNameVars[id.Name] {
				isFormName = true
			}
			if !isFormName || node.Body == nil {
				break
			}
			for _, stmt := range node.Body.List {
				cc, ok := stmt.(*ast.CaseClause)
				if !ok {
					continue
				}
				for _, expr := range cc.List {
					onRead(expr)
				}
			}
		}
		return true
	})
}

func (sc *funcScope) funcLitForwardedParams(lit *ast.FuncLit) map[int]bool {
	params := paramIndexes(lit.Type)
	forwarded := map[int]bool{}
	sc.visitFormReads(lit.Body, func(expr ast.Expr) {
		if id, ok := expr.(*ast.Ident); ok {
			if idx, isParam := params[id.Name]; isParam {
				forwarded[idx] = true
			}
		}
	}, nil)
	return forwarded
}

func (p *serverPackage) computeForwardedParams() {
	changed := true
	for changed {
		changed = false
		for key, fn := range p.decls {
			if fn.Body == nil {
				continue
			}
			sc := p.newScope(fn)
			params := paramIndexes(fn.Type)
			sc.visitFormReads(fn.Body, func(expr ast.Expr) {
				id, ok := expr.(*ast.Ident)
				if !ok {
					return
				}
				idx, isParam := params[id.Name]
				if !isParam {
					return
				}
				if p.forwardedParams[key] == nil {
					p.forwardedParams[key] = map[int]bool{}
				}
				if !p.forwardedParams[key][idx] {
					p.forwardedParams[key][idx] = true
					changed = true
				}
			}, nil)
		}
	}
}

func (p *serverPackage) fieldsReadBy(name string) ([]string, bool) {
	startKey := funcKey("server", name)
	if _, ok := p.decls[startKey]; !ok {
		if _, ok := p.decls[name]; !ok {
			return nil, false
		}
		startKey = name
	}
	seen := map[string]bool{}
	visited := map[string]bool{}
	queue := []string{startKey}
	for len(queue) > 0 {
		key := queue[0]
		queue = queue[1:]
		if visited[key] {
			continue
		}
		visited[key] = true
		fn := p.decls[key]
		if fn == nil || fn.Body == nil {
			continue
		}
		sc := p.newScope(fn)
		addArg := func(expr ast.Expr) {
			if val, ok := evalStringExpr(expr, p.consts, sc.locals); ok {
				seen[val] = true
			}
		}
		sc.visitFormReads(fn.Body, addArg, func(calleeKey string) {
			if !visited[calleeKey] {
				queue = append(queue, calleeKey)
			}
		})
	}
	return sortedKeys(seen), true
}

type viewsPackage struct {
	consts map[string]string
	funcs  map[string]*ast.FuncDecl
}

func parseViewsPackage(files map[string][]byte) (*viewsPackage, error) {
	fset := token.NewFileSet()
	var parsed []*ast.File
	funcs := map[string]*ast.FuncDecl{}
	for _, path := range sortedByteMapKeys(files) {
		file, err := parser.ParseFile(fset, path, files[path], parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		parsed = append(parsed, file)
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil {
				funcs[fn.Name.Name] = fn
			}
		}
	}
	return &viewsPackage{consts: collectStringConsts(parsed), funcs: funcs}, nil
}

func (v *viewsPackage) resolveFieldValues(src TemplateFieldSource) []string {
	fn := v.funcs[src.ViewFunc]
	if fn == nil || fn.Body == nil {
		return nil
	}
	helperParam := map[string]int{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			return true
		}
		ident, ok := as.Lhs[0].(*ast.Ident)
		lit, isLit := as.Rhs[0].(*ast.FuncLit)
		if !ok || !isLit || lit.Body == nil {
			return true
		}
		params := paramIndexes(lit.Type)
		ast.Inspect(lit.Body, func(inner ast.Node) bool {
			cl, ok := inner.(*ast.CompositeLit)
			if !ok || exprTypeName(cl.Type) != src.Struct {
				return true
			}
			for _, elt := range cl.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				k, ok := kv.Key.(*ast.Ident)
				val, isID := kv.Value.(*ast.Ident)
				if ok && isID && k.Name == src.Field {
					if idx, isParam := params[val.Name]; isParam {
						helperParam[ident.Name] = idx
					}
				}
			}
			return true
		})
		return true
	})

	seen := map[string]bool{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CompositeLit:
			if exprTypeName(node.Type) != src.Struct {
				return true
			}
			for _, elt := range node.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				if k, ok := kv.Key.(*ast.Ident); ok && k.Name == src.Field {
					if val, ok := evalStringExpr(kv.Value, v.consts, nil); ok {
						seen[val] = true
					}
				}
			}
		case *ast.CallExpr:
			id, ok := node.Fun.(*ast.Ident)
			if !ok {
				return true
			}
			if idx, ok := helperParam[id.Name]; ok && idx < len(node.Args) {
				if val, ok := evalStringExpr(node.Args[idx], v.consts, nil); ok {
					seen[val] = true
				}
			}
		}
		return true
	})
	return sortedKeys(seen)
}

func uniqueMatches(re *regexp.Regexp, text string) []string {
	seen := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		seen[m[1]] = true
	}
	return sortedKeys(seen)
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedByteMapKeys(m map[string][]byte) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func extractBetween(text, startMarker, endMarker string) string {
	_, rest, ok := strings.Cut(text, startMarker)
	if !ok {
		return ""
	}
	body, _, ok := strings.Cut(rest, endMarker)
	if !ok {
		return ""
	}
	return body
}

var (
	dataPartAttrRe  = regexp.MustCompile(`data-part="([a-z-]+)"`)
	dataPartSelRe   = regexp.MustCompile(`\[data-part="([a-z-]+)"\]`)
	specPartTableRe = regexp.MustCompile(`(?m)^And the part names are:\n((?:[ \t]*\|[^\n]*\|\n)+)`)
)

func KnownPartsFromGo(path string, src []byte) ([]string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range vs.Names {
				if name.Name != "KnownParts" || i >= len(vs.Values) {
					continue
				}
				lit, ok := vs.Values[i].(*ast.CompositeLit)
				if !ok {
					return nil, fmt.Errorf("%s: KnownParts is not a slice literal", path)
				}
				parts := make([]string, 0, len(lit.Elts))
				for _, elt := range lit.Elts {
					str, ok := elt.(*ast.BasicLit)
					if !ok || str.Kind != token.STRING {
						return nil, fmt.Errorf("%s: KnownParts contains a non-string literal element", path)
					}
					val, err := strconv.Unquote(str.Value)
					if err != nil {
						return nil, fmt.Errorf("%s: %w", path, err)
					}
					parts = append(parts, val)
				}
				if len(parts) == 0 {
					return nil, fmt.Errorf("%s: KnownParts is empty", path)
				}
				return parts, nil
			}
		}
	}
	return nil, fmt.Errorf("%s: KnownParts variable not found", path)
}

func CheckScreenPartParity(knownParts []string, indexHTML string, jsFiles map[string]string, screenSpec string) []string {
	var problems []string
	htmlParts := uniqueMatches(dataPartAttrRe, indexHTML)
	known := slices.Clone(knownParts)
	sort.Strings(known)
	if !slices.Equal(htmlParts, known) {
		problems = append(problems, fmt.Sprintf("assets/index.html data-part set %v differs from render.KnownParts %v", htmlParts, known))
	}
	for _, path := range slices.Sorted(maps.Keys(jsFiles)) {
		for _, part := range uniqueMatches(dataPartSelRe, jsFiles[path]) {
			if !slices.Contains(knownParts, part) {
				problems = append(problems, fmt.Sprintf("%s queries unknown data-part %q", path, part))
			}
		}
	}
	if specParts := specPartNames(screenSpec); !slices.Equal(specParts, knownParts) {
		problems = append(problems, fmt.Sprintf("docs/specs/screen.md parts %v differ from render.KnownParts %v", specParts, knownParts))
	}
	return problems
}

func specPartNames(screenSpec string) []string {
	table := specPartTableRe.FindStringSubmatch(screenSpec)
	if table == nil {
		return nil
	}
	var names []string
	for _, row := range strings.Split(strings.TrimSpace(table[1]), "\n") {
		names = append(names, strings.Trim(row, " \t|"))
	}
	return names
}

func jsonTagsInStruct(src, structName string) []string {
	body := extractBetween(src, "type "+structName+" struct {", "}")
	return uniqueMatches(jsonTagRe, body)
}
