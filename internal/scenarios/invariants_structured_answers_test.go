package scenarios_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func TestTheSchemaCountsAgainstTheContextWindow(t *testing.T) {
	t.Parallel()
	roomForTheAnswer := func(structured bool) int {
		a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
			for i := range s.DefaultSettings.Connections {
				s.DefaultSettings.Connections[i].MaxContextTokens = 4096
				s.DefaultSettings.Connections[i].StructuredAnswers = structured
			}
		}))
		a.Run("look")
		for _, req := range a.Model.Requests() {
			if req.Purpose == "quantifier" {
				return req.MaxTokens
			}
		}
		t.Fatal("the Quantifier was not asked")
		return 0
	}
	if on, off := roomForTheAnswer(true), roomForTheAnswer(false); on >= off {
		t.Fatalf("room for the answer: %d with a schema, %d without", on, off)
	}
}
