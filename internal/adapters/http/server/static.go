package server

import (
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/auth"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
)

// StaticDeps configures shared liveness, static asset, static image, and auth handlers
// that do not require a per-visitor engine.
type StaticDeps struct {
	Renderer           *render.Renderer
	Assets             fs.FS
	DataDirs           []string
	ResolveStaticImage StaticImageResolver
	Auth               *auth.Guard
	Log                *slog.Logger
}

// NewStaticMiddleware handles shared static, health, and auth routes before delegating
// all visitor-scoped routes to next.
func NewStaticMiddleware(deps StaticDeps, next http.Handler) http.Handler {
	log := deps.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	guard := deps.Auth
	if guard == nil {
		guard = auth.New(auth.Config{})
	}
	s := &server{
		Deps: Deps{
			Renderer:           deps.Renderer,
			Assets:             deps.Assets,
			DataDirs:           deps.DataDirs,
			ResolveStaticImage: deps.ResolveStaticImage,
			Log:                log,
			Auth:               guard,
		},
		auth:     guard,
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
		case p == "/login":
			switch r.Method {
			case http.MethodGet, http.MethodHead:
				s.loginPage(w, r)
			case http.MethodPost:
				s.loginSubmit(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		case p == "/logout":
			if r.Method != http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			s.logout(w, r)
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
	handleStatic := s.observeRequests(httpkit.RefuseCrossSite(staticHandler))
	dispatch := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isStaticOrAuthPath(r.URL.Path) {
			handleStatic.ServeHTTP(w, r)
			return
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
	return guard.Protect(dispatch, handleStatic)
}

func newAppRouteMatcher(routes []RouteInfo) *http.ServeMux {
	routeMatcher := http.NewServeMux()
	nop := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	for _, r := range routes {
		if isStaticOrAuthPath(r.Pattern) || r.Pattern == "/{file...}" {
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

func isStaticOrAuthPath(p string) bool {
	return p == "/health" || p == "/login" || p == "/logout" || p == "/favicon.ico" ||
		strings.HasPrefix(p, "/assets/") || strings.HasPrefix(p, "/data/images/")
}
