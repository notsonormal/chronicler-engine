package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

const cardConflictHeader = "X-Chronicler-Card-Conflict"

func (s *server) gameCharacterPreview(w http.ResponseWriter, r *http.Request, gameID ident.GameID) {
	id := ident.CharacterID(strings.TrimSpace(r.PathValue("id")))
	if id == "" {
		httpkit.Fragment(w, http.StatusBadRequest, formNotOpened, "Character ID is required.")
		return
	}
	preview, err := s.Reader.GameCharacterPreview(r.Context(), gameID, id)
	if err != nil {
		if errors.Is(err, errtext.ErrNotFound) {
			if rl := httpkit.RequestLogFor(w); rl != nil {
				rl.Reason = "not-found"
			}
			httpkit.Fragment(w, http.StatusNotFound, formNotOpened, "Character not found in this World.")
			return
		}
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Game = gameID.String()
			rl.Err = err.Error()
		}
		httpkit.Fragment(w, http.StatusInternalServerError, formNotOpened, err.Error())
		return
	}
	html, err := s.Renderer.GameCharacterPreview(preview)
	writeDialog(w, html, err)
}

func (s *server) gamePersonaForm(w http.ResponseWriter, r *http.Request, gameID ident.GameID) {
	s.renderGameCharacterCard(w, r, gameID, story.CardPersona, "")
}

func (s *server) gameCharacterForm(w http.ResponseWriter, r *http.Request, gameID ident.GameID) {
	id := ident.CharacterID(strings.TrimSpace(r.PathValue("id")))
	if id == "" {
		httpkit.Fragment(w, http.StatusBadRequest, formNotOpened, "Character ID is required.")
		return
	}
	s.renderGameCharacterCard(w, r, gameID, story.CardCharacter, id)
}

func (s *server) renderGameCharacterCard(w http.ResponseWriter, r *http.Request, gameID ident.GameID, kind story.CardTargetKind, targetID ident.CharacterID) {
	card, err := s.Reader.GameCharacterCard(r.Context(), gameID, kind, targetID)
	if err != nil {
		if errors.Is(err, errtext.ErrNotFound) {
			if rl := httpkit.RequestLogFor(w); rl != nil {
				rl.Reason = "not-found"
			}
			httpkit.Fragment(w, http.StatusNotFound, formNotOpened, "Character not found in this World.")
			return
		}
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Game = gameID.String()
			rl.Err = err.Error()
		}
		httpkit.Fragment(w, http.StatusInternalServerError, formNotOpened, err.Error())
		return
	}
	html, err := s.Renderer.GameCharacterCard(card)
	writeDialog(w, html, err)
}

func readScalarField(form url.Values, field story.CardField, textKey, startKey, worldKey string) (jobspec.PlayerFieldEdit, string, bool) {
	has := form.Has(textKey) || form.Has(startKey)
	text := form.Get(textKey)
	start := form.Get(startKey)
	var worldPtr *string
	if form.Has(worldKey) {
		w := form.Get(worldKey)
		worldPtr = &w
	}
	if !has {
		return jobspec.PlayerFieldEdit{}, "", false
	}
	return jobspec.PlayerFieldEdit{
		Field:             field,
		StartingText:      start,
		StartingWorldText: worldPtr,
		NewText:           text,
	}, text, true
}

func (s *server) saveGameCharacterChanges(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, savePlayerChangesWords) {
		return
	}
	targetKind := story.CardTargetKind(strings.TrimSpace(r.PostForm.Get("target_kind")))
	targetID := ident.CharacterID(strings.TrimSpace(r.PostForm.Get("target_id")))

	var fields []jobspec.PlayerFieldEdit
	scalarDrafts := make(map[story.CardField]string, 5)
	for _, read := range []func() (jobspec.PlayerFieldEdit, string, bool){
		func() (jobspec.PlayerFieldEdit, string, bool) {
			return readScalarField(r.PostForm, story.FieldDescription, "description", "starting_description", "starting_world_description")
		},
		func() (jobspec.PlayerFieldEdit, string, bool) {
			return readScalarField(r.PostForm, story.FieldPersonality, "personality", "starting_personality", "starting_world_personality")
		},
		func() (jobspec.PlayerFieldEdit, string, bool) {
			return readScalarField(r.PostForm, story.FieldScenario, "scenario", "starting_scenario", "starting_world_scenario")
		},
		func() (jobspec.PlayerFieldEdit, string, bool) {
			return readScalarField(r.PostForm, story.FieldExampleDialogue, "example_dialogue", "starting_example_dialogue", "starting_world_example_dialogue")
		},
		func() (jobspec.PlayerFieldEdit, string, bool) {
			return readScalarField(r.PostForm, story.FieldSecrets, "secrets", "starting_secrets", "starting_world_secrets")
		},
	} {
		if edit, draft, ok := read(); ok {
			fields = append(fields, edit)
			scalarDrafts[edit.Field] = draft
		}
	}

	var relDrafts []views.GameRelationshipDraftItem
	if rawRels := strings.TrimSpace(r.PostForm.Get("relationships_json")); rawRels != "" {
		if err := json.Unmarshal([]byte(rawRels), &relDrafts); err != nil {
			s.Ledger.WriteRejected(http.StatusBadRequest)
			httpkit.Fragment(w, http.StatusBadRequest, savePlayerChangesWords.Sentence(), "Invalid relationships data.")
			return
		}
		for _, item := range relDrafts {
			if item.PartnerKind == "" && item.PartnerID == "" && strings.TrimSpace(item.NewText) == "" {
				continue
			}
			fields = append(fields, jobspec.PlayerFieldEdit{
				Field:             story.FieldRelationship,
				PartnerKind:       item.PartnerKind,
				PartnerID:         item.PartnerID,
				StartingText:      item.StartingText,
				StartingWorldText: item.StartingWorldText,
				NewText:           item.NewText,
			})
		}
	}

	ref := gameRefOf(game)
	rep := s.Engine.SavePlayerChanges(r.Context(), ref, jobspec.PlayerCardEdit{
		TargetKind: targetKind,
		TargetID:   targetID,
		Fields:     fields,
	})
	if rep.Refusal != nil && rep.Refusal.Reason == jobspec.ReasonConflict {
		s.writeCardConflict(w, r, game, ref, savePlayerChangesWords, rep, targetKind, targetID, scalarDrafts, relDrafts)
		return
	}
	s.writeReply(w, ref, savePlayerChangesWords, rep)
}

func (s *server) resetGameCharacterField(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, resetPlayerFieldWords) {
		return
	}
	targetKind := story.CardTargetKind(strings.TrimSpace(r.PostForm.Get("target_kind")))
	targetID := ident.CharacterID(strings.TrimSpace(r.PostForm.Get("target_id")))
	field := story.CardField(strings.TrimSpace(r.PostForm.Get("field")))
	partnerKind := story.CardTargetKind(strings.TrimSpace(r.PostForm.Get("partner_kind")))
	partnerID := ident.CharacterID(strings.TrimSpace(r.PostForm.Get("partner_id")))
	startingText := r.PostForm.Get("starting_text")
	var startingWorld *string
	if r.PostForm.Has("starting_world_text") {
		wt := r.PostForm.Get("starting_world_text")
		startingWorld = &wt
	}

	ref := gameRefOf(game)
	rep := s.Engine.ResetPlayerField(r.Context(), ref, jobspec.PlayerFieldReset{
		TargetKind:        targetKind,
		TargetID:          targetID,
		Field:             field,
		PartnerKind:       partnerKind,
		PartnerID:         partnerID,
		StartingText:      startingText,
		StartingWorldText: startingWorld,
	})
	if rep.Refusal != nil && rep.Refusal.Reason == jobspec.ReasonConflict {
		s.writeCardConflict(w, r, game, ref, resetPlayerFieldWords, rep, targetKind, targetID, nil, nil)
		return
	}
	s.writeReply(w, ref, resetPlayerFieldWords, rep)
}

func (s *server) setGameCardChangeUndone(w http.ResponseWriter, r *http.Request, game ident.GameID) {
	if !s.parseForm(w, r, undoCardChangeWords) {
		return
	}
	var ccID ident.CardChangeID
	if raw := strings.TrimSpace(r.PostForm.Get("card_change_id")); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			ccID = ident.CardChangeID(parsed)
		}
	}
	undone := r.PostForm.Get("undone") == "true"
	var startingText *string
	if r.PostForm.Has("starting_text") {
		st := r.PostForm.Get("starting_text")
		startingText = &st
	}
	targetKind := story.CardTargetKind(strings.TrimSpace(r.PostForm.Get("target_kind")))
	targetID := ident.CharacterID(strings.TrimSpace(r.PostForm.Get("target_id")))

	ref := gameRefOf(game)
	rep := s.Engine.SetCardChangeUndone(r.Context(), ref, jobspec.CardChangeUndo{
		CardChangeID: ccID,
		Undone:       undone,
		StartingText: startingText,
	})
	if rep.Refusal != nil && rep.Refusal.Reason == jobspec.ReasonConflict && targetKind != "" {
		s.writeCardConflict(w, r, game, ref, undoCardChangeWords, rep, targetKind, targetID, nil, nil)
		return
	}
	s.writeReply(w, ref, undoCardChangeWords, rep)
}

func (s *server) writeCardConflict(
	w http.ResponseWriter,
	r *http.Request,
	game ident.GameID,
	ref jobspec.GameRef,
	words httpkit.Words,
	rep jobspec.Reply,
	targetKind story.CardTargetKind,
	targetID ident.CharacterID,
	scalarDrafts map[story.CardField]string,
	relDrafts []views.GameRelationshipDraftItem,
) {
	card, err := s.Reader.GameCharacterCard(r.Context(), game, targetKind, targetID)
	if err != nil {
		s.writeReply(w, ref, words, rep)
		return
	}
	banner := ""
	if len(rep.Refusal.Lines) > 0 {
		banner = rep.Refusal.Lines[0]
	}
	if err := card.ApplyConflictAndDraft(banner, rep.Refusal.CardConflicts, scalarDrafts, relDrafts); err != nil {
		s.writeReply(w, ref, words, rep)
		return
	}
	html, err := s.Renderer.GameCharacterCard(card)
	if err != nil {
		s.writeReply(w, ref, words, rep)
		return
	}
	s.noteRefusal(ref, rep.Refusal)
	if rl := httpkit.RequestLogFor(w); rl != nil {
		rl.Reason = string(rep.Refusal.Reason)
	}
	w.Header().Set(cardConflictHeader, "1")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusConflict)
	_, _ = w.Write([]byte(html))
}
