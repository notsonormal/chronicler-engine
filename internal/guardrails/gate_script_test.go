package guardrails_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheGateRunsCheapChecksBeforeTheSlotAndSplitsTheSteps(t *testing.T) {
	t.Parallel()
	repo, _ := repoFiles(t)
	raw, err := os.ReadFile(filepath.Join(repo.Root, "scripts", "gate.py"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	var problems []string
	pre := pythonFunction(text, "_pre_slot_checks")
	for _, want := range []string{"shutil.which", "scripts/public_check.py", "_format_check"} {
		if !strings.Contains(pre, want) {
			problems = append(problems, "_pre_slot_checks does not contain "+want)
		}
	}
	main := pythonFunction(text, "main")
	preAt := strings.Index(main, "_pre_slot_checks(")
	mergeAt := strings.Index(main, "_run_merge_gate(")
	if preAt == -1 || mergeAt == -1 || preAt > mergeAt {
		problems = append(problems, "main does not run the cheap checks before the merge gate")
	}
	if !strings.Contains(pythonFunction(text, "_lint"), "--allow-parallel-runners") {
		problems = append(problems, "the lint step does not allow parallel runners")
	}
	if strings.Contains(pythonFunction(text, "_everyday_steps"), "trim_go_cache") {
		problems = append(problems, "the everyday gate trims the Go build cache")
	}
	if !strings.Contains(pythonFunction(text, "_merge_steps"), "trim_go_cache") {
		problems = append(problems, "the merge gate does not trim the Go build cache")
	}
	if !strings.Contains(main, "left out") || !strings.Contains(main, "--merge") {
		problems = append(problems, "the everyday gate does not name what it left out and how to run it")
	}
	fail(t, problems)
}
