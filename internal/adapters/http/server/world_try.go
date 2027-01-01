package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// tryWorld plays one step of "Try it" and answers the screen below its head. The browser holds the
// way so far, so nothing is stored.
func (s *server) tryWorld(w http.ResponseWriter, r *http.Request) {
	fail := func(err error) { s.writeHTTPError(w, r.Method, tryWorldWords, "", err, true) }
	if !s.parseForm(w, r, tryWorldWords) {
		return
	}
	way, err := nextWay(r)
	if err != nil {
		fail(err)
		return
	}
	page, found, err := s.Editor.Try(r.Context(), ident.WorldKey(r.PathValue("world_key")), way)
	if err != nil {
		fail(err)
		return
	}
	if !found {
		http.NotFound(w, r)
		return
	}
	html, err := s.Renderer.WorldTryBody(page)
	if err != nil {
		fail(err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, html)
}

// nextWay is the way that the form holds, changed as its button says.
func nextWay(r *http.Request) (worldeditor.TryWay, error) {
	var way worldeditor.TryWay
	if held := r.PostFormValue("way"); held != "" && r.PostFormValue("do") != "start" {
		if err := json.Unmarshal([]byte(held), &way); err != nil {
			return way, fmt.Errorf("%w: The run cannot be read. Start again", errtext.ErrInvalidInput)
		}
	}
	switch r.PostFormValue("do") {
	case "start":
		way = worldeditor.TryWay{}
		kind, key, _ := strings.Cut(r.PostFormValue("start"), ":")
		if kind == "o" {
			way.Objective = ident.ObjectiveKey(key)
		} else {
			way.Scenario = ident.ScenarioID(key)
		}
	case "again":
		way.Steps = nil
	case "back":
		way.Steps = way.Steps[:max(0, len(way.Steps)-1)]
	case "next":
		step := worldeditor.TryStep{Text: strings.TrimSpace(r.PostFormValue("text")), Room: ident.RoomID(r.PostFormValue("room"))}
		for _, id := range r.PostForm["present"] {
			step.Present = append(step.Present, ident.CharacterID(id))
		}
		for _, key := range r.PostForm["done"] {
			step.Done = append(step.Done, ident.ObjectiveKey(key))
		}
		way.Steps = append(way.Steps, step)
	}
	return way, nil
}
