package guardrails_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

const cleanSpec = "# Feature Spec: A thing\n" + `
Endpoints:

- ` + "`POST /action`" + `
- ` + "`GET /screen?parts=story-log`" + ` (the story)

- every ` + "`POST`" + ` route

See also: [the topic](../reference/game-flow.md)

## Scenarios

### One part

#### Scenario 1: A send adds the Message

` + "````gherkin" + `
Given the Game holds this story text
  """
  ## Not a heading
  ` + "```" + `
  """
When the client sends <Input> in the Swipe state
Then the story log holds it

Examples:
| Input |
| wait  |
` + "````" + `

#### Scenario 2: A table after the block

` + "```gherkin" + `
Then <n> Messages show
` + "```" + `

Examples:

| n |
|---|
| 1 |
`

func TestACleanSpecPasses(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{
		"all the parts": cleanSpec,
		"a browser spec": "# Feature Spec: B\n\nEndpoint: browser DOM.\n\nSee also: `docs/reference/dashboard.md`.\n\n## Scenarios\n\n" +
			"#### Scenario 1: x\n\n```gherkin\nThen it shows the `sqlite` storage mode\n```\n",
	} {
		if got := guardrails.CheckSpecGrammar("docs/specs/a.md", text); len(got) != 0 {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestSpecGrammarRules(t *testing.T) {
	t.Parallel()
	const head, block = "# Feature Spec: A\n\n## Scenarios\n\n#### Scenario 1: x\n\n", "```gherkin\nThen x\n```\n"
	cases := map[string]struct{ text, want string }{
		"no title":                     {"## Scenarios\n", "a.md:1: the file starts with"},
		"another title":                {"# A\n", "a.md:1: the file starts with"},
		"an empty file":                {"", "a.md:1: the file starts with"},
		"a preamble":                   {"# Feature Spec: A\n\nHow it works.\n", "a.md:3: prose not allowed: How it works."},
		"prose before a list":          {"# Feature Spec: A\n\nReads:\n- `x`\n", "a.md:3: prose not allowed"},
		"one endpoint in a sentence":   {"# Feature Spec: A\n\nEndpoint: `POST /action`, with a field\n", "prose not allowed"},
		"a bullet of prose":            {"# Feature Spec: A\n\nEndpoints:\n- A run ends for `x` reasons\n", "a.md:4: prose not allowed"},
		"a bullet after a refused one": {"# Feature Spec: A\n\nEndpoints:\n- prose\n- `GET /a`\n", "a.md:5: prose not allowed"},
		"prose after the list":         {"# Feature Spec: A\n\nEndpoints:\n- `GET /a`\nmore of it\n", "a.md:5: prose not allowed"},
		"a bullet with no list":        {"# Feature Spec: A\n\n- `GET /a`\n", "a.md:3: prose not allowed"},
		"a bullet in a scenario":       {head + "- `GET /a`\n" + block, "a.md:7: prose not allowed"},
		"a list in a scenario":         {head + "Endpoints:\n" + block, "a.md:7: prose not allowed: Endpoints:"},
		"a browser line in a scenario": {head + "Endpoint: browser DOM.\n" + block, "a.md:7: prose not allowed"},
		"See also in a scenario":       {head + "See also: `docs/reference/a.md`\n" + block, "a.md:7: prose not allowed"},
		"a list after a bad section":   {"# Feature Spec: A\n\n## Overview\n\nEndpoints:\n", "a.md:5: prose not allowed: Endpoints:"},
		"a block after a bad heading":  {head + block + "##### Note\n" + block, "a.md:11: a code block stands only in a scenario"},
		"Examples after a heading":     {head + block + "### Part\nExamples:\n", "a.md:11: prose not allowed: Examples:"},
		"a table past a heading":       {head + block + "Examples:\n| a |\n### Part\n| b |\n", "a.md:13: prose not allowed: | b |"},
		"a table past prose":           {head + block + "Examples:\nA note.\n| b |\n", "a.md:12: prose not allowed: | b |"},
		"two See also lines":           {"# Feature Spec: A\n\nSee also: `docs/reference/a.md`\nSee also: `docs/reference/b.md`\n", "a.md:4: prose not allowed"},
		"See also elsewhere":           {"# Feature Spec: A\n\nSee also: [c](context.md)\n", "prose not allowed"},
		"a section intro":              {"# Feature Spec: A\n\n## Scenarios\n\n### Part\n\nIntro.\n", "a.md:7: prose not allowed"},
		"another section":              {"# Feature Spec: A\n\n## Properties\n", "a.md:3: heading not allowed: ## Properties"},
		"a subsection too early":       {"# Feature Spec: A\n\n### Part\n", "heading not allowed"},
		"Scenarios twice":              {"# Feature Spec: A\n\n## Scenarios\n\n## Scenarios\n", "a.md:5: heading not allowed"},
		"a heading of another level":   {head + block + "\n##### Note\n", "heading not allowed: ##### Note"},
		"a scenario with no section":   {"# Feature Spec: A\n\n#### Scenario 1: x\n\n" + block, "a.md:3: a scenario stands under `## Scenarios`"},
		"a note above the block":       {head + "A note.\n" + block, "a.md:7: prose not allowed"},
		"a note below the block":       {head + block + "\nA note.\n", "a.md:11: prose not allowed"},
		"a table with no Examples":     {head + block + "\n| a |\n", "prose not allowed: | a |"},
		"Examples before the block":    {head + "Examples:\n| a |\n\n" + block, "prose not allowed: Examples:"},
		"no block":                     {head, "a.md:5: the scenario has no gherkin block"},
		"no block before the next":     {head + "#### Scenario 2: y\n\n" + block, "a.md:5: the scenario has no gherkin block"},
		"two blocks":                   {head + block + block, "a.md:10: a scenario holds one gherkin block"},
		"another language":             {head + block + "```text\nx\n```\n", "a.md:10: a scenario holds a ```gherkin block and no other"},
		"a tilde fence":                {head + "~~~gherkin\nThen x\n~~~\n", "a ```gherkin block and no other"},
		"a block outside a scenario":   {"# Feature Spec: A\n\n" + block, "a.md:3: a code block stands only in a scenario"},
		"an open block":                {head + "```gherkin\nThen x\n", "a.md:7: no line closes the code block"},
		"a banned word in a step":      {head + "```gherkin\nThen memstore holds it\n```\n", `a.md:8: "memstore" is a name`},
		"a banned word in a title":     {"# Feature Spec: SQLite rules\n", `a.md:1: "SQLite" is a name`},
		"a banned word in a docstring": {head + "```gherkin\n\"\"\"\nupdated_at\n\"\"\"\n```\n", `a.md:9: "updated_at"`},
	}
	for name, c := range cases {
		got := guardrails.CheckSpecGrammar("a.md", c.text)
		if len(got) == 0 || !strings.Contains(strings.Join(got, "\n"), c.want) {
			t.Errorf("%s: want %q in:\n%s", name, c.want, strings.Join(got, "\n"))
		}
	}
}

func TestSpecsNameNothingInsideTheEngine(t *testing.T) {
	t.Parallel()
	text := func(step string) string {
		return "# Feature Spec: A\n\n## Scenarios\n\n#### Scenario 1: x\n\n```gherkin\n" + step + "\n```\n"
	}
	for _, word := range []string{"SQLite", "memstore", "updated_at", "error_text", "tabGame", "SwipeState", "GameSettings", "transaction", "Transactions"} {
		if got := guardrails.CheckSpecGrammar("a.md", text("Then "+word)); len(got) != 1 {
			t.Errorf("%s: %v", word, got)
		}
	}
	for _, step := range []string{
		"Then the Swipe state and the Game settings stay",
		"Given a server config with storage_mode \"sqlite\" and db/chronicler.sqlite",
		"Then saveGameSettings, data-updated and errorText are other words",
		"Given localStorage throws and htmx sends the request",
	} {
		if got := guardrails.CheckSpecGrammar("a.md", text(step)); len(got) != 0 {
			t.Errorf("%s: %v", step, got)
		}
	}
}

func TestTheListOfUncleanSpecsOnlyShrinks(t *testing.T) {
	t.Parallel()
	specs := map[string]string{"docs/specs/a.md": cleanSpec, "docs/specs/b.md": "# Feature Spec: B\n\nProse.\n"}
	if got := guardrails.CheckSpecs(specs, []string{"docs/specs/b.md"}); len(got) != 0 {
		t.Error(got)
	}
	for name, c := range map[string]struct {
		unclean []string
		want    string
	}{
		"an unlisted unclean spec": {nil, "docs/specs/b.md:3: prose not allowed"},
		"a listed clean spec":      {[]string{"docs/specs/a.md", "docs/specs/b.md"}, "docs/specs/a.md is clean: take it off"},
		"a listed missing file":    {[]string{"docs/specs/b.md", "docs/specs/gone.md"}, "there is no such file"},
		"a spec listed twice":      {[]string{"docs/specs/b.md", "docs/specs/b.md"}, "twice"},
	} {
		got := guardrails.CheckSpecs(specs, c.unclean)
		if len(got) != 1 || !strings.Contains(got[0], c.want) {
			t.Errorf("%s: want %q, got %v", name, c.want, got)
		}
	}
}
