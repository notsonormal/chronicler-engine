package scenarios_test

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"strconv"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

type d1Recorder struct {
	mu      sync.Mutex
	started bool
	log     *tlc.Log
	counts  map[string]int
	err     error
	changed chan struct{}
}

func newD1Recorder(buf *bytes.Buffer) *d1Recorder {
	return &d1Recorder{
		log:     tlc.NewLog(buf),
		counts:  map[string]int{},
		changed: make(chan struct{}),
	}
}

func (r *d1Recorder) start(fields observe.Fields) {
	r.mu.Lock()
	r.started = true
	r.log.Step(jobspec.ActStart, fields)
	r.mu.Unlock()
}

func (r *d1Recorder) harnessStep(name string, fields observe.Fields) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.started && r.err == nil {
		r.err = fmt.Errorf("harness step %s emitted before Start", name)
	}
	r.log.Step(name, fields)
}

func (r *d1Recorder) Step(name string, fields observe.Fields) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.started && r.err == nil {
		r.err = fmt.Errorf("engine step %s emitted before Start", name)
	}
	r.log.Step(name, fields)
	r.counts[name]++
	close(r.changed)
	r.changed = make(chan struct{})
}

func (r *d1Recorder) waitCount(name string, want int) {
	for {
		r.mu.Lock()
		got := r.counts[name]
		ch := r.changed
		r.mu.Unlock()
		if got >= want {
			return
		}
		<-ch
	}
}

func (r *d1Recorder) checkErr() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	return r.log.Err()
}

func TestProductionD1Trace(t *testing.T) {
	t.Parallel()
	gate.TLC(t)

	ctx := context.Background()
	var buf bytes.Buffer
	rec := newD1Recorder(&buf)
	a := harness.New(t, harness.WithObserver(rec))

	g1 := a.Game
	g2, err := a.Games.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Store.SetInitialGame(ctx, g1); err != nil {
		t.Fatal(err)
	}
	form1, ok1, err := a.Reader.GameSettingsForm(ctx, g1)
	if err != nil || !ok1 {
		t.Fatalf("GameSettingsForm(%d): ok=%v err=%v", g1, ok1, err)
	}
	form2, ok2, err := a.Reader.GameSettingsForm(ctx, g2)
	if err != nil || !ok2 {
		t.Fatalf("GameSettingsForm(%d): ok=%v err=%v", g2, ok2, err)
	}
	rec.start(observe.Fields{
		jobspec.FieldGames:   []string{g1.String(), g2.String()},
		jobspec.FieldActive:  g1.String(),
		jobspec.FieldToggles: []bool{form1.OptionsAlwaysOn, form2.OptionsAlwaysOn},
	})

	a.Model.Queue("narration", mock.Reply{Text: "The wind crosses the roof."})
	rec.harnessStep(jobspec.ActTyping, observe.Fields{jobspec.FieldGame: g1.String()})
	a.Act("look around")
	a.Done()

	rows := a.Rows()
	lastID := strconv.FormatInt(int64(rows[len(rows)-1].ID), 10)

	a.Model.Queue("narration", mock.Reply{Text: "A crow circles the parapet."})
	if res := a.Post("/swipe/new", url.Values{"message": {lastID}}); res.Code != 200 {
		t.Fatalf("POST /swipe/new = %d %s", res.Code, res.Body)
	}
	a.Done()
	if res := a.Post("/message/"+lastID+"/swipe/0", url.Values{}); res.Code != 200 {
		t.Fatalf("POST /message/%s/swipe/0 = %d %s", lastID, res.Code, res.Body)
	}

	rec.harnessStep(jobspec.ActTyping, observe.Fields{jobspec.FieldGame: g1.String()})
	release := a.Held("listen", mock.Reply{Text: "Too late."})
	if res := a.Post("/status/reset-busy", url.Values{}); res.Code != 200 || res.Body.String() != "reset" {
		release()
		t.Fatalf("POST /status/reset-busy = %d %q", res.Code, res.Body)
	}
	release()
	a.WaitLate(1)

	a.Model.Queue("narration", mock.Reply{Text: "Wind sweeps the roof."})
	if res := a.Post("/rewrite", url.Values{"message": {lastID}, "request": {"Make it shorter."}}); res.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", res.Code, res.Body)
	}
	a.Done()
	panel, err := a.Reader.RewritePanel(ctx, g1, rows[len(rows)-1].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(panel.Requests) == 0 || panel.Requests[0].Draft == nil {
		t.Fatalf("expected rewrite draft on message %s, got %+v", lastID, panel)
	}
	draftID := strconv.FormatInt(int64(panel.Requests[0].Draft.ID), 10)
	if res := a.Post("/rewrite/use", url.Values{"message": {lastID}, "draft": {draftID}}); res.Code != 200 {
		t.Fatalf("POST /rewrite/use = %d %s", res.Code, res.Body)
	}
	a.Done()

	a.Model.Queue("options", mock.Reply{Text: "<Option>Climb down</Option>"})
	rec.harnessStep(jobspec.ActTyping, observe.Fields{jobspec.FieldGame: g1.String()})
	a.Act("/options")
	a.Done()

	a.Model.Queue("narration", mock.Reply{Text: "You descend the stairs."})
	if res := a.Post("/autoplay", url.Values{"cycles": {"1"}}); res.Code != 200 {
		t.Fatalf("POST /autoplay = %d %s", res.Code, res.Body)
	}
	rec.waitCount(jobspec.ActRunRelease, 1)
	a.Done()

	if err := rec.checkErr(); err != nil {
		t.Fatalf("recorder error: %v", err)
	}
	var batch tlc.Batch
	batch.Add("production-d1", buf.Bytes())
	refusals, err := batch.Check("d1-prod")
	if err != nil {
		t.Fatal(err)
	}
	if len(refusals) > 0 {
		t.Fatalf("TLC refused production D1 trace:\n%v\ntrace:\n%s", refusals, buf.String())
	}
}
