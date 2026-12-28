package guardrails_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

const specText = "# Spec\n\n#### Scenario 1: one\n\n#### Scenario 2: two\n\n### Scenario 3: three\n"

func input(tests map[string]string, skips ...guardrails.Skip) guardrails.CoverageInput {
	return guardrails.CoverageInput{
		Specs: map[string]string{"docs/specs/a.md": specText, "docs/specs/browser_b.md": "#### Scenario 1: x\n"},
		Tests: tests,
		Skips: skips,
	}
}

func tagged(spec, id, name string) string {
	return "// [" + spec + "] SCENARIO: " + id + "\nfunc " + name + "(t *testing.T) {\n}\n"
}

var skipAll = []guardrails.Skip{
	{Spec: "docs/specs/a.md", Reason: "later"}, {Spec: "docs/specs/browser_b.md", Reason: "no browser"},
}

func problemsOf(t *testing.T, in guardrails.CoverageInput) string {
	t.Helper()
	return strings.Join(guardrails.CheckCoverage(in).Problems, "\n")
}

func TestCoverageOfATaggedTestAndAWholeFileSkip(t *testing.T) {
	t.Parallel()
	got := guardrails.CheckCoverage(input(map[string]string{
		"internal/x/a_test.go": tagged("docs/specs/a.md", "1", "TestOne"),
	}, skipAll...))
	if len(got.Problems) != 0 || got.Declared != 4 || got.Tagged != 1 || got.Skipped["later"] != 2 || got.Skipped["no browser"] != 1 {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains(got.Summary(), "4 declared, 1 tagged") {
		t.Fatal(got.Summary())
	}
}

func TestAScenarioWithNoTestAndNoSkipIsAGap(t *testing.T) {
	t.Parallel()
	got := problemsOf(t, input(nil, guardrails.Skip{Spec: "docs/specs/browser_b.md", Reason: "r"}))
	for _, id := range []string{"scenario 1 of docs/specs/a.md", "scenario 2 of", "scenario 3 of"} {
		if !strings.Contains(got, id+" ") && !strings.Contains(got, id) {
			t.Errorf("no gap for %s: %s", id, got)
		}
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
		got := problemsOf(t, input(c.tests, skipAll...))
		if c.want == "" {
			continue
		}
		if !strings.Contains(got, c.want) {
			t.Errorf("%s: want %q in:\n%s", name, c.want, got)
		}
	}
	// Two tests may cover the same scenario; it counts once toward Tagged.
	two := guardrails.CheckCoverage(input(map[string]string{
		"internal/x/a_test.go": tagged("docs/specs/a.md", "1", "TestX") + tagged("docs/specs/a.md", "1", "TestY"),
	}, skipAll...))
	if len(two.Problems) != 0 || two.Tagged != 1 {
		t.Errorf("two tests, one scenario: want 0 problems and Tagged == 1, got %+v", two)
	}
	// An untagged test outside scenarios is fine, and so is an untagged invariant test in scenarios.
	if got := problemsOf(t, input(map[string]string{"internal/x/a_test.go": "func TestX(t *testing.T) {\n}\n"}, skipAll...)); got != "" {
		t.Errorf("an untagged unit test: %s", got)
	}
	if got := problemsOf(t, input(map[string]string{"internal/scenarios/invariants_ordering_test.go": "func TestX(t *testing.T) {\n}\n"}, skipAll...)); got != "" {
		t.Errorf("an untagged invariant test: %s", got)
	}
	if got := problemsOf(t, input(map[string]string{"tests/browser/layout.spec.ts": "test('x', async () => {\n});\n"}, skipAll...)); got != "" {
		t.Errorf("an untagged layout check: %s", got)
	}
	if got := problemsOf(t, input(map[string]string{"tests/browser/a.spec.ts": "test('x', async () => {\n});\n"}, skipAll...)); !strings.Contains(got, "has no SCENARIO tag") {
		t.Errorf("an untagged browser test passes: %s", got)
	}
	// The tag of a TypeScript browser test.
	ts := map[string]string{"tests/browser/a.spec.ts": "// [docs/specs/browser_b.md] SCENARIO: 1\ntest('x', async () => {\n});\n"}
	if got := problemsOf(t, input(ts, skipAll[0])); got != "" {
		t.Errorf("a browser test: %s", got)
	}
}

func TestADuplicateDeclarationIsAProblem(t *testing.T) {
	t.Parallel()
	in := guardrails.CoverageInput{
		Specs: map[string]string{"docs/specs/a.md": "#### Scenario 1: a\n#### Scenario 1: b\n"},
		Skips: []guardrails.Skip{{Spec: "docs/specs/a.md", Reason: "r"}},
	}
	if got := problemsOf(t, in); !strings.Contains(got, "declares scenario 1 more than once") {
		t.Fatal(got)
	}
}

func TestSkipRules(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		tests map[string]string
		skips []guardrails.Skip
		want  string
	}{
		"no reason":         {nil, []guardrails.Skip{{Spec: "docs/specs/a.md", Reason: " "}}, "has no reason"},
		"no such spec":      {nil, []guardrails.Skip{{Spec: "docs/specs/zz.md", Reason: "r"}}, "does not exist"},
		"undeclared number": {nil, []guardrails.Skip{{Spec: "docs/specs/a.md", Scenario: "8", Reason: "r"}}, "does not declare"},
		"stale one":         {map[string]string{"internal/x/a_test.go": tagged("docs/specs/a.md", "1", "TestX")}, []guardrails.Skip{{Spec: "docs/specs/a.md", Scenario: "1", Reason: "r"}}, "is stale"},
		"listed twice":      {nil, []guardrails.Skip{{Spec: "docs/specs/a.md", Scenario: "1", Reason: "r"}, {Spec: "docs/specs/a.md", Scenario: "1", Reason: "r"}}, "listed twice"},
		"stale whole file": {map[string]string{"internal/x/a_test.go": tagged("docs/specs/a.md", "1", "TestA") +
			tagged("docs/specs/a.md", "2", "TestB") + tagged("docs/specs/a.md", "3", "TestC")}, []guardrails.Skip{{Spec: "docs/specs/a.md", Reason: "r"}}, "skip of docs/specs/a.md is stale"},
	}
	for name, c := range cases {
		skips := append([]guardrails.Skip{{Spec: "docs/specs/browser_b.md", Reason: "r"}}, c.skips...)
		if got := problemsOf(t, input(c.tests, skips...)); !strings.Contains(got, c.want) {
			t.Errorf("%s: want %q in:\n%s", name, c.want, got)
		}
	}
	// A skip of one scenario covers it.
	skips := []guardrails.Skip{
		{Spec: "docs/specs/browser_b.md", Reason: "r"}, {Spec: "docs/specs/a.md", Scenario: "1", Reason: "r"},
		{Spec: "docs/specs/a.md", Scenario: "2", Reason: "r"}, {Spec: "docs/specs/a.md", Scenario: "3", Reason: "r"},
	}
	if got := problemsOf(t, input(nil, skips...)); got != "" {
		t.Errorf("one skip each: %s", got)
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
