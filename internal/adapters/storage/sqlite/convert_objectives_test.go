package sqlite_test

import (
	"bytes"
	"database/sql"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

// The rows of the Objective conversion that the database of the old version does not reach: an
// Objective that the World lost, a World that is gone, and values that cannot be read.
func TestOpeningAnOlderDatabaseConvertsLostAndUnreadableObjectiveProgress(t *testing.T) {
	t.Parallel()
	pkGirl := pkGirlWith("before", "the_plaza", "home_for_dinner")
	twin := pkGirlWith("before", "the_plaza", "home_for_dinner")
	twin.Key = "twin"
	hollow := pkGirlWith("before")
	hollow.Key = "hollow"
	old := openAged(t, []world.World{pkGirl, twin, hollow}, []agedGame{
		{"card", "the_pk_girl", `{"current_key":"the_card_in_the_plaza","narration_count":2}`},
		{"cafe", "the_pk_girl", `{"current_key":"the_cafe"}`},
		{"evening", "the_pk_girl", `{"current_key":"the_evening_at_monikas"}`},
		{"lost", "the_pk_girl", `{"current_key":"nowhere"}`},
		{"other world", "twin", `{"current_key":"the_cafe"}`},
		{"unreadable swipe", "alpha", `"halfway"`},
		{"unreadable world", "beta", `{"done":true}`},
		{"missing world", "alpha", `{"done":true}`},
		{"null in the list", "hollow", `{"done":true}`},
	})

	old.want(t, map[string]string{
		"card":        "before=done the_plaza=current/2 home_for_dinner=waiting",
		"cafe":        "before=done the_plaza=current home_for_dinner=waiting",
		"evening":     "before=done the_plaza=done home_for_dinner=current",
		"lost":        "nowhere=current",
		"other world": "the_cafe=current",
	})
	for _, name := range []string{"unreadable swipe", "unreadable world", "missing world", "null in the list"} {
		if _, err := old.store.Story(t.Context(), old.games[name]); err == nil {
			t.Errorf("%s: the story was read", name)
		}
	}
	// One line for each Game. Its Swipes are those of the opening, two in the World "alpha" with
	// its two Scenarios, and one of a Narration.
	left := func(game, worldKey, reason string, swipes int) string {
		return "the Objective progress of a Game cannot be converted and stays as it is\" game=" +
			old.games[game].String() + " world=" + worldKey + " reason=\"" + reason + "\" swipes=" + strconv.Itoa(swipes)
	}
	for _, want := range []string{
		"the stored Objectives of a World cannot be read and stay as they are\" world=beta",
		"the stored Scenarios of a World cannot be read and stay as they are\" world=beta",
		"the stored Objectives of a World cannot be read and stay as they are\" world=hollow error=\"the list holds null\"",
		"the stored Scenarios of a World cannot be read and stay as they are\" world=hollow error=\"the list holds null\"",
		left("unreadable swipe", "alpha", "a Swipe state cannot be read", 3) + " error=",
		left("unreadable world", "beta", "the Objectives of its World cannot be read", 2) + "\n",
		left("missing world", "gone", "its World is missing", 3) + "\n",
		left("null in the list", "hollow", "the Objectives of its World cannot be read", 2) + "\n",
	} {
		if !strings.Contains(old.log, want) {
			t.Errorf("the log lacks %q:\n%s", want, old.log)
		}
	}
	if got := strings.Count(old.log, "of a Game cannot be converted"); got != 4 || strings.Contains(old.log, "<nil>") {
		t.Errorf("%d lines for 4 Games:\n%s", got, old.log)
	}

	// The list replaces the single Objective of a Scenario, which nothing reads any more.
	raw, err := sql.Open("sqlite", old.path)
	memstore.WantOK(t, "open raw", err)
	defer func() { _ = raw.Close() }()
	var scenarios string
	memstore.WantOK(t, "read the Scenarios", raw.QueryRowContext(t.Context(),
		"SELECT scenarios FROM worlds WHERE world_key = 'twin'").Scan(&scenarios))
	if want := `[{"id":"s","objectives":["the_plaza"]},{"id":"none","objectives":[]}]`; scenarios != want {
		t.Errorf("stored Scenarios = %s, want %s", scenarios, want)
	}
	var objectives string
	memstore.WantOK(t, "read the lists with null", raw.QueryRowContext(t.Context(),
		"SELECT objectives, scenarios FROM worlds WHERE world_key = 'hollow'").Scan(&objectives, &scenarios))
	if objectives != "[null]" || scenarios != "[null]" {
		t.Errorf("stored lists with null = %s and %s", objectives, scenarios)
	}
}

// A stored Swipe state of null cannot be read as an object; the migration leaves it alone and
// the database still opens.
func TestOpeningAnOlderDatabaseSurvivesANullSwipeState(t *testing.T) {
	t.Parallel()
	old := openAged(t, []world.World{pkGirlWith("a")}, []agedGame{
		{"null state", "alpha", "null"},
	})
	raw, err := sql.Open("sqlite", old.path)
	memstore.WantOK(t, "open raw", err)
	defer func() { _ = raw.Close() }()
	var state string
	memstore.WantOK(t, "read the null state", raw.QueryRowContext(t.Context(),
		"SELECT state FROM swipes WHERE message_id = (SELECT id FROM messages WHERE game_id = ?)",
		int64(old.games["null state"])).Scan(&state))
	if state != "null" {
		t.Errorf("stored state = %s, want null unchanged", state)
	}
	if strings.Contains(old.log, "the Objective progress of a Game") {
		t.Errorf("migration 8 logged a null state as unreadable:\n%s", old.log)
	}
}

// Its author may have kept an Objective that the shipped World replaced, or lack the replacement.
func TestOpeningAnOlderDatabaseReplacesAnObjectiveOnlyWhenTheWorldSwappedIt(t *testing.T) {
	t.Parallel()
	old := openAged(t, []world.World{pkGirlWith("the_plaza", "the_cafe")}, []agedGame{
		{"kept", "the_pk_girl", `{"current_key":"the_cafe"}`},
		{"no replacement", "the_pk_girl", `{"current_key":"the_evening_at_monikas"}`},
	})

	old.want(t, map[string]string{
		"kept":           "the_plaza=done the_cafe=current",
		"no replacement": "the_evening_at_monikas=current",
	})
}

// In the shipped World two Objectives no longer need each other that an older database played one
// after the other. A Game that was past the first must not get it back, also when it stood at a
// key that the World retired.
func TestOpeningAnOlderDatabaseKeepsFinishedObjectivesOfTheShippedWorldDone(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../../data"))
	memstore.WantOK(t, "load the shipped data", err)
	i := slices.IndexFunc(shipped.Worlds, func(w world.World) bool { return w.Key == "the_pk_girl" })
	aged := func(name string, at ident.ObjectiveKey) agedGame {
		return agedGame{name, "the_pk_girl", `{"current_key":"` + string(at) + `"}`}
	}
	// The player has not saved the shipped World, so only the shipped data holds it.
	old := openAged(t, nil, []agedGame{
		aged("card", "the_card_in_the_plaza"), aged("cafe", "the_cafe"), aged("evening", "the_evening_at_monikas"),
		aged("night", "the_night_meeting"), aged("ethan", "ethan_and_rosa"), aged("chair", "the_empty_chair"),
	}, shipped.Worlds[i])

	// In the order of the World.
	toMonikas := []ident.ObjectiveKey{
		"an_evening_at_the_mall", "the_helicopter", "the_chase", "the_small_window", "the_run",
		"the_rescue", "away_from_the_grey_building", "monikas_house",
	}
	toPlaza := append(slices.Clone(toMonikas), "ethan_and_rosa")
	toDinner := append(slices.Clone(toPlaza), "the_plaza")
	toNight := append(slices.Clone(toDinner), "home_for_dinner")
	for _, c := range []struct {
		name    string
		current ident.ObjectiveKey
		done    []ident.ObjectiveKey
		// later are the Objectives that become current at the next Action.
		later []ident.ObjectiveKey
	}{
		{"card", "the_plaza", toPlaza, nil},
		{"cafe", "the_plaza", toPlaza, nil},
		{"evening", "home_for_dinner", toDinner, nil},
		{"night", "the_night_meeting", toNight, nil},
		{"ethan", "ethan_and_rosa", toMonikas, []ident.ObjectiveKey{"the_plaza"}},
		{"chair", "the_empty_chair", append(slices.Clone(toNight), "the_night_meeting"), nil},
	} {
		msgs, err := old.store.Story(t.Context(), old.games[c.name])
		memstore.WantOK(t, "read "+c.name, err)
		progress := msgs[0].Swipes[0].State.Objectives
		var current, done []ident.ObjectiveKey
		for _, o := range old.objectives {
			switch progress[o.Key].Status {
			case story.ObjectiveCurrent:
				current = append(current, o.Key)
			case story.ObjectiveDone:
				done = append(done, o.Key)
			case story.ObjectiveWaiting, story.ObjectiveSkipped:
			}
		}
		if !slices.Equal(current, []ident.ObjectiveKey{c.current}) || !slices.Equal(done, c.done) {
			t.Errorf("%s: current %v, done %v; want %s and %v", c.name, current, done, c.current, c.done)
		}
		// What an Action in which nothing was completed does to the Objectives.
		var later []ident.ObjectiveKey
		for _, o := range progress.MarkDoneAndPromote(old.objectives, nil, msgs[0].ID+1) {
			later = append(later, o.Key)
		}
		if !slices.Equal(later, c.later) {
			t.Errorf("%s: the next Action makes %v current, want %v", c.name, later, c.later)
		}
	}
}

// pkGirlWith is a World under the key of The PK Girl whose Objectives are played in the order of
// keys.
func pkGirlWith(keys ...ident.ObjectiveKey) world.World {
	w := memstore.ShippedWorldBeta()
	w.Key = "the_pk_girl"
	list := make([]world.Objective, len(keys))
	for i, key := range keys {
		list[i] = world.Objective{Key: key, Direction: "Go."}
	}
	for i := 1; i < len(list); i++ {
		list[i].Needs = []ident.ObjectiveKey{list[i-1].Key}
	}
	w.Objectives = list
	return w
}

// agedGame is a Game of one Narration whose Swipe holds the Objective progress of the old form.
type agedGame struct{ name, world, progress string }

type agedDatabase struct {
	store ports.Store
	path  string
	games map[string]ident.GameID
	log   string
	// objectives are those of the first World given to openAged.
	objectives []world.Objective
}

// openAged builds a database of games in the old form and opens it, which converts it. The
// stored Objectives of the World "beta" cannot be read, the stored lists of the World "hollow"
// hold null, and the World of the game "missing world" is gone.
func openAged(t *testing.T, worlds []world.World, games []agedGame, onlyShipped ...world.World) agedDatabase {
	t.Helper()
	ctx := t.Context()
	shipped := memstore.DefaultShipped()
	shipped.Worlds = append(append(shipped.Worlds, worlds...), onlyShipped...)
	dbPath := filepath.Join(t.TempDir(), "old.db")
	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shipped})
	memstore.WantOK(t, "open", err)
	for _, w := range append([]world.World{memstore.ShippedWorldBeta()}, worlds...) {
		memstore.WantOK(t, "store a World", st.SaveWorld(ctx, w.WorldMeta))
	}

	old := agedDatabase{games: map[string]ident.GameID{}, objectives: slices.Concat(worlds, onlyShipped)[0].Objectives}
	for _, g := range games {
		id, err := st.CreateGame(ctx, story.NewGame{
			WorldKey: ident.WorldKey(g.world), PersonaKey: "traveler-free", Name: g.name, DisplayName: g.name,
			Settings: memstore.SampleGameSettings(),
		})
		memstore.WantOK(t, "create "+g.name, err)
		memstore.WantOK(t, "write "+g.name, st.Update(ctx, id, func(tx ports.GameTx) error {
			_, err := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{
				Text: g.name, State: memstore.SampleSwipeState("yard"),
			}})
			return err
		}))
		old.games[g.name] = id
	}
	memstore.WantOK(t, "close", st.Close())

	raw, err := sql.Open("sqlite", dbPath)
	memstore.WantOK(t, "open raw", err)
	for _, g := range games {
		if g.progress == "null" {
			_, err = raw.ExecContext(ctx, `UPDATE swipes SET state = 'null'
				WHERE message_id IN (SELECT id FROM messages WHERE game_id = ?)`, int64(old.games[g.name]))
		} else {
			_, err = raw.ExecContext(ctx, `UPDATE swipes SET state = json_set(json_remove(state, '$.objectives'),
				'$.objective_progress', json(?)) WHERE message_id IN (SELECT id FROM messages WHERE game_id = ?)`,
				g.progress, int64(old.games[g.name]))
		}
		memstore.WantOK(t, "age "+g.name, err)
	}
	_, err = raw.ExecContext(ctx, `UPDATE worlds SET objectives = '"broken"', scenarios = '"broken"' WHERE world_key = 'beta'`)
	memstore.WantOK(t, "break the World", err)
	_, err = raw.ExecContext(ctx, `UPDATE worlds SET scenarios =
		'[{"id":"s","objective":"the_plaza"},{"id":"none","objective":""}]' WHERE world_key = 'twin'`)
	memstore.WantOK(t, "age the Scenarios", err)
	_, err = raw.ExecContext(ctx, `UPDATE worlds SET objectives = '[null]', scenarios = '[null]' WHERE world_key = 'hollow'`)
	memstore.WantOK(t, "put null in the lists", err)
	_, err = raw.ExecContext(ctx, "UPDATE games SET world_key = 'gone' WHERE id = ?", int64(old.games["missing world"]))
	memstore.WantOK(t, "lose a World", err)
	ageSchema(t, raw, 7)
	memstore.WantOK(t, "close raw", raw.Close())

	var logged bytes.Buffer
	old.store, err = sqlite.OpenSQLite(ctx, dbPath,
		ports.Options{Shipped: shipped, Log: slog.New(slog.NewTextHandler(&logged, nil))})
	memstore.WantOK(t, "open the older database", err)
	t.Cleanup(func() { _ = old.store.Close() })
	old.log = logged.String()
	old.path = dbPath
	return old
}

// want checks the Objective progress of the first Message of each named Game.
func (d agedDatabase) want(t *testing.T, progress map[string]string) {
	t.Helper()
	for name, want := range progress {
		msgs, err := d.store.Story(t.Context(), d.games[name])
		memstore.WantOK(t, "read "+name, err)
		if got := describeObjectives(msgs[0].Swipes[0].State.Objectives, d.objectives); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}

// A Retry or a swipe starts from another state than the newest one, so each Swipe gets the Message
// at which its Objective became current in the story that is shown, or its own when that is earlier.
func TestOpeningAnOlderDatabaseDatesTheStartOfACurrentObjective(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	shipped := memstore.DefaultShipped()
	shipped.Worlds = append(shipped.Worlds, pkGirlWith("a", "b"))
	dbPath := filepath.Join(t.TempDir(), "old.db")
	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shipped})
	memstore.WantOK(t, "open", err)
	id, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "the_pk_girl", PersonaKey: "traveler-free", Name: "g", DisplayName: "g",
		Settings: memstore.SampleGameSettings(),
	})
	memstore.WantOK(t, "create", err)

	// The current key of each Swipe of the opening and three Narrations; the last Swipe of a
	// Message is the active one.
	aged := [][]string{{"a"}, {"b", "a"}, {"b"}, {"b"}}
	opening, err := st.Story(ctx, id)
	memstore.WantOK(t, "read the opening", err)
	messages := []ident.MessageID{opening[0].ID}
	for _, swipes := range aged[1:] {
		memstore.WantOK(t, "write", st.Update(ctx, id, func(tx ports.GameTx) error {
			ids, err := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{
				Text: "One.", State: memstore.SampleSwipeState("yard"),
			}})
			if err != nil {
				return err
			}
			messages = append(messages, ids[0])
			for range swipes[1:] {
				if _, err := tx.AddSwipe(ids[0], story.NewSwipe{Text: "Two.", State: memstore.SampleSwipeState("yard")}); err != nil {
					return err
				}
			}
			return nil
		}))
	}
	memstore.WantOK(t, "close", st.Close())
	raw, err := sql.Open("sqlite", dbPath)
	memstore.WantOK(t, "open raw", err)
	for i, swipes := range aged {
		for j, key := range swipes {
			_, err = raw.ExecContext(ctx, `UPDATE swipes SET state = json_set(json_remove(state, '$.objectives'),
				'$.objective_progress', json_object('current_key', ?)) WHERE message_id = ? AND idx = ?`,
				key, int64(messages[i]), j)
			memstore.WantOK(t, "age", err)
		}
	}
	ageSchema(t, raw, 7)
	memstore.WantOK(t, "close raw", raw.Close())

	st, err = sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shipped})
	memstore.WantOK(t, "open the older database", err)
	t.Cleanup(func() { _ = st.Close() })
	msgs, err := st.Story(ctx, id)
	memstore.WantOK(t, "read", err)

	started := func(message, swipe int, key ident.ObjectiveKey) ident.MessageID {
		s := msgs[message].Swipes[swipe].State.Objectives[key]
		if s.StartedAt == nil {
			t.Fatalf("Message %d, Swipe %d: %s has no start: %+v", message, swipe, key, s)
		}
		return *s.StartedAt
	}
	for _, c := range []struct {
		message, swipe int
		key            ident.ObjectiveKey
		want           ident.MessageID
	}{
		{0, 0, "a", 0},           // the start of the Game
		{1, 0, "b", messages[1]}, // before b stands in the shown story
		{1, 1, "a", 0},
		{2, 0, "b", messages[2]},
		{3, 0, "b", messages[2]},
	} {
		if got := started(c.message, c.swipe, c.key); got != c.want {
			t.Errorf("Message %d, Swipe %d: %s started at %d, want %d", c.message, c.swipe, c.key, got, c.want)
		}
	}
}

// describeObjectives names each Objective of progress with its state and its count, in the order
// of list, then by key.
func describeObjectives(progress story.ObjectiveProgress, list []world.Objective) string {
	keys := make([]ident.ObjectiveKey, 0, len(progress))
	for _, o := range list {
		if _, ok := progress[o.Key]; ok {
			keys = append(keys, o.Key)
		}
	}
	var rest []ident.ObjectiveKey
	for key := range progress {
		if !slices.Contains(keys, key) {
			rest = append(rest, key)
		}
	}
	slices.Sort(rest)
	parts := make([]string, 0, len(progress))
	for _, key := range append(keys, rest...) {
		s := progress[key]
		part := string(key) + "=" + string(s.Status)
		if s.Narrations > 0 {
			part += "/" + strconv.Itoa(s.Narrations)
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, " ")
}
