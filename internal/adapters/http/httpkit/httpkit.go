// Package httpkit holds the rules that every route of the server shares: the two-line body
// of a refused request, the revision stamp on each POST answer, the refusal of a request
// from another site, and the guard of a route that acts on the active Game.
package httpkit

import (
	"context"
	"html"
	"net/http"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// Header names of the screen protocol.
const (
	RevisionHeader    = "X-Revision"
	GameAnswerHeader  = "X-Game"
	GameRequestHeader = "X-Chronicler-Game"
)

// RequestLog carries safe diagnostic metadata populated by handlers and middleware for the
// outermost server log wrapper. Zero fields are omitted from logs.
type RequestLog struct {
	Game   string
	Reason string
	Err    string
}

type requestLogCarrier interface {
	RequestLog() *RequestLog
}

// RequestLogFor returns the RequestLog attached to the outermost wrapper of w, walking
// Unwrap chains. It returns nil when no RequestLog carrier wraps w.
func RequestLogFor(w http.ResponseWriter) *RequestLog {
	for w != nil {
		if c, ok := w.(requestLogCarrier); ok {
			return c.RequestLog()
		}
		u, ok := w.(interface{ Unwrap() http.ResponseWriter })
		if !ok {
			return nil
		}
		w = u.Unwrap()
	}
	return nil
}

// Words say what a route does, for the first line of a refusal: "the Action was not sent".
type Words struct{ Noun, Predicate string }

func (w Words) what() string { return "the " + w.Noun + " " + w.Predicate }

// Sentence is the capitalized sentence of the words: "The Action was not sent."
func (w Words) Sentence() string { return capitalised(w.what()) + "." }

func capitalised(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// Fragment writes an error fragment: one `error-message` element whose text is the lines.
// The answer is HTML for the dashboard to put in a slot, so the text is escaped.
func Fragment(w http.ResponseWriter, status int, lines ...string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`<div class="error-message">` + html.EscapeString(strings.Join(lines, "\n")) + `</div>`))
}

// Refused answers a refusal of a route: its reason names what was not done, and the engine's
// own line says why. `reason` is `The active Game changed`, `The Game is busy` and so on.
func Refused(w http.ResponseWriter, words Words, reason, engineLine string) {
	Fragment(w, http.StatusConflict, reason+", so "+words.what()+".", engineLine)
}

// Stamper gives the value of the X-Revision header.
type Stamper interface {
	Stamp() string
	StampPost(dialog bool) string
}

// StampPosts puts the revision stamp on each POST answer. The stamp is read when the
// handler first writes, so it is the stamp after the handler's own write.
func StampPosts(ledger Stamper, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w = &stampingWriter{ResponseWriter: w, ledger: ledger, dialog: r.URL.Path == "/games"}
		}
		next.ServeHTTP(w, r)
	})
}

type stampingWriter struct {
	http.ResponseWriter
	ledger  Stamper
	dialog  bool
	stamped bool
}

func (s *stampingWriter) stamp(status int) {
	if !s.stamped {
		s.stamped = true
		isDialog := s.dialog && status >= http.StatusOK && status < http.StatusMultipleChoices
		s.Header().Set(RevisionHeader, s.ledger.StampPost(isDialog))
	}
}

func (s *stampingWriter) WriteHeader(status int) {
	s.stamp(status)
	s.ResponseWriter.WriteHeader(status)
}
func (s *stampingWriter) Write(p []byte) (int, error) {
	s.stamp(http.StatusOK)
	return s.ResponseWriter.Write(p)
}
func (s *stampingWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// RefuseCrossSite answers 403 to a POST that another site sent. A browser sends `Origin` and
// `Sec-Fetch-Site`; a command-line client sends neither and passes. `same-site` is refused:
// a page on another port of the same host is same-site to the browser and not the dashboard.
func RefuseCrossSite(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && comesFromAnotherSite(r) {
			Fragment(w, http.StatusForbidden, "The request came from another site.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func comesFromAnotherSite(r *http.Request) bool {
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		return true
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return false
	}
	host, ok := strings.CutPrefix(origin, "http://")
	if !ok {
		host, ok = strings.CutPrefix(origin, "https://")
	}
	return !ok || !strings.EqualFold(host, r.Host)
}

// ActiveGame says which Game is active.
type ActiveGame interface {
	Active(ctx context.Context) (ident.GameID, bool)
}

// GameBound is a route that acts on the active Game. The request may name the Game it was
// made for in `X-Chronicler-Game`. A name that is not the active Game, or any name while no
// Game is active, is refused with 409 before the handler runs. With no name and no active
// Game the answer is 400. The handler gets the Game that was active when the request came.
// Of a request refused with 409, onStale is told the name when it is non-nil, and a non-POST
// answer carries the X-Revision of stamper when that is non-nil.
func GameBound(active ActiveGame, words Words, stamper Stamper, onStale func(named string), handle func(w http.ResponseWriter, r *http.Request, game ident.GameID)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		game, ok := active.Active(r.Context())
		if values, present := r.Header[GameRequestHeader]; present && len(values) > 0 {
			raw := strings.TrimSpace(values[0])
			if !ok || raw != game.String() {
				named := raw
				if named == "" {
					named = "empty"
				}
				if onStale != nil {
					onStale(named)
				}
				if stamper != nil && r.Method != http.MethodPost {
					w.Header().Set(RevisionHeader, stamper.Stamp())
				}
				if rl := RequestLogFor(w); rl != nil {
					rl.Reason = "stale-game"
				}
				Refused(w, words, "The active Game changed", "The request named a Game that is no longer active.")
				return
			}
		}
		if !ok {
			if rl := RequestLogFor(w); rl != nil {
				rl.Reason = "no-game"
			}
			Fragment(w, http.StatusBadRequest, capitalised(words.what())+": No active game.")
			return
		}
		handle(w, r, game)
	})
}
