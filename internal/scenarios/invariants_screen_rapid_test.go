package scenarios_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
	"github.com/notsonormal/chronicler-engine/internal/wiring"
)

type gatedCall struct {
	entered chan struct{}
	release chan struct{}
}

type gatedModel struct {
	base  ports.Model
	mu    sync.Mutex
	gates []*gatedCall
}

func (m *gatedModel) armGate() (entered <-chan struct{}, release func()) {
	g := &gatedCall{entered: make(chan struct{}), release: make(chan struct{})}
	m.mu.Lock()
	m.gates = append(m.gates, g)
	m.mu.Unlock()
	return g.entered, func() { close(g.release) }
}

func (m *gatedModel) Complete(ctx context.Context, req ports.ModelRequest) (ports.ModelReply, error) {
	if mock.KindOf(req) == "narration" {
		m.mu.Lock()
		var g *gatedCall
		if len(m.gates) > 0 {
			g = m.gates[0]
			m.gates = m.gates[1:]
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
	}
	return m.base.Complete(ctx, req)
}

type rapidRig struct {
	*rig
	gated *gatedModel
}

func newRapidRig(rt *rapid.T, dataDir string, buf *bytes.Buffer, withGame bool) *rapidRig {
	log := tlc.NewLog(buf)
	ledger := revision.New(nil)
	store := &observedStore{ledger: ledger}
	store.ledgerPtr.Store(ledger)
	raw, err := memstore.Open(ports.Options{
		Shipped: harness.SampleShipped(),
		OnStoryCommit: func() {
			if l := store.ledgerPtr.Load(); l != nil {
				l.BumpStory()
			}
		},
		Clock: func() time.Time { return harness.Now },
	})
	if err != nil {
		rt.Fatal(err)
	}
	store.Store = raw
	svc := games.New(store, harness.NewClock(), nil, nil)
	if withGame {
		if _, err := svc.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"}); err != nil {
			rt.Fatal(err)
		}
		log.Step(observe.ActStart, observe.Fields{
			observe.FieldGames:  []string{"1", "2"},
			observe.FieldActive: "1",
			observe.FieldExists: []bool{true, false},
			observe.FieldBusy:   []bool{false, false},
		})
	} else {
		log.Step(observe.ActStart, observe.Fields{
			observe.FieldGames:  []string{"1", "2"},
			observe.FieldActive: "",
			observe.FieldExists: []bool{false, false},
			observe.FieldBusy:   []bool{false, false},
		})
	}
	// The log starts at revision 0, after the first Game.
	ledger = revision.New(log)
	store.ledger = ledger
	store.ledgerPtr.Store(ledger)
	mdl := mock.New()
	gm := &gatedModel{base: mdl}
	notify := newJobNotify()
	wired, err := wiring.Wire(store, wiring.Deps{
		Ledger:      ledger,
		Clock:       harness.NewClock(),
		Models:      func(settings.Connection) (ports.Model, error) { return gm, nil },
		StoryMemory: harness.NoMemory{},
		Observer:    notify,
		Assets:      fstest.MapFS{"index.html": {Data: []byte("<html></html>")}},
		DataDirs:    []string{dataDir},
	})
	if err != nil {
		rt.Fatal(err)
	}
	rt.Cleanup(wired.Engine.Close)
	return &rapidRig{
		rig:   &rig{handler: wired.Handler, ledger: ledger, store: store, games: wired.Games, engine: wired.Engine, model: mdl, notify: notify, log: log, buf: buf},
		gated: gm,
	}
}

func serverOf(ledger *revision.Ledger) string {
	server, _, _ := strings.Cut(ledger.Stamp(), ":")
	return server
}

func parseRevisionHeader(rt *rapid.T, serverID, stamp string) uint32 {
	srv, revStr, ok := strings.Cut(stamp, ":")
	if !ok || srv != serverID {
		rt.Fatalf("X-Revision %q does not match server %q", stamp, serverID)
	}
	rev, err := strconv.ParseUint(revStr, 10, 32)
	if err != nil {
		rt.Fatalf("invalid revision in %q: %v", stamp, err)
	}
	return uint32(rev)
}

func TestScreenSyncRapid(t *testing.T) {
	t.Parallel()
	gate.FullRapidOrTLC(t)
	var mu sync.Mutex
	var batch bytes.Buffer
	var ops atomic.Int64

	t.Run("Sequences", func(t *testing.T) {
		dataDir := t.TempDir()
		rapid.Check(t, func(rt *rapid.T) {
			withGame := rapid.Bool().Draw(rt, "withGame")
			var local bytes.Buffer
			rr := newRapidRig(rt, dataDir, &local, withGame)
			active := ""
			created := 0
			if withGame {
				active = "1"
				created = 1
			}
			held := map[string]func(){}
			lateExpected := 0
			var lastRev uint32

			defer func() {
				for gid, rel := range held {
					rel()
					delete(held, gid)
					n, _ := strconv.ParseInt(gid, 10, 64)
					rr.notify.waitIdle(context.Background(), rr.engine, ident.GameID(n))
				}
				if lateExpected > 0 {
					rr.notify.waitLate(lateExpected)
				}
				if err := rr.log.Err(); err != nil {
					rt.Fatalf("observer error: %v", err)
				}
				if !rt.Failed() {
					mu.Lock()
					batch.Write(local.Bytes())
					mu.Unlock()
				}
			}()

			checkRevMonotonic := func(rev uint32, label string) {
				if rev < lastRev {
					rt.Fatalf("%s: revision went backwards %d -> %d", label, lastRev, rev)
				}
				lastRev = rev
			}

			storyCount := func(game string) int {
				if game == "" {
					return 0
				}
				n, err := strconv.ParseInt(game, 10, 64)
				if err != nil {
					rt.Fatalf("parse game %q: %v", game, err)
				}
				msgs, err := rr.store.Story(context.Background(), ident.GameID(n))
				if err != nil {
					rt.Fatalf("story(%s): %v", game, err)
				}
				return len(msgs)
			}

			pickHeader := func(kind string) []string {
				switch kind {
				case "none":
					return nil
				case "current":
					if active == "" {
						return nil
					}
					return []string{httpkit.GameRequestHeader, active}
				case "blank":
					return []string{httpkit.GameRequestHeader, " "}
				case "gone":
					return []string{httpkit.GameRequestHeader, "999"}
				default:
					return []string{httpkit.GameRequestHeader, "not-a-game"}
				}
			}

			steps := rapid.IntRange(8, 22).Draw(rt, "steps")
			for i := 0; i < steps; i++ {
				choice := rapid.SampledFrom([]string{
					"changes",
					"screen",
					"screen_bad",
					"screen_concurrent",
					"create_game",
					"action",
					"stop",
					"is_busy",
					"finish_held",
				}).Draw(rt, fmt.Sprintf("step-%d", i))

				switch choice {
				case "changes":
					rev := changesRev(rt, rr.rig)
					checkRevMonotonic(rev, "GET /changes")
					ops.Add(1)

				case "screen":
					parts := rapid.SampledFrom([]string{
						"header",
						"status-display",
						"story-log",
						"header,story-log,status-display",
					}).Draw(rt, "parts")
					rec := rr.get("/screen?parts=" + parts)
					if rec.Code != 200 {
						rt.Fatalf("GET /screen?parts=%s = %d: %s", parts, rec.Code, rec.Body)
					}
					if gotGame := rec.Header().Get(httpkit.GameAnswerHeader); gotGame != active {
						rt.Fatalf("X-Game = %q, want %q", gotGame, active)
					}
					stampRev := parseRevisionHeader(rt, serverOf(rr.ledger), rec.Header().Get(httpkit.RevisionHeader))
					checkRevMonotonic(stampRev, "GET /screen")
					curRev := changesRev(rt, rr.rig)
					if stampRev > curRev {
						rt.Fatalf("screen stamp %d > changes %d", stampRev, curRev)
					}
					checkRevMonotonic(curRev, "GET /changes after screen")
					ops.Add(1)

				case "screen_bad":
					bad := rapid.SampledFrom([]string{"nonsense", "", "header,header"}).Draw(rt, "badParts")
					before := changesRev(rt, rr.rig)
					rec := rr.get("/screen?parts=" + bad)
					if rec.Code != 400 || strings.Contains(rec.Body.String(), "<template") {
						rt.Fatalf("bad /screen?parts=%s = %d: %s", bad, rec.Code, rec.Body)
					}
					if after := changesRev(rt, rr.rig); after != before {
						rt.Fatalf("bad screen moved rev: %d -> %d", before, after)
					}
					ops.Add(1)

				case "screen_concurrent":
					if active == "" {
						continue
					}
					paused, releasePause := rr.store.armStoryPause()
					beforeStamp := rr.ledger.Stamp()
					beforeRev := parseRevisionHeader(rt, serverOf(rr.ledger), beforeStamp)
					done := make(chan *httptest.ResponseRecorder, 1)
					go func() { done <- rr.get("/screen?parts=story-log") }()
					<-paused

					n, _ := strconv.ParseInt(active, 10, 64)
					if err := rr.store.Update(context.Background(), ident.GameID(n), func(tx ports.GameTx) error {
						g, err := tx.Game()
						if err != nil {
							return err
						}
						return tx.UpdateGameSettings("Concurrent", g.Settings)
					}); err != nil {
						releasePause()
						<-done
						rt.Fatalf("concurrent update: %v", err)
					}
					releasePause()
					rec := <-done
					if rec.Code != 200 {
						rt.Fatalf("concurrent screen = %d: %s", rec.Code, rec.Body)
					}
					if got := rec.Header().Get(httpkit.RevisionHeader); got != beforeStamp {
						rt.Fatalf("concurrent screen stamp = %q, want pre-mutation %q", got, beforeStamp)
					}
					if gotGame := rec.Header().Get(httpkit.GameAnswerHeader); gotGame != active {
						rt.Fatalf("concurrent X-Game = %q, want %q", gotGame, active)
					}
					afterRev := changesRev(rt, rr.rig)
					if afterRev <= beforeRev {
						rt.Fatalf("concurrent update did not advance rev: %d -> %d", beforeRev, afterRev)
					}
					checkRevMonotonic(afterRev, "concurrent screen")
					ops.Add(1)

				case "create_game":
					before := changesRev(rt, rr.rig)
					if created < 2 && rapid.Bool().Draw(rt, "validCreate") {
						rec := rr.post("/games", createForm(rt, rr.rig, "tower"))
						if rec.Code != 200 {
							rt.Fatalf("POST /games = %d: %s", rec.Code, rec.Body)
						}
						created++
						active = strconv.Itoa(created)
						stampRev := parseRevisionHeader(rt, serverOf(rr.ledger), rec.Header().Get(httpkit.RevisionHeader))
						after := changesRev(rt, rr.rig)
						if after <= before || stampRev != after {
							rt.Fatalf("POST /games rev before=%d stamp=%d after=%d", before, stampRev, after)
						}
						checkRevMonotonic(after, "POST /games")
					} else {
						failDisk := rapid.Bool().Draw(rt, "diskFail")
						if failDisk {
							rr.store.mu.Lock()
							rr.store.failCreate = errors.New("disk full")
							rr.store.mu.Unlock()
						}
						worldKey := "tower"
						wantCode := 500
						if !failDisk {
							worldKey = "missing"
							wantCode = 400
						}
						rec := rr.post("/games", createForm(rt, rr.rig, worldKey))
						if failDisk {
							rr.store.mu.Lock()
							rr.store.failCreate = nil
							rr.store.mu.Unlock()
						}
						if rec.Code != wantCode {
							rt.Fatalf("rejected POST /games = %d, want %d: %s", rec.Code, wantCode, rec.Body)
						}
						stampRev := parseRevisionHeader(rt, serverOf(rr.ledger), rec.Header().Get(httpkit.RevisionHeader))
						if after := changesRev(rt, rr.rig); after != before || stampRev != before {
							rt.Fatalf("rejected POST /games moved rev: before=%d stamp=%d after=%d", before, stampRev, after)
						}
					}
					ops.Add(1)

				case "action":
					mode := rapid.SampledFrom([]string{"none", "current", "blank", "gone", "bad"}).Draw(rt, "actionHeader")
					hdrs := pickHeader(mode)
					before := changesRev(rt, rr.rig)
					rowsBefore := storyCount(active)
					isStale := mode == "blank" || mode == "gone" || mode == "bad"
					if isStale {
						rec := rr.post("/action", url.Values{"command": {"look"}}, hdrs...)
						if rec.Code != 409 || !strings.Contains(rec.Body.String(), "The Game is gone") {
							rt.Fatalf("stale action (%s) = %d: %s", mode, rec.Code, rec.Body)
						}
						stampRev := parseRevisionHeader(rt, serverOf(rr.ledger), rec.Header().Get(httpkit.RevisionHeader))
						if after := changesRev(rt, rr.rig); after != before || stampRev != before || storyCount(active) != rowsBefore {
							rt.Fatalf("stale action mutated state/rev: before=%d stamp=%d after=%d", before, stampRev, after)
						}
						ops.Add(1)
						continue
					}
					if active == "" {
						rec := rr.post("/action", url.Values{"command": {"look"}}, hdrs...)
						if rec.Code != 400 || !strings.Contains(rec.Body.String(), "No active game") {
							rt.Fatalf("no-game action = %d: %s", rec.Code, rec.Body)
						}
						stampRev := parseRevisionHeader(rt, serverOf(rr.ledger), rec.Header().Get(httpkit.RevisionHeader))
						if after := changesRev(rt, rr.rig); after != before || stampRev != before {
							rt.Fatalf("no-game action moved rev: %d -> %d (stamp %d)", before, after, stampRev)
						}
						ops.Add(1)
						continue
					}
					if held[active] != nil {
						rec := rr.post("/action", url.Values{"command": {"busy"}}, hdrs...)
						if rec.Code != 409 || !strings.Contains(rec.Body.String(), "Still thinking...") {
							rt.Fatalf("busy action = %d: %s", rec.Code, rec.Body)
						}
						stampRev := parseRevisionHeader(rt, serverOf(rr.ledger), rec.Header().Get(httpkit.RevisionHeader))
						if after := changesRev(rt, rr.rig); after != before || stampRev != before || storyCount(active) != rowsBefore {
							rt.Fatalf("busy action mutated state/rev: before=%d stamp=%d after=%d", before, stampRev, after)
						}
						ops.Add(1)
						continue
					}
					holdIt := rapid.Bool().Draw(rt, "holdAction")
					if holdIt {
						entered, release := rr.gated.armGate()
						rec := rr.post("/action", url.Values{"command": {"look"}}, hdrs...)
						if rec.Code != 200 {
							release()
							rt.Fatalf("held action = %d: %s", rec.Code, rec.Body)
						}
						<-entered
						held[active] = release
						stampRev := parseRevisionHeader(rt, serverOf(rr.ledger), rec.Header().Get(httpkit.RevisionHeader))
						after := changesRev(rt, rr.rig)
						if after <= before || stampRev < before || stampRev > after {
							rt.Fatalf("held action rev before=%d stamp=%d after=%d", before, stampRev, after)
						}
						checkRevMonotonic(after, "held action")
					} else {
						rec := rr.post("/action", url.Values{"command": {"look"}}, hdrs...)
						if rec.Code != 200 {
							rt.Fatalf("quick action = %d: %s", rec.Code, rec.Body)
						}
						n, _ := strconv.ParseInt(active, 10, 64)
						rr.notify.waitIdle(context.Background(), rr.engine, ident.GameID(n))
						after := changesRev(rt, rr.rig)
						if after <= before {
							rt.Fatalf("quick action did not advance rev: %d -> %d", before, after)
						}
						checkRevMonotonic(after, "quick action")
					}
					ops.Add(1)

				case "stop":
					mode := rapid.SampledFrom([]string{"none", "current", "gone", "blank"}).Draw(rt, "stopHeader")
					hdrs := pickHeader(mode)
					before := changesRev(rt, rr.rig)
					if mode == "gone" || mode == "blank" {
						rec := rr.post("/status/reset-busy", nil, hdrs...)
						if rec.Code != 409 || !strings.Contains(rec.Body.String(), "The Game is gone") {
							rt.Fatalf("stale stop (%s) = %d: %s", mode, rec.Code, rec.Body)
						}
						stampRev := parseRevisionHeader(rt, serverOf(rr.ledger), rec.Header().Get(httpkit.RevisionHeader))
						if after := changesRev(rt, rr.rig); after != before || stampRev != before {
							rt.Fatalf("stale stop moved rev: %d -> %d", before, after)
						}
						ops.Add(1)
						continue
					}
					if active == "" {
						rec := rr.post("/status/reset-busy", nil, hdrs...)
						if rec.Code != 400 || !strings.Contains(rec.Body.String(), "No active game") {
							rt.Fatalf("no-game stop = %d: %s", rec.Code, rec.Body)
						}
						if after := changesRev(rt, rr.rig); after != before {
							rt.Fatalf("no-game stop moved rev: %d -> %d", before, after)
						}
						ops.Add(1)
						continue
					}
					rec := rr.post("/status/reset-busy", nil, hdrs...)
					if rec.Code != 200 || rec.Body.String() != "reset" {
						rt.Fatalf("stop = %d: %s", rec.Code, rec.Body)
					}
					if rel := held[active]; rel != nil {
						rel()
						delete(held, active)
						lateExpected++
						rr.notify.waitLate(lateExpected)
					}
					stampRev := parseRevisionHeader(rt, serverOf(rr.ledger), rec.Header().Get(httpkit.RevisionHeader))
					after := changesRev(rt, rr.rig)
					if after <= before || stampRev != after {
						rt.Fatalf("stop rev before=%d stamp=%d after=%d", before, stampRev, after)
					}
					checkRevMonotonic(after, "stop")
					ops.Add(1)

				case "is_busy":
					mode := rapid.SampledFrom([]string{"none", "current", "gone", "blank"}).Draw(rt, "busyHeader")
					hdrs := pickHeader(mode)
					before := changesRev(rt, rr.rig)
					if mode == "gone" || mode == "blank" {
						rec := rr.get("/debug/is_busy", hdrs...)
						if rec.Code != 409 || !strings.Contains(rec.Body.String(), "The Game is gone") {
							rt.Fatalf("stale is_busy (%s) = %d: %s", mode, rec.Code, rec.Body)
						}
						stampRev := parseRevisionHeader(rt, serverOf(rr.ledger), rec.Header().Get(httpkit.RevisionHeader))
						if stampRev != before || changesRev(rt, rr.rig) != before {
							rt.Fatalf("stale is_busy stamp/rev mismatch")
						}
						ops.Add(1)
						continue
					}
					rec := rr.get("/debug/is_busy", hdrs...)
					if active == "" {
						if rec.Code != 400 || !strings.Contains(rec.Body.String(), "No active game") {
							rt.Fatalf("no-game is_busy = %d: %s", rec.Code, rec.Body)
						}
						ops.Add(1)
						continue
					}
					want := "false"
					if held[active] != nil {
						want = "true"
					}
					if rec.Code != 200 || rec.Body.String() != want {
						rt.Fatalf("is_busy = %d %q, want %q", rec.Code, rec.Body, want)
					}
					if after := changesRev(rt, rr.rig); after != before {
						rt.Fatalf("is_busy moved rev: %d -> %d", before, after)
					}
					ops.Add(1)

				case "finish_held":
					if len(held) == 0 {
						continue
					}
					for gid, rel := range held {
						before := changesRev(rt, rr.rig)
						rel()
						delete(held, gid)
						n, _ := strconv.ParseInt(gid, 10, 64)
						rr.notify.waitIdle(context.Background(), rr.engine, ident.GameID(n))
						after := changesRev(rt, rr.rig)
						if after <= before {
							rt.Fatalf("finishing held job on %s did not advance rev: %d -> %d", gid, before, after)
						}
						checkRevMonotonic(after, "finish_held")
						ops.Add(1)
						break
					}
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
		if err := tlc.CheckLog("screen", "rapid", data); err != nil {
			t.Fatal(err)
		}
	})
}
