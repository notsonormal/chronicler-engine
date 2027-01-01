package httpkit_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

type stamp struct {
	n      int
	dialog []bool
}

func (s *stamp) Stamp() string { s.n++; return "srv:" + string(rune('0'+s.n)) }
func (s *stamp) StampPost(dialog bool) string {
	s.dialog = append(s.dialog, dialog)
	return s.Stamp()
}

type active struct {
	id     ident.GameID
	ok     bool
	exists map[ident.GameID]bool
}

func (a active) Initial(context.Context) (ident.GameID, bool, error) { return a.id, a.ok, nil }
func (a active) Exists(_ context.Context, id ident.GameID) (bool, error) {
	if a.exists != nil {
		return a.exists[id], nil
	}
	return a.ok && id == a.id, nil
}

func do(h http.Handler, method string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

var words = httpkit.Words{Subject: "the busy state", Predicate: "was not read"}

func guarded(a active, ran *int) http.Handler {
	return httpkit.GameBound(a, words, nil, nil, func(w http.ResponseWriter, _ *http.Request, game ident.GameID) {
		*ran++
		_, _ = w.Write([]byte("game " + game.String()))
	})
}

func TestGameBoundRunsForNoNameOrTheInitialGame(t *testing.T) {
	t.Parallel()
	ran := 0
	h := guarded(active{id: 3, ok: true}, &ran)
	for _, headers := range []map[string]string{nil, {httpkit.GameRequestHeader: "3"}} {
		if rec := do(h, "GET", headers); rec.Code != 200 || rec.Body.String() != "game 3" {
			t.Fatalf("%d %q", rec.Code, rec.Body)
		}
	}
	if ran != 2 {
		t.Fatal(ran)
	}
}

func TestGameBoundRefusesAStaleNameBeforeTheHandlerRuns(t *testing.T) {
	t.Parallel()
	ran := 0
	for name, a := range map[string]active{"other game": {id: 3, ok: true}, "no game": {}} {
		for _, named := range []string{"4", "not-a-game", "", " "} {
			var stale string
			h := httpkit.GameBound(a, words, &stamp{}, func(n string) { stale = n }, func(w http.ResponseWriter, _ *http.Request, game ident.GameID) {
				ran++
				_, _ = w.Write([]byte("game " + game.String()))
			})
			rec := do(h, "GET", map[string]string{httpkit.GameRequestHeader: named})
			want := `<div class="error-message">The Game is gone, so the busy state was not read.` + "\n" +
				`The request named a Game that does not exist.</div>`
			if rec.Code != 409 || rec.Body.String() != want || rec.Header().Get(httpkit.RevisionHeader) != "srv:1" {
				t.Errorf("%s %q: %d %q rev=%q", name, named, rec.Code, rec.Body, rec.Header().Get(httpkit.RevisionHeader))
			}
			wantStale := strings.TrimSpace(named)
			if wantStale == "" {
				wantStale = "empty"
			}
			if stale != wantStale {
				t.Errorf("%s %q: stale=%q, want %q", name, named, stale, wantStale)
			}
		}
	}
	if ran != 0 {
		t.Fatal("the handler ran")
	}
}

func TestGameBoundWithNoGameAndNoNameAnswers400(t *testing.T) {
	t.Parallel()
	ran := 0
	rec := do(guarded(active{}, &ran), "GET", nil)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "The busy state was not read: No active game.") || ran != 0 {
		t.Fatalf("%d %q", rec.Code, rec.Body)
	}
}

func TestFragmentEscapesItsText(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	httpkit.Fragment(rec, 400, "a <b>", "c & d")
	if rec.Body.String() != "<div class=\"error-message\">a &lt;b&gt;\nc &amp; d</div>" {
		t.Fatal(rec.Body)
	}
}

func TestStampPostsStampsEachPostAnswerAndNoGet(t *testing.T) {
	t.Parallel()
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("x")) })
	refusal := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(409) })
	isDialog := func(r *http.Request) bool { return r.Header.Get("X-Test-Dialog") == "1" }

	st := &stamp{}
	if got := do(httpkit.StampPosts(st, nil, ok), "POST", nil).Header().Get(httpkit.RevisionHeader); got != "srv:1" {
		t.Errorf("a success: %q", got)
	}
	if got := do(httpkit.StampPosts(st, nil, refusal), "POST", nil).Header().Get(httpkit.RevisionHeader); got != "srv:2" {
		t.Errorf("a refusal: %q", got)
	}
	if got := do(httpkit.StampPosts(st, isDialog, ok), "GET", map[string]string{"X-Test-Dialog": "1"}).Header().Get(httpkit.RevisionHeader); got != "" {
		t.Errorf("a GET: %q", got)
	}
	if got := do(httpkit.StampPosts(st, isDialog, ok), "POST", map[string]string{"X-Test-Dialog": "1"}).Header().Get(httpkit.RevisionHeader); got != "srv:3" {
		t.Errorf("dialog success: %q", got)
	}
	if got := do(httpkit.StampPosts(st, isDialog, refusal), "POST", map[string]string{"X-Test-Dialog": "1"}).Header().Get(httpkit.RevisionHeader); got != "srv:4" {
		t.Errorf("dialog refusal: %q", got)
	}
	wantDialog := []bool{false, false, true, false}
	if len(st.dialog) != len(wantDialog) {
		t.Fatalf("dialog flags = %v, want %v", st.dialog, wantDialog)
	}
	for i := range wantDialog {
		if st.dialog[i] != wantDialog[i] {
			t.Errorf("dialog[%d] = %v, want %v", i, st.dialog[i], wantDialog[i])
		}
	}
}

func TestRefuseCrossSite(t *testing.T) {
	t.Parallel()
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	h := httpkit.RefuseCrossSite(ok)
	// httptest requests have the host `example.com`.
	refused := []map[string]string{
		{"Origin": "http://evil.test"}, {"Origin": "http://example.com:81"}, {"Origin": "null"},
		{"Sec-Fetch-Site": "cross-site"}, {"Sec-Fetch-Site": "same-site"},
	}
	for _, headers := range refused {
		if rec := do(h, "POST", headers); rec.Code != 403 {
			t.Errorf("%v: %d", headers, rec.Code)
		}
	}
	passed := []map[string]string{
		nil, {"Origin": "http://example.com"}, {"Origin": "https://EXAMPLE.COM"}, {"Sec-Fetch-Site": "none"}, {"Sec-Fetch-Site": "same-origin"},
	}
	for _, headers := range passed {
		if rec := do(h, "POST", headers); rec.Code != 200 {
			t.Errorf("%v: %d", headers, rec.Code)
		}
	}
	if rec := do(h, "GET", map[string]string{"Origin": "http://evil.test"}); rec.Code != 200 {
		t.Error("a GET is not refused")
	}
}
