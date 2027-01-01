package worldeditor_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestAMeetingConditionSaysHowOften(t *testing.T) {
	t.Parallel()
	if got := worldeditor.ComparisonText(world.OperatorEq, "2 times"); got != "2 times" {
		t.Fatalf("ComparisonText Eq = %q", got)
	}
	if got := worldeditor.ComparisonText(world.OperatorLt, "2 times"); got != "fewer than 2 times" {
		t.Fatalf("ComparisonText Lt = %q", got)
	}
	if got := worldeditor.ComparisonText(world.OperatorGte, "1 time"); got != "at least 1 time" {
		t.Fatalf("ComparisonText Gte = %q", got)
	}
}
