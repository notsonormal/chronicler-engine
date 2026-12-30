package guardrails

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

var (
	specTitle       = regexp.MustCompile(`^# Feature Spec: \S`)
	scenarioTitle   = regexp.MustCompile(`^#### Scenario \d+: \S`)
	scenariosTitle  = regexp.MustCompile(`^## Scenarios\s*$`)
	subsectionTitle = regexp.MustCompile(`^### \S`)
	endpointBullet  = regexp.MustCompile("^\\s*- .*`(GET|HEAD|POST|PUT|PATCH|DELETE)( /[^`]*)?`")
	seeAlsoLine     = regexp.MustCompile("^See also: (\\[[^\\]]*\\]\\(\\.\\./reference/[\\w-]+\\.md(#[\\w-]+)?\\)|`docs/reference/[\\w-]+\\.md`)\\.?$")
	tableRow        = regexp.MustCompile(`^\s*\|.*\|\s*$`)
)

// bannedSpecTokens name the inside of the engine, which no client sees.
var bannedSpecTokens = []struct {
	word *regexp.Regexp
	use  string
}{
	// The server config value `sqlite` stays free.
	{regexp.MustCompile(`\bSQLite\b`), "name the storage mode `sqlite`, or say \"the database\""},
	{regexp.MustCompile(`\bmemstore\b`), "say what the client sees"},
	{regexp.MustCompile(`\bupdated_at\b`), "say \"last changed\""},
	{regexp.MustCompile(`\berror_text\b`), "say \"the failure text\""},
	{regexp.MustCompile(`\btabGame\b`), "say \"the Game of the tab\""},
	{regexp.MustCompile(`\bSwipeStates?\b`), "say \"Swipe state\""},
	{regexp.MustCompile(`\bGameSettings\b`), "say \"Game settings\""},
	{regexp.MustCompile(`(?i)\btransactions?\b`), "say what the client sees: what is saved together"},
}

type specPart int

const (
	specHead      specPart = iota // before ## Scenarios
	specEndpoints                 // in the Endpoints: list
	specSections                  // headings between scenarios
	specScenario
)

// CheckSpecGrammar holds a spec file to scenarios alone: the title `# Feature Spec: <Name>`, an
// optional `Endpoints:` list of routes or `Endpoint: browser DOM.`, one optional `See also:` link to
// docs/reference/, `## Scenarios`, `###` headings, and `#### Scenario N: <Title>` sections. Each
// section is one gherkin block, which an `Examples:` table can follow. No word of
// bannedSpecTokens is anywhere in the file.
func CheckSpecGrammar(name, text string) []string {
	var out []string
	add := func(line int, format string, args ...any) {
		out = append(out, fmt.Sprintf("%s:%d: ", name, line)+fmt.Sprintf(format, args...))
	}
	lines, unclosed := markdownLines(text)
	part := specHead
	var titled, scenarios, seeAlso, examples bool
	blocks, headingAt := 0, 0
	endScenario := func() {
		if part == specScenario && blocks == 0 {
			add(headingAt, "the scenario has no gherkin block")
		}
	}
	for _, line := range lines {
		for _, banned := range bannedSpecTokens {
			if word := banned.word.FindString(line.text); word != "" {
				add(line.n, "%q is a name of the inside of the engine: %s", word, banned.use)
			}
		}
		text := strings.TrimRight(line.text, " \t")
		switch {
		case line.kind == mdFenceBody || line.kind == mdFenceClose:
		case text == "":
		case !titled:
			titled = true
			if !specTitle.MatchString(text) {
				add(line.n, "the file starts with `# Feature Spec: <Name>`")
			}
		case line.kind == mdFenceOpen:
			switch {
			case part != specScenario:
				add(line.n, "a code block stands only in a scenario")
			case line.info != "gherkin" || !strings.HasPrefix(strings.TrimSpace(text), "`"):
				add(line.n, "a scenario holds a ```gherkin block and no other")
			default:
				if blocks++; blocks > 1 {
					add(line.n, "a scenario holds one gherkin block")
				}
			}
		case strings.HasPrefix(text, "#"):
			endScenario()
			examples = false
			switch {
			case scenarioTitle.MatchString(text):
				if !scenarios {
					add(line.n, "a scenario stands under `## Scenarios`")
				}
				part, blocks, headingAt = specScenario, 0, line.n
			case scenariosTitle.MatchString(text) && !scenarios:
				scenarios, part = true, specSections
			case subsectionTitle.MatchString(text) && scenarios:
				part = specSections
			default:
				add(line.n, "heading not allowed: %s", text)
				part = specSections
			}
		case part == specScenario && blocks > 0 && text == "Examples:":
			examples = true
		case examples && tableRow.MatchString(text):
		case part == specEndpoints && endpointBullet.MatchString(text):
		case (part == specHead || part == specEndpoints) && text == "Endpoints:":
			part = specEndpoints
		case (part == specHead || part == specEndpoints) && text == "Endpoint: browser DOM.":
			part = specHead
		case (part == specHead || part == specEndpoints) && !seeAlso && seeAlsoLine.MatchString(text):
			seeAlso, part = true, specHead
		default:
			examples = false
			if part == specEndpoints {
				part = specHead // the list ends here
			}
			add(line.n, "prose not allowed: %s", clip(text))
		}
	}
	endScenario()
	if !titled {
		add(1, "the file starts with `# Feature Spec: <Name>`")
	}
	if unclosed != 0 {
		add(unclosed, "no line closes the code block")
	}
	return out
}

func clip(s string) string {
	if r := []rune(s); len(r) > 60 {
		return string(r[:60]) + "…"
	}
	return s
}

// CheckSpecs runs CheckSpecGrammar on each spec that unclean does not name. A spec that unclean
// names must have a problem, so that the list only shrinks.
func CheckSpecs(specs map[string]string, unclean []string) []string {
	var out []string
	listed := map[string]bool{}
	for _, name := range unclean {
		if _, ok := specs[name]; !ok {
			out = append(out, name+" is on the list of unclean specs, and there is no such file")
		}
		if listed[name] {
			out = append(out, name+" is on the list of unclean specs twice")
		}
		listed[name] = true
	}
	for _, name := range slices.Sorted(maps.Keys(specs)) {
		problems := CheckSpecGrammar(name, specs[name])
		switch {
		case !listed[name]:
			out = append(out, problems...)
		case len(problems) == 0:
			out = append(out, name+" is clean: take it off the list of unclean specs")
		}
	}
	return out
}
