package server

import (
	"net/http"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

func (s *server) rewrite(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, rewriteWords) {
		return
	}
	msgID, ok := s.parseOptionalLastMessage(w, r, rewriteWords)
	if !ok {
		return
	}
	request, ok := s.expandUser(w, r, game, rewriteWords, r.PostForm.Get("request"))
	if !ok {
		return
	}
	ref := gameRefOf(game)
	s.writeReply(w, ref, rewriteWords, s.Engine.Rewrite(r.Context(), ref, msgID, request))
}

func (s *server) newDraft(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, rewriteWords) {
		return
	}
	msgID, ok := s.parseOptionalLastMessage(w, r, rewriteWords)
	if !ok {
		return
	}
	ref := gameRefOf(game)
	s.writeReply(w, ref, rewriteWords, s.Engine.AnotherDraft(r.Context(), ref, msgID))
}

func (s *server) parseDraftForm(w http.ResponseWriter, r *http.Request, words httpkit.Words) (jobspec.MessageID, jobspec.DraftID, bool) {
	if !s.parseForm(w, r, words) {
		return 0, 0, false
	}
	msgID, ok := s.parseOptionalLastMessage(w, r, words)
	if !ok {
		return 0, 0, false
	}
	draftRaw, ok := s.parseOptionalFieldID(w, r, "draft", words)
	if !ok {
		return 0, 0, false
	}
	return msgID, jobspec.DraftID(draftRaw), true
}

func (s *server) showDraft(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	msgID, draftID, ok := s.parseDraftForm(w, r, showDraftWords)
	if !ok {
		return
	}
	ref := gameRefOf(game)
	s.writeReply(w, ref, showDraftWords, s.Engine.DraftShow(r.Context(), ref, msgID, draftID))
}

func (s *server) useDraft(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	msgID, draftID, ok := s.parseDraftForm(w, r, useDraftWords)
	if !ok {
		return
	}
	ref := gameRefOf(game)
	s.writeReply(w, ref, useDraftWords, s.Engine.DraftUse(r.Context(), ref, msgID, draftID))
}

func (s *server) removeRequest(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, chatRemoveWords) {
		return
	}
	msgID, ok := s.parseOptionalLastMessage(w, r, chatRemoveWords)
	if !ok {
		return
	}
	requestRaw, ok := s.parseOptionalFieldID(w, r, "request", chatRemoveWords)
	if !ok {
		return
	}
	ref := gameRefOf(game)
	s.writeReply(w, ref, chatRemoveWords, s.Engine.RemoveChatRequest(r.Context(), ref, msgID, jobspec.RequestID(requestRaw)))
}

func (s *server) clearChat(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, chatClearWords) {
		return
	}
	msgID, ok := s.parseOptionalLastMessage(w, r, chatClearWords)
	if !ok {
		return
	}
	ref := gameRefOf(game)
	s.writeReply(w, ref, chatClearWords, s.Engine.ClearChat(r.Context(), ref, msgID))
}
