package guardrails_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func TestTheNolintRuleRefusesEverySpellingThatHidesVet(t *testing.T) {
	t.Parallel()
	for comment, refused := range map[string]bool{
		"//nolint:govet // why":            true,
		"////nolint:govet // why":          true,
		"//nolint: GoVet // why":           true,
		"//nolint:errcheck, govet // why":  true,
		"//nolint:govet,all // why":        true,
		"//nolint:all // why":              true,
		"//nolint:nilerr // why":           false,
		"//nolint:nilerr // govet is fine": false,
		"// no nolint:govet here":          false,
	} {
		problems, err := guardrails.CheckNolint("internal/a/a.go", []byte("package a\n\nvar X int "+comment+"\n"))
		if err != nil {
			t.Fatal(err)
		}
		if (len(problems) > 0) != refused {
			t.Errorf("%q: problems %v, want refused %v", comment, problems, refused)
		}
	}
}
