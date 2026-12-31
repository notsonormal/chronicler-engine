package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/presets"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	appsettings "github.com/notsonormal/chronicler-engine/internal/application/settings"
	apptextcheck "github.com/notsonormal/chronicler-engine/internal/application/textcheck"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

type DemoMeta struct {
	Enabled          bool   `json:"enabled"`
	ProviderLabel    string `json:"provider_label"`
	TermsURL         string `json:"terms_url"`
	PrivacyURL       string `json:"privacy_url,omitempty"`
	LockedConnection string `json:"locked_connection_id"`
}

type Deps struct {
	Ledger             *revision.Ledger
	Games              Games
	Settings           *appsettings.Service
	ConnTest           *appsettings.TestService
	Presets            *presets.Service
	Worlds             *catalogue.Worlds
	Characters         *catalogue.Characters
	Personas           *catalogue.Personas
	Triggers           *catalogue.Triggers
	Objectives         *catalogue.Objectives
	Images             *catalogue.Images
	ActionCheck        *apptextcheck.Service
	Engine             jobspec.Engine
	Reader             *views.Reader
	Renderer           *render.Renderer
	Assets             fs.FS
	DataDirs           []string
	ResolveStaticImage StaticImageResolver
	BrowserStorageMode bool
	DemoMode           bool
	DemoMeta           *DemoMeta
	Log                *slog.Logger
}

type server struct {
	Deps
	log   *slog.Logger
	etags sync.Map
	// Embedded files have no time of their own, so every file shares this Last-Modified.
	modified time.Time
	parts    map[string]partRenderer
}

type Server struct {
	http.Handler
	Routes []RouteInfo
}

func New(deps Deps) *Server {
	log := deps.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	s := &server{Deps: deps, log: log, modified: time.Now().UTC().Truncate(time.Second)}
	s.parts = s.partRenderers()
	mux := http.NewServeMux()
	table := s.routeTable()
	routes := make([]RouteInfo, 0, len(table))
	for _, entry := range table {
		routes = append(routes, entry.RouteInfo)
		pattern := entry.Method + " " + entry.Pattern
		switch entry.Scope {
		case ScopeGameBound:
			if entry.Words.Noun == "" || entry.Words.Predicate == "" || entry.gameHandler == nil {
				panic("server: invalid GameBound route " + pattern)
			}
			gh := entry.gameHandler
			wrapped := func(w http.ResponseWriter, r *http.Request, game ident.GameID) {
				if rl := httpkit.RequestLogFor(w); rl != nil {
					rl.Game = game.String()
				}
				gh(w, r, game)
			}
			mux.Handle(pattern, httpkit.GameBound(deps.Games, entry.Words, deps.Ledger, deps.Ledger.StaleRefused, wrapped))
		case ScopeGlobal:
			if entry.Reason == "" || entry.globalHandler == nil {
				panic("server: invalid Global route " + pattern)
			}
			mux.Handle(pattern, entry.globalHandler)
		default:
			panic("server: unknown route scope for " + pattern)
		}
		if entry.Words.Noun != "" {
			other := http.MethodGet
			if entry.Method == http.MethodGet {
				other = http.MethodPost
			}
			mux.HandleFunc(other+" "+entry.Pattern, s.methodNotAllowed(entry.Words))
		}
	}
	base := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/browser-storage/") {
			notFound(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})
	handler := httpkit.StampPosts(deps.Ledger, httpkit.RefuseCrossSite(base))
	return &Server{
		Handler: s.observeRequests(handler),
		Routes:  routes,
	}
}

type responseRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	log         httpkit.RequestLog
}

func (rw *responseRecorder) RequestLog() *httpkit.RequestLog { return &rw.log }

func (rw *responseRecorder) Unwrap() http.ResponseWriter { return rw.ResponseWriter }

func (rw *responseRecorder) WriteHeader(status int) {
	if !rw.wroteHeader {
		rw.status = status
		rw.wroteHeader = true
	}
	rw.ResponseWriter.WriteHeader(status)
}

func (rw *responseRecorder) Write(p []byte) (int, error) {
	if !rw.wroteHeader {
		rw.status = http.StatusOK
		rw.wroteHeader = true
	}
	return rw.ResponseWriter.Write(p)
}

func routeOf(r *http.Request) string {
	if r.Pattern != "" {
		return r.Pattern
	}
	return r.URL.Path
}

func (s *server) observeRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &responseRecorder{ResponseWriter: w}
		panicked := true
		defer func() {
			if !panicked {
				return
			}
			p := recover()
			if err, ok := p.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				panic(p)
			}
			s.log.Error("http panic", "method", r.Method, "route", routeOf(r), "panic", fmt.Sprint(p))
			if !rec.wroteHeader {
				httpkit.Fragment(rec, http.StatusInternalServerError, "Internal server error.")
			}
		}()
		next.ServeHTTP(rec, r)
		panicked = false
		switch {
		case rec.status >= http.StatusInternalServerError:
			attrs := []any{"method", r.Method, "route", routeOf(r), "status", rec.status}
			if rec.log.Game != "" {
				attrs = append(attrs, "game", rec.log.Game)
			}
			if rec.log.Err != "" {
				attrs = append(attrs, "error", rec.log.Err)
			}
			s.log.Error("http internal error", attrs...)
		case rec.status == http.StatusBadRequest || rec.status == http.StatusConflict:
			attrs := []any{"method", r.Method, "route", routeOf(r), "status", rec.status}
			if rec.log.Reason != "" {
				attrs = append(attrs, "reason", rec.log.Reason)
			}
			s.log.Debug("http request refused", attrs...)
		}
	})
}

func (s *server) methodNotAllowed(words httpkit.Words) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			s.Ledger.WriteRejected(http.StatusMethodNotAllowed)
		}
		httpkit.Fragment(w, http.StatusMethodNotAllowed, words.Sentence())
	}
}

func (s *server) index(w http.ResponseWriter, r *http.Request) { s.serve(w, r, "index.html") }

func (s *server) asset(w http.ResponseWriter, r *http.Request) { s.serve(w, r, r.PathValue("file")) }

// The 404 shares a file's revalidation line so a file that appears later is not hidden behind a
// cached miss.
func notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-cache")
	http.NotFound(w, r)
}

// The browser asks again on each load and gets a 304 while the file is the same, so
// `index.html` needs no version in its script URLs.
func (s *server) serve(w http.ResponseWriter, r *http.Request, name string) {
	name = path.Clean(name)
	if !fs.ValidPath(name) {
		notFound(w, r)
		return
	}
	content, err := fs.ReadFile(s.Assets, name)
	if err != nil {
		notFound(w, r)
		return
	}
	etag, ok := s.etags.Load(name)
	if !ok {
		sum := sha256.Sum256(content)
		etag, _ = s.etags.LoadOrStore(name, `"`+hex.EncodeToString(sum[:8])+`"`)
	}
	w.Header().Set("Cache-Control", "no-cache")
	tag, _ := etag.(string)
	w.Header().Set("ETag", tag)
	http.ServeContent(w, r, name, s.modified, bytes.NewReader(content))
}

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func (s *server) changes(w http.ResponseWriter, _ *http.Request) {
	srv, rev := s.Ledger.Changes()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(struct {
		Server         string    `json:"server"`
		Revision       uint64    `json:"revision"`
		BrowserStorage bool      `json:"browser_storage,omitempty"`
		Demo           *DemoMeta `json:"demo,omitempty"`
	}{srv, uint64(rev), s.BrowserStorageMode, s.DemoMeta})
}

func (s *server) isBusy(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if s.Reader.IsBusy(r.Context(), game) {
		_, _ = w.Write([]byte("true"))
		return
	}
	_, _ = w.Write([]byte("false"))
}

func (s *server) debugState(w http.ResponseWriter, r *http.Request, id ident.GameID) {
	view, err := s.Reader.DebugState(r.Context(), id)
	if err != nil {
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Game = id.String()
			rl.Err = err.Error()
		}
		httpkit.Fragment(w, http.StatusInternalServerError, "The debug state was not read.", err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(view)
}

func (s *server) debugBackend(w http.ResponseWriter, r *http.Request) {
	backend, model := s.Reader.NarratorBackend(r.Context())
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(struct {
		BackendName string `json:"backend_name"`
		ModelName   string `json:"model_name"`
	}{backend, model})
}

// The stamp is read before the data, so the answer never carries a stamp newer than its data.
func (s *server) screen(w http.ResponseWriter, r *http.Request) {
	names, problem := partsNamed(r.URL.Query()["parts"])
	gamesPage := 1
	if problem == "" {
		gamesPage, problem = pageParam("games_page", r.URL.Query()["games_page"])
	}
	historyPage := 1
	if problem == "" {
		historyPage, problem = pageParam("history_page", r.URL.Query()["history_page"])
	}
	var rewriteMsg *ident.MessageID
	if problem == "" {
		rewriteMsg, problem = rewriteMessageParam(r.URL.Query()["rewrite_message"], containsString(names, "rewrite-panel"))
	}
	llmFilter, ferr := llmGameFilter(r.URL.Query()["llm_game"])
	if problem == "" && ferr != nil {
		problem = stripSentinel(ferr)
	}
	var worldsSel *views.WorldsSelection
	if problem == "" {
		worldsSel, problem = views.ParseWorldsSelection(r.URL.Query()["worlds_selection"])
	}
	var storyFrom ident.MessageID
	if problem == "" {
		storyFrom, problem = storyFromParam(r.URL.Query()["story_from"])
	}
	var contextMode string
	if problem == "" {
		contextMode, problem = contextModeParam(r.URL.Query()["context_mode"])
	}
	if problem != "" {
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Reason = "invalid-query"
		}
		s.Ledger.ScreenFail("", http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, problem)
		return
	}
	req, stamp, stampRev := s.Ledger.StampScreen()
	serverID, storyRev := s.Ledger.StoryVersion()
	resolved, err := httpkit.ResolveGame(r.Context(), r, s.Games)
	if err != nil {
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Err = err.Error()
		}
		s.Ledger.ScreenFail(req, http.StatusInternalServerError)
		httpkit.Fragment(w, http.StatusInternalServerError, "The screen was not read.", err.Error())
		return
	}
	game := resolved.Game
	missing := resolved.Missing
	var snap jobspec.GameSnapshot
	gameHeader := ""
	reader := s.Reader
	if game != nil {
		id := *game
		gameHeader = id.String()
		snap = s.Engine.Snapshot(r.Context(), id)
		reader = s.Reader.WithSnapshot(id, snap)
	}
	dataVer := s.Ledger.ScreenSnapshot(req, gameHeader, snap.Status.Busy, snap.HasPending)
	storyToken := queryLast(r.URL.Query()["story_token"])
	tokenPrefix := ""
	if game != nil {
		tokenPrefix = storyTokenPrefix(serverID, *game, storyRev, snap)
	}
	opts := screenOptions{gamesPage: gamesPage, historyPage: historyPage, rewriteMessage: rewriteMsg, llmFilter: llmFilter, worldsSel: worldsSel, storyFrom: storyFrom, contextMode: contextMode, missingGame: missing, busy: snap.Status.Busy}
	var body strings.Builder
	for _, name := range names {
		if name == "story-log" && game != nil {
			if storyToken != "" && storyTokenMatches(storyToken, tokenPrefix, storyFrom) {
				body.WriteString(`<template data-part="story-log" data-unchanged></template>`)
				continue
			}
			html, firstID, err := s.renderStoryLog(r.Context(), reader, *game, storyFrom)
			if err != nil {
				if rl := httpkit.RequestLogFor(w); rl != nil {
					rl.Game = game.String()
					rl.Err = err.Error()
				}
				s.Ledger.ScreenFail(req, http.StatusInternalServerError)
				httpkit.Fragment(w, http.StatusInternalServerError, "Failed to render "+name+": "+err.Error())
				return
			}
			tok := formatStoryToken(tokenPrefix, storyFrom, firstID)
			body.WriteString(`<template data-part="story-log" data-token="` + tok + `">` + html + `</template>`)
			continue
		}
		html, err := s.renderPart(r.Context(), reader, name, game, opts)
		if err != nil {
			if rl := httpkit.RequestLogFor(w); rl != nil {
				if game != nil {
					rl.Game = game.String()
				}
				rl.Err = err.Error()
			}
			s.Ledger.ScreenFail(req, http.StatusInternalServerError)
			httpkit.Fragment(w, http.StatusInternalServerError, "Failed to render "+name+": "+err.Error())
			return
		}
		body.WriteString(`<template data-part="` + name + `">` + html + `</template>`)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set(httpkit.RevisionHeader, stamp)
	w.Header().Set(httpkit.GameAnswerHeader, gameHeader)
	if missing {
		w.Header().Set(httpkit.GameMissingHeader, "1")
	}
	s.Ledger.ScreenRespond(req, stampRev, gameHeader, dataVer, snap.Status.Busy, snap.HasPending)
	_, _ = w.Write([]byte(body.String()))
}

func queryLast(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[len(values)-1]
}

func storyTokenPrefix(serverID string, game ident.GameID, storyRev uint32, snap jobspec.GameSnapshot) string {
	pendingDigest := "0"
	if snap.HasPending {
		h := fnv.New64a()
		_, _ = h.Write([]byte(snap.Pending))
		pendingDigest = fmt.Sprintf("%x-%d", h.Sum64(), len(snap.Pending))
	}
	return fmt.Sprintf("%s:%d:%d:%t:%t:%d:%s",
		serverID, game, storyRev, snap.Status.Busy, snap.HasPending, snap.PendingAfterID, pendingDigest)
}

func formatStoryToken(prefix string, storyFrom, firstID ident.MessageID) string {
	return fmt.Sprintf("%s:%d:%d", prefix, storyFrom, firstID)
}

func storyTokenMatches(token, prefix string, storyFrom ident.MessageID) bool {
	rest, ok := strings.CutPrefix(token, prefix+":")
	if !ok {
		return false
	}
	rawFrom, rawFirst, ok := strings.Cut(rest, ":")
	if !ok {
		return false
	}
	tokFrom, err1 := strconv.ParseInt(rawFrom, 10, 64)
	tokFirst, err2 := strconv.ParseInt(rawFirst, 10, 64)
	if err1 != nil || err2 != nil {
		return false
	}
	if ident.MessageID(tokFrom) == storyFrom {
		return true
	}
	// The first load of a Game omits story_from (0) and then records the first shown Message ID;
	// at the same storyRev and snapshot, passing that ID renders the identical slice.
	return tokFrom == 0 && storyFrom > 0 && ident.MessageID(tokFirst) == storyFrom
}

func (s *server) renderStoryLog(ctx context.Context, reader *views.Reader, game ident.GameID, storyFrom ident.MessageID) (string, ident.MessageID, error) {
	view, err := reader.StoryLog(ctx, game, storyFrom)
	if err != nil {
		return "", 0, err
	}
	html, err := s.Renderer.StoryLog(view)
	if err != nil {
		return "", 0, err
	}
	var firstID ident.MessageID
	if len(view.Entries) > 0 {
		firstID = view.Entries[0].ID
	}
	return html, firstID, nil
}

func llmGameFilter(values []string) (*calls.GameFilter, error) {
	if len(values) == 0 {
		return nil, nil
	}
	return calls.ParseGameFilter(values[len(values)-1], true)
}

func (s *server) renderPart(ctx context.Context, reader *views.Reader, name string, game *ident.GameID, opts screenOptions) (string, error) {
	if build, ok := s.parts[name]; ok {
		return build(ctx, reader, game, opts)
	}
	return "", nil
}

func partsNamed(values []string) (names []string, problem string) {
	if len(values) != 1 {
		return nil, "The parts query names no part"
	}
	for _, raw := range strings.Split(values[0], ",") {
		name := strings.TrimSpace(raw)
		switch {
		case name == "":
			if strings.TrimSpace(strings.ReplaceAll(values[0], ",", "")) == "" {
				return nil, "The parts query names no part"
			}
			return nil, "The parts query holds an empty part name"
		case !render.IsKnownPart(name):
			return nil, `Unknown screen part "` + name + `"`
		case containsString(names, name):
			return nil, `Screen part "` + name + `" is named twice`
		}
		names = append(names, name)
	}
	return names, ""
}

func pageParam(name string, values []string) (int, string) {
	if len(values) == 0 {
		return 1, ""
	}
	raw := values[len(values)-1]
	page, err := strconv.Atoi(raw)
	if err != nil || page < 1 {
		return 0, name + ` "` + raw + `" is not a page number: pages count from 1`
	}
	return page, ""
}

func rewriteMessageParam(values []string, panelNamed bool) (*ident.MessageID, string) {
	if len(values) == 0 {
		if panelNamed {
			return nil, "The part rewrite-panel needs rewrite_message, the id of its Message"
		}
		return nil, ""
	}
	raw := values[len(values)-1]
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 0 {
		return nil, `rewrite_message "` + raw + `" is not the id of a Message`
	}
	mid := ident.MessageID(id)
	return &mid, ""
}

func storyFromParam(values []string) (ident.MessageID, string) {
	if len(values) == 0 {
		return 0, ""
	}
	raw := values[len(values)-1]
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 1 {
		return 0, `story_from "` + raw + `" is not a valid Message id`
	}
	return ident.MessageID(id), ""
}

func contextModeParam(values []string) (string, string) {
	if len(values) == 0 {
		return "next", ""
	}
	raw := values[len(values)-1]
	switch raw {
	case "", "next":
		return "next", ""
	case "sent":
		return "sent", ""
	default:
		return "", `context_mode "` + raw + `" is not valid: use next or sent`
	}
}

func containsString(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

type screenOptions struct {
	gamesPage      int
	historyPage    int
	rewriteMessage *ident.MessageID
	llmFilter      *calls.GameFilter
	worldsSel      *views.WorldsSelection
	storyFrom      ident.MessageID
	contextMode    string
	missingGame    bool
	busy           bool
}

type partRenderer func(ctx context.Context, reader *views.Reader, game *ident.GameID, opts screenOptions) (string, error)

// partRenderers has one entry for each of `render.KnownParts`; a test keeps the two in step.
func (s *server) partRenderers() map[string]partRenderer {
	onGame := func(build func(ctx context.Context, reader *views.Reader, game ident.GameID) (string, error)) partRenderer {
		return func(ctx context.Context, reader *views.Reader, game *ident.GameID, _ screenOptions) (string, error) {
			if game == nil {
				return "", nil
			}
			return build(ctx, reader, *game)
		}
	}
	return map[string]partRenderer{
		"header": func(ctx context.Context, reader *views.Reader, game *ident.GameID, opts screenOptions) (string, error) {
			header, err := reader.Header(ctx, game, opts.missingGame)
			if err != nil {
				s.log.Error("the Game could not be read", "game", game.String(), "error", err)
			}
			return s.Renderer.Header(header)
		},
		"failure-banner": func(ctx context.Context, reader *views.Reader, _ *ident.GameID, _ screenOptions) (string, error) {
			roles, err := reader.FailureBanner(ctx)
			if err != nil {
				return "", err
			}
			return s.Renderer.FailureBanner(roles)
		},
		"options-dock": onGame(func(ctx context.Context, reader *views.Reader, game ident.GameID) (string, error) {
			view, err := reader.OptionsDock(ctx, game)
			if err != nil {
				return "", err
			}
			return s.Renderer.OptionsDock(view)
		}),
		"more-actions-control": func(ctx context.Context, reader *views.Reader, game *ident.GameID, _ screenOptions) (string, error) {
			disabled := game != nil && reader.MoreActionsDisabled(ctx, *game)
			return s.Renderer.MoreActions(disabled)
		},
		"autoplay-start-control": func(ctx context.Context, reader *views.Reader, game *ident.GameID, _ screenOptions) (string, error) {
			disabled := game != nil && reader.AutoplayStartDisabled(ctx, *game)
			return s.Renderer.AutoplayStart(disabled)
		},
		"autoplay-controls": func(ctx context.Context, reader *views.Reader, game *ident.GameID, _ screenOptions) (string, error) {
			showsStop := game != nil && reader.AutoplayStopShown(ctx, *game)
			return s.Renderer.AutoplayControls(showsStop)
		},
		"story-log": func(ctx context.Context, reader *views.Reader, game *ident.GameID, opts screenOptions) (string, error) {
			if game == nil {
				return "", nil
			}
			html, _, err := s.renderStoryLog(ctx, reader, *game, opts.storyFrom)
			return html, err
		},
		"visual-sidebar": onGame(func(ctx context.Context, reader *views.Reader, game ident.GameID) (string, error) {
			view, err := reader.Sidebar(ctx, game)
			if err != nil {
				return "", err
			}
			return s.Renderer.Sidebar(view)
		}),
		"rewrite-panel": func(ctx context.Context, reader *views.Reader, game *ident.GameID, opts screenOptions) (string, error) {
			if game == nil || opts.rewriteMessage == nil {
				return "", nil
			}
			view, err := reader.RewritePanel(ctx, *game, *opts.rewriteMessage)
			if err != nil {
				return "", err
			}
			return s.Renderer.RewritePanel(view)
		},
		"send-control": func(ctx context.Context, reader *views.Reader, game *ident.GameID, _ screenOptions) (string, error) {
			mode := views.SendIdle
			if game != nil {
				mode = reader.SendMode(ctx, *game)
			}
			return s.Renderer.SendControl(mode)
		},
		"status-display": func(ctx context.Context, reader *views.Reader, game *ident.GameID, _ screenOptions) (string, error) {
			if game == nil {
				return s.Renderer.Status(views.Status{})
			}
			return s.Renderer.Status(reader.Status(ctx, *game))
		},
		"context": func(ctx context.Context, reader *views.Reader, game *ident.GameID, opts screenOptions) (string, error) {
			if game == nil {
				return s.Renderer.ContextEmpty(opts.missingGame)
			}
			if opts.contextMode == "sent" {
				view, err := reader.ContextSent(ctx, *game, opts.busy)
				if err != nil {
					return "", err
				}
				return s.Renderer.ContextSent(view)
			}
			view, err := reader.Context(ctx, *game, opts.busy)
			if err != nil {
				return "", err
			}
			return s.Renderer.Context(view)
		},
		"story-history": func(ctx context.Context, reader *views.Reader, game *ident.GameID, opts screenOptions) (string, error) {
			if game == nil {
				return "", nil
			}
			view, err := reader.StoryHistory(ctx, *game, opts.historyPage)
			if err != nil {
				return "", err
			}
			return s.Renderer.StoryHistory(view)
		},
		"settings": func(ctx context.Context, reader *views.Reader, _ *ident.GameID, _ screenOptions) (string, error) {
			view, err := reader.Settings(ctx)
			if err != nil {
				return "", err
			}
			return s.Renderer.Settings(view)
		},
		"prompt-presets": func(ctx context.Context, reader *views.Reader, game *ident.GameID, _ screenOptions) (string, error) {
			view, err := reader.PromptPresets(ctx, game)
			if err != nil {
				return "", err
			}
			return s.Renderer.PromptPresets(view)
		},
		"worlds": func(ctx context.Context, reader *views.Reader, _ *ident.GameID, opts screenOptions) (string, error) {
			view, err := reader.WorldsPanel(ctx, opts.worldsSel)
			if err != nil {
				return "", err
			}
			return s.Renderer.Worlds(view)
		},
		"games": func(ctx context.Context, reader *views.Reader, game *ident.GameID, opts screenOptions) (string, error) {
			view, err := reader.GamesPanel(ctx, game, opts.gamesPage, opts.missingGame)
			if err != nil {
				return "", err
			}
			return s.Renderer.Games(view)
		},
		"llm-messages": func(ctx context.Context, reader *views.Reader, game *ident.GameID, opts screenOptions) (string, error) {
			view, err := reader.LLMMessages(ctx, game, opts.llmFilter)
			if err != nil {
				return "", err
			}
			return s.Renderer.LLMMessages(view)
		},
	}
}
