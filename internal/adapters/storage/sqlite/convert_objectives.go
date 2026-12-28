package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Migration 8 changes the Objectives from a list with one current one to Objectives that need
// each other: stored Worlds first, then the state of every Swipe, because a Retry starts from
// an older state than the active one.
func convertObjectives(ctx context.Context, tx *sql.Tx, shipped ports.Shipped, log *slog.Logger) error {
	objectives := make(map[string][]world.Objective, len(shipped.Worlds))
	for _, w := range shipped.Worlds {
		objectives[string(w.Key)] = w.Objectives
	}
	unreadable, err := chainStoredWorlds(ctx, tx, objectives, log)
	if err != nil {
		return err
	}
	return convertSwipeStates(ctx, tx, objectives, unreadable, log)
}

type jsonObject = map[string]json.RawMessage

// chainStoredWorlds gives the Objectives of each stored World the needs that keep their order,
// and each of its Scenarios a list of Objectives. It puts the Objectives of each stored World
// into objectives, where a stored World replaces the shipped one. It takes a World whose
// Objectives it cannot read out of objectives and returns it in unreadable.
func chainStoredWorlds(
	ctx context.Context,
	tx *sql.Tx,
	objectives map[string][]world.Objective,
	log *slog.Logger,
) (unreadable map[string]bool, err error) {
	type row struct{ key, objectives, scenarios string }
	var rows []row
	err = eachRow(ctx, tx, "SELECT world_key, objectives, scenarios FROM worlds", nil, func(r *sql.Rows) error {
		var w row
		if err := r.Scan(&w.key, &w.objectives, &w.scenarios); err != nil {
			return err
		}
		rows = append(rows, w)
		return nil
	})
	if err != nil {
		return nil, err
	}
	unreadable = map[string]bool{}
	for _, w := range rows {
		list, chained, err := chainObjectives(w.objectives)
		if err != nil {
			delete(objectives, w.key)
			unreadable[w.key] = true
			log.Warn("the stored Objectives of a World cannot be read and stay as they are", "world", w.key, "error", err)
		} else {
			objectives[w.key] = list
			if _, err := tx.ExecContext(ctx, "UPDATE worlds SET objectives = ? WHERE world_key = ?", chained, w.key); err != nil {
				return nil, err
			}
		}
		scenarios, err := listScenarioObjectives(w.scenarios)
		if err != nil {
			log.Warn("the stored Scenarios of a World cannot be read and stay as they are", "world", w.key, "error", err)
			continue
		}
		if _, err := tx.ExecContext(ctx, "UPDATE worlds SET scenarios = ? WHERE world_key = ?", scenarios, w.key); err != nil {
			return nil, err
		}
	}
	return unreadable, nil
}

// chainObjectives returns the stored list both as Objectives and in its new form, in which each
// one needs the one before it.
func chainObjectives(raw string) ([]world.Objective, string, error) {
	list, err := decodeObjectives(raw)
	if err != nil {
		return nil, "", err
	}
	stored, err := decodeObjectList(raw)
	if err != nil {
		return nil, "", err
	}
	for i, o := range stored {
		if i > 0 {
			list[i].Needs = []ident.ObjectiveKey{list[i-1].Key}
		}
		if o["needs"], err = json.Marshal(toStrings(list[i].Needs)); err != nil {
			return nil, "", err
		}
	}
	chained, err := encodeJSON(stored)
	return list, chained, err
}

// decodeObjectList reads a stored list of JSON objects, none of which may be null.
func decodeObjectList(raw string) ([]jsonObject, error) {
	var list []jsonObject
	if err := decodeJSON(raw, &list); err != nil {
		return nil, err
	}
	if slices.ContainsFunc(list, func(o jsonObject) bool { return o == nil }) {
		return nil, errors.New("the list holds null")
	}
	return list, nil
}

func listScenarioObjectives(raw string) (string, error) {
	stored, err := decodeObjectList(raw)
	if err != nil {
		return "", err
	}
	for _, s := range stored {
		old, ok := s["objective"]
		if !ok {
			continue
		}
		var key string
		if err := json.Unmarshal(old, &key); err != nil {
			return "", err
		}
		keys := []string{}
		if key != "" {
			keys = append(keys, key)
		}
		var err error
		if s["objectives"], err = json.Marshal(keys); err != nil {
			return "", err
		}
		delete(s, "objective")
	}
	return encodeJSON(stored)
}

// retiredPKGirlObjectives are the Objectives that the shipped The PK Girl replaced by another.
func retiredPKGirlObjectives() map[ident.ObjectiveKey]ident.ObjectiveKey {
	return map[ident.ObjectiveKey]ident.ObjectiveKey{
		"the_card_in_the_plaza":  "the_plaza",
		"the_cafe":               "the_plaza",
		"the_evening_at_monikas": "home_for_dinner",
	}
}

type oldSwipe struct {
	game, world string
	message     ident.MessageID
	index       int
	active      bool
	state       jsonObject
	done        bool
	current     ident.ObjectiveKey
	narrations  int
}

// leftGame is a Game with Swipe states that stay in the old form.
type leftGame struct {
	game, world, reason string
	swipes              int
	// err is why the first of them cannot be read, nil when the World is the reason.
	err error
}

func (g leftGame) warn(log *slog.Logger) {
	attrs := []any{"game", g.game, "world", g.world, "reason", g.reason, "swipes", g.swipes}
	if g.err != nil {
		attrs = append(attrs, "error", g.err)
	}
	log.Warn("the Objective progress of a Game cannot be converted and stays as it is", attrs...)
}

func convertSwipeStates(
	ctx context.Context,
	tx *sql.Tx,
	objectives map[string][]world.Objective,
	unreadable map[string]bool,
	log *slog.Logger,
) error {
	swipes, left, firstMessage, err := readOldSwipes(ctx, tx, objectives, unreadable)
	if err != nil {
		return err
	}
	for _, g := range left {
		g.warn(log)
	}
	type named struct {
		game string
		key  ident.ObjectiveKey
	}
	// The first Message whose active Swipe names each Objective of each Game.
	since := map[named]ident.MessageID{}
	for _, s := range swipes {
		if _, ok := since[named{s.game, s.current}]; s.active && !ok {
			since[named{s.game, s.current}] = s.message
		}
	}
	for _, s := range swipes {
		list := objectives[s.world]
		progress := story.ObjectiveProgress{}
		switch {
		case s.done:
			progress = story.AllObjectives(list, story.ObjectiveDone)
		case len(list) > 0 && s.current != "":
			at, ok := since[named{s.game, s.current}]
			if !ok || at > s.message {
				at = s.message
			}
			// The first Message is the start of the Game, which a new Game counts as 0.
			if at == firstMessage[s.game] {
				at = 0
			}
			progress = reachedObjectives(list, s.current, s.narrations, at)
		}
		delete(s.state, "objective_progress")
		if s.state["objectives"], err = json.Marshal(storeObjectives(progress)); err != nil {
			return err
		}
		state, err := encodeJSON(s.state)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE swipes SET state = ? WHERE message_id = ? AND idx = ?",
			state, int64(s.message), s.index); err != nil {
			return err
		}
	}
	return nil
}

// reachedObjectives returns the progress of a Game that has played its Objectives one at a time,
// in the order of the list, and stands at current: each one listed before current is done, and so
// is everything that current needs. The count and the start of current are kept. A current that
// the World lacks is all that the progress holds, so that nothing is promoted.
func reachedObjectives(
	objectives []world.Objective,
	current ident.ObjectiveKey,
	narrations int,
	since ident.MessageID,
) story.ObjectiveProgress {
	progress := story.ObjectiveProgress{}
	at := slices.IndexFunc(objectives, func(o world.Objective) bool { return o.Key == current })
	if at >= 0 {
		progress = story.StartingObjectives(objectives, []ident.ObjectiveKey{current})
		for _, o := range objectives[:at] {
			progress[o.Key] = story.ObjectiveState{Status: story.ObjectiveDone}
		}
	}
	progress[current] = story.ObjectiveState{Status: story.ObjectiveCurrent, Narrations: narrations, StartedAt: &since}
	return progress
}

// readOldSwipes reads, in the order of the Messages, every Swipe state that is still in the old
// form, the Games with states that cannot be converted, and the first Message of each Game.
func readOldSwipes(
	ctx context.Context,
	tx *sql.Tx,
	objectives map[string][]world.Objective,
	unreadable map[string]bool,
) (swipes []oldSwipe, left []leftGame, firstMessage map[string]ident.MessageID, err error) {
	firstMessage = map[string]ident.MessageID{}
	leftAt := map[string]int{}
	leave := func(game, worldKey, reason string, cause error) {
		i, ok := leftAt[game]
		if !ok {
			i = len(left)
			leftAt[game] = i
			left = append(left, leftGame{game: game, world: worldKey, reason: reason, err: cause})
		}
		left[i].swipes++
	}
	err = eachRow(ctx, tx, `SELECT g.id, g.world_key, m.id, s.idx, s.idx = m.active_swipe_index, s.state
		FROM swipes s JOIN messages m ON m.id = s.message_id JOIN games g ON g.id = m.game_id
		ORDER BY m.id, s.idx`, nil, func(r *sql.Rows) error {
		var s oldSwipe
		var message int64
		var raw string
		if err := r.Scan(&s.game, &s.world, &message, &s.index, &s.active, &raw); err != nil {
			return err
		}
		s.message = ident.MessageID(message)
		if _, ok := firstMessage[s.game]; !ok {
			firstMessage[s.game] = s.message
		}
		// Unknown is a World that the program lacks or whose Objectives cannot be read.
		list, known := objectives[s.world]
		var old struct {
			Done  bool               `json:"done"`
			Key   ident.ObjectiveKey `json:"current_key"`
			Count int                `json:"narration_count"`
		}
		err := decodeJSON(raw, &s.state)
		if err == nil {
			progress, ok := s.state["objective_progress"]
			if !ok {
				return nil
			}
			err = json.Unmarshal(progress, &old)
		}
		switch {
		case unreadable[s.world]:
			leave(s.game, s.world, "the Objectives of its World cannot be read", nil)
			return nil
		case !known:
			leave(s.game, s.world, "its World is missing", nil)
			return nil
		case err != nil:
			leave(s.game, s.world, "a Swipe state cannot be read", err)
			return nil
		}
		s.done, s.current, s.narrations = old.Done, old.Key, old.Count
		has := func(key ident.ObjectiveKey) bool {
			return slices.ContainsFunc(list, func(o world.Objective) bool { return o.Key == key })
		}
		if next, ok := retiredPKGirlObjectives()[s.current]; ok && s.world == "the_pk_girl" && !has(s.current) && has(next) {
			s.current = next
		}
		swipes = append(swipes, s)
		return nil
	})
	return swipes, left, firstMessage, err
}
