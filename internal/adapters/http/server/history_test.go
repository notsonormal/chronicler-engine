package server_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func TestHistoryAndSwipeRoutesValidateInputAndGameBinding(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "Second."})
	a.Run("look")
	last := a.Last()

	// Missing message field on retry / delete -> 400.
	for _, route := range []string{"/swipe/new", "/history/delete"} {
		rec := a.Post(route, url.Values{})
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), "The request names no Message.") {
			t.Errorf("%s empty form = %d %s", route, rec.Code, rec.Body)
		}
	}

	// Non-numeric / negative swipe index -> 400.
	for _, idx := range []string{"abc", "-1", "99"} {
		rec := a.Post(fmt.Sprintf("/message/%d/swipe/%s", last.ID, idx), url.Values{})
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), "Swipe index out of bounds") {
			t.Errorf("swipe %s = %d %s", idx, rec.Code, rec.Body)
		}
	}

	// Empty / whitespace edit -> 400.
	for _, txt := range []string{"", "   \t\n"} {
		rec := a.Post(fmt.Sprintf("/history/%d", last.ID), url.Values{"text": {txt}})
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), "Message text cannot be empty") {
			t.Errorf("empty edit %q = %d %s", txt, rec.Code, rec.Body)
		}
	}

	// Stale X-Chronicler-Game -> 409 across all S3 POST routes.
	stale := []string{"X-Chronicler-Game", "999"}
	for _, tc := range []struct {
		path string
		form url.Values
	}{
		{"/swipe/new", url.Values{"message": {fmt.Sprint(last.ID)}}},
		{fmt.Sprintf("/message/%d/swipe/0", last.ID), url.Values{}},
		{fmt.Sprintf("/history/%d", last.ID), url.Values{"text": {"edited"}}},
		{"/history/delete", url.Values{"message": {fmt.Sprint(last.ID)}}},
	} {
		rec := a.Post(tc.path, tc.form, stale...)
		if rec.Code != 409 || !strings.Contains(rec.Body.String(), "The active Game changed") {
			t.Errorf("stale %s = %d %s", tc.path, rec.Code, rec.Body)
		}
		if rec.Header().Get("X-Revision") == "" {
			t.Errorf("stale %s missing X-Revision", tc.path)
		}
	}

	// Cross-site POST refused -> 403.
	rec := a.Post("/swipe/new", url.Values{"message": {fmt.Sprint(last.ID)}}, "Origin", "http://evil.example")
	if rec.Code != http.StatusForbidden {
		t.Errorf("cross-site status = %d", rec.Code)
	}
}
