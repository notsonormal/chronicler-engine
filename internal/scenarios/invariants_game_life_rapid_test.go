package scenarios_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
	"github.com/notsonormal/chronicler-engine/internal/wiring"
)

type lifeGate struct {
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (g *lifeGate) closeRelease() { g.once.Do(func() { close(g.release) }) }

type lifeGatedModel struct {
	base  ports.Model
	mu    sync.Mutex
	gates map[string][]*lifeGate
}

func newLifeGatedModel(base ports.Model) *lifeGatedModel {
	return &lifeGatedModel{base: base, gates: map[string][]*lifeGate{}}
}

func (m *lifeGatedModel) arm(kind string) (entered <-chan struct{}, release func()) {
	g := &lifeGate{entered: make(chan struct{}), release: make(chan struct{})}
	m.mu.Lock()
	m.gates[kind] = append(m.gates[kind], g)
	m.mu.Unlock()
	return g.entered, g.closeRelease
}

func (m *lifeGatedModel) Complete(ctx context.Context, req ports.ModelRequest) (ports.ModelReply, error) {
	kind := mock.KindOf(req)
	m.mu.Lock()
	var g *lifeGate
	if q := m.gates[kind]; len(q) > 0 {
		g = q[0]
		m.gates[kind] = q[1:]
	}
	m.mu.Unlock()
	if g != nil {
		close(g.entered)
		select {
		case <-g.release:
		case <-ctx.Done():
			return ports.ModelReply{}, ctx.Err()
		}
	}
	return m.base.Complete(ctx, req)
}

var lifeMutatingSteps = map[string]bool{
	observe.ActCreate:         true,
	observe.ActSwitch:         true,
	observe.ActDelete:         true,
	observe.ActReset:          true,
	observe.ActJobStart:       true,
	observe.ActJobReleaseSend: true,
	observe.ActJobCommit:      true,
	observe.ActSaveSettings:   true,
	observe.ActStop:           true,
}

// lifeRecorder verifies real ledger monotonicity on every Model 3 step and emits logical
// +1 revisions to match models/game_life/GameLife.tla.
type lifeRecorder struct {
	mu          sync.Mutex
	log         *tlc.Log
	lastRealRev uint32
	logicalRev  uint32
	counts      map[string]int
	err         error
	changed     chan struct{}
}

func newLifeRecorder(buf *bytes.Buffer) *lifeRecorder {
	return &lifeRecorder{
		log:     tlc.NewLog(buf),
		counts:  map[string]int{},
		changed: make(chan struct{}),
	}
}

func (r *lifeRecorder) start(startRev uint32, fields observe.Fields) {
	r.mu.Lock()
	r.lastRealRev = startRev
	r.logicalRev = 0
	r.log.Step(observe.ActStart, fields)
	r.mu.Unlock()
}

func (r *lifeRecorder) Step(step string, fields observe.Fields) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var realRev uint32
	switch v := fields[observe.FieldRev].(type) {
	case uint32:
		realRev = v
	case uint64:
		realRev = uint32(v)
	case int:
		realRev = uint32(v)
	default:
		if r.err == nil {
			r.err = fmt.Errorf("step %s missing numeric rev field: %#v", step, fields[observe.FieldRev])
		}
	}
	if r.err == nil {
		if lifeMutatingSteps[step] {
			if realRev <= r.lastRealRev {
				r.err = fmt.Errorf("mutating step %s did not advance rev (%d -> %d)", step, r.lastRealRev, realRev)
			} else {
				r.logicalRev++
				r.lastRealRev = realRev
			}
		} else if realRev != r.lastRealRev {
			r.err = fmt.Errorf("no-op step %s moved rev (%d -> %d)", step, r.lastRealRev, realRev)
		}
	}
	out := observe.Fields{}
	for k, v := range fields {
		out[k] = v
	}
	out[observe.FieldRev] = r.logicalRev
	r.log.Step(step, out)
	r.counts[step]++
	close(r.changed)
	r.changed = make(chan struct{})
}

func (r *lifeRecorder) count(step string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.counts[step]
}

func (r *lifeRecorder) waitCount(step string, want int) {
	for {
		r.mu.Lock()
		got := r.counts[step]
		ch := r.changed
		r.mu.Unlock()
		if got >= want {
			return
		}
		<-ch
	}
}

func (r *lifeRecorder) checkErr() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	return r.log.Err()
}

type lifeRig struct {
	handler http.Handler
	ledger  *revision.Ledger
	store   ports.Store
	games   *games.Service
	engine  jobspec.Engine
	model   *mock.Model
	gated   *lifeGatedModel
	rec     *lifeRecorder
	buf     *bytes.Buffer
}

func newLifeRig(dataDir string, buf *bytes.Buffer, initialGames int) (*lifeRig, error) {
	shipped := harness.SampleShipped()
	alwaysOnSeed(&shipped)
	clock := harness.NewClock()
	ledger := revision.New(nil)
	store, err := memstore.Open(ports.Options{
		Shipped:  shipped,
		OnCommit: ledger.BumpData,
		Clock:    clock.Now,
	})
	if err != nil {
		return nil, err
	}
	mdl := mock.New()
	gm := newLifeGatedModel(mdl)
	wired, err := wiring.Wire(store, wiring.Deps{
		Ledger:      ledger,
		Clock:       clock,
		Models:      func(settings.Connection) (ports.Model, error) { return gm, nil },
		StoryMemory: harness.NoMemory{},
		Assets:      fstest.MapFS{"index.html": {Data: []byte("<html></html>")}},
		DataDirs:    []string{dataDir},
	})
	if err != nil {
		return nil, err
	}
	for range initialGames {
		if _, err := wired.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"}); err != nil {
			wired.Engine.Close()
			return nil, err
		}
	}
	rec := newLifeRecorder(buf)
	gameNames := []string{"", "", ""}
	exists := []bool{false, false, false}
	active := ""
	for i := range initialGames {
		id := strconv.Itoa(i + 1)
		gameNames[i] = id
		exists[i] = true
		active = id
	}
	rec.start(ledger.Revision(), observe.Fields{
		observe.FieldGames:    gameNames,
		observe.FieldActive:   active,
		observe.FieldExists:   exists,
		observe.FieldBusy:     []bool{false, false, false},
		observe.FieldSendHeld: []bool{false, false, false},
	})
	wired.Engine.SetGameLifeObserver(rec)
	return &lifeRig{
		handler: wired.Handler, ledger: ledger, store: store, games: wired.Games, engine: wired.Engine,
		model: mdl, gated: gm, rec: rec, buf: buf,
	}, nil
}

func (r *lifeRig) post(path string, form url.Values, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	r.handler.ServeHTTP(rec, req)
	return rec
}

func (r *lifeRig) settingsForm(id string, displayName string) (url.Values, error) {
	gid, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, err
	}
	g, err := r.store.Game(context.Background(), ident.GameID(gid))
	if err != nil {
		return nil, err
	}
	form := url.Values{
		"display_name":          {displayName},
		"narrator_mode":         {string(g.Settings.NarratorMode)},
		"narrative_perspective": {string(g.Settings.Perspective)},
		"narrative_tense":       {string(g.Settings.Tense)},
		"system_preset_id":      {string(g.Settings.Presets.System)},
		"quantifier_preset_id":  {string(g.Settings.Presets.Quantifier)},
		"impersonate_preset_id": {string(g.Settings.Presets.Impersonate)},
		"options_preset_id":     {string(g.Settings.Presets.Options)},
		"authors_note":          {g.Settings.AuthorsNote},
	}
	if g.Settings.OptionsAlwaysOn {
		form.Set("options_always_on", "true")
	}
	return form, nil
}

func (r *lifeRig) createForm() (url.Values, error) {
	ctx := context.Background()
	w, err := r.store.World(ctx, "tower")
	if err != nil {
		return nil, err
	}
	cfg, err := r.store.Settings(ctx)
	if err != nil {
		return nil, err
	}
	bundle, _ := cfg.PresetsOf(w.NarratorMode)
	form := url.Values{
		"world_key":             {"tower"},
		"persona_key":           {"amy"},
		"narrator_mode":         {string(w.NarratorMode)},
		"narrative_perspective": {string(w.Perspective)},
		"narrative_tense":       {string(w.Tense)},
		"system_preset_id":      {string(bundle.System)},
		"quantifier_preset_id":  {string(bundle.Quantifier)},
		"impersonate_preset_id": {string(bundle.Impersonate)},
		"options_preset_id":     {string(bundle.Options)},
	}
	if w.OptionsAlwaysOn {
		form.Set("options_always_on", "true")
	}
	return form, nil
}

func TestLiveGameLifeTrace(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	lr, err := newLifeRig(t.TempDir(), &buf, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer lr.engine.Close()

	// Switch to Game 1 so both Game 1 (active) and Game 2 (saved) exist.
	if rec := lr.post("/games/1/switch", nil); rec.Code != 200 {
		t.Fatalf("switch 1 = %d %s", rec.Code, rec.Body)
	}
	// Reset recorder so Start reflects the two-Game baseline (1 active, 2 saved).
	buf.Reset()
	lr.rec.start(lr.ledger.Revision(), observe.Fields{
		observe.FieldGames:    []string{"1", "2", ""},
		observe.FieldActive:   "1",
		observe.FieldExists:   []bool{true, true, false},
		observe.FieldBusy:     []bool{false, false, false},
		observe.FieldSendHeld: []bool{false, false, false},
	})

	// 1. Start a held Job on Game 1 (blocked at narration, then at options).
	narrEntered, releaseNarr := lr.gated.arm("narration")
	optEntered, releaseOpt := lr.gated.arm("options")
	lr.model.Queue("options", mock.Reply{Text: `["look around","wait"]`})
	if rec := lr.post("/action", harness.Command("look")); rec.Code != 200 {
		releaseNarr()
		releaseOpt()
		t.Fatalf("action on 1 = %d %s", rec.Code, rec.Body)
	}
	<-narrEntered

	// 2. SaveSettings is refused while Send is held on Game 1.
	form1, err := lr.settingsForm("1", "Blocked Save")
	if err != nil {
		t.Fatal(err)
	}
	if rec := lr.post("/games/1/settings", form1); rec.Code != 409 || !strings.Contains(rec.Body.String(), "Still thinking...") {
		t.Fatalf("save while held = %d %s", rec.Code, rec.Body)
	}

	// 3. Switch to Game 2 (Job on 1 keeps running), then SwitchSame to Game 2.
	if rec := lr.post("/games/2/switch", nil); rec.Code != 200 {
		t.Fatalf("switch 2 = %d %s", rec.Code, rec.Body)
	}
	if rec := lr.post("/games/2/switch", nil); rec.Code != 200 {
		t.Fatalf("switch same 2 = %d %s", rec.Code, rec.Body)
	}

	// 4. Release narration on Game 1 so Send frees into the Options tail.
	wantRelease := lr.rec.count(observe.ActJobReleaseSend) + 1
	releaseNarr()
	<-optEntered
	lr.rec.waitCount(observe.ActJobReleaseSend, wantRelease)

	// 5. SaveSettings succeeds on non-active Game 1 during its tail.
	form1.Set("display_name", "Updated G1")
	if rec := lr.post("/games/1/settings", form1); rec.Code != 200 {
		t.Fatalf("save in tail = %d %s", rec.Code, rec.Body)
	}

	// 6. Delete non-active Game 1 while its tail holds it; late Options answer drops cleanly.
	wantDrop := lr.rec.count(observe.ActDropLate) + 1
	if rec := lr.post("/games/1/delete", nil); rec.Code != 200 {
		t.Fatalf("delete 1 = %d %s", rec.Code, rec.Body)
	}
	releaseOpt()
	lr.rec.waitCount(observe.ActDropLate, wantDrop)

	// 7. Deleting an unknown Game is idempotent; deleting active Game 2 is refused.
	if rec := lr.post("/games/99999/delete", nil); rec.Code != 200 {
		t.Fatalf("delete unknown = %d %s", rec.Code, rec.Body)
	}
	if rec := lr.post("/games/2/delete", nil, httpkit.GameRequestHeader, "2"); rec.Code != 400 || !strings.Contains(rec.Body.String(), "Cannot delete the active game") {
		t.Fatalf("delete active = %d %s", rec.Code, rec.Body)
	}

	// 8. Reset active Game 2 while a Job runs -> Game 3 becomes active, late answer drops as Game 3.
	narr2Entered, releaseNarr2 := lr.gated.arm("narration")
	if rec := lr.post("/action", harness.Command("step")); rec.Code != 200 {
		releaseNarr2()
		t.Fatalf("action on 2 = %d %s", rec.Code, rec.Body)
	}
	<-narr2Entered
	wantDrop = lr.rec.count(observe.ActDropLate) + 1
	resRec := lr.post("/reset", nil, httpkit.GameRequestHeader, "2")
	if resRec.Code != 200 || resRec.Header().Get(httpkit.GameAnswerHeader) != "3" || resRec.Header().Get(httpkit.RevisionHeader) == "" {
		releaseNarr2()
		t.Fatalf("reset 2 = %d X-Game=%q X-Revision=%q body=%s",
			resRec.Code, resRec.Header().Get(httpkit.GameAnswerHeader), resRec.Header().Get(httpkit.RevisionHeader), resRec.Body)
	}
	releaseNarr2()
	lr.rec.waitCount(observe.ActDropLate, wantDrop)

	// 9. Create Game 4, start a held Job on it, Stop it, and drop its late answer.
	cForm, err := lr.createForm()
	if err != nil {
		t.Fatal(err)
	}
	if rec := lr.post("/games", cForm); rec.Code != 200 {
		t.Fatalf("create 4 = %d %s", rec.Code, rec.Body)
	}
	narr4Entered, releaseNarr4 := lr.gated.arm("narration")
	if rec := lr.post("/action", harness.Command("wait")); rec.Code != 200 {
		releaseNarr4()
		t.Fatalf("action on 4 = %d %s", rec.Code, rec.Body)
	}
	<-narr4Entered
	wantDrop = lr.rec.count(observe.ActDropLate) + 1
	if rec := lr.post("/status/reset-busy", nil); rec.Code != 200 || rec.Body.String() != "reset" {
		releaseNarr4()
		t.Fatalf("stop 4 = %d %s", rec.Code, rec.Body)
	}
	releaseNarr4()
	lr.rec.waitCount(observe.ActDropLate, wantDrop)

	if err := lr.rec.checkErr(); err != nil {
		t.Fatalf("observer error: %v", err)
	}
	t.Run("TLC", func(t *testing.T) {
		gate.TLC(t)
		if err := tlc.CheckLog("game_life", "live", buf.Bytes()); err != nil {
			t.Fatal(err)
		}
	})
}

type heldJob struct {
	stage       string // "narration" or "options"
	releaseNarr func()
	releaseOpt  func()
}

func TestGameLifeRapid(t *testing.T) {
	t.Parallel()
	gate.FullRapidOrTLC(t)
	var mu sync.Mutex
	var batch bytes.Buffer
	var ops atomic.Int64

	t.Run("Sequences", func(t *testing.T) {
		dataDir := t.TempDir()
		rapid.Check(t, func(rt *rapid.T) {
			initial := rapid.IntRange(1, 2).Draw(rt, "initialGames")
			var local bytes.Buffer
			lr, err := newLifeRig(dataDir, &local, initial)
			if err != nil {
				rt.Fatal(err)
			}
			defer lr.engine.Close()

			slots := make(map[string]bool, 3)
			for i := 1; i <= initial; i++ {
				slots[strconv.Itoa(i)] = true
			}
			nextID := initial + 1
			active := strconv.Itoa(initial)
			held := map[string]*heldJob{}

			defer func() {
				for gid, hj := range held {
					wantCommit := lr.rec.count(observe.ActJobCommit) + 1
					if hj.stage == "narration" {
						hj.releaseNarr()
					} else {
						hj.releaseOpt()
					}
					lr.rec.waitCount(observe.ActJobCommit, wantCommit)
					delete(held, gid)
				}
				if err := lr.rec.checkErr(); err != nil {
					rt.Fatalf("observer error: %v", err)
				}
				if !rt.Failed() {
					mu.Lock()
					batch.Write(local.Bytes())
					mu.Unlock()
				}
			}()

			sortedIDs := func() []string {
				out := make([]string, 0, len(slots))
				for id := range slots {
					out = append(out, id)
				}
				slices.Sort(out)
				return out
			}
			nonActiveIDs := func() []string {
				var out []string
				for id := range slots {
					if id != active {
						out = append(out, id)
					}
				}
				slices.Sort(out)
				return out
			}

			steps := rapid.IntRange(8, 24).Draw(rt, "steps")
			for i := range steps {
				choice := rapid.SampledFrom([]string{
					"create",
					"switch",
					"delete_non_active",
					"delete_active",
					"delete_unknown",
					"reset",
					"save_settings",
					"start_job",
					"release_tail",
					"finish_job",
					"stop",
				}).Draw(rt, fmt.Sprintf("step-%d", i))

				switch choice {
				case "create":
					if len(slots) >= 3 {
						continue
					}
					form, err := lr.createForm()
					if err != nil {
						rt.Fatal(err)
					}
					rec := lr.post("/games", form)
					if rec.Code != 200 {
						rt.Fatalf("POST /games = %d: %s", rec.Code, rec.Body)
					}
					id := strconv.Itoa(nextID)
					nextID++
					slots[id] = true
					active = id
					ops.Add(1)

				case "switch":
					ids := sortedIDs()
					target := rapid.SampledFrom(ids).Draw(rt, "switchTarget")
					rec := lr.post("/games/"+target+"/switch", nil)
					if rec.Code != 200 {
						rt.Fatalf("switch %s = %d: %s", target, rec.Code, rec.Body)
					}
					active = target
					ops.Add(1)

				case "delete_non_active":
					others := nonActiveIDs()
					if len(others) == 0 {
						continue
					}
					target := rapid.SampledFrom(others).Draw(rt, "deleteTarget")
					hj := held[target]
					wantDrop := lr.rec.count(observe.ActDropLate)
					rec := lr.post("/games/"+target+"/delete", nil, httpkit.GameRequestHeader, active)
					if rec.Code != 200 {
						rt.Fatalf("delete %s = %d: %s", target, rec.Code, rec.Body)
					}
					delete(slots, target)
					if hj != nil {
						delete(held, target)
						if hj.stage == "narration" {
							hj.releaseNarr()
						} else {
							hj.releaseOpt()
						}
						lr.rec.waitCount(observe.ActDropLate, wantDrop+1)
					}
					ops.Add(1)

				case "delete_active":
					rec := lr.post("/games/"+active+"/delete", nil, httpkit.GameRequestHeader, active)
					if rec.Code != 400 || !strings.Contains(rec.Body.String(), "Cannot delete the active game") {
						rt.Fatalf("delete active %s = %d: %s", active, rec.Code, rec.Body)
					}
					ops.Add(1)

				case "delete_unknown":
					rec := lr.post("/games/99999/delete", nil)
					if rec.Code != 200 {
						rt.Fatalf("delete unknown = %d: %s", rec.Code, rec.Body)
					}
					ops.Add(1)

				case "reset":
					hj := held[active]
					wantDrop := lr.rec.count(observe.ActDropLate)
					rec := lr.post("/reset", nil, httpkit.GameRequestHeader, active)
					newID := strconv.Itoa(nextID)
					if rec.Code != 200 || rec.Header().Get(httpkit.GameAnswerHeader) != newID {
						rt.Fatalf("reset %s = %d X-Game=%q want %q body=%s", active, rec.Code, rec.Header().Get(httpkit.GameAnswerHeader), newID, rec.Body)
					}
					oldActive := active
					delete(slots, oldActive)
					slots[newID] = true
					nextID++
					active = newID
					if hj != nil {
						delete(held, oldActive)
						if hj.stage == "narration" {
							hj.releaseNarr()
						} else {
							hj.releaseOpt()
						}
						lr.rec.waitCount(observe.ActDropLate, wantDrop+1)
					}
					ops.Add(1)

				case "save_settings":
					ids := sortedIDs()
					target := rapid.SampledFrom(ids).Draw(rt, "saveTarget")
					name := fmt.Sprintf("Saved-%d", i)
					form, err := lr.settingsForm(target, name)
					if err != nil {
						rt.Fatal(err)
					}
					hj := held[target]
					sendHeld := hj != nil && hj.stage == "narration"
					rec := lr.post("/games/"+target+"/settings", form)
					if sendHeld {
						if rec.Code != 409 || !strings.Contains(rec.Body.String(), "Still thinking...") {
							rt.Fatalf("save %s while sendHeld = %d: %s", target, rec.Code, rec.Body)
						}
					} else {
						if rec.Code != 200 {
							rt.Fatalf("save %s when send free = %d: %s", target, rec.Code, rec.Body)
						}
						gid, _ := strconv.ParseInt(target, 10, 64)
						g, err := lr.store.Game(context.Background(), ident.GameID(gid))
						if err != nil || g.DisplayName != name {
							rt.Fatalf("saved game %s name = %q err=%v, want %q", target, g.DisplayName, err, name)
						}
					}
					ops.Add(1)

				case "start_job":
					if held[active] != nil {
						continue
					}
					narrEntered, releaseNarr := lr.gated.arm("narration")
					lr.model.Queue("options", mock.Reply{Text: `["look around","wait"]`})
					rec := lr.post("/action", harness.Command("look"))
					if rec.Code != 200 {
						releaseNarr()
						rt.Fatalf("action on %s = %d: %s", active, rec.Code, rec.Body)
					}
					<-narrEntered
					held[active] = &heldJob{stage: "narration", releaseNarr: releaseNarr}
					ops.Add(1)

				case "release_tail":
					hj := held[active]
					if hj == nil || hj.stage != "narration" {
						continue
					}
					optEntered, releaseOpt := lr.gated.arm("options")
					wantRelease := lr.rec.count(observe.ActJobReleaseSend) + 1
					hj.stage = "options"
					hj.releaseOpt = releaseOpt
					hj.releaseNarr()
					<-optEntered
					lr.rec.waitCount(observe.ActJobReleaseSend, wantRelease)
					ops.Add(1)

				case "finish_job":
					hj := held[active]
					if hj == nil {
						continue
					}
					wantCommit := lr.rec.count(observe.ActJobCommit) + 1
					if hj.stage == "narration" {
						hj.releaseNarr()
					} else {
						hj.releaseOpt()
					}
					delete(held, active)
					lr.rec.waitCount(observe.ActJobCommit, wantCommit)
					ops.Add(1)

				case "stop":
					hj := held[active]
					if hj == nil {
						continue
					}
					wantDrop := lr.rec.count(observe.ActDropLate) + 1
					rec := lr.post("/status/reset-busy", nil, httpkit.GameRequestHeader, active)
					if rec.Code != 200 || rec.Body.String() != "reset" {
						rt.Fatalf("stop %s = %d: %s", active, rec.Code, rec.Body)
					}
					delete(held, active)
					if hj.stage == "narration" {
						hj.releaseNarr()
					} else {
						hj.releaseOpt()
					}
					lr.rec.waitCount(observe.ActDropLate, wantDrop)
					ops.Add(1)
				}
			}
		})
	})

	t.Run("Progress", func(t *testing.T) {
		if ops.Load() == 0 {
			t.Fatal("rapid ran zero operations")
		}
	})

	t.Run("TLC", func(t *testing.T) {
		gate.TLC(t)
		mu.Lock()
		data := bytes.Clone(batch.Bytes())
		mu.Unlock()
		if len(data) == 0 {
			t.Fatal("empty rapid trace buffer")
		}
		if err := tlc.CheckLog("game_life", "rapid", data); err != nil {
			t.Fatal(err)
		}
	})
}
