package server

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// Games is the active Game, Game creation, Game settings saves, Room changes, and placeholder expansion. `games.Service` is one.
type Games interface {
	httpkit.ActiveGame
	Create(ctx context.Context, req games.CreateRequest) (ident.GameID, error)
	ExpandUser(ctx context.Context, id ident.GameID, text string) (string, error)
}

const (
	gameNotStarted   = "The Game was not started."
	settingsNotSaved = "The Game settings were not saved."
	formNotOpened    = "The form was not opened."
)

// writeDialog answers with the HTML of a dialog, or says that the dialog did not open.
func writeDialog(w http.ResponseWriter, html string, err error) {
	if err != nil {
		httpkit.Fragment(w, http.StatusInternalServerError, formNotOpened, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}

func parseGameID(raw string) (ident.GameID, bool) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id < 1 {
		return 0, false
	}
	return ident.GameID(id), true
}

func settingsFieldsFromForm(form url.Values) games.SettingsFields {
	field := func(name string) *string {
		if values, ok := form[name]; ok && len(values) > 0 {
			return &values[0]
		}
		return nil
	}
	return games.SettingsFields{
		NarratorMode: field("narrator_mode"), Perspective: field("narrative_perspective"), Tense: field("narrative_tense"),
		System: field("system_preset_id"), Quantifier: field("quantifier_preset_id"),
		ObjectiveCheck: field("objective_check_preset_id"),
		Impersonate:    field("impersonate_preset_id"), Options: field("options_preset_id"),
		OptionsAlwaysOn: field("options_always_on"), AllowRoomChange: field("allow_room_change"),
		AuthorsNote: field("authors_note"),
	}
}

// createGame starts a Game from the New Game form. The answer is empty: the new Game is
// the active Game, and the page learns it from the revision.
func (s *server) createGame(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, gameWords) {
		return
	}
	form := r.PostForm
	chosen, err := settingsFieldsFromForm(form).Read()
	if err == nil {
		_, err = s.Games.Create(r.Context(), games.CreateRequest{
			WorldKey: ident.WorldKey(form.Get("world_key")), PersonaKey: ident.PersonaKey(form.Get("persona_key")),
			DisplayName: form.Get("display_name"), Settings: &chosen,
		})
	}
	var invalid *games.InvalidError
	switch {
	case err == nil:
		w.WriteHeader(http.StatusOK)
	case errors.As(err, &invalid):
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Reason = "invalid"
		}
		s.Ledger.WriteRejected(http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, gameNotStarted, err.Error())
	default:
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Err = err.Error()
		}
		s.Ledger.WriteRejected(http.StatusInternalServerError)
		httpkit.Fragment(w, http.StatusInternalServerError, gameNotStarted, err.Error())
	}
}

func (s *server) switchGame(w http.ResponseWriter, r *http.Request) {
	id, ok := parseGameID(r.PathValue("id"))
	if !ok {
		s.Ledger.WriteRejected(http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, switchGameWords.Sentence(), "Invalid Game id.")
		return
	}
	rep := s.Engine.SwitchGame(r.Context(), id)
	s.writeReply(w, jobspec.GameRef{Kind: jobspec.NamesNothing}, switchGameWords, rep)
}

func (s *server) deleteGame(w http.ResponseWriter, r *http.Request) {
	id, ok := parseGameID(r.PathValue("id"))
	if !ok {
		s.Ledger.WriteRejected(http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, deleteGameWords.Sentence(), "Invalid Game id.")
		return
	}
	rep := s.Engine.RemoveGame(r.Context(), id)
	s.writeReply(w, jobspec.GameRef{Kind: jobspec.NamesNothing}, deleteGameWords, rep)
}

// resetGame replaces the active Game with a fresh incarnation, preserving Display name and Game settings.
func (s *server) resetGame(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	ref := gameRefOf(game)
	rep, into := s.Engine.Reset(r.Context(), ref)
	if rep.Refusal != nil {
		s.writeReply(w, ref, resetGameWords, rep)
		return
	}
	if into != 0 {
		w.Header().Set(httpkit.GameAnswerHeader, into.String())
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) saveGameSettings(w http.ResponseWriter, r *http.Request) {
	id, ok := parseGameID(r.PathValue("id"))
	if !ok {
		s.Ledger.WriteRejected(http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, settingsNotSaved, "Invalid Game id.")
		return
	}
	if !s.parseForm(w, r, saveGameSettingsWords) {
		return
	}
	form := r.PostForm
	displayName := form.Get("display_name")
	chosen, err := settingsFieldsFromForm(form).Read()
	// The engine refuses a busy Game before an empty Display name, and an empty Display name goes
	// before the other fields.
	if _, ok := story.ParseDisplayName(displayName); ok && err != nil {
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Reason = "invalid"
		}
		s.Ledger.WriteRejected(http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, "The Game settings were not saved: "+err.Error())
		return
	}
	ref := jobspec.GameRef{Kind: jobspec.NamesNothing}
	s.writeReply(w, ref, saveGameSettingsWords, s.Engine.SaveGameSettings(r.Context(), id, displayName, chosen))
}

// gameSettingsForm opens the Game settings dialog for any saved Game.
func (s *server) gameSettingsForm(w http.ResponseWriter, r *http.Request) {
	id, ok := parseGameID(r.PathValue("id"))
	if !ok {
		httpkit.Fragment(w, http.StatusBadRequest, formNotOpened, "Invalid Game id.")
		return
	}
	form, found, err := s.Reader.GameSettingsForm(r.Context(), id)
	if err != nil {
		httpkit.Fragment(w, http.StatusInternalServerError, formNotOpened, err.Error())
		return
	}
	if !found {
		httpkit.Fragment(w, http.StatusNotFound, "The form was not opened: Game not found.")
		return
	}
	html, err := s.Renderer.GameSettingsForm(form)
	writeDialog(w, html, err)
}

// newGameForm opens the New Game dialog.
func (s *server) newGameForm(w http.ResponseWriter, r *http.Request) {
	var active *ident.GameID
	if id, ok := s.Games.Active(r.Context()); ok {
		active = &id
	}
	form, err := s.Reader.NewGameForm(r.Context(), active)
	var html string
	if err == nil {
		html, err = s.Renderer.NewGameForm(form)
	}
	writeDialog(w, html, err)
}
