package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/browserstorage"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
)

type StaticDeps struct {
	Assets             fs.FS
	DataDirs           []string
	ResolveStaticImage StaticImageResolver
	BrowserStorage     http.Handler
	DemoMode           bool
	Log                *slog.Logger
}

type assetServer struct {
	assets             fs.FS
	dataDirs           []string
	resolveStaticImage StaticImageResolver
	etags              sync.Map
	// Embedded files have no time of their own, so every file shares this Last-Modified.
	modified time.Time
}

func newAssetServer(assets fs.FS, dataDirs []string, resolve StaticImageResolver) *assetServer {
	return &assetServer{
		assets:             assets,
		dataDirs:           dataDirs,
		resolveStaticImage: resolve,
		modified:           time.Now().UTC().Truncate(time.Second),
	}
}

func (a *assetServer) routes() []routeEntry {
	return []routeEntry{
		{
			RouteInfo:     RouteInfo{Method: http.MethodGet, Pattern: "/health", Scope: ScopeGlobal, Reason: "reports server liveness without game or instance data"},
			staticOnly:    true,
			globalHandler: http.HandlerFunc(a.health),
		},
		{
			RouteInfo:     RouteInfo{Method: http.MethodGet, Pattern: "/{$}", Scope: ScopeGlobal, Reason: "serves the dashboard shell HTML"},
			globalHandler: http.HandlerFunc(a.index),
		},
		{
			RouteInfo:     RouteInfo{Method: http.MethodGet, Pattern: "/assets/{file...}", Scope: ScopeGlobal, Reason: "serves static dashboard JS and CSS assets"},
			staticOnly:    true,
			globalHandler: http.HandlerFunc(a.asset),
		},
		{
			RouteInfo:     RouteInfo{Method: http.MethodGet, Pattern: "/{file...}", Scope: ScopeGlobal, Reason: "serves root-level static shell files and 404s per dashboard.md"},
			staticOnly:    true,
			globalHandler: http.HandlerFunc(a.asset),
		},
		{
			RouteInfo:     RouteInfo{Method: http.MethodGet, Pattern: "/data/images/", Scope: ScopeGlobal, Reason: "serves static World and Character portrait images"},
			staticOnly:    true,
			globalHandler: http.StripPrefix("/data/images/", dataImagesHandler(a.dataDirs, a.resolveStaticImage)),
		},
	}
}

func (a *assetServer) index(w http.ResponseWriter, r *http.Request) { a.serve(w, r, "index.html") }

func (a *assetServer) asset(w http.ResponseWriter, r *http.Request) {
	a.serve(w, r, r.PathValue("file"))
}

// The 404 shares a file's revalidation line so a file that appears later is not hidden behind a
// cached miss.
func notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-cache")
	http.NotFound(w, r)
}

// The browser asks again on each load and gets a 304 while the file is the same, so
// `index.html` needs no version in its script URLs.
func (a *assetServer) serve(w http.ResponseWriter, r *http.Request, name string) {
	name = path.Clean(name)
	if a.assets == nil || !fs.ValidPath(name) {
		notFound(w, r)
		return
	}
	content, err := fs.ReadFile(a.assets, name)
	if err != nil {
		notFound(w, r)
		return
	}
	etag, ok := a.etags.Load(name)
	if !ok {
		sum := sha256.Sum256(content)
		etag, _ = a.etags.LoadOrStore(name, `"`+hex.EncodeToString(sum[:8])+`"`)
	}
	w.Header().Set("Cache-Control", "no-cache")
	tag, _ := etag.(string)
	w.Header().Set("ETag", tag)
	http.ServeContent(w, r, name, a.modified, bytes.NewReader(content))
}

func (a *assetServer) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func (a *assetServer) hasRootFile(urlPath string) bool {
	if a.assets == nil {
		return false
	}
	name := path.Clean(strings.TrimPrefix(urlPath, "/"))
	if !fs.ValidPath(name) {
		return false
	}
	info, err := fs.Stat(a.assets, name)
	return err == nil && !info.IsDir()
}

func NewStaticMiddleware(deps StaticDeps, next http.Handler) http.Handler {
	log := deps.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	assets := newAssetServer(deps.Assets, deps.DataDirs, deps.ResolveStaticImage)
	staticRoutes := http.NewServeMux()
	staticPaths := http.NewServeMux()
	nop := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	staticHandled := make(map[string]bool)
	for _, entry := range assets.routes() {
		if entry.staticOnly {
			pattern := entry.Method + " " + entry.Pattern
			staticRoutes.Handle(pattern, entry.globalHandler)
			staticHandled[pattern] = true
			if entry.Pattern != "/{file...}" {
				staticPaths.Handle(entry.Pattern, nop)
			}
		}
	}

	appRoutes := newAppRouteMatcher(Routes(deps.DemoMode), staticHandled)
	browserStorageRoutes := newBrowserStorageRouteMatcher(browserstorage.Routes())
	handleStatic := observeRequests(log, httpkit.RefuseCrossSite(staticRoutes))
	var handleBrowserStorage http.Handler
	if deps.BrowserStorage != nil {
		handleBrowserStorage = observeRequests(log, httpkit.RefuseCrossSite(deps.BrowserStorage))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if handleBrowserStorage != nil {
			if _, pattern := browserStorageRoutes.Handler(r); pattern != "" {
				handleBrowserStorage.ServeHTTP(w, r)
				return
			}
		}
		if _, pattern := appRoutes.Handler(r); pattern != "" {
			if next != nil {
				next.ServeHTTP(w, r)
				return
			}
			notFound(w, r)
			return
		}
		if _, pattern := staticPaths.Handler(r); pattern != "" {
			handleStatic.ServeHTTP(w, r)
			return
		}
		if _, pattern := staticRoutes.Handler(r); pattern != "" || assets.hasRootFile(r.URL.Path) {
			handleStatic.ServeHTTP(w, r)
			return
		}
		notFound(w, r)
	})
}

func newBrowserStorageRouteMatcher(routes []browserstorage.Route) *http.ServeMux {
	routeMatcher := http.NewServeMux()
	nop := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	for _, r := range routes {
		routeMatcher.Handle(r.Pattern, nop)
	}
	return routeMatcher
}

func newAppRouteMatcher(routes []RouteInfo, skip map[string]bool) *http.ServeMux {
	routeMatcher := http.NewServeMux()
	nop := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	for _, r := range routes {
		if skip[r.Method+" "+r.Pattern] {
			continue
		}
		routeMatcher.Handle(r.Method+" "+r.Pattern, nop)
		if other, ok := r.alternateMethod(); ok {
			routeMatcher.Handle(other+" "+r.Pattern, nop)
		}
	}
	return routeMatcher
}
