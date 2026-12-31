package guardrails_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

const specText = "# Spec\n\n#### Scenario 1: one\n\n#### Scenario 2: two\n\n### Scenario 3: three\n"

// input adds the given test files to files that hold a test of every scenario.
func input(tests map[string]string) guardrails.CoverageInput {
	all := map[string]string{
		"internal/all/a_test.go":  tagged("docs/specs/a.md", "1", "TestA") + tagged("docs/specs/a.md", "2", "TestB") + tagged("docs/specs/a.md", "3", "TestC"),
		"tests/browser/b.spec.ts": "// [docs/specs/browser_b.md] SCENARIO: 1\ntest('x', async () => {\n});\n",
	}
	maps.Copy(all, tests)
	return guardrails.CoverageInput{
		Specs: map[string]string{"docs/specs/a.md": specText, "docs/specs/browser_b.md": "#### Scenario 1: x\n"},
		Tests: all,
	}
}

func tagged(spec, id, name string) string {
	return "// [" + spec + "] SCENARIO: " + id + "\nfunc " + name + "(t *testing.T) {\n}\n"
}

func problemsOf(t *testing.T, in guardrails.CoverageInput) string {
	t.Helper()
	return strings.Join(guardrails.CheckCoverage(in).Problems, "\n")
}

func TestCoverageOfAScenarioThatEachHasATest(t *testing.T) {
	t.Parallel()
	got := guardrails.CheckCoverage(input(nil))
	if len(got.Problems) != 0 || got.Declared != 4 || got.Tagged != 4 {
		t.Fatalf("%+v", got)
	}
	if got.Summary() != "4 declared, 4 tagged" {
		t.Fatal(got.Summary())
	}
}

func TestAScenarioWithNoTestIsAGap(t *testing.T) {
	t.Parallel()
	got := problemsOf(t, input(map[string]string{"internal/all/a_test.go": tagged("docs/specs/a.md", "2", "TestB")}))
	if want := "scenario 1 of docs/specs/a.md has no test\nscenario 3 of docs/specs/a.md has no test"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTagRules(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		tests map[string]string
		want  string
	}{
		"an undeclared scenario": {map[string]string{"internal/x/a_test.go": tagged("docs/specs/a.md", "9", "TestX")}, "which no spec declares"},
		"an unknown spec":        {map[string]string{"internal/x/a_test.go": tagged("docs/specs/zz.md", "1", "TestX")}, "which no spec declares"},
		"two tags, one test": {map[string]string{
			"internal/x/a_test.go": "// [docs/specs/a.md] SCENARIO: 1\n// [docs/specs/a.md] SCENARIO: 2\nfunc TestX(t *testing.T) {\n}\n",
		}, "carries 2 tags"},
		"a browser spec from Go": {map[string]string{"internal/x/a_test.go": tagged("docs/specs/browser_b.md", "1", "TestX")}, "outside tests/browser/"},
		"a plain spec from a browser test": {map[string]string{
			"tests/browser/a.spec.ts": "// [docs/specs/a.md] SCENARIO: 1\ntest('x', async () => {\n});\n",
		}, "from tests/browser/"},
		"an untagged scenario test":          {map[string]string{"internal/scenarios/actions_test.go": "func TestX(t *testing.T) {\n}\n"}, "has no SCENARIO tag"},
		"an untagged nested invariants file": {map[string]string{"internal/scenarios/sub/invariants_x_test.go": "func TestX(t *testing.T) {\n}\n"}, "has no SCENARIO tag"},
		"an untagged non-prefix invariants":  {map[string]string{"internal/scenarios/foo_invariants_test.go": "func TestX(t *testing.T) {\n}\n"}, "has no SCENARIO tag"},
		"an untagged browser test":           {map[string]string{"tests/browser/a.spec.ts": "test('x', async () => {\n});\n"}, "has no SCENARIO tag"},
		"a tag too far from its test": {map[string]string{
			"internal/x/a_test.go": "// [docs/specs/a.md] SCENARIO: 1\n\n\n\n\n\n\nfunc TestX(t *testing.T) {\n}\n",
		}, ""},
	}
	for name, c := range cases {
		got := problemsOf(t, input(c.tests))
		if c.want == "" {
			continue
		}
		if !strings.Contains(got, c.want) {
			t.Errorf("%s: want %q in:\n%s", name, c.want, got)
		}
	}
	two := guardrails.CheckCoverage(input(map[string]string{
		"internal/x/a_test.go": tagged("docs/specs/a.md", "1", "TestX") + tagged("docs/specs/a.md", "1", "TestY"),
	}))
	if len(two.Problems) != 0 || two.Tagged != 4 {
		t.Errorf("two tests, one scenario: want 0 problems and Tagged == 4, got %+v", two)
	}
	if got := problemsOf(t, input(map[string]string{"internal/x/a_test.go": "func TestX(t *testing.T) {\n}\n"})); got != "" {
		t.Errorf("an untagged unit test: %s", got)
	}
	if got := problemsOf(t, input(map[string]string{"internal/scenarios/invariants_ordering_test.go": "func TestX(t *testing.T) {\n}\n"})); got != "" {
		t.Errorf("an untagged invariant test: %s", got)
	}
	if got := problemsOf(t, input(map[string]string{"tests/browser/layout.spec.ts": "test('x', async () => {\n});\n"})); got != "" {
		t.Errorf("an untagged layout check: %s", got)
	}
	if got := problemsOf(t, input(map[string]string{"tests/browser/a.spec.ts": "test('x', async () => {\n});\n"})); !strings.Contains(got, "has no SCENARIO tag") {
		t.Errorf("an untagged browser test passes: %s", got)
	}
	ts := map[string]string{"tests/browser/a.spec.ts": "// [docs/specs/browser_b.md] SCENARIO: 1\ntest('x', async () => {\n});\n"}
	if got := problemsOf(t, input(ts)); got != "" {
		t.Errorf("a browser test: %s", got)
	}
}

func TestADuplicateDeclarationIsAProblem(t *testing.T) {
	t.Parallel()
	in := guardrails.CoverageInput{
		Specs: map[string]string{"docs/specs/a.md": "#### Scenario 1: a\n#### Scenario 1: b\n"},
	}
	if got := problemsOf(t, in); !strings.Contains(got, "declares scenario 1 more than once") {
		t.Fatal(got)
	}
}

func TestReferencesNameTheirSpecFile(t *testing.T) {
	t.Parallel()
	names := []string{"docs/specs/screen.md"}
	got := guardrails.CheckReferences(map[string]string{
		"a.md": "#### Scenario 4: heading\nSee scenario 4 of `screen.md`.\nBut scenario 12 alone.\nNo number: scenarios here.\nTag: SCENARIO: 3\n",
	}, names)
	if len(got) != 1 || !strings.Contains(got[0], "a.md:3") {
		t.Fatalf("%v", got)
	}
}
