package scenarios_test

import (
	"context"
	"errors"
	"fmt"
	"html"
	"iter"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

const plantedFailure = "planted failure"

type sender = func(a fullApp) *httptest.ResponseRecorder

func post(path string, form url.Values) sender {
	return func(a fullApp) *httptest.ResponseRecorder { return a.Post(path, form) }
}

func postLast(path string, extra ...string) sender {
	return func(a fullApp) *httptest.ResponseRecorder {
		id := fmt.Sprint(a.Last().ID)
		form := url.Values{"message": {id}}
		for i := 0; i+1 < len(extra); i += 2 {
			form.Set(extra[i], extra[i+1])
		}
		return a.Post(strings.ReplaceAll(path, "{id}", id), form)
	}
}

func postCard(path string, fields map[string]string) sender {
	return func(a fullApp) *httptest.ResponseRecorder { return postMultipart(a.T, a.App, path, fields) }
}

func postDraft(path string) sender {
	return func(a fullApp) *httptest.ResponseRecorder {
		last := a.Last().ID
		reqID, draftID := a.FirstRewriteIDs(last)
		return a.Post(path, url.Values{"message": {fmt.Sprint(last)}, "draft": {fmt.Sprint(draftID)}, "request": {fmt.Sprint(reqID)}})
	}
}

func askForADraft(a fullApp) { postRewriteOK(a.T, a.App, a.Last().ID, "Make it shorter.") }

func retryOnce(a fullApp) {
	if rec := a.Post("/swipe/new", msgForm(a.Last().ID)); rec.Code != 200 {
		a.T.Fatalf("Retry = %d %s", rec.Code, rec.Body)
	}
	a.Done()
}

func saveCardChange(a fullApp) {
	last := a.Last().ID
	if err := a.Store.Update(a.T.Context(), a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveCardChanges(last, 0, []story.NewCardChange{{TargetKind: story.CardPersona, Field: story.FieldScenario, SourceMessageID: last, NewText: "Amy left the inn."}})
		return err
	}); err != nil {
		a.T.Fatal(err)
	}
}

func renameTheLake(a fullApp) {
	if rec := a.Post("/worlds/spare/objectives/lake", url.Values{"name": {"Sea"}}); rec.Code != 200 {
		a.T.Fatalf("edit of an Objective = %d %s", rec.Code, rec.Body)
	}
}

func renameAndUndo(a fullApp) {
	renameTheLake(a)
	if rec := a.Post("/worlds/spare/undo", nil); rec.Code != 200 {
		a.T.Fatalf("undo = %d %s", rec.Code, rec.Body)
	}
}

func turnTextCheckOn(a fullApp) {
	if rec := a.Post("/settings/text-check", url.Values{"check_mode": {"spell"}}); rec.Code != 200 {
		a.T.Fatalf("text check = %d %s", rec.Code, rec.Body)
	}
}

type noIssues struct{}

func (noIssues) Check(context.Context, string, settings.TextCheckMode, []string) (ports.TextCheckResult, error) {
	return ports.TextCheckResult{}, nil
}

var postRequests = map[string]struct {
	prepare func(a fullApp)
	send    sender
}{
	"/action":                      {send: post("/action", harness.Command("wait"))},
	"/action/check":                {turnTextCheckOn, post("/action/check", harness.Command("wait"))},
	"/autoplay":                    {send: post("/autoplay", url.Values{"cycles": {"1"}})},
	"/swipe/new":                   {send: postLast("/swipe/new")},
	"/retrigger":                   {send: postLast("/retrigger")},
	"/events/trigger":              {offerManualEvent, postLast("/events/trigger", "trigger", "ann_bell")},
	"/message/{id}/swipe/{index}":  {retryOnce, postLast("/message/{id}/swipe/0")},
	"/message/{id}/room":           {send: postLast("/message/{id}/room", "room_id", "roof")},
	"/history/delete":              {send: postLast("/history/delete")},
	"/history/{id}":                {send: postLast("/history/{id}", "text", "changed")},
	"/rewrite":                     {send: postLast("/rewrite", "request", "Make it shorter.")},
	"/rewrite/new-draft":           {askForADraft, postLast("/rewrite/new-draft")},
	"/rewrite/show":                {askForADraft, postDraft("/rewrite/show")},
	"/rewrite/use":                 {askForADraft, postDraft("/rewrite/use")},
	"/rewrite/remove":              {askForADraft, postDraft("/rewrite/remove")},
	"/reset":                       {send: post("/reset", nil)},
	"/status/reset-busy":           {send: post("/status/reset-busy", nil)},
	"/game/characters/save":        {send: post("/game/characters/save", url.Values{"target_kind": {"persona"}, "scenario": {"New."}, "starting_scenario": {""}, "starting_world_scenario": {""}})},
	"/game/characters/reset":       {send: post("/game/characters/reset", url.Values{"target_kind": {"persona"}, "field": {"scenario"}})},
	"/game/characters/card-change": {saveCardChange, post("/game/characters/card-change", url.Values{"card_change_id": {"1"}, "undone": {"true"}})},
	"/games": {send: func(a fullApp) *httptest.ResponseRecorder {
		return a.Post("/games", harness.CreateForm(a.T, a.App, "tower", "amy"))
	}},
	"/games/{id}/switch": {send: func(a fullApp) *httptest.ResponseRecorder {
		return a.Post(fmt.Sprintf("/games/%d/switch", a.second), nil)
	}},
	"/games/{id}/delete": {send: func(a fullApp) *httptest.ResponseRecorder {
		return a.Post(fmt.Sprintf("/games/%d/delete", a.second), nil)
	}},
	"/games/{id}/settings": {send: func(a fullApp) *httptest.ResponseRecorder {
		form := make(url.Values, len(a.settingsForm))
		for k, v := range a.settingsForm {
			form[k] = slices.Clone(v)
		}
		form.Set("display_name", "Renamed")
		return a.Post(fmt.Sprintf("/games/%d/settings", a.Game), form)
	}},
	"/connections/add":                  {send: post("/connections/add", connForm("Third", "mock", "m3"))},
	"/connections/{id}/edit":            {send: postConn("/connections/%s/edit", connForm("Renamed", "mock", "m3"))},
	"/connections/test":                 {send: post("/connections/test", connForm("Third", "mock", "m3"))},
	"/connections/{id}/test":            {send: postConn("/connections/%s/test", nil)},
	"/connections/{id}/delete":          {send: postConn("/connections/%s/delete", nil)},
	"/connections/set-narrator":         {send: postSlot("/connections/set-narrator")},
	"/connections/set-quantifier":       {send: postSlot("/connections/set-quantifier")},
	"/connections/set-objective-check":  {send: postSlot("/connections/set-objective-check")},
	"/settings/text-check":              {send: post("/settings/text-check", url.Values{"check_mode": {"spell"}})},
	"/settings/prompt-storage":          {send: post("/settings/prompt-storage", url.Values{"stop_storing_prompts": {"true"}})},
	"/settings/prompt-storage/purge":    {send: post("/settings/prompt-storage/purge", nil)},
	"/prompt-presets":                   {send: post("/prompt-presets", url.Values{"name": {"Third"}, "preset_type": {"system"}})},
	"/prompt-presets/{id}":              {send: postPreset("", url.Values{"name": {"Renamed"}})},
	"/prompt-presets/{id}/mode-default": {send: postPreset("/mode-default?mode=novel", nil)},
	"/prompt-presets/{id}/delete":       {send: postPreset("/delete", nil)},
	"/prompt-presets/{id}/duplicate":    {send: postPreset("/duplicate", nil)},
	"/quick-setup":                      {send: post("/quick-setup", quickSetupForm())},
	"/games/import": {send: func(a fullApp) *httptest.ResponseRecorder {
		other := newFullApp(a.T)
		exported := other.Get("/games/" + other.Game.String() + "/export")
		return a.Do(buildGameImportRequest(a.T, "game.zip", exported.Body.Bytes(), true))
	}},
	"/worlds/import": {send: func(a fullApp) *httptest.ResponseRecorder {
		exported := newFullApp(a.T).Get("/worlds/spare/export")
		return a.Do(buildWorldImportRequest(a.T, "spare.zip", exported.Body.Bytes(), true))
	}},
	"/worlds/{key}/delete":                                  {send: post("/worlds/spare/delete", nil)},
	"/worlds/{world_key}/try":                               {send: post("/worlds/spare/try", nil)},
	"/worlds/{world_key}/undo":                              {prepare: renameTheLake, send: post("/worlds/spare/undo", nil)},
	"/worlds/{world_key}/redo":                              {prepare: renameAndUndo, send: post("/worlds/spare/redo", nil)},
	"/worlds/{world_key}/settings":                          {send: post("/worlds/spare/settings", url.Values{"description": {"Probe."}})},
	"/worlds/{world_key}/settings/room-image":               {send: postCard("/worlds/spare/settings/room-image", map[string]string{"default_room_image": ""})},
	"/worlds/{world_key}/objectives":                        {send: post("/worlds/spare/objectives", url.Values{"name": {"Sea"}, "where": {"start"}})},
	"/worlds/{world_key}/objectives/{objective_key}":        {send: post("/worlds/spare/objectives/lake", url.Values{"name": {"Sea"}})},
	"/worlds/{world_key}/objectives/{objective_key}/delete": {send: post("/worlds/spare/objectives/lake/delete", nil)},
	"/worlds/{world_key}/events":                            {send: post("/worlds/spare/events", url.Values{"name": {"Bell"}, "text": {"It tolls."}})},
	"/worlds/{world_key}/nudges":                            {send: post("/worlds/spare/nudges", url.Values{"name": {"Hum"}, "text": {"She hums."}})},
	"/worlds/{world_key}/events/{key}":                      {send: post("/worlds/spare/events/omen", url.Values{"name": {"Sign"}})},
	"/worlds/{world_key}/events/{key}/delete":               {send: post("/worlds/spare/events/omen/delete", nil)},
	"/worlds/{world_key}/events/{key}/move": {func(a fullApp) {
		if rec := a.Post("/worlds/spare/events", url.Values{"name": {"Second"}, "text": {"Again."}}); rec.Code != 200 {
			a.T.Fatal(rec.Body)
		}
	}, post("/worlds/spare/events/omen/move", url.Values{"direction": {"down"}})},
	"/worlds/{world_key}/scenarios":                 {send: post("/worlds/spare/scenarios", url.Values{"name": {"Night"}, "room": {"start"}})},
	"/worlds/{world_key}/scenarios/{key}":           {send: post("/worlds/spare/scenarios/intro", url.Values{"name": {"Renamed"}})},
	"/worlds/{world_key}/scenarios/{key}/delete":    {send: post("/worlds/spare/scenarios/intro/delete", nil)},
	"/worlds/{world_key}/lore":                      {send: post("/worlds/spare/lore", url.Values{"name": {"Bell"}})},
	"/worlds/{world_key}/lore/{key}":                {send: post("/worlds/spare/lore/bell", url.Values{"text": {"Bronze."}})},
	"/worlds/{world_key}/lore/{key}/delete":         {send: post("/worlds/spare/lore/bell/delete", nil)},
	"/worlds/{world_key}/rooms":                     {send: post("/worlds/spare/rooms", url.Values{"name": {"Attic"}, "region": {"r1"}})},
	"/worlds/{world_key}/rooms/{key}":               {send: post("/worlds/spare/rooms/start", url.Values{"name": {"Porch"}})},
	"/worlds/{world_key}/rooms/{key}/image":         {send: postCard("/worlds/spare/rooms/start/image", map[string]string{"image_path": ""})},
	"/worlds/{world_key}/rooms/{key}/delete":        {send: post("/worlds/spare/rooms/loft/delete", nil)},
	"/worlds/{world_key}/regions":                   {send: post("/worlds/spare/regions", url.Values{"name": {"Marsh"}})},
	"/worlds/{world_key}/regions/{key}":             {send: post("/worlds/spare/regions/r1", url.Values{"name": {"Valley"}})},
	"/worlds/{world_key}/regions/{key}/delete":      {send: post("/worlds/spare/regions/hills/delete", nil)},
	"/worlds/{world_key}/versions/{number}/restore": {renameTheLake, post("/worlds/spare/versions/1/restore", nil)},
	"/worlds/{world_key}/characters":                {send: post("/worlds/spare/characters", url.Values{"name": {"Dina"}})},
	"/worlds/{world_key}/characters/{key}":          {send: post("/worlds/spare/characters/cara", url.Values{"name": {"Renamed"}})},
	"/worlds/{world_key}/characters/{key}/images":   {send: postCard("/worlds/spare/characters/cara/images", map[string]string{"profile_image": ""})},
	"/worlds/{world_key}/characters/{key}/delete": {func(a fullApp) {
		if rec := a.Post("/worlds/spare/events/omen/delete", nil); rec.Code != 200 {
			a.T.Fatal(rec.Body)
		}
	}, post("/worlds/spare/characters/cara/delete", nil)},
	"/worlds/{world_key}/characters/{key}/copy": {send: post("/worlds/spare/characters/cara/copy", url.Values{"target": {"world:tower"}})},
	"/worlds/{world_key}/personas":              {send: post("/worlds/spare/personas", url.Values{"name": {"Dina"}})},
	"/worlds/{world_key}/personas/{key}":        {send: post("/worlds/spare/personas/dora", url.Values{"name": {"Renamed"}})},
	"/worlds/{world_key}/personas/{key}/images": {send: postCard("/worlds/spare/personas/dora/images", map[string]string{"profile_image": ""})},
	"/worlds/{world_key}/personas/{key}/delete": {send: post("/worlds/spare/personas/dora/delete", nil)},
	"/worlds/{world_key}/personas/{key}/copy":   {send: post("/worlds/tower/personas/amy/copy", url.Values{"target": {"world:spare"}})},
	"/personas":              {send: postCard("/personas", map[string]string{"key": "dina", "name": "Dina"})},
	"/personas/{key}":        {send: postCard("/personas/free", map[string]string{"key": "free", "name": "Renamed"})},
	"/personas/{key}/delete": {send: post("/personas/free/delete", nil)},
	"/personas/{key}/copy":   {send: post("/personas/free/copy", url.Values{"target": {"world:tower"}})},
}

func postConn(path string, form url.Values) sender {
	return func(a fullApp) *httptest.ResponseRecorder { return a.Post(fmt.Sprintf(path, a.connection), form) }
}

func postSlot(path string) sender {
	return func(a fullApp) *httptest.ResponseRecorder {
		return a.Post(path, url.Values{"connection_id": {string(a.connection)}})
	}
}

func postPreset(action string, form url.Values) sender {
	return func(a fullApp) *httptest.ResponseRecorder {
		return a.Post("/prompt-presets/"+string(a.preset)+action, form)
	}
}

func jobReplies() map[string][]mock.Reply {
	reading := mock.Reply{Text: `{"characters_present":["ann"],"movement":{"destination":null}}`}
	check := mock.Reply{Text: `[{"key":"obj_watch","done":false,"quote":""}]`}
	replies := map[string][]mock.Reply{
		"memory":          {sceneReply(memFirstEntry), sceneReply(memSecondEntry)},
		"narration":       {{Text: "You look."}, {Text: "Ann rings the bell."}},
		"quantifier":      {reading, reading},
		"objective_check": {check, check},
		"options":         {{Text: "<Option>Ask Ann</Option>\n<Option>Wait</Option>\n<Option>Leave</Option>"}},
	}
	for _, queue := range replies {
		for i := range queue {
			queue[i].MayStay = true
		}
	}
	return replies
}

func newJobApp(t *testing.T, opts ...harness.Option) fullApp {
	t.Helper()
	return fullApp{App: newStoryMemoryApp(t, memShapeCutAndWriteAhead, append([]harness.Option{harness.WithSeed(allCallKindsPromptSeed)}, opts...)...)}
}

var jobRequests = map[string]struct {
	prepare func(a fullApp)
	send    sender
	calls   string
}{
	"typed Action":   {nil, post("/action", harness.Command("look")), "memory memory narration narration objective_check objective_check options quantifier quantifier"},
	"Impersonate":    {nil, post("/action", harness.Command("/impersonate")), "memory memory narration narration objective_check options quantifier quantifier"},
	"Options":        {nil, post("/action", harness.Command("/options")), "options"},
	"Retry":          {nil, postLast("/swipe/new"), "memory memory narration narration objective_check objective_check options quantifier quantifier"},
	"Retrigger":      {offerRetrigger, postLast("/retrigger"), "memory narration objective_check options quantifier"},
	"Manual event":   {offerManualEvent, postLast("/events/trigger", "trigger", "ann_bell"), "memory narration objective_check options quantifier"},
	"Draft":          {nil, postLast("/rewrite", "request", "Make it shorter."), "memory narration"},
	"use of a Draft": {askForAnAnsweredDraft, postDraft("/rewrite/use"), "memory narration objective_check objective_check options quantifier quantifier"},
}

func offerRetrigger(a fullApp) {
	appendMessageWithEvent(a.T, a.App, story.MessageNarration, "Ann waits.", &story.EventRecord{TriggerKey: "ann_bell", Name: "Bell", Direction: "Ann rings the bell."})
}

func offerManualEvent(a fullApp) {
	ctx := a.T.Context()
	var worldKey ident.WorldKey
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		g, err := tx.Game()
		if err != nil {
			return err
		}
		worldKey = g.WorldKey
		g.Settings.Events = story.EventsManual
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	}); err != nil {
		a.T.Fatal(err)
	}
	if err := a.Store.UpdateWorld(ctx, worldKey, storetest.OnWorld(func(w *world.World) error {
		w.Triggers = append(w.Triggers, world.Trigger{
			Key:       "ann_bell",
			Narration: &world.TriggerNarration{Name: "Bell", Direction: "Ann rings the bell."},
		})
		return nil
	})); err != nil {
		a.T.Fatal(err)
	}
}

func askForAnAnsweredDraft(a fullApp) {
	a.Model.Queue("narration", mock.Reply{Text: "You look again."})
	askForADraft(a)
	a.Done()
}

func queueAll(a fullApp, replies map[string][]mock.Reply) {
	for kind, queue := range replies {
		a.Model.Queue(kind, queue...)
	}
}

func numbered(names []string) iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		earlier := map[string]int{}
		for _, name := range names {
			n := earlier[name]
			earlier[name]++
			if !yield(name, n) {
				return
			}
		}
	}
}

var quietFailures = regexp.MustCompile(`msg="the call could not be recorded"|` +
	`msg="failed to read \w+ for text check|` +
	`msg="the World could not be read for the answer"|` +
	`msg="the Persona could not be read for the answer"|` +
	`msg="the old LLM messages could not be deleted"|` +
	`msg="job step failed" role=(objective_check|memory) `)

type failingApp struct {
	fullApp
	log *strings.Builder // read it after Done, when the Job writes no more
}

func (a failingApp) logTells(answer string) bool {
	for line := range strings.Lines(a.log.String()) {
		if !strings.Contains(line, plantedFailure) {
			continue
		}
		if quietFailures.MatchString(line) || strings.Contains(line, `msg="the Game could not be read"`) &&
			(!strings.Contains(answer, `data-part="status-display"`) || strings.Contains(answer, "The data for this request is missing: the game.")) {
			return true
		}
	}
	return false
}

var engineText = regexp.MustCompile(`^((cannot read the [\w ]+: )*` + plantedFailure + `|The data for this request is missing: the [\w ]+\.|The new text could not be saved\.)$`)

func checkAFailureIsTold(t *testing.T, a failingApp, words httpkit.Words, rec *httptest.ResponseRecorder) {
	t.Helper()
	body := html.UnescapeString(rec.Body.String())
	screen := html.UnescapeString(a.Screen("status-display", "options-dock", "failure-banner"))
	if rec.Code != http.StatusOK {
		prefix := words.Subject
		if prefix != "" {
			prefix = strings.ToUpper(prefix[:1]) + prefix[1:]
		}
		if lines := errorLines(t, rec.Body.String()); rec.Code != 500 || rec.Header().Get("HX-Reswap") != "" ||
			len(lines) != 2 || !strings.HasPrefix(lines[0], prefix) || !strings.HasSuffix(lines[0], words.Predicate+".") || !engineText.MatchString(lines[1]) {
			t.Errorf("%d %q, want 500 with the sentence of the route and the cause", rec.Code, body)
		}
	}
	if strings.Contains(body, plantedFailure) || strings.Contains(screen, plantedFailure) {
		return
	}
	if a.logTells(body) {
		return
	}
	t.Errorf("nothing gives the cause of the failure: %d %q\n%s\n%s", rec.Code, body, screen, a.log)
}

func checkTheActionIsSavedWithItsNarration(t *testing.T, a failingApp) {
	t.Helper()
	rows := a.Rows()
	for i, row := range rows {
		if row.Kind == story.MessageTypedInput && row.Text == "look" && (i+1 == len(rows) || rows[i+1].Kind != story.MessageNarration) {
			t.Errorf("the story holds the Action with no Narration after it: %v", row)
		}
	}
}

func failEachCall(t *testing.T, words httpkit.Words, open func(t *testing.T) failingApp, send sender) {
	t.Helper()
	clean := open(t)
	var rec *httptest.ResponseRecorder
	calls := clean.Faults.Record(func() {
		rec = send(clean.fullApp)
		clean.Done()
	})
	if status := clean.Status(); rec.Code != 200 || strings.Contains(status, `data-status="failed"`) {
		t.Fatalf("the request fails with no fault: %d %s %s", rec.Code, rec.Body, status)
	}
	for call, n := range numbered(calls) {
		t.Run(fmt.Sprintf("%s %d", call, n+1), func(t *testing.T) {
			t.Parallel()
			a := open(t)
			commits := a.Commits.Load()
			a.Faults.FailOnceAfter(call, n, errors.New(plantedFailure))
			rec := send(a.fullApp)
			a.Done()
			allowed := int64(0)
			if strings.Contains(a.Status(), plantedFailure) {
				allowed = 1
			}
			if stored := a.Commits.Load() - commits; rec.Code != 200 && stored > allowed {
				t.Errorf("the refused request stored %d changes, want %d", stored, allowed)
			}
			if a.Faults.Fired(call) != 1 {
				t.Fatalf("the request made no call %d of %s", n+1, call)
			}
			checkAFailureIsTold(t, a, words, rec)
			checkTheActionIsSavedWithItsNarration(t, a)
		})
	}
}

func openWithLog(open func(*testing.T, ...harness.Option) fullApp, prepare func(fullApp)) func(*testing.T) failingApp {
	return func(t *testing.T) failingApp {
		t.Helper()
		log := &strings.Builder{}
		a := failingApp{open(t, harness.WithTextChecker(noIssues{}), harness.WithLog(slog.New(slog.NewTextHandler(log, nil)))), log}
		if prepare != nil {
			prepare(a.fullApp)
		}
		return a
	}
}

// [docs/specs/failure_display.md] SCENARIO: 33
func TestEveryFailedStoreAndModelCallIsTold(t *testing.T) {
	t.Parallel()
	t.Run("post_routes_store_calls", func(t *testing.T) {
		t.Parallel()
		for _, r := range harness.New(t).Handler.Routes {
			if r.Method != http.MethodPost {
				continue
			}
			request, ok := postRequests[r.Pattern]
			if !ok {
				t.Errorf("postRequests has no request for %s", r.Pattern)
				continue
			}
			t.Run(r.Pattern, func(t *testing.T) {
				t.Parallel()
				failEachCall(t, r.Words, openWithLog(newFullApp, request.prepare), request.send)
			})
		}
	})

	t.Run("job_store_calls", func(t *testing.T) {
		t.Parallel()
		for name, job := range jobRequests {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				failEachCall(t, httpkit.Words{}, openWithLog(newJobApp, func(a fullApp) {
					if job.prepare != nil {
						job.prepare(a)
					}
					queueAll(a, jobReplies())
				}), job.send)
			})
		}
	})

	t.Run("job_model_calls", func(t *testing.T) {
		t.Parallel()
		for name, job := range jobRequests {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				run := func(t *testing.T, replies map[string][]mock.Reply) (a failingApp, kinds []string) {
					a = openWithLog(newJobApp, job.prepare)(t)
					earlier := len(a.Model.Requests())
					queueAll(a.fullApp, replies)
					if rec := job.send(a.fullApp); rec.Code != 200 {
						t.Fatalf("%d %s", rec.Code, rec.Body)
					}
					a.Done()
					return a, kindsOf(a.Model.Requests()[earlier:])
				}
				_, kinds := run(t, jobReplies())
				// The Quantifier call and the Objective check start together.
				slices.Sort(kinds)
				if got := strings.Join(kinds, " "); got != job.calls {
					t.Errorf("the Job makes the calls %q, want %q", got, job.calls)
				}
				for kind, n := range numbered(kinds) {
					t.Run(fmt.Sprintf("%s %d", kind, n+1), func(t *testing.T) {
						t.Parallel()
						replies := jobReplies()
						refused := httpFailure(401, plantedFailure)
						refused.MayStay = true
						replies[kind] = append(replies[kind][:n], slices.Repeat([]mock.Reply{refused}, calls.Tries)...)
						a, _ := run(t, replies)
						log := a.log.String()
						screen := a.Screen("status-display", "options-dock")
						logged := regexp.MustCompile(`msg="job step failed" role=` + kind + ` .*` + regexp.QuoteMeta(failure.LineAuthRefused))
						if !strings.Contains(screen, failure.LineAuthRefused) && !strings.Contains(screen, plantedFailure) && !logged.MatchString(log) {
							t.Errorf("nothing names the failed call: %s\n%s", screen, log)
						}
						panel, err := a.Reader.LLMMessages(t.Context(), &a.Game, nil)
						if err != nil {
							t.Fatal(err)
						}
						foundFailedWithRequest := false
						for _, row := range panel.Messages {
							rec, err := a.Reader.LLMMessageRecord(t.Context(), row.ID)
							if err != nil {
								t.Fatal(err)
							}
							if strings.Contains(rec.ErrorMessage, plantedFailure) && len(rec.RawRequestJSON) > 0 {
								foundFailedWithRequest = true
								break
							}
						}
						if !foundFailedWithRequest {
							t.Error("no record holds the failed call with its request")
						}
						checkTheActionIsSavedWithItsNarration(t, a)
					})
				}
			})
		}
	})
}

func TestEveryFailedReadOfAPartOrADialogIsTold(t *testing.T) {
	t.Parallel()
	a := openWithLog(newFullApp, nil)(t)
	requests := []screenRequest{{http.MethodGet, "/"}, {http.MethodGet, "/worlds/spare/export"}, {http.MethodGet, "/games/" + a.Game.String() + "/export"}}
	for _, name := range render.KnownParts {
		requests = append(requests, screenRequest{http.MethodGet, a.partURI(name)})
	}
	for address := range a.eachWorldScreen() {
		requests = append(requests, screenRequest{http.MethodGet, worldScreenURI(address)})
	}
	for dialog := range a.eachDialog() {
		requests = append(requests, dialog)
	}
	for _, request := range requests {
		var clean *httptest.ResponseRecorder
		reads := a.Faults.Record(func() { clean = a.send(request) })
		if clean.Code != 200 || (len(reads) == 0) != needsNoRead.MatchString(request.uri) {
			t.Errorf("%v = %d after the reads %v", request, clean.Code, reads)
		}
		for read, n := range numbered(reads) {
			a.Faults.FailOnceAfter(read, n, errors.New(plantedFailure))
			a.log.Reset()
			rec := a.send(request)
			if a.Faults.Fired(read) != 1 {
				t.Fatalf("%v made no call %d of %s", request, n+1, read)
			}
			body := rec.Body.String()
			if rec.Code != 200 && (rec.Code != 500 || strings.Contains(body, "<template") || rec.Header().Get("HX-Reswap") != "") {
				t.Errorf("%v with failed %s %d answers %d, or renders a part beside the failure: %.300s", request, read, n+1, rec.Code, body)
			}
			told := strings.Contains(body, plantedFailure) && (rec.Code != 200 || tellsInside.MatchString(request.uri))
			if !told && !a.logTells(body) {
				t.Errorf("%v with failed %s %d = %d %.300s", request, read, n+1, rec.Code, body)
			}
		}
	}
}

var needsNoRead = regexp.MustCompile(`^/$|^/fragment/(worlds/import|games/import|connections/new|settings/prompt-storage/enable|prompt-presets/new\?type=\w+)$`)

var tellsInside = regexp.MustCompile(`parts=context$|^/connections/[^/]+/test$`)
