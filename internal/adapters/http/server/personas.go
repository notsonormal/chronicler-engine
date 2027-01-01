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

func (s *server) newWorldPersonaForm(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	ctx, err := s.Personas.NewWorldContext(r.Context(), worldKey)
	s.renderPersonaForm(w, r, ctx, err)
}

func (s *server) newFreePersonaForm(w http.ResponseWriter, r *http.Request) {
	s.renderPersonaForm(w, r, s.Personas.NewFreeContext(), nil)
}

func (s *server) editWorldPersonaForm(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	key := ident.PersonaKey(r.PathValue("key"))
	ctx, err := s.Personas.EditWorldContext(r.Context(), worldKey, key)
	s.renderPersonaForm(w, r, ctx, err)
}

func (s *server) editFreePersonaForm(w http.ResponseWriter, r *http.Request) {
	key := ident.PersonaKey(r.PathValue("key"))
	ctx, err := s.Personas.EditFreeContext(r.Context(), key)
	s.renderPersonaForm(w, r, ctx, err)
}

func (s *server) renderPersonaForm(w http.ResponseWriter, r *http.Request, formCtx catalogue.PersonaFormContext, err error) {
	if err != nil {
		s.writeHTTPError(w, r.Method, formWords, "", err, true)
		return
	}
	pickable, err := s.pickableImages(r.Context())
	if err != nil {
		s.writeHTTPError(w, r.Method, formWords, "", err, true)
		return
	}
	html, err := s.Renderer.PersonaForm(views.BuildPersonaForm(formCtx, pickable))
	writeDialog(w, html, err)
}

func (s *server) createWorldPersona(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	s.savePersonaForm(w, r, createPersonaWords, func(ctx context.Context, card world.Persona, uploads catalogue.PortraitUploads) (world.Persona, error) {
		made, err := s.Personas.Create(ctx, worldKey, card, uploads)
		if err == nil {
			setAddress(w, render.PartAddress(worldKey, world.PartRef{Kind: world.PartPersona, Key: string(made.Key)}))
		}
		return made, err
	})
}

func (s *server) createFreePersona(w http.ResponseWriter, r *http.Request) {
	s.savePersonaForm(w, r, createPersonaWords, func(ctx context.Context, card world.Persona, uploads catalogue.PortraitUploads) (world.Persona, error) {
		return s.Personas.Create(ctx, "", card, uploads)
	})
}

func (s *server) updateWorldPersona(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	key := ident.PersonaKey(r.PathValue("key"))
	s.savePersonaForm(w, r, savePersonaWords, func(ctx context.Context, card world.Persona, uploads catalogue.PortraitUploads) (world.Persona, error) {
		return s.Personas.Update(ctx, worldKey, key, card, uploads)
	})
}

func (s *server) updateFreePersona(w http.ResponseWriter, r *http.Request) {
	key := ident.PersonaKey(r.PathValue("key"))
	s.savePersonaForm(w, r, savePersonaWords, func(ctx context.Context, card world.Persona, uploads catalogue.PortraitUploads) (world.Persona, error) {
		return s.Personas.Update(ctx, "", key, card, uploads)
	})
}

func (s *server) savePersonaForm(
	w http.ResponseWriter,
	r *http.Request,
	words httpkit.Words,
	save func(context.Context, world.Persona, catalogue.PortraitUploads) (world.Persona, error),
) {
	sub, ok := s.readCardSubmission(w, r, words)
	if !ok {
		return
	}
	name := sub.fields["name"]
	sheet, inv := sub.sheetAndInventory()
	sheet.Inventory = inv
	card := world.Persona{
		Key:       ident.PersonaKey(sub.fields["key"]),
		CardSheet: sheet,
	}
	if _, err := save(r.Context(), card, sub.uploads); err != nil {
		s.writeHTTPError(w, r.Method, words, name, err, true)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) deleteWorldPersona(w http.ResponseWriter, r *http.Request) {
	s.deletePersona(w, r, ident.WorldKey(r.PathValue("world_key")), ident.PersonaKey(r.PathValue("key")))
}

func (s *server) deleteFreePersona(w http.ResponseWriter, r *http.Request) {
	s.deletePersona(w, r, "", ident.PersonaKey(r.PathValue("key")))
}

func (s *server) deletePersona(w http.ResponseWriter, r *http.Request, worldKey ident.WorldKey, key ident.PersonaKey) {
	if err := s.Personas.Delete(r.Context(), worldKey, key); err != nil {
		var name string
		if p, err := s.Personas.Get(r.Context(), key); err == nil && p.WorldKey == worldKey {
			name = p.Name
		}
		s.writeHTTPError(w, r.Method, deletePersonaWords, name, err, true)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) copyWorldPersonaForm(w http.ResponseWriter, r *http.Request) {
	s.renderCopyPersonaForm(w, r, ident.WorldKey(r.PathValue("world_key")), ident.PersonaKey(r.PathValue("key")))
}

func (s *server) copyFreePersonaForm(w http.ResponseWriter, r *http.Request) {
	s.renderCopyPersonaForm(w, r, "", ident.PersonaKey(r.PathValue("key")))
}

func (s *server) renderCopyPersonaForm(w http.ResponseWriter, r *http.Request, sourceWorldKey ident.WorldKey, key ident.PersonaKey) {
	copyCtx, err := s.Personas.CopyContext(r.Context(), sourceWorldKey, key)
	if err != nil {
		s.writeHTTPError(w, r.Method, formWords, "", err, true)
		return
	}
	html, err := s.Renderer.CopyDialog(views.BuildPersonaCopyDialog(copyCtx))
	writeDialog(w, html, err)
}

func (s *server) copyWorldPersona(w http.ResponseWriter, r *http.Request) {
	s.copyPersona(w, r, ident.WorldKey(r.PathValue("world_key")), ident.PersonaKey(r.PathValue("key")))
}

func (s *server) copyFreePersona(w http.ResponseWriter, r *http.Request) {
	s.copyPersona(w, r, "", ident.PersonaKey(r.PathValue("key")))
}

func (s *server) copyPersona(w http.ResponseWriter, r *http.Request, sourceWorldKey ident.WorldKey, key ident.PersonaKey) {
	if !s.parseForm(w, r, copyPersonaWords) {
		return
	}
	targetWorldKey, _, err := views.ParseCopyTarget(r.PostForm.Get("target"))
	if err != nil {
		s.writeHTTPError(w, r.Method, copyPersonaWords, "", fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error()), true)
		return
	}
	card, err := s.Personas.Copy(r.Context(), sourceWorldKey, key, targetWorldKey)
	if err != nil {
		s.writeHTTPError(w, r.Method, copyPersonaWords, "", err, true)
		return
	}
	address := render.WorldAddress{Screen: render.ScreenWorlds}
	editURL := "/fragment/personas/" + url.PathEscape(string(card.Key)) + "/edit"
	if card.WorldKey != "" {
		address = render.PartAddress(card.WorldKey, world.PartRef{Kind: world.PartPersona, Key: string(card.Key)})
		editURL = "/fragment/worlds/" + url.PathEscape(string(card.WorldKey)) + "/personas/" + url.PathEscape(string(card.Key)) + "/edit"
	}
	setAddress(w, address)
	w.Header().Set(copyEditHeader, editURL)
	w.WriteHeader(http.StatusOK)
}
