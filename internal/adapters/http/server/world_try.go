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

// tryWorld plays one Narration of "Try it" and answers the screen below its head. The browser holds the
// answers so far, so nothing is stored.
func (s *server) tryWorld(w http.ResponseWriter, r *http.Request) {
	fail := func(err error) { s.writeHTTPError(w, r.Method, tryWorldWords, "", err, true) }
	if !s.parseForm(w, r, tryWorldWords) {
		return
	}
	play, err := nextPlay(r)
	if err != nil {
		fail(err)
		return
	}
	page, found, err := s.Editor.Try(r.Context(), ident.WorldKey(r.PathValue("world_key")), play)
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

// nextPlay is what the form holds, changed as its button says.
func nextPlay(r *http.Request) (worldeditor.TryPlay, error) {
	var play worldeditor.TryPlay
	if held := r.PostFormValue("play"); held != "" && r.PostFormValue("do") != "start" {
		if err := json.Unmarshal([]byte(held), &play); err != nil {
			return play, fmt.Errorf("%w: What was played cannot be read. Start again", errtext.ErrInvalidInput)
		}
	}
	switch r.PostFormValue("do") {
	case "start":
		play = worldeditor.TryPlay{}
		kind, key, _ := strings.Cut(r.PostFormValue("start"), ":")
		if kind == "o" {
			play.Objective = ident.ObjectiveKey(key)
		} else {
			play.Scenario = ident.ScenarioID(key)
		}
	// "reset" gives up the start too, which can be what the World no longer allows.
	case "reset":
		play = worldeditor.TryPlay{}
	case "again":
		play.Answers = nil
	case "back":
		play.Answers = play.Answers[:max(0, len(play.Answers)-1)]
	case "next":
		answer := worldeditor.TryAnswer{Text: strings.TrimSpace(r.PostFormValue("text")), Room: ident.RoomID(r.PostFormValue("room"))}
		for _, id := range r.PostForm["present"] {
			answer.Present = append(answer.Present, ident.CharacterID(id))
		}
		for _, key := range r.PostForm["done"] {
			answer.Done = append(answer.Done, ident.ObjectiveKey(key))
		}
		play.Answers = append(play.Answers, answer)
	}
	return play, nil
}
