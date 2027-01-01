package server

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	copyEditHeader = "X-Chronicler-Copy-Edit"
)

func (s *server) newCharacterForm(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	ctx, err := s.Characters.NewContext(r.Context(), worldKey)
	s.renderCharacterForm(w, r, ctx, err)
}

func (s *server) editCharacterForm(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	key := ident.CharacterID(r.PathValue("key"))
	ctx, err := s.Characters.EditContext(r.Context(), worldKey, key)
	s.renderCharacterForm(w, r, ctx, err)
}

func (s *server) renderCharacterForm(w http.ResponseWriter, r *http.Request, formCtx catalogue.CharacterFormContext, err error) {
	if err != nil {
		s.writeHTTPError(w, r.Method, formWords, "", err, true)
		return
	}
	pickable, err := s.pickableImages(r.Context())
	if err != nil {
		s.writeHTTPError(w, r.Method, formWords, "", err, true)
		return
	}
	model, err := views.BuildCharacterForm(formCtx, pickable)
	if err != nil {
		httpkit.Fragment(w, http.StatusInternalServerError, formNotOpened, err.Error())
		return
	}
	html, err := s.Renderer.CharacterForm(model)
	writeDialog(w, html, err)
}

func (s *server) createCharacter(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	s.saveCharacterForm(w, r, createCharacterWords, func(ctx context.Context, card world.Character, uploads catalogue.PortraitUploads) (world.Character, error) {
		made, err := s.Characters.Create(ctx, worldKey, card, uploads)
		if err == nil {
			setAddress(w, render.PartAddress(worldKey, world.PartRef{Kind: world.PartCharacter, Key: string(made.ID)}))
		}
		return made, err
	})
}

func (s *server) updateCharacter(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	key := ident.CharacterID(r.PathValue("key"))
	s.saveCharacterForm(w, r, saveCharacterWords, func(ctx context.Context, card world.Character, uploads catalogue.PortraitUploads) (world.Character, error) {
		return s.Characters.Update(ctx, worldKey, key, card, uploads)
	})
}

func (s *server) saveCharacterForm(
	w http.ResponseWriter,
	r *http.Request,
	words httpkit.Words,
	save func(context.Context, world.Character, catalogue.PortraitUploads) (world.Character, error),
) {
	sub, ok := s.readCardSubmission(w, r, words)
	if !ok {
		return
	}
	name := sub.fields["name"]
	rels, err := world.ParseRelationshipsJSON(sub.fields["relationships_json"])
	if err != nil {
		s.writeHTTPError(w, r.Method, words, name, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error()), true)
		return
	}
	sheet, inv := sub.sheetAndInventory()
	sheet.Inventory = inv
	sheet.Relationships = rels
	card := world.Character{
		ID:        ident.CharacterID(sub.fields["id"]),
		CardSheet: sheet,
	}
	if _, err := save(r.Context(), card, sub.uploads); err != nil {
		s.writeHTTPError(w, r.Method, words, name, err, true)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) deleteCharacterConfirm(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	key := ident.CharacterID(r.PathValue("key"))
	impact, err := s.Characters.DeleteImpact(r.Context(), worldKey, key)
	if err != nil {
		s.writeHTTPError(w, r.Method, formWords, "", err, true)
		return
	}
	html, err := s.Renderer.CharacterDeleteConfirm(views.BuildCharacterDeleteConfirm(impact))
	writeDialog(w, html, err)
}

func (s *server) deleteCharacter(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, deleteCharacterWords) {
		return
	}
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	key := ident.CharacterID(r.PathValue("key"))
	name := r.PostForm.Get("name")
	if _, err := s.Characters.Delete(r.Context(), worldKey, key); err != nil {
		s.writeHTTPError(w, r.Method, deleteCharacterWords, name, err, true)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) copyCharacterForm(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	key := ident.CharacterID(r.PathValue("key"))
	copyCtx, err := s.Characters.CopyContext(r.Context(), worldKey, key)
	if err != nil {
		s.writeHTTPError(w, r.Method, formWords, "", err, true)
		return
	}
	html, err := s.Renderer.CopyDialog(views.BuildCharacterCopyDialog(copyCtx))
	writeDialog(w, html, err)
}

func (s *server) copyCharacter(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, copyCharacterWords) {
		return
	}
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	key := ident.CharacterID(r.PathValue("key"))
	targetWorldKey, err := views.ParseCopyTargetWorldKey(r.PostForm.Get("target"))
	if err != nil {
		s.writeHTTPError(w, r.Method, copyCharacterWords, "", fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error()), true)
		return
	}
	card, err := s.Characters.Copy(r.Context(), worldKey, key, targetWorldKey)
	if err != nil {
		s.writeHTTPError(w, r.Method, copyCharacterWords, "", err, true)
		return
	}
	editURL := "/fragment/worlds/" + url.PathEscape(string(targetWorldKey)) + "/characters/" + url.PathEscape(string(card.ID)) + "/edit"
	setAddress(w, render.PartAddress(targetWorldKey, world.PartRef{Kind: world.PartCharacter, Key: string(card.ID)}))
	w.Header().Set(copyEditHeader, editURL)
	w.WriteHeader(http.StatusOK)
}
