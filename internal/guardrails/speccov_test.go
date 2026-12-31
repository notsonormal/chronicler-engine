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
		"internal/scenarios/a_test.go": tagged("docs/specs/a.md", "1", "TestA") + tagged("docs/specs/a.md", "2", "TestB") + tagged("docs/specs/a.md", "3", "TestC"),
		"tests/browser/b.spec.ts":      "// [docs/specs/browser_b.md] SCENARIO: 1\ntest('x', async () => {\n});\n",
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
	got := problemsOf(t, input(map[string]string{"internal/scenarios/a_test.go": tagged("docs/specs/a.md", "2", "TestB")}))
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
		"an undeclared scenario": {map[string]string{"internal/scenarios/x_test.go": tagged("docs/specs/a.md", "9", "TestX")}, "which no spec declares"},
		"an unknown spec":        {map[string]string{"internal/scenarios/x_test.go": tagged("docs/specs/zz.md", "1", "TestX")}, "which no spec declares"},
		"two tags, one test": {map[string]string{
			"internal/scenarios/x_test.go": "// [docs/specs/a.md] SCENARIO: 1\n// [docs/specs/a.md] SCENARIO: 2\nfunc TestX(t *testing.T) {\n}\n",
		}, "carries 2 tags"},
		"a browser spec from Go": {map[string]string{"internal/scenarios/x_test.go": tagged("docs/specs/browser_b.md", "1", "TestX")}, "outside tests/browser/"},
		"a plain spec from a browser test": {map[string]string{
			"tests/browser/a.spec.ts": "// [docs/specs/a.md] SCENARIO: 1\ntest('x', async () => {\n});\n",
		}, "from tests/browser/"},
		"a plain spec outside scenarios and bootstrap": {map[string]string{
			"internal/domain/rules/x_test.go": tagged("docs/specs/a.md", "1", "TestX"),
		}, "outside internal/scenarios/ or internal/bootstrap/"},
		"an untagged browser test":    {map[string]string{"tests/browser/a.spec.ts": "test('x', async () => {\n});\n"}, "has no SCENARIO tag"},
		"test.skip in browser":        {map[string]string{"tests/browser/a.spec.ts": "test.skip('x', async () => {\n});\n"}, "uses test.skip"},
		"test.fixme in browser":       {map[string]string{"tests/browser/a.spec.ts": "test.fixme('x', async () => {\n});\n"}, "uses test.fixme"},
		"test.only in browser":        {map[string]string{"tests/browser/a.spec.ts": "test.only('x', async () => {\n});\n"}, "uses test.only"},
		"test.describe.skip":          {map[string]string{"tests/browser/a.spec.ts": "test.describe.skip('x', () => {\n});\n"}, "uses test.describe.skip"},
		"test.describe.only":          {map[string]string{"tests/browser/a.spec.ts": "test.describe.only('x', () => {\n});\n"}, "uses test.describe.only"},
		"test.describe.serial.skip":   {map[string]string{"tests/browser/a.spec.ts": "test.describe.serial.skip('x', () => {\n});\n"}, "uses test.describe.serial.skip"},
		"test.describe.parallel.only": {map[string]string{"tests/browser/a.spec.ts": "test.describe.parallel.only('x', () => {\n});\n"}, "uses test.describe.parallel.only"},
		"test.describe.serial.only":   {map[string]string{"tests/browser/a.spec.ts": "test.describe.serial.only('x', () => {\n});\n"}, "uses test.describe.serial.only"},
		"a tag too far from its test": {map[string]string{
			"internal/scenarios/x_test.go": "// [docs/specs/a.md] SCENARIO: 1\n\n\n\n\n\n\nfunc TestX(t *testing.T) {\n}\n",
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

	twoGo := problemsOf(t, input(map[string]string{
		"internal/scenarios/a_test.go": tagged("docs/specs/a.md", "1", "TestA") + tagged("docs/specs/a.md", "1", "TestX") + tagged("docs/specs/a.md", "2", "TestB") + tagged("docs/specs/a.md", "3", "TestC"),
	}))
	if !strings.Contains(twoGo, "scenario 1 of docs/specs/a.md has 2 tests") {
		t.Errorf("two Go tests, one scenario: want duplicate failure, got %q", twoGo)
	}

	twoTS := problemsOf(t, input(map[string]string{
		"tests/browser/a.spec.ts": "// [docs/specs/browser_b.md] SCENARIO: 1\ntest('y', async () => {\n});\n",
	}))
	if !strings.Contains(twoTS, "scenario 1 of docs/specs/browser_b.md has 2 tests") {
		t.Errorf("two browser tests, one scenario: want duplicate failure, got %q", twoTS)
	}

	bootstrapOK := guardrails.CheckCoverage(guardrails.CoverageInput{
		Specs: map[string]string{"docs/specs/a.md": "#### Scenario 1: one\n"},
		Tests: map[string]string{"internal/bootstrap/old_test.go": tagged("docs/specs/a.md", "1", "TestBoot")},
	})
	if len(bootstrapOK.Problems) != 0 {
		t.Errorf("bootstrap tag: %v", bootstrapOK.Problems)
	}

	if got := problemsOf(t, input(map[string]string{"internal/x/a_test.go": "func TestX(t *testing.T) {\n}\n"})); got != "" {
		t.Errorf("an untagged unit test: %s", got)
	}
	if got := problemsOf(t, input(map[string]string{"internal/scenarios/actions_test.go": "func TestSweep(t *testing.T) {\n}\n"})); got != "" {
		t.Errorf("an untagged scenario sweep/regression test: %s", got)
	}
	if got := problemsOf(t, input(map[string]string{"tests/browser/layout.spec.ts": "test('x', async () => {\n});\n"})); got != "" {
		t.Errorf("an untagged layout check: %s", got)
	}
	ts := map[string]string{"tests/browser/a.spec.ts": "// [docs/specs/browser_b.md] SCENARIO: 1\ntest('x', async () => {\n});\n"}
	twoB := input(ts)
	delete(twoB.Tests, "tests/browser/b.spec.ts")
	if got := problemsOf(t, twoB); got != "" {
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
