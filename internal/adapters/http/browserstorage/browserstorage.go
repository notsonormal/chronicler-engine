package browserstorage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/visitors"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	defaultMaxRestoreBytes int64 = 32 * 1024 * 1024
	maxGenerationPartBytes int64 = 64
)

type RestoreRequest struct {
	State  []byte
	Games  map[ident.GameID][]byte
	Images map[string][]byte
}

type RestoreFunc func(ctx context.Context, generation uint64, req RestoreRequest) (visitors.Session, error)

type Deps struct {
	SchemaVersion int
	Visitors      *visitors.Manager
	MaxBytes      int64
	Restore       RestoreFunc
	Log           *slog.Logger
}

type handler struct {
	schemaVersion int
	visitors      *visitors.Manager
	maxBytes      int64
	restore       RestoreFunc
	log           *slog.Logger
}

type Route struct {
	Method  string
	Pattern string
}

type routeEntry struct {
	Route
	handle http.HandlerFunc
}

func (h *handler) routeTable() []routeEntry {
	return []routeEntry{
		{Route: Route{Method: http.MethodGet, Pattern: "/browser-storage/manifest"}, handle: h.manifest},
		{Route: Route{Method: http.MethodGet, Pattern: "/browser-storage/state"}, handle: h.state},
		{Route: Route{Method: http.MethodGet, Pattern: "/browser-storage/game"}, handle: h.game},
		{Route: Route{Method: http.MethodGet, Pattern: "/browser-storage/image"}, handle: h.image},
		{Route: Route{Method: http.MethodPost, Pattern: "/browser-storage/restore"}, handle: h.handleRestore},
		{Route: Route{Method: http.MethodPost, Pattern: "/browser-storage/forget"}, handle: h.forget},
	}
}

func Routes() []Route {
	table := (&handler{}).routeTable()
	out := make([]Route, len(table))
	for i, entry := range table {
		out[i] = entry.Route
	}
	return out
}

func New(deps Deps) (http.Handler, error) {
	if deps.Visitors == nil {
		return nil, errors.New("browserstorage: visitors manager must not be nil")
	}
	if deps.Restore == nil {
		return nil, errors.New("browserstorage: restore function must not be nil")
	}
	ver := deps.SchemaVersion
	if ver <= 0 {
		ver = 1
	}
	maxBytes := deps.MaxBytes
	if maxBytes <= 0 {
		maxBytes = defaultMaxRestoreBytes
	}
	log := deps.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h := &handler{
		schemaVersion: ver,
		visitors:      deps.Visitors,
		maxBytes:      maxBytes,
		restore:       deps.Restore,
		log:           log,
	}
	mux := http.NewServeMux()
	for _, entry := range h.routeTable() {
		mux.HandleFunc(entry.Method+" "+entry.Pattern, entry.handle)
	}
	return mux, nil
}

func (h *handler) acquireSnapshot(w http.ResponseWriter, r *http.Request) (visitors.SaveSnapshot, bool) {
	sess, _, release, err := h.visitors.AcquireSaveSession(w, r)
	if err != nil {
		h.writeAcquireError(w, err)
		return visitors.SaveSnapshot{}, false
	}
	defer release()
	if sess == nil {
		writeJSONError(w, http.StatusInternalServerError, "browser storage snapshot is unavailable")
		return visitors.SaveSnapshot{}, false
	}
	snap, err := sess.SaveSnapshot()
	if err != nil {
		h.log.Error("failed to encode browser storage snapshot", "error", err)
		writeJSONError(w, http.StatusInternalServerError, "could not prepare browser storage")
		return visitors.SaveSnapshot{}, false
	}
	return snap, true
}

func (h *handler) manifest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	snap, ok := h.acquireSnapshot(w, r)
	if !ok {
		return
	}
	games := make(map[string]string, len(snap.Games))
	for id, blob := range snap.Games {
		games[id.String()] = blob.Hash
	}
	images := snap.ImageHashes
	if images == nil {
		images = []string{}
	}
	imageWireHashes := make(map[string]string, len(snap.Images))
	for hash, blob := range snap.Images {
		imageWireHashes[hash] = blob.Hash
	}
	writeJSON(w, http.StatusOK, struct {
		SchemaVersion   int               `json:"schema_version"`
		Server          string            `json:"server"`
		Revision        uint32            `json:"revision"`
		Generation      uint64            `json:"generation"`
		Fresh           bool              `json:"fresh"`
		StateHash       string            `json:"state_hash"`
		Games           map[string]string `json:"games"`
		Images          []string          `json:"images"`
		ImageWireHashes map[string]string `json:"image_wire_hashes"`
	}{
		SchemaVersion:   h.schemaVersion,
		Server:          snap.ServerID,
		Revision:        snap.Revision,
		Generation:      snap.Generation,
		Fresh:           snap.Fresh,
		StateHash:       snap.StateHash,
		Games:           games,
		Images:          images,
		ImageWireHashes: imageWireHashes,
	})
}

func (h *handler) state(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	snap, ok := h.acquireSnapshot(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Browser-Storage-Hash", snap.StateHash)
	w.Header().Set("X-Browser-Storage-Generation", strconv.FormatUint(snap.Generation, 10))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(snap.State)
}

func (h *handler) game(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	gid, ok := httpkit.ParseGameID(r.URL.Query().Get("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	snap, ok := h.acquireSnapshot(w, r)
	if !ok {
		return
	}
	blob, exists := snap.Games[gid]
	if !exists {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Browser-Storage-Hash", blob.Hash)
	w.Header().Set("X-Browser-Storage-Generation", strconv.FormatUint(snap.Generation, 10))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(blob.Data)
}

func (h *handler) image(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	hash := r.URL.Query().Get("hash")
	if !world.IsValidImageHash(hash) {
		http.NotFound(w, r)
		return
	}
	snap, ok := h.acquireSnapshot(w, r)
	if !ok {
		return
	}
	blob, exists := snap.Images[hash]
	if !exists {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Browser-Storage-Hash", blob.Hash)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(blob.Data)
}

func (h *handler) handleRestore(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	var (
		hasHeaderGen bool
		headerGen    uint64
	)
	if rawGen := r.Header.Get("X-Browser-Storage-Generation"); rawGen != "" {
		parsed, err := strconv.ParseUint(strings.TrimSpace(rawGen), 10, 64)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid generation header")
			return
		}
		hasHeaderGen = true
		headerGen = parsed
		if meta, err := h.visitors.CheckRestore(r, headerGen); err != nil {
			h.writeRestoreError(w, meta, err)
			return
		}
	} else if err := h.visitors.CheckRestoreCapacity(r); err != nil {
		h.writeRestoreError(w, visitors.SessionMeta{}, err)
		return
	}

	overhead := max(h.maxBytes/4, 256*1024)
	bodyCap := h.maxBytes + overhead
	r.Body = http.MaxBytesReader(w, r.Body, bodyCap)

	mr, err := r.MultipartReader()
	if err != nil {
		if isMaxBytesError(err) {
			writeJSONError(w, http.StatusRequestEntityTooLarge, "browser storage exceeds size limit")
			return
		}
		writeJSONError(w, http.StatusBadRequest, "invalid multipart restore request")
		return
	}

	var (
		hasGen     bool
		gen        uint64
		hasState   bool
		stateBytes []byte
		games      = map[ident.GameID][]byte{}
		images     = map[string][]byte{}
		totalRead  int64
	)

	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			if isMaxBytesError(err) {
				writeJSONError(w, http.StatusRequestEntityTooLarge, "browser storage exceeds size limit")
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid multipart part")
			return
		}
		name := part.FormName()
		partLimit := bodyCap - totalRead
		if name == "generation" && partLimit > maxGenerationPartBytes {
			partLimit = maxGenerationPartBytes
		}
		data, readErr := readPartBounded(part, partLimit)
		_ = part.Close()
		if readErr != nil {
			if isMaxBytesError(readErr) {
				writeJSONError(w, http.StatusRequestEntityTooLarge, "browser storage exceeds size limit")
				return
			}
			if errors.Is(readErr, errPartTooLarge) {
				if name == "generation" {
					writeJSONError(w, http.StatusBadRequest, "invalid generation value")
					return
				}
				writeJSONError(w, http.StatusRequestEntityTooLarge, "browser storage exceeds size limit")
				return
			}
			writeJSONError(w, http.StatusBadRequest, "could not read restore part")
			return
		}
		totalRead += int64(len(data))

		switch {
		case name == "generation":
			if hasGen {
				writeJSONError(w, http.StatusBadRequest, "duplicate generation part")
				return
			}
			parsed, perr := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
			if perr != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid generation value")
				return
			}
			if hasHeaderGen && parsed != headerGen {
				writeJSONError(w, http.StatusBadRequest, "generation header does not match generation part")
				return
			}
			hasGen = true
			gen = parsed
			if !hasHeaderGen {
				if meta, err := h.visitors.CheckRestore(r, gen); err != nil {
					h.writeRestoreError(w, meta, err)
					return
				}
			}
		case name == "state":
			if hasState || len(data) == 0 {
				writeJSONError(w, http.StatusBadRequest, "missing or duplicate state part")
				return
			}
			hasState = true
			stateBytes = data
		case strings.HasPrefix(name, "game:"):
			rawID := strings.TrimPrefix(name, "game:")
			gid, ok := httpkit.ParseGameID(rawID)
			if !ok || len(data) == 0 {
				writeJSONError(w, http.StatusBadRequest, "invalid game part")
				return
			}
			if _, dup := games[gid]; dup {
				writeJSONError(w, http.StatusBadRequest, "duplicate game part")
				return
			}
			games[gid] = data
		case strings.HasPrefix(name, "image:"):
			hash := strings.TrimPrefix(name, "image:")
			if !world.IsValidImageHash(hash) || len(data) == 0 {
				writeJSONError(w, http.StatusBadRequest, "invalid image part")
				return
			}
			if _, dup := images[hash]; dup {
				writeJSONError(w, http.StatusBadRequest, "duplicate image part")
				return
			}
			images[hash] = data
		default:
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unknown restore part %q", name))
			return
		}
	}

	if !hasGen || !hasState {
		writeJSONError(w, http.StatusBadRequest, "restore requires generation and state parts")
		return
	}

	replaced, meta, err := h.visitors.ReplaceSession(w, r, gen, func(ctx context.Context) (visitors.Session, error) {
		return h.restore(ctx, gen, RestoreRequest{
			State:  stateBytes,
			Games:  games,
			Images: images,
		})
	})
	if err != nil {
		h.writeRestoreError(w, meta, err)
		return
	}
	if !replaced {
		writeJSONError(w, http.StatusConflict, "stale browser storage generation")
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Server     string `json:"server"`
		Revision   uint32 `json:"revision"`
		Generation uint64 `json:"generation"`
	}{
		Server:     meta.ServerID,
		Revision:   meta.Revision,
		Generation: meta.Generation,
	})
}

func (h *handler) writeRestoreError(w http.ResponseWriter, meta visitors.SessionMeta, err error) {
	switch {
	case errors.Is(err, visitors.ErrStaleSave):
		writeJSON(w, http.StatusConflict, struct {
			Server     string `json:"server"`
			Revision   uint32 `json:"revision"`
			Generation uint64 `json:"generation"`
		}{
			Server:     meta.ServerID,
			Revision:   meta.Revision,
			Generation: meta.Generation,
		})
	case errors.Is(err, visitors.ErrSessionForgotten):
		writeJSONError(w, http.StatusConflict, "visitor session was forgotten")
	case errors.Is(err, errtext.ErrStorageLimit):
		writeJSONError(w, http.StatusRequestEntityTooLarge, "visitor storage limit reached")
	case errors.Is(err, visitors.ErrAtCapacity):
		w.Header().Set("Retry-After", "60")
		writeJSONError(w, http.StatusServiceUnavailable, "server capacity reached")
	case errors.Is(err, visitors.ErrManagerClosed):
		writeJSONError(w, http.StatusServiceUnavailable, "server is shutting down")
	case errors.Is(err, errtext.ErrInvalidInput),
		errors.Is(err, errtext.ErrNotFound),
		errors.Is(err, errtext.ErrKeyReserved),
		errors.Is(err, errtext.ErrDuplicateName),
		errors.Is(err, errtext.ErrInUse),
		errors.Is(err, errtext.ErrReadOnly),
		errors.Is(err, errtext.ErrPresetModeNotAllowed):
		writeJSONError(w, http.StatusBadRequest, err.Error())
	default:
		h.log.Error("browser storage restore failed", "error", err)
		writeJSONError(w, http.StatusInternalServerError, "could not restore browser storage")
	}
}

func (h *handler) forget(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	h.visitors.ForgetSession(w, r)
	writeJSON(w, http.StatusOK, struct {
		OK bool `json:"ok"`
	}{OK: true})
}

func (h *handler) writeAcquireError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, visitors.ErrAtCapacity):
		w.Header().Set("Retry-After", "60")
		writeJSONError(w, http.StatusServiceUnavailable, "server capacity reached")
	case errors.Is(err, visitors.ErrManagerClosed):
		writeJSONError(w, http.StatusServiceUnavailable, "server is shutting down")
	default:
		h.log.Error("failed to acquire visitor session", "error", err)
		writeJSONError(w, http.StatusInternalServerError, "could not start visitor session")
	}
}

var errPartTooLarge = errors.New("part exceeds restore limit")

func readPartBounded(r io.Reader, remaining int64) ([]byte, error) {
	if remaining < 0 {
		return nil, errPartTooLarge
	}
	limited := io.LimitReader(r, remaining+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > remaining {
		return nil, errPartTooLarge
	}
	return data, nil
}

func isMaxBytesError(err error) bool {
	var maxErr *http.MaxBytesError
	return errors.As(err, &maxErr)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, struct {
		Error string `json:"error"`
	}{Error: message})
}
