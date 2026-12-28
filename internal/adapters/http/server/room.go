package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
)

func parseMessageID(raw string) (ident.MessageID, bool) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id < 1 {
		return 0, false
	}
	return ident.MessageID(id), true
}

func (s *server) roomForm(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.Games.Active(r.Context())
	if !ok {
		httpkit.Fragment(w, http.StatusBadRequest, "The form was not opened: No active game.")
		return
	}
	msgID, ok := parseMessageID(r.PathValue("id"))
	if !ok {
		httpkit.Fragment(w, http.StatusBadRequest, formNotOpened, "Invalid Message id.")
		return
	}
	dialog, err := s.Reader.RoomDialog(r.Context(), gameID, msgID)
	if errors.Is(err, views.ErrLastMessageChanged) {
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Reason = "last-changed"
		}
		httpkit.Refused(w, formWords, "The last Message changed", jobspec.LastChangedWhy)
		return
	}
	if err != nil {
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Game = gameID.String()
			rl.Err = err.Error()
		}
		httpkit.Fragment(w, http.StatusInternalServerError, formNotOpened, err.Error())
		return
	}
	html, err := s.Renderer.RoomDialog(dialog)
	if err != nil {
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Game = gameID.String()
			rl.Err = err.Error()
		}
		httpkit.Fragment(w, http.StatusInternalServerError, formNotOpened, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}

func (s *server) setRoom(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, roomWords) {
		return
	}
	msgID, ok := parseMessageID(r.PathValue("id"))
	if !ok {
		s.Ledger.WriteRejected(http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, roomWords.Sentence(), "Invalid Message id.")
		return
	}
	roomID := r.PostForm.Get("room_id")
	var choice rules.RoomChoice
	if strings.TrimSpace(roomID) == views.NewRoomOptionValue {
		choice = rules.RoomChoice{
			IsNew:       true,
			Name:        r.PostForm.Get("name"),
			Description: r.PostForm.Get("description"),
		}
	} else {
		choice = rules.RoomChoice{ExistingRoomID: ident.RoomID(roomID)}
	}
	ref := gameRefOf(game)
	s.writeReply(w, ref, roomWords, s.Engine.ChangeRoom(r.Context(), ref, msgID, choice))
}
