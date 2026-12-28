package scenarios_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func TestEditAndUseDraftOnOpeningPreserveStartPremise(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds[0].Scenarios[0].Text = "Original opening."
		s.Worlds[0].Scenarios[0].StartPremise = "Secret starting premise for {{user}}."
	}))
	open := a.Rows()[0]

	if rec := a.Post(fmt.Sprintf("/history/%d", open.ID), url.Values{"text": {"Edited opening."}}); rec.Code != 200 {
		t.Fatalf("POST /history/%d = %d %s", open.ID, rec.Code, rec.Body)
	}
	a.Model.Queue("narration", mock.Reply{Text: "Drafted opening."})
	postRewriteOK(t, a, open.ID, "Make it shorter.")

	reqs := a.RequestTexts("narration")
	if len(reqs) != 1 || !strings.Contains(reqs[0], "Secret starting premise for") {
		t.Fatalf("opening rewrite draft prompt missing StartPremise: %v", reqs)
	}

	draftID := firstDraftID(t, a, open.ID)
	postUseDraftOK(t, a, open.ID, draftID)

	a.Act("look")
	a.Done()
	reqs = a.RequestTexts("narration")
	if len(reqs) != 2 || !strings.Contains(reqs[1], "Secret starting premise for") {
		t.Fatalf("follow-up narration after opening DraftUse missing StartPremise: %v", reqs)
	}
}
