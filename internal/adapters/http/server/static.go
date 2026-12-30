package server

import (
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/browsersave"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
)

type StaticDeps struct {
	Renderer           *render.Renderer
	Assets             fs.FS
	DataDirs           []string
	ResolveStaticImage StaticImageResolver
	BrowserSave        http.Handler
	Log                *slog.Logger
}

func NewStaticMiddleware(deps StaticDeps, next http.Handler) http.Handler {
	log := deps.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	s := &server{
		Deps: Deps{
			Renderer:           deps.Renderer,
			Assets:             deps.Assets,
			DataDirs:           deps.DataDirs,
			ResolveStaticImage: deps.ResolveStaticImage,
			Log:                log,
		},
		log:      log,
		modified: time.Now().UTC().Truncate(time.Second),
	}
	dataImages := http.StripPrefix("/data/images/", dataImagesHandler(s.DataDirs, s.ResolveStaticImage))

	staticHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		isGet := r.Method == http.MethodGet || r.Method == http.MethodHead
		switch {
		case p == "/health":
			if !isGet {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			s.health(w, r)
		case strings.HasPrefix(p, "/assets/"):
			if !isGet {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			s.serve(w, r, strings.TrimPrefix(p, "/assets/"))
		case strings.HasPrefix(p, "/data/images/"):
			if !isGet {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			dataImages.ServeHTTP(w, r)
		case p == "/favicon.ico":
			if !isGet {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			s.serve(w, r, "favicon.ico")
		default:
			http.NotFound(w, r)
		}
	})

	appRoutes := newAppRouteMatcher(Routes())
	browserSaveRoutes := newBrowserSaveRouteMatcher(browsersave.Routes())
	handleStatic := s.observeRequests(httpkit.RefuseCrossSite(staticHandler))
	var handleBrowserSave http.Handler
	if deps.BrowserSave != nil {
		handleBrowserSave = s.observeRequests(httpkit.RefuseCrossSite(deps.BrowserSave))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isStaticOrHealthPath(r.URL.Path) {
			handleStatic.ServeHTTP(w, r)
			return
		}
		if handleBrowserSave != nil {
			if _, pattern := browserSaveRoutes.Handler(r); pattern != "" {
				handleBrowserSave.ServeHTTP(w, r)
				return
			}
		}
		if _, pattern := appRoutes.Handler(r); pattern == "" {
			notFound(w, r)
			return
		}
		if next != nil {
			next.ServeHTTP(w, r)
			return
		}
		notFound(w, r)
	})
}

func newBrowserSaveRouteMatcher(routes []browsersave.Route) *http.ServeMux {
	routeMatcher := http.NewServeMux()
	nop := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	for _, r := range routes {
		routeMatcher.Handle(r.Pattern, nop)
	}
	return routeMatcher
}

func newAppRouteMatcher(routes []RouteInfo) *http.ServeMux {
	routeMatcher := http.NewServeMux()
	nop := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	for _, r := range routes {
		if isStaticOrHealthPath(r.Pattern) || r.Pattern == "/{file...}" {
			continue
		}
		routeMatcher.Handle(r.Method+" "+r.Pattern, nop)
		if r.Words.Noun != "" {
			other := http.MethodGet
			if r.Method == http.MethodGet {
				other = http.MethodPost
			}
			routeMatcher.Handle(other+" "+r.Pattern, nop)
		}
	}
	return routeMatcher
}

func isStaticOrHealthPath(p string) bool {
	return p == "/health" || p == "/favicon.ico" ||
		strings.HasPrefix(p, "/assets/") || strings.HasPrefix(p, "/data/images/")
}
