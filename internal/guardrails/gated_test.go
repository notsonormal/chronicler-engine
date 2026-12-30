package guardrails_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func goFile(path, source string) guardrails.GoFile {
	return guardrails.GoFile{Path: path, Source: []byte(source)}
}

const gateImport = `import "github.com/notsonormal/chronicler-engine/internal/testkit/gate"`

func TestFindGatedFindsTheGateCallInTheBodyOfATest(t *testing.T) {
	t.Parallel()
	files := []guardrails.GoFile{
		goFile("internal/app/a_test.go", `package app
import "testing"
`+gateImport+`
import suite "github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
func TestDirect(t *testing.T) { gate.TLC(t) }
func TestInASubtest(t *testing.T) { t.Run("x", func(t *testing.T) { gate.FullRapid(t) }) }
func TestEither(t *testing.T) { gate.FullRapidOrTLC(t) }
func TestPassedToAHelper(t *testing.T) { suite.Run(t, gate.TLC) }
func TestSkipMessageOnly(t *testing.T) { t.Skip("runs with CHRONICLER_TLC=1") }
func TestPlain(t *testing.T) { t.Run("x", func(t *testing.T) {}) }
func helperNotATest(t *testing.T) { gate.TLC(t) }
`),
		goFile("internal/other/b_test.go", `package other
import "testing"
`+gateImport+`
func TestDirect(t *testing.T) { gate.FullRapid(t) }
`),
	}
	got, err := guardrails.FindGated(files)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"TestDirect", "TestEither", "TestPassedToAHelper"}; !slices.Equal(guardrails.GatedNames(got[guardrails.GateTLC]), want) {
		t.Errorf("tlc: %v, want %v", got[guardrails.GateTLC], want)
	}
	if want := []string{"TestDirect", "TestEither", "TestInASubtest"}; !slices.Equal(guardrails.GatedNames(got[guardrails.GateRapid]), want) {
		t.Errorf("rapid: %v, want %v", got[guardrails.GateRapid], want)
	}
	if want := []string{"internal/app"}; !slices.Equal(guardrails.GatedPackages(got[guardrails.GateTLC]), want) {
		t.Errorf("tlc packages: %v, want %v", guardrails.GatedPackages(got[guardrails.GateTLC]), want)
	}
	if want := []string{"internal/app", "internal/other"}; !slices.Equal(guardrails.GatedPackages(got[guardrails.GateRapid]), want) {
		t.Errorf("rapid packages: %v, want %v", guardrails.GatedPackages(got[guardrails.GateRapid]), want)
	}
}

func TestTheNoRaceTestIsSplitOffTheRapidTests(t *testing.T) {
	t.Parallel()
	tests := []guardrails.GatedTest{{Name: "TestRapid", Package: "internal/a"}, {Name: "TestOther", Package: "internal/b"}}
	if got := guardrails.GatedNames(guardrails.OnlyNoRace(tests)); !slices.Equal(got, []string{"TestRapid"}) {
		t.Errorf("no race: %v", got)
	}
	if got := guardrails.GatedNames(guardrails.WithoutNoRace(tests)); !slices.Equal(got, []string{"TestOther"}) {
		t.Errorf("race: %v", got)
	}
}

func TestCheckGateUseFailsOnEveryOtherUse(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, path, source string
		want               bool
	}{
		{"a call in a test", "internal/x/a_test.go", "package x\nimport \"testing\"\n" + gateImport + "\nfunc TestA(t *testing.T) { gate.TLC(t) }\n", false},
		{"a call under another name", "internal/x/a_test.go", "package x\nimport \"testing\"\nimport g \"github.com/notsonormal/chronicler-engine/internal/testkit/gate\"\nfunc TestA(t *testing.T) { g.TLC(t) }\n", false},
		{"a constant that holds the variable", "internal/x/a_test.go", "package x\nimport \"os\"\nconst myEnv = \"CHRONICLER_TLC\"\nfunc TestA() { _ = os.Getenv(myEnv) }\n", true},
		{"a read in a test", "internal/x/a_test.go", "package x\nimport \"os\"\nfunc TestA() { _ = os.Getenv(\"CHRONICLER_FULL_RAPID\") }\n", true},
		{"a read in a package variable", "internal/x/a_test.go", "package x\nimport \"os\"\nvar on = os.Getenv(\"CHRONICLER_FULL_RAPID\") == \"1\"\n", true},
		{"a method that calls the gate", "internal/x/a_test.go", "package x\nimport \"testing\"\n" + gateImport + "\ntype s struct{}\nfunc (s) skip(t *testing.T) { gate.TLC(t) }\nfunc TestA(t *testing.T) { s{}.skip(t) }\n", true},
		{"a helper that calls the gate", "internal/x/a_test.go", "package x\nimport \"testing\"\n" + gateImport + "\nfunc skip(t *testing.T) { gate.TLC(t) }\nfunc TestA(t *testing.T) { skip(t) }\n", true},
		{"a package variable that holds the gate", "internal/x/a_test.go", "package x\n" + gateImport + "\nvar on = gate.TLC\n", true},
		{"a call in a file that is not a test", "internal/x/a.go", "package x\nimport \"testing\"\n" + gateImport + "\nfunc Skip(t *testing.T) { gate.TLC(t) }\n", true},
		{"a dot import", "internal/x/a_test.go", "package x\nimport . \"github.com/notsonormal/chronicler-engine/internal/testkit/gate\"\nvar _ = 1\n", true},
		{"the removed helper of tlc", "internal/x/a_test.go", "package x\nimport \"github.com/notsonormal/chronicler-engine/internal/testkit/tlc\"\nvar on = tlc.Enabled\n", true},
		{"the removed helper of memstore", "internal/x/a_test.go", "package x\nimport \"github.com/notsonormal/chronicler-engine/internal/testkit/memstore\"\nfunc TestA() { _ = memstore.FullRapidEnabled() }\n", true},
		{"the package gate itself", "internal/testkit/gate/gate.go", "package gate\nimport \"os\"\nfunc TLC() bool { return os.Getenv(\"CHRONICLER_TLC\") == \"1\" }\n", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := guardrails.CheckGateUse([]guardrails.GoFile{goFile(tc.path, tc.source)})
			if err != nil {
				t.Fatal(err)
			}
			if (len(got) > 0) != tc.want {
				t.Fatalf("problems %v, want a problem: %v", got, tc.want)
			}
		})
	}
}

func TestEveryGatedTestRunsInTheGate(t *testing.T) {
	t.Parallel()
	repo, files := repoFiles(t)
	found, err := guardrails.FindGated(files)
	if err != nil {
		t.Fatal(err)
	}
	problems, err := guardrails.CheckGateUse(files)
	if err != nil {
		t.Fatal(err)
	}
	// These tests reach their gate in a few ways (a subtest, a function that is passed to a
	// helper, two gates at once), so they pin that each way is found.
	for gate, names := range map[guardrails.Gate][]string{
		guardrails.GateTLC:   {"TestDraftStopAtEachModelCallTraceValid", "TestEditLastNarrationClearsDockBeforeAutoplayTraceValid", "TestAutoplayTraceValid", "TestEngine", "TestGameLifeRapid", "TestTheCommittedModelLogs"},
		guardrails.GateRapid: {"TestRapidRewriteDraftLifecycle", "TestRapidAutoplayLifecycle", guardrails.NoRaceTest, "TestScreenSyncRapid"},
	} {
		for _, name := range names {
			if !slices.Contains(guardrails.GatedNames(found[gate]), name) {
				problems = append(problems, name+" is not found as a test of the "+string(gate)+" gate")
			}
		}
	}
	if !slices.Contains(found[guardrails.GateRapid], guardrails.GatedTest{Name: guardrails.NoRaceTest, Package: "internal/adapters/storage/sqlite"}) {
		problems = append(problems, guardrails.NoRaceTest+" of internal/adapters/storage/sqlite is not found: it is the one test that runs without -race")
	}
	script, err := os.ReadFile(filepath.Join(repo.Root, "scripts", "gate.py"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(script)
	for _, want := range []string{`gated("tlc")`, `gated("rapid")`, `gated("rapid-norace")`, "scripts/gated_tests.go"} {
		if !strings.Contains(text, want) {
			problems = append(problems, "scripts/gate.py does not use the discovery: it lacks "+want)
		}
	}
	for _, fn := range []string{"traces", "rapid_suites"} {
		body := pythonFunction(text, fn)
		if !strings.Contains(body, `"go", "test"`) {
			problems = append(problems, "scripts/gate.py: "+fn+" runs no go test")
		}
		for _, line := range strings.Split(body, "\n") {
			if strings.Contains(line, `"go", "test"`) && !strings.Contains(line, `"-run", gated_run`) {
				problems = append(problems, "scripts/gate.py: "+fn+" has a go test that does not take its tests from gated_run: "+strings.TrimSpace(line))
			}
		}
	}
	race := true
	for _, line := range strings.Split(pythonFunction(text, "rapid_suites"), "\n") {
		switch {
		case strings.Contains(line, `gated("rapid-norace")`):
			race = false
		case strings.Contains(line, `"go", "test"`) && strings.Contains(line, `"-race"`) != race:
			problems = append(problems, "scripts/gate.py: the -race flag of this line does not match its step: "+strings.TrimSpace(line))
		}
	}
	fail(t, problems)
}

func pythonFunction(script, name string) string {
	_, rest, found := strings.Cut(script, "\ndef "+name+"(")
	if !found {
		return ""
	}
	var lines []string
	for _, line := range strings.Split(rest, "\n") {
		if len(lines) > 0 && line != "" && line[0] != ' ' && line[0] != '\t' && line[0] != '#' {
			break
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// Lock order: gate_slot wraps browser_slot, never the reverse, so the two cannot deadlock.
func TestTheGateTakesTheGateSlotAndTheEditLoopDoesNot(t *testing.T) {
	t.Parallel()
	repo, _ := repoFiles(t)
	read := func(rel string) string {
		raw, err := os.ReadFile(filepath.Join(repo.Root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	var problems []string
	script := read("scripts/gate.py")
	if !strings.Contains(pythonFunction(script, "_run_merge_gate"), "gate_slot.SLOT.hold") {
		problems = append(problems, "the merge gate does not run inside the gate slot")
	}
	if strings.Contains(pythonFunction(script, "_everyday_steps"), "gate_slot") {
		problems = append(problems, "the everyday gate takes the gate slot")
	}
	for _, free := range []string{"scripts/changed.py", "tests/browser/run.py"} {
		if strings.Contains(read(free), "gate_slot") {
			problems = append(problems, free+" takes the gate slot")
		}
	}
	if strings.Contains(read("scripts/browser_slot.py"), "gate_slot") {
		problems = append(problems, "scripts/browser_slot.py takes the gate slot while it holds the browser slot")
	}
	fail(t, problems)
}
