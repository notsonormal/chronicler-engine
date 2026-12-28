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

// TestProductionD1Trace drives the full production HTTP -> jobs.Engine -> jobsteps -> memstore
// path and validates the recorded NDJSON trace against models/d1/Trace.tla.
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
	if err := a.Store.SetActiveGame(ctx, g1); err != nil {
		t.Fatal(err)
	}
	game1, err := a.Store.Game(ctx, g1)
	if err != nil {
		t.Fatal(err)
	}
	game2, err := a.Store.Game(ctx, g2)
	if err != nil {
		t.Fatal(err)
	}
	rec.start(observe.Fields{
		jobspec.FieldGames:   []string{g1.String(), g2.String()},
		jobspec.FieldActive:  g1.String(),
		jobspec.FieldToggles: []bool{game1.Settings.OptionsAlwaysOn, game2.Settings.OptionsAlwaysOn},
	})

	// 1. Normal Action through POST /action.
	a.Model.Queue("narration", mock.Reply{Text: "The wind crosses the roof."})
	rec.harnessStep(jobspec.ActTyping, observe.Fields{jobspec.FieldGame: g1.String()})
	a.Act("look around")
	a.Done()

	rows := a.Rows()
	lastID := strconv.FormatInt(int64(rows[len(rows)-1].ID), 10)

	// 2. Retry the last Narration and switch back to the first Swipe.
	a.Model.Queue("narration", mock.Reply{Text: "A crow circles the parapet."})
	if res := a.Post("/swipe/new", url.Values{"message": {lastID}}); res.Code != 200 {
		t.Fatalf("POST /swipe/new = %d %s", res.Code, res.Body)
	}
	a.Done()
	if res := a.Post("/message/"+lastID+"/swipe/0", url.Values{}); res.Code != 200 {
		t.Fatalf("POST /message/%s/swipe/0 = %d %s", lastID, res.Code, res.Body)
	}

	// 3. Stop a held Action and wait for its late answer to be dropped.
	rec.harnessStep(jobspec.ActTyping, observe.Fields{jobspec.FieldGame: g1.String()})
	release := a.Held("listen", mock.Reply{Text: "Too late."})
	if res := a.Post("/status/reset-busy", url.Values{}); res.Code != 200 || res.Body.String() != "reset" {
		release()
		t.Fatalf("POST /status/reset-busy = %d %q", res.Code, res.Body)
	}
	release()
	a.WaitLate(1)

	// 4. Draft rewrite and promote the Draft into a new Swipe.
	a.Model.Queue("narration", mock.Reply{Text: "Wind sweeps the roof."})
	if res := a.Post("/rewrite", url.Values{"message": {lastID}, "request": {"Make it shorter."}}); res.Code != 200 {
		t.Fatalf("POST /rewrite = %d %s", res.Code, res.Body)
	}
	a.Done()
	chats, err := a.Store.RewriteChats(ctx, g1)
	if err != nil {
		t.Fatal(err)
	}
	chat := chats[rows[len(rows)-1].ID]
	if len(chat.Requests) == 0 || len(chat.Requests[0].Drafts) == 0 {
		t.Fatalf("expected rewrite draft on message %s, got %+v", lastID, chat)
	}
	draftID := strconv.FormatInt(int64(chat.Requests[0].Drafts[0].ID), 10)
	if res := a.Post("/rewrite/use", url.Values{"message": {lastID}, "draft": {draftID}}); res.Code != 200 {
		t.Fatalf("POST /rewrite/use = %d %s", res.Code, res.Body)
	}
	a.Done()

	// 5. On-demand Options through POST /action /options.
	a.Model.Queue("options", mock.Reply{Text: "<Suggestion>Climb down</Suggestion>"})
	rec.harnessStep(jobspec.ActTyping, observe.Fields{jobspec.FieldGame: g1.String()})
	a.Act("/options")
	a.Done()

	// 6. Autoplay for one cycle through POST /autoplay.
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
