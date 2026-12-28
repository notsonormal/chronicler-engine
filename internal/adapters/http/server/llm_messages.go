package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
)

func (s *server) llmMessageRecord(w http.ResponseWriter, r *http.Request) {
	rawID := strings.TrimSpace(r.PathValue("id"))
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		httpkit.Fragment(w, http.StatusBadRequest, formWords.Sentence(), err.Error())
		return
	}
	record, err := s.Reader.LLMMessageRecord(r.Context(), id)
	if err != nil {
		if errors.Is(err, errtext.ErrNotFound) {
			httpkit.Fragment(w, http.StatusNotFound, "The form was not opened: LLM message not found.")
			return
		}
		httpkit.Fragment(w, http.StatusInternalServerError, formNotOpened, err.Error())
		return
	}
	html, err := s.Renderer.LLMMessageRecord(record)
	writeDialog(w, html, err)
}
