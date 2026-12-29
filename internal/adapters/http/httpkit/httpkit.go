// Package httpkit holds the rules that every route of the server shares: the two-line body
// of a refused request, the revision stamp on each POST answer, the refusal of a request
// from another site, and the guard of a route that acts on a named or initial Game.
package httpkit

import (
	"context"
	"html"
	"net/http"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// Header names of the screen protocol.
const (
	RevisionHeader    = "X-Revision"
	GameAnswerHeader  = "X-Game"
	GameRequestHeader = "X-Chronicler-Game"
	GameMissingHeader = "X-Game-Missing"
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
// own line says why. `reason` is `The Game is gone`, `The Game is busy`, and so on.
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

// ParseGameID parses a positive decimal Game ID.
func ParseGameID(raw string) (ident.GameID, bool) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id < 1 {
		return 0, false
	}
	return ident.GameID(id), true
}

// NamedGame reads the Game named on r from X-Chronicler-Game (checked first) or a non-empty
// ?game= query parameter.
func NamedGame(r *http.Request) (raw string, id ident.GameID, present bool, valid bool) {
	if values, has := r.Header[GameRequestHeader]; has && len(values) > 0 {
		raw = strings.TrimSpace(values[0])
		id, valid = ParseGameID(raw)
		return raw, id, true, valid
	}
	if values := r.URL.Query()["game"]; len(values) > 0 {
		q := strings.TrimSpace(values[len(values)-1])
		if q != "" {
			id, valid = ParseGameID(q)
			return q, id, true, valid
		}
	}
	return "", 0, false, false
}

// GameLookup resolves the initial Game (when a request names none) and checks whether a named
// Game exists.
type GameLookup interface {
	Initial(ctx context.Context) (ident.GameID, bool)
	Exists(ctx context.Context, id ident.GameID) (bool, error)
}

// ResolvedGame is the result of resolving the Game named on a request or falling back to
// lookup.Initial when no Game is named.
type ResolvedGame struct {
	Game      *ident.GameID
	Missing   bool
	StaleName string
}

// ResolveGame resolves the Game named on r (via X-Chronicler-Game or ?game=) if present, or
// falls back to lookup.Initial when r names none. If r names an invalid or unknown Game,
// Missing is true and StaleName holds the named value.
func ResolveGame(ctx context.Context, r *http.Request, lookup GameLookup) (ResolvedGame, error) {
	if raw, id, present, valid := NamedGame(r); present {
		if !valid {
			if raw == "" {
				raw = "empty"
			}
			return ResolvedGame{Missing: true, StaleName: raw}, nil
		}
		exists, err := lookup.Exists(ctx, id)
		if err != nil {
			return ResolvedGame{}, err
		}
		if !exists {
			return ResolvedGame{Missing: true, StaleName: id.String()}, nil
		}
		return ResolvedGame{Game: &id}, nil
	}
	if id, ok := lookup.Initial(ctx); ok {
		return ResolvedGame{Game: &id}, nil
	}
	return ResolvedGame{}, nil
}

// GameBound is a route that acts on a named Game (or the initial Game when the request names
// none). It refuses a request whose named Game is invalid or missing before running handle, and
// refuses a request with no named and no initial Game with 400. Of a request refused with 409,
// onStale is told the name when it is non-nil, and a non-POST answer carries the X-Revision of
// stamper when that is non-nil.
func GameBound(lookup GameLookup, words Words, stamper Stamper, onStale func(named string), handle func(w http.ResponseWriter, r *http.Request, game ident.GameID)) http.Handler {
	refuseGone := func(w http.ResponseWriter, r *http.Request, named string) {
		if onStale != nil {
			onStale(named)
		}
		if stamper != nil && r.Method != http.MethodPost {
			w.Header().Set(RevisionHeader, stamper.Stamp())
		}
		if rl := RequestLogFor(w); rl != nil {
			rl.Reason = "stale-game"
		}
		Refused(w, words, "The Game is gone", "The request named a Game that does not exist.")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resolved, err := ResolveGame(r.Context(), r, lookup)
		if err != nil {
			if rl := RequestLogFor(w); rl != nil {
				rl.Err = err.Error()
			}
			Fragment(w, http.StatusInternalServerError, capitalised(words.what())+".", err.Error())
			return
		}
		if resolved.Missing {
			refuseGone(w, r, resolved.StaleName)
			return
		}
		if resolved.Game == nil {
			if rl := RequestLogFor(w); rl != nil {
				rl.Reason = "no-game"
			}
			Fragment(w, http.StatusBadRequest, capitalised(words.what())+": No active game.")
			return
		}
		handle(w, r, *resolved.Game)
	})
}
