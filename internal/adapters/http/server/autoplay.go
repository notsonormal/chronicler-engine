package server

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

const badAutoplayCycles = "The Autoplay run did not start: The number of cycles must be a whole number from 1 to 100."

func parseAutoplayCycles(raw string) (*int, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, true
	}
	n, err := strconv.Atoi(trimmed)
	if err != nil {
		return nil, false
	}
	return &n, true
}

func (s *server) autoplay(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, autoplayWords) {
		return
	}
	cycles, ok := parseAutoplayCycles(r.PostForm.Get("cycles"))
	if !ok {
		s.Ledger.WriteRejected(http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, badAutoplayCycles)
		return
	}
	ref := gameRefOf(game)
	s.writeReply(w, ref, autoplayWords, s.Engine.StartAutoplay(r.Context(), ref, cycles))
}
