package visitors_test

import (
	"context"
	"net/http"
	"net/http/httptest"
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
		// Background context is never cancelled; Close must still stop StartReaper cleanly.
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
