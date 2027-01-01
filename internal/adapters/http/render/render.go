package render

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"regexp"
	"strings"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

//go:embed templates/*.html
var templateFiles embed.FS

// Templates are written one element per line for readability; strip breaks so rendered HTML omits that whitespace.
var lineStart = regexp.MustCompile(`\n[ \t]*`)

const failureBannerFallback = "no recorded call"

type Renderer struct{ t *template.Template }

// Never mutate the parsed set (no Funcs, Clone, or Parse after init); html/template locks first-execution escaping, making concurrent execution safe.
var parsedTemplates = sync.OnceValues(func() (*template.Template, error) {
	t := template.New("").Option("missingkey=error").Funcs(template.FuncMap{
		"storyAddress": func(worldKey, objective string) string { return objectiveAddress(worldKey, objective) },
	})
	files, err := fs.Glob(templateFiles, "templates/*.html")
	if err != nil {
		return nil, err
	}
	for _, name := range files {
		raw, err := templateFiles.ReadFile(name)
		if err != nil {
			return nil, err
		}
		if _, err := t.Parse(lineStart.ReplaceAllString(string(raw), "")); err != nil {
			return nil, fmt.Errorf("render: %s: %w", name, err)
		}
	}
	return t, nil
})

func New() (*Renderer, error) {
	t, err := parsedTemplates()
	if err != nil {
		return nil, err
	}
	return &Renderer{t: t}, nil
}

func (r *Renderer) run(name string, data any) (string, error) {
	var out strings.Builder
	if err := r.t.ExecuteTemplate(&out, name, data); err != nil {
		return "", fmt.Errorf("render %s: %w", name, err)
	}
	return out.String(), nil
}

func (r *Renderer) Header(h views.Header) (string, error) { return r.run("header", h) }

type bannerLine struct {
	Agent, Label, Sentence string
	FailureID              int64
}

type bannerDetail struct {
	Class, Name, Backend, Error string
	Succeeded                   bool
}

func (r *Renderer) FailureBanner(roles []views.RoleHealth) (string, error) {
	var data struct {
		Lines   []bannerLine
		Details []bannerDetail
	}
	for _, h := range roles {
		backend := h.BackendModel
		if backend == "" {
			backend = failureBannerFallback
		}
		class := "error-role"
		if h.LastError != "" {
			class = "error-role degraded"
			data.Lines = append(data.Lines, bannerLine{
				Agent: string(h.Role), Label: h.Role.Label(), Sentence: h.Role.Sentence(), FailureID: h.FailureID,
			})
		}
		data.Details = append(data.Details, bannerDetail{
			Class: class, Name: h.Role.Label(), Backend: backend, Error: h.LastError,
			Succeeded: h.LastError == "" && h.BackendModel != "",
		})
	}
	return r.run("failure-banner", data)
}

func pluralWord(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

func cardFieldLabel(field story.CardField) string {
	switch field {
	case story.FieldRole:
		return "Role"
	case story.FieldDescription:
		return "Description"
	case story.FieldPersonality:
		return "Personality"
	case story.FieldScenario:
		return "Scenario"
	case story.FieldExampleDialogue:
		return "Example dialogue"
	case story.FieldSecrets:
		return "Secrets"
	case story.FieldRelationship:
		return "Relationship"
	default:
		return string(field)
	}
}
