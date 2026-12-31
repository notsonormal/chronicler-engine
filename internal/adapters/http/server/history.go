package server

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

func (s *server) parseOptionalFieldID(w http.ResponseWriter, r *http.Request, field string, words httpkit.Words) (int64, bool) {
	raw := strings.TrimSpace(r.PostForm.Get(field))
	if raw == "" {
		return 0, true
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		s.Ledger.WriteRejected(http.StatusUnprocessableEntity)
		httpkit.Fragment(w, http.StatusUnprocessableEntity, words.Sentence(), err.Error())
		return 0, false
	}
	if n < 0 {
		s.Ledger.WriteRejected(http.StatusUnprocessableEntity)
		httpkit.Fragment(w, http.StatusUnprocessableEntity, words.Sentence(), errtext.Errorf("Field %q must be a non-negative integer.", field).Error())
		return 0, false
	}
	return n, true
}

func (s *server) parseOptionalLastMessage(w http.ResponseWriter, r *http.Request, words httpkit.Words) (jobspec.MessageID, bool) {
	raw, ok := s.parseOptionalFieldID(w, r, "message", words)
	if !ok {
		return 0, false
	}
	return jobspec.MessageID(raw), true
}

func (s *server) retry(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, retryWords) {
		return
	}
	msgID, ok := s.parseOptionalLastMessage(w, r, retryWords)
	if !ok {
		return
	}
	ref := gameRefOf(game)
	s.writeReply(w, ref, retryWords, s.Engine.Retry(r.Context(), ref, msgID))
}

func (s *server) retrigger(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, retriggerWords) {
		return
	}
	msgID, ok := s.parseOptionalLastMessage(w, r, retriggerWords)
	if !ok {
		return
	}
	ref := gameRefOf(game)
	s.writeReply(w, ref, retriggerWords, s.Engine.Retrigger(r.Context(), ref, msgID))
}

func (s *server) triggerEvent(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, triggerEventWords) {
		return
	}
	msgID, ok := s.parseOptionalLastMessage(w, r, triggerEventWords)
	if !ok {
		return
	}
	trigger := ident.TriggerKey(strings.TrimSpace(r.PostForm.Get("trigger")))
	ref := gameRefOf(game)
	s.writeReply(w, ref, triggerEventWords, s.Engine.TriggerEvent(r.Context(), ref, msgID, trigger))
}

func (s *server) switchSwipe(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	var msgID jobspec.MessageID
	if n, err := strconv.ParseInt(strings.TrimSpace(r.PathValue("id")), 10, 64); err == nil && n > 0 {
		msgID = jobspec.MessageID(n)
	}
	idx, err := strconv.Atoi(strings.TrimSpace(r.PathValue("index")))
	if err != nil {
		s.Ledger.WriteRejected(http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, "The swipe was not switched: "+jobspec.LineNoSuchSwipe)
		return
	}
	// HTTP uses 0-based swipe indices; jobspec.Engine.SwitchSwipe expects 1-based indices.
	// Pass 0 for negative indices so Engine still applies stale/busy/last checks first.
	swipe := 0
	if idx >= 0 && idx < math.MaxInt {
		swipe = idx + 1
	}
	ref := gameRefOf(game)
	s.writeReply(w, ref, switchSwipeWords, s.Engine.SwitchSwipe(r.Context(), ref, msgID, swipe))
}

func (s *server) editHistory(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, editWords) {
		return
	}
	rawID := strings.TrimSpace(r.PathValue("id"))
	parsedID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		s.Ledger.WriteRejected(http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, editWords.Sentence(), err.Error())
		return
	}
	msgID := jobspec.MessageID(parsedID)
	text, ok := s.expandUser(w, r, game, editWords, r.PostForm.Get("text"))
	if !ok {
		return
	}
	ref := gameRefOf(game)
	s.writeReply(w, ref, editWords, s.Engine.Edit(r.Context(), ref, msgID, text))
}

func (s *server) deleteHistory(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, deleteWords) {
		return
	}
	msgID, ok := s.parseOptionalLastMessage(w, r, deleteWords)
	if !ok {
		return
	}
	ref := gameRefOf(game)
	s.writeReply(w, ref, deleteWords, s.Engine.Delete(r.Context(), ref, msgID))
}
