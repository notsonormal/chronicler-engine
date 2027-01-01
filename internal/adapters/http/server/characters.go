package server

import (
	"fmt"
	"net/http"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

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
	changes, err := s.Characters.Delete(r.Context(), worldKey, key)
	if err != nil {
		s.writeHTTPError(w, r.Method, deleteCharacterWords, name, err, true)
		return
	}
	s.writeStoryNote(w, r, worldKey, func(now world.World) string { return worldeditor.DeletedPartNote(now, name, changes) })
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
	setAddress(w, render.PartAddress(targetWorldKey, world.PartRef{Kind: world.PartCharacter, Key: string(card.ID)}))
	w.WriteHeader(http.StatusOK)
}
