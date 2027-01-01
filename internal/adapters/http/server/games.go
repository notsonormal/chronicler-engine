package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

const gameFileUploadField = "game_file"

type Games interface {
	httpkit.GameLookup
	Create(ctx context.Context, req games.CreateRequest) (ident.GameID, error)
	ExpandUser(ctx context.Context, id ident.GameID, text string) (string, error)
	Export(ctx context.Context, id ident.GameID) (games.GameExportResult, error)
	Import(ctx context.Context, raw []byte) (ident.GameID, error)
}

const formNotOpened = "The form was not opened."

func writeDialog(w http.ResponseWriter, html string, err error) {
	if err != nil {
		httpkit.Fragment(w, http.StatusInternalServerError, formNotOpened, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}

func settingsFieldsFromForm(form url.Values) games.SettingsFields {
	field := func(name string) *string {
		// The last value is what a checkbox with a hidden "false" says.
		if values := form[name]; len(values) > 0 {
			return &values[len(values)-1]
		}
		return nil
	}
	return games.SettingsFields{
		NarratorMode: field("narrator_mode"), Perspective: field("narrative_perspective"), Tense: field("narrative_tense"),
		System: field("system_preset_id"), Quantifier: field("quantifier_preset_id"),
		ObjectiveCheck: field("objective_check_preset_id"),
		Impersonate:    field("impersonate_preset_id"), Options: field("options_preset_id"),
		OptionsAlwaysOn: field("options_always_on"), AllowRoomChange: field("allow_room_change"),
		Nudges: field("nudges"), Events: field("events"),
		AuthorsNote: field("authors_note"),
	}
}

func (s *server) createGame(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, gameWords) {
		return
	}
	form := r.PostForm
	chosen, err := settingsFieldsFromForm(form).Read()
	var id ident.GameID
	if err == nil {
		id, err = s.Games.Create(r.Context(), games.CreateRequest{
			WorldKey: ident.WorldKey(form.Get("world_key")), PersonaKey: ident.PersonaKey(form.Get("persona_key")),
			DisplayName: form.Get("display_name"), Settings: &chosen,
		})
	}
	if err == nil {
		w.Header().Set(httpkit.GameAnswerHeader, id.String())
		w.WriteHeader(http.StatusOK)
		return
	}
	s.writeHTTPError(w, r.Method, gameWords, "", err, false)
}

func (s *server) switchGame(w http.ResponseWriter, r *http.Request) {
	id, ok := httpkit.ParseGameID(r.PathValue("id"))
	if !ok {
		s.Ledger.WriteRejected(http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, switchGameWords.Sentence(), "Invalid Game id.")
		return
	}
	rep := s.Engine.SwitchGame(r.Context(), id)
	if rep.Refusal == nil {
		w.Header().Set(httpkit.GameAnswerHeader, id.String())
		w.WriteHeader(http.StatusOK)
		return
	}
	s.writeReply(w, jobspec.GameRef{Kind: jobspec.NamesNothing}, switchGameWords, rep)
}

func (s *server) deleteGame(w http.ResponseWriter, r *http.Request) {
	id, ok := httpkit.ParseGameID(r.PathValue("id"))
	if !ok {
		s.Ledger.WriteRejected(http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, deleteGameWords.Sentence(), "Invalid Game id.")
		return
	}
	var ref jobspec.GameRef
	if _, namedID, present, valid := httpkit.NamedGame(r); present {
		if valid {
			ref = gameRefOf(namedID)
		} else {
			ref = jobspec.GameRef{Kind: jobspec.NamesNoGame}
		}
	}
	rep := s.Engine.RemoveGame(r.Context(), ref, id)
	s.writeReply(w, jobspec.GameRef{Kind: jobspec.NamesNothing}, deleteGameWords, rep)
}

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
	id, ok := httpkit.ParseGameID(r.PathValue("id"))
	if !ok {
		s.Ledger.WriteRejected(http.StatusBadRequest)
		httpkit.Fragment(w, http.StatusBadRequest, saveGameSettingsWords.Sentence(), "Invalid Game id.")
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
		s.writeHTTPError(w, r.Method, saveGameSettingsWords, "", err, false)
		return
	}
	ref := jobspec.GameRef{Kind: jobspec.NamesNothing}
	s.writeReply(w, ref, saveGameSettingsWords, s.Engine.SaveGameSettings(r.Context(), id, displayName, chosen))
}

func (s *server) gameSettingsForm(w http.ResponseWriter, r *http.Request) {
	id, ok := httpkit.ParseGameID(r.PathValue("id"))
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

func (s *server) newGameForm(w http.ResponseWriter, r *http.Request) {
	resolved, err := httpkit.ResolveGame(r.Context(), r, s.Games)
	if err != nil {
		httpkit.Fragment(w, http.StatusInternalServerError, formNotOpened, err.Error())
		return
	}
	form, err := s.Reader.NewGameForm(r.Context(), resolved.Game, ident.WorldKey(r.URL.Query().Get("world")))
	var html string
	if err == nil {
		html, err = s.Renderer.NewGameForm(form)
	}
	writeDialog(w, html, err)
}

func (s *server) exportGame(w http.ResponseWriter, r *http.Request) {
	id, ok := httpkit.ParseGameID(r.PathValue("id"))
	if !ok {
		httpkit.Fragment(w, http.StatusBadRequest, exportGameWords.Sentence(), "Invalid Game id.")
		return
	}
	res, err := s.Games.Export(r.Context(), id)
	if err != nil {
		if errors.Is(err, games.ErrBusy) {
			if rl := httpkit.RequestLogFor(w); rl != nil {
				rl.Game = id.String()
				rl.Reason = string(jobspec.ReasonBusy)
			}
			httpkit.Refused(w, exportGameWords, "The Game is busy", jobspec.BusyWait)
			return
		}
		s.writeHTTPError(w, r.Method, exportGameWords, "", err, true)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, res.Filename))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(res.Data)
}

func (s *server) importGameForm(w http.ResponseWriter, _ *http.Request) {
	html, err := s.Renderer.GameImportForm()
	writeDialog(w, html, err)
}

func (s *server) importGame(w http.ResponseWriter, r *http.Request) {
	fileData, ok := s.readUploadedZip(w, r, gameFileUploadField, games.MaxGameFileBytes, importGameWords,
		"Choose a Game file (.zip) to import",
		"The Game file could not be read.",
		"The Game was not imported: The Game file is larger than %d MB.")
	if !ok {
		return
	}
	id, err := s.Games.Import(r.Context(), fileData)
	if err != nil {
		s.writeHTTPError(w, r.Method, importGameWords, "", err, false)
		return
	}
	w.Header().Set(httpkit.GameAnswerHeader, id.String())
	w.WriteHeader(http.StatusOK)
}
