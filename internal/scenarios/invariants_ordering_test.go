package scenarios_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/screen.md] SCENARIO: 37
//
// The screen takes its stamp before it reads, so a change that lands while it renders is
// newer than the stamp and the browser asks again. A stamp taken after the render would hide
// that change.
func TestTheScreenStampIsTakenBeforeTheDataIsRead(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	before := a.Ledger.Stamp()
	pause := a.Faults.PauseNext("Story")
	answer := make(chan *httptest.ResponseRecorder, 1)
	go func() { answer <- a.Get("/screen?parts=story-log") }()
	<-pause.Entered()
	a.Ledger.BumpData()
	pause.Release()
	rec := <-answer
	if got := rec.Header().Get("X-Revision"); got != before {
		t.Fatalf("X-Revision %q, want the stamp from before the read, %q", got, before)
	}
}

func TestTheStoryLogNeverShowsBothPendingAndSavedAction(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	qGate, quantifying := make(chan struct{}), make(chan struct{})
	a.Model.Queue("quantifier", mock.Reply{Text: "{}", Gate: qGate, Started: quantifying})
	release := a.Held("open the door", mock.Reply{Text: "It opens."})

	beforeSave := a.Screen("story-log")
	if shownPending, shownSaved := strings.Contains(beforeSave, `data-pending="input"`), strings.Contains(beforeSave, `data-raw-text="open the door"`); !shownPending || shownSaved {
		t.Fatalf("before save: pending %v, saved %v\n%s", shownPending, shownSaved, beforeSave)
	}

	release()
	<-quantifying
	afterSave := a.Screen("story-log")
	if shownPending, shownSaved := strings.Contains(afterSave, `data-pending="input"`), strings.Contains(afterSave, `data-raw-text="open the door"`); shownPending || !shownSaved {
		t.Fatalf("after save: pending %v, saved %v\n%s", shownPending, shownSaved, afterSave)
	}
	close(qGate)
	a.Done()
}
