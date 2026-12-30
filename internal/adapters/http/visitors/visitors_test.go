package visitors_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/visitors"
)

func TestCloseStopsReaperWithoutCancellingContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		mgr, err := visitors.New(visitors.Config{
			Factory: func(context.Context) (visitors.Session, error) {
				return visitors.Session{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(http.StatusOK)
				})}, nil
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		mgr.StartReaper(context.Background(), 10*time.Millisecond)
		synctest.Wait()
		if err := mgr.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
	})
}

func TestCloseWaitsForInFlightFactory(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := make(chan struct{})
		release := make(chan struct{})
		var sessionClosed atomic.Bool

		mgr, err := visitors.New(visitors.Config{
			Factory: func(context.Context) (visitors.Session, error) {
				close(started)
				<-release
				return visitors.Session{
					Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
						w.WriteHeader(http.StatusOK)
					}),
					Close: func() error {
						sessionClosed.Store(true)
						return nil
					},
				}, nil
			},
		})
		if err != nil {
			t.Fatal(err)
		}

		reqDone := make(chan int, 1)
		go func() {
			rec := httptest.NewRecorder()
			mgr.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
			reqDone <- rec.Code
		}()
		<-started

		closeDone := make(chan error, 1)
		go func() {
			closeDone <- mgr.Close()
		}()
		synctest.Wait()

		select {
		case err := <-closeDone:
			t.Fatalf("Close returned while Factory was still in flight: %v", err)
		default:
		}

		close(release)
		if err := <-closeDone; err != nil {
			t.Fatalf("Close: %v", err)
		}
		if code := <-reqDone; code != http.StatusServiceUnavailable {
			t.Fatalf("in-flight request after Close = %d, want 503", code)
		}
		if !sessionClosed.Load() {
			t.Fatal("session created during Close was not closed")
		}
	})
}

type fakeSaveSession struct {
	serverID string
	rev      atomic.Uint32
	ver      atomic.Uint64
}

func (f *fakeSaveSession) Revision() uint32    { return f.rev.Load() }
func (f *fakeSaveSession) DataVersion() uint64 { return f.ver.Load() }
func (f *fakeSaveSession) ServerID() string    { return f.serverID }
func (f *fakeSaveSession) SaveSnapshot() (visitors.SaveSnapshot, error) {
	return visitors.SaveSnapshot{ServerID: f.serverID, Revision: f.rev.Load()}, nil
}

func TestGenerationProgressionAndReplaceSessionWaitsForInFlight(t *testing.T) {
	t.Parallel()

	inFlightStarted := make(chan struct{})
	inFlightRelease := make(chan struct{})
	var oldClosed atomic.Bool

	oldSave := &fakeSaveSession{serverID: "srv-1"}
	oldSave.rev.Store(2)
	oldSave.ver.Store(2)

	mgr, err := visitors.New(visitors.Config{
		Factory: func(context.Context) (visitors.Session, error) {
			return visitors.Session{
				Save: oldSave,
				Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/slow" {
						close(inFlightStarted)
						<-inFlightRelease
					}
					w.WriteHeader(http.StatusOK)
				}),
				Close: func() error {
					oldClosed.Store(true)
					return nil
				},
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mgr.Close() })

	// Create visitor session via normal request; fresh engine has generation 0.
	initRec := httptest.NewRecorder()
	mgr.ServeHTTP(initRec, httptest.NewRequest(http.MethodGet, "/init", nil))
	var cookie *http.Cookie
	for _, c := range initRec.Result().Cookies() {
		if c.Name == visitors.VisitorCookieName {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("missing visitor cookie")
	}

	saveReq := httptest.NewRequest(http.MethodGet, "/save", nil)
	saveReq.AddCookie(cookie)
	_, meta, release, err := mgr.AcquireSaveSession(httptest.NewRecorder(), saveReq)
	if err != nil {
		t.Fatalf("AcquireSaveSession: %v", err)
	}
	release()
	if !meta.Fresh || meta.Generation != 0 {
		t.Fatalf("initial meta = %+v, want Fresh=true Generation=0", meta)
	}

	// Commit bumps data version 2 -> 3, so generation becomes 1 and Fresh=false.
	oldSave.rev.Store(3)
	oldSave.ver.Store(3)
	_, meta, release, err = mgr.AcquireSaveSession(httptest.NewRecorder(), saveReq)
	if err != nil {
		t.Fatalf("AcquireSaveSession after commit: %v", err)
	}
	release()
	if meta.Fresh || meta.Generation != 1 {
		t.Fatalf("post-commit meta = %+v, want Fresh=false Generation=1", meta)
	}

	// Start an in-flight request on the old session.
	slowDone := make(chan int, 1)
	go func() {
		req := httptest.NewRequest(http.MethodGet, "/slow", nil)
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		mgr.ServeHTTP(rec, req)
		slowDone <- rec.Code
	}()
	<-inFlightStarted

	// ReplaceSession with incomingGen=5 succeeds while /slow is still running,
	// and does not close the old session until /slow finishes.
	newSave := &fakeSaveSession{serverID: "srv-2"}
	newSave.rev.Store(0)
	repReq := httptest.NewRequest(http.MethodPost, "/browser-save/restore", nil)
	repReq.AddCookie(cookie)
	replaced, repMeta, err := mgr.ReplaceSession(httptest.NewRecorder(), repReq, 5, func(context.Context) (visitors.Session, error) {
		return visitors.Session{
			Save: newSave,
			Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
		}, nil
	})
	if err != nil || !replaced {
		t.Fatalf("ReplaceSession = (%v, %+v, %v), want replaced=true", replaced, repMeta, err)
	}
	if repMeta.Fresh || repMeta.Generation != 5 || repMeta.ServerID != "srv-2" {
		t.Fatalf("restored meta = %+v", repMeta)
	}
	if oldClosed.Load() {
		t.Fatal("old session closed before in-flight request finished")
	}

	// Stale generation (<= 5) is refused with ErrStaleSave.
	replaced, staleMeta, err := mgr.ReplaceSession(httptest.NewRecorder(), repReq, 5, func(context.Context) (visitors.Session, error) {
		t.Fatal("builder should not run for stale generation")
		return visitors.Session{}, nil
	})
	if replaced || !errors.Is(err, visitors.ErrStaleSave) || staleMeta.Generation != 5 {
		t.Fatalf("stale ReplaceSession = (%v, %+v, %v), want ErrStaleSave with gen=5", replaced, staleMeta, err)
	}

	// Next commit on restored session bumps generation 5 -> 6.
	newSave.rev.Store(1)
	newSave.ver.Store(1)
	_, meta, release, err = mgr.AcquireSaveSession(httptest.NewRecorder(), saveReq)
	if err != nil {
		t.Fatalf("AcquireSaveSession after restored commit: %v", err)
	}
	release()
	if meta.Fresh || meta.Generation != 6 {
		t.Fatalf("post-restore commit meta = %+v, want Fresh=false Generation=6", meta)
	}

	close(inFlightRelease)
	if code := <-slowDone; code != http.StatusOK {
		t.Fatalf("/slow status = %d, want 200", code)
	}
	if !oldClosed.Load() {
		t.Fatal("old session was not closed after in-flight request completed")
	}
}

func TestConcurrentReplaceSessionOnlyOneWinner(t *testing.T) {
	t.Parallel()

	mgr, err := visitors.New(visitors.Config{
		Factory: func(context.Context) (visitors.Session, error) {
			return visitors.Session{
				Save: &fakeSaveSession{serverID: "init"},
				Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(http.StatusOK)
				}),
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mgr.Close() })

	initRec := httptest.NewRecorder()
	mgr.ServeHTTP(initRec, httptest.NewRequest(http.MethodGet, "/", nil))
	cookie := initRec.Result().Cookies()[0]

	const racers = 8
	start := make(chan struct{})
	var wins atomic.Int32
	var stale atomic.Int32
	var built atomic.Int32
	var builtClosed atomic.Int32
	var wg sync.WaitGroup
	for range racers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/restore", nil)
			req.AddCookie(cookie)
			<-start
			replaced, _, err := mgr.ReplaceSession(httptest.NewRecorder(), req, 3, func(context.Context) (visitors.Session, error) {
				built.Add(1)
				return visitors.Session{
					Save: &fakeSaveSession{serverID: "winner"},
					Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
						w.WriteHeader(http.StatusOK)
					}),
					Close: func() error {
						builtClosed.Add(1)
						return nil
					},
				}, nil
			})
			switch {
			case err == nil && replaced:
				wins.Add(1)
			case errors.Is(err, visitors.ErrStaleSave):
				stale.Add(1)
			default:
				t.Errorf("unexpected result: replaced=%v err=%v", replaced, err)
			}
		}()
	}
	close(start)
	wg.Wait()

	if wins.Load() != 1 || stale.Load() != racers-1 {
		t.Fatalf("wins=%d stale=%d, want 1 and %d", wins.Load(), stale.Load(), racers-1)
	}
	_ = mgr.Close()
	if builtClosed.Load() != built.Load() {
		t.Fatalf("closed %d of %d built sessions", builtClosed.Load(), built.Load())
	}
}

func TestReplaceSessionPostBuildRaceClosesLoser(t *testing.T) {
	t.Parallel()

	mgr, err := visitors.New(visitors.Config{
		Factory: func(context.Context) (visitors.Session, error) {
			return visitors.Session{
				Save: &fakeSaveSession{serverID: "init"},
				Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(http.StatusOK)
				}),
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mgr.Close() })

	initRec := httptest.NewRecorder()
	mgr.ServeHTTP(initRec, httptest.NewRequest(http.MethodGet, "/", nil))
	cookie := initRec.Result().Cookies()[0]

	var entered atomic.Int32
	bothEntered := make(chan struct{})
	var wins, stale, closed atomic.Int32
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/restore", nil)
			req.AddCookie(cookie)
			replaced, _, err := mgr.ReplaceSession(httptest.NewRecorder(), req, 4, func(context.Context) (visitors.Session, error) {
				if entered.Add(1) == 2 {
					close(bothEntered)
				}
				<-bothEntered
				return visitors.Session{
					Save: &fakeSaveSession{serverID: "racer"},
					Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
						w.WriteHeader(http.StatusOK)
					}),
					Close: func() error {
						closed.Add(1)
						return nil
					},
				}, nil
			})
			switch {
			case err == nil && replaced:
				wins.Add(1)
			case errors.Is(err, visitors.ErrStaleSave):
				stale.Add(1)
			default:
				t.Errorf("unexpected result: replaced=%v err=%v", replaced, err)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 || stale.Load() != 1 || closed.Load() != 1 {
		t.Fatalf("wins=%d stale=%d closed=%d, want 1, 1, 1", wins.Load(), stale.Load(), closed.Load())
	}
	_ = mgr.Close()
	if closed.Load() != 2 {
		t.Fatalf("closed=%d after mgr.Close, want 2", closed.Load())
	}
}

func TestForgetSessionClosesEngineClearsCookieAndSkipsUnknown(t *testing.T) {
	t.Parallel()

	var factoryCalls atomic.Int32
	var sessionClosed atomic.Bool

	mgr, err := visitors.New(visitors.Config{
		Factory: func(context.Context) (visitors.Session, error) {
			factoryCalls.Add(1)
			return visitors.Session{
				Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(http.StatusOK)
				}),
				Close: func() error {
					sessionClosed.Store(true)
					return nil
				},
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mgr.Close() })

	// Forget without cookie does not spawn an engine, but clears cookie.
	noCookieRec := httptest.NewRecorder()
	noCookieReq := httptest.NewRequest(http.MethodPost, "/browser-save/forget", nil)
	noCookieReq.Header.Set("X-Forwarded-Proto", "https")
	mgr.ForgetSession(noCookieRec, noCookieReq)
	if factoryCalls.Load() != 0 || mgr.ActiveCount() != 0 {
		t.Fatalf("factoryCalls=%d active=%d, want 0", factoryCalls.Load(), mgr.ActiveCount())
	}
	var cleared *http.Cookie
	for _, c := range noCookieRec.Result().Cookies() {
		if c.Name == visitors.VisitorCookieName {
			cleared = c
		}
	}
	if cleared == nil || cleared.MaxAge != -1 || !cleared.Secure || !cleared.HttpOnly {
		t.Fatalf("unexpected cleared cookie: %+v", cleared)
	}

	// Create visitor, then forget it.
	initRec := httptest.NewRecorder()
	mgr.ServeHTTP(initRec, httptest.NewRequest(http.MethodGet, "/", nil))
	cookie := initRec.Result().Cookies()[0]
	if mgr.ActiveCount() != 1 {
		t.Fatalf("ActiveCount = %d, want 1", mgr.ActiveCount())
	}

	forgetReq := httptest.NewRequest(http.MethodPost, "/browser-save/forget", nil)
	forgetReq.AddCookie(cookie)
	forgetRec := httptest.NewRecorder()
	mgr.ForgetSession(forgetRec, forgetReq)
	if mgr.ActiveCount() != 0 {
		t.Fatalf("ActiveCount after ForgetSession = %d, want 0", mgr.ActiveCount())
	}
	if !sessionClosed.Load() {
		t.Fatal("forgotten session was not closed")
	}
}

func TestReplaceSessionExistingVisitorSucceedsAtCapacity(t *testing.T) {
	t.Parallel()

	mgr, err := visitors.New(visitors.Config{
		MaxVisitors: 1,
		Factory: func(context.Context) (visitors.Session, error) {
			return visitors.Session{
				Save: &fakeSaveSession{serverID: "init"},
				Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(http.StatusOK)
				}),
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mgr.Close() })

	initRec := httptest.NewRecorder()
	mgr.ServeHTTP(initRec, httptest.NewRequest(http.MethodGet, "/", nil))
	if initRec.Code != http.StatusOK || mgr.ActiveCount() != 1 {
		t.Fatalf("init = (%d, active=%d)", initRec.Code, mgr.ActiveCount())
	}
	cookie := initRec.Result().Cookies()[0]

	// New visitor without cookie is rejected with ErrAtCapacity.
	newReq := httptest.NewRequest(http.MethodPost, "/browser-save/restore", nil)
	if _, _, err := mgr.ReplaceSession(httptest.NewRecorder(), newReq, 3, func(context.Context) (visitors.Session, error) {
		t.Fatal("builder should not run when at capacity for new visitor")
		return visitors.Session{}, nil
	}); !errors.Is(err, visitors.ErrAtCapacity) {
		t.Fatalf("new visitor ReplaceSession = %v, want ErrAtCapacity", err)
	}

	// Existing visitor replaces its own slot even when ActiveCount() == MaxVisitors.
	repReq := httptest.NewRequest(http.MethodPost, "/browser-save/restore", nil)
	repReq.AddCookie(cookie)
	replaced, meta, err := mgr.ReplaceSession(httptest.NewRecorder(), repReq, 3, func(context.Context) (visitors.Session, error) {
		return visitors.Session{
			Save: &fakeSaveSession{serverID: "restored"},
			Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
		}, nil
	})
	if err != nil || !replaced || meta.Generation != 3 || meta.ServerID != "restored" {
		t.Fatalf("existing ReplaceSession at capacity = (%v, %+v, %v)", replaced, meta, err)
	}
	if mgr.ActiveCount() != 1 {
		t.Fatalf("ActiveCount = %d, want 1", mgr.ActiveCount())
	}
}

func TestForgetDuringInFlightReplaceSessionDoesNotResurrect(t *testing.T) {
	t.Parallel()

	mgr, err := visitors.New(visitors.Config{
		Factory: func(context.Context) (visitors.Session, error) {
			return visitors.Session{
				Save: &fakeSaveSession{serverID: "init"},
				Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(http.StatusOK)
				}),
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mgr.Close() })

	initRec := httptest.NewRecorder()
	mgr.ServeHTTP(initRec, httptest.NewRequest(http.MethodGet, "/", nil))
	cookie := initRec.Result().Cookies()[0]

	buildStarted := make(chan struct{})
	releaseBuild := make(chan struct{})
	var builtClosed atomic.Bool
	type res struct {
		replaced bool
		err      error
	}
	done := make(chan res, 1)

	go func() {
		req := httptest.NewRequest(http.MethodPost, "/browser-save/restore", nil)
		req.AddCookie(cookie)
		replaced, _, err := mgr.ReplaceSession(httptest.NewRecorder(), req, 4, func(context.Context) (visitors.Session, error) {
			close(buildStarted)
			<-releaseBuild
			return visitors.Session{
				Save: &fakeSaveSession{serverID: "resurrected"},
				Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(http.StatusOK)
				}),
				Close: func() error {
					builtClosed.Store(true)
					return nil
				},
			}, nil
		})
		done <- res{replaced, err}
	}()

	<-buildStarted
	forgetReq := httptest.NewRequest(http.MethodPost, "/browser-save/forget", nil)
	forgetReq.AddCookie(cookie)
	mgr.ForgetSession(httptest.NewRecorder(), forgetReq)
	if mgr.ActiveCount() != 0 {
		t.Fatalf("ActiveCount after ForgetSession = %d, want 0", mgr.ActiveCount())
	}

	close(releaseBuild)
	got := <-done
	if got.replaced || !errors.Is(got.err, visitors.ErrSessionForgotten) {
		t.Fatalf("ReplaceSession after ForgetSession = (%v, %v), want (false, ErrSessionForgotten)", got.replaced, got.err)
	}
	if !builtClosed.Load() {
		t.Fatal("discarded restored session was not closed")
	}
	if mgr.ActiveCount() != 0 {
		t.Fatalf("ActiveCount resurrected to %d, want 0", mgr.ActiveCount())
	}
}
