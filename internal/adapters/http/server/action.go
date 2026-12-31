package server

import (
	"errors"
	"mime"
	"net/http"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	apptextcheck "github.com/notsonormal/chronicler-engine/internal/application/textcheck"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/action"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

const maxFormBytes = 1 << 20

func (s *server) expandUser(w http.ResponseWriter, r *http.Request, game ident.GameID, words httpkit.Words, text string) (string, bool) {
	if text == "" {
		return "", true
	}
	expanded, err := s.Games.ExpandUser(r.Context(), game, text)
	if err != nil {
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Err = err.Error()
		}
		s.Ledger.WriteRejected(http.StatusInternalServerError)
		httpkit.Fragment(w, http.StatusInternalServerError, words.Sentence(), err.Error())
		return "", false
	}
	return expanded, true
}

func (s *server) parseForm(w http.ResponseWriter, r *http.Request, words httpkit.Words) bool {
	ct := r.Header.Get("Content-Type")
	media, _, err := mime.ParseMediaType(ct)
	if err != nil || media != "application/x-www-form-urlencoded" {
		s.Ledger.WriteRejected(http.StatusUnsupportedMediaType)
		httpkit.Fragment(w, http.StatusUnsupportedMediaType, words.Sentence(),
			"Invalid Content-Type: expected application/x-www-form-urlencoded.")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	if err := r.ParseForm(); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			s.Ledger.WriteRejected(http.StatusRequestEntityTooLarge)
			httpkit.Fragment(w, http.StatusRequestEntityTooLarge, words.Sentence(), "The request is too large.")
			return false
		}
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Reason = "invalid-form"
		}
		s.Ledger.WriteRejected(http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, words.Sentence(), "The form could not be read.")
		return false
	}
	return true
}

func gameRefOf(game ident.GameID) jobspec.GameRef {
	return jobspec.GameRef{Kind: jobspec.NamesGame, Game: game}
}

func (s *server) writeReply(w http.ResponseWriter, ref jobspec.GameRef, words httpkit.Words, rep jobspec.Reply) {
	if rep.Refusal == nil {
		w.WriteHeader(http.StatusOK)
		return
	}
	s.noteRefusal(ref, rep.Refusal)
	lines := rep.Refusal.Lines
	if rep.Refusal.Status == http.StatusInternalServerError && len(lines) == 1 &&
		!strings.HasPrefix(lines[0], strings.TrimSuffix(words.Sentence(), ".")) {
		lines = []string{words.Sentence(), lines[0]}
	}
	if rl := httpkit.RequestLogFor(w); rl != nil {
		rl.Reason = string(rep.Refusal.Reason)
		if rep.Refusal.Status >= http.StatusInternalServerError {
			rl.Err = strings.Join(lines, "; ")
		}
	}
	httpkit.Fragment(w, rep.Refusal.Status, lines...)
}

func (s *server) action(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, actionWords) {
		return
	}
	command := strings.TrimSpace(r.PostForm.Get("command"))
	s.sendAction(w, r, game, action.Parse(command))
}

func (s *server) actionCheck(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, actionWords) {
		return
	}
	command := strings.TrimSpace(r.PostForm.Get("command"))
	if s.ActionCheck == nil {
		s.sendAction(w, r, game, action.Parse(command))
		return
	}
	dec, err := s.ActionCheck.BeforeSend(r.Context(), game, command)
	if err != nil {
		if errors.Is(err, errtext.ErrInvalidInput) {
			if rl := httpkit.RequestLogFor(w); rl != nil {
				rl.Reason = "text-check-unavailable"
			}
			s.Ledger.WriteRejected(http.StatusBadRequest)
			httpkit.Fragment(w, http.StatusBadRequest, actionWords.Sentence(), ensurePeriod(stripSentinel(err)))
			return
		}
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Err = err.Error()
		}
		s.Ledger.WriteRejected(http.StatusInternalServerError)
		httpkit.Fragment(w, http.StatusInternalServerError, actionWords.Sentence(), err.Error(),
			"To send the Action without a check, turn off Text Check in Settings.")
		return
	}
	if dec.Preview != nil {
		html, rerr := s.Renderer.TextCheckPreview(textCheckPreviewView(*dec.Preview))
		if rerr != nil {
			if rl := httpkit.RequestLogFor(w); rl != nil {
				rl.Err = rerr.Error()
			}
			s.Ledger.WriteRejected(http.StatusInternalServerError)
			httpkit.Fragment(w, http.StatusInternalServerError, actionWords.Sentence(), rerr.Error())
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(html))
		return
	}
	s.sendAction(w, r, game, dec.Action)
}

func (s *server) sendAction(w http.ResponseWriter, r *http.Request, game ident.GameID, act action.Action) {
	text, ok := s.expandUser(w, r, game, actionWords, act.Text)
	if !ok {
		return
	}
	act.Text = text
	ref := gameRefOf(game)
	s.writeReply(w, ref, actionWords, s.Engine.Send(r.Context(), ref, act))
}

func (s *server) noteRefusal(ref jobspec.GameRef, refusal *jobspec.Refusal) {
	if refusal.Reason == jobspec.ReasonStaleGame {
		named := ref.Game.String()
		if ref.Kind == jobspec.NamesNoGame {
			named = "empty"
		}
		s.Ledger.StaleRefused(named)
		return
	}
	s.Ledger.WriteRejected(refusal.Status)
}

func (s *server) reset(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	ref := gameRefOf(game)
	rep := s.Engine.Stop(r.Context(), ref)
	if rep.Refusal != nil {
		s.writeReply(w, ref, stopWords, rep)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("reset"))
}

func textCheckPreviewView(p apptextcheck.Preview) views.TextCheckPreview {
	var issues []views.TextCheckIssue
	if len(p.Issues) > 0 {
		issues = make([]views.TextCheckIssue, len(p.Issues))
		for i, iss := range p.Issues {
			issues[i] = views.TextCheckIssue{
				Kind:    iss.Kind,
				Message: iss.Message,
			}
		}
	}
	return views.TextCheckPreview{
		Original:  p.Original,
		Corrected: p.Corrected,
		Issues:    issues,
	}
}
