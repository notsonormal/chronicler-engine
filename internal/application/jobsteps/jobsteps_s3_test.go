package jobsteps_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func newMultiScenarioEnv(t *testing.T) *bridgeEnv {
	t.Helper()
	shipped := storetest.DefaultShipped()
	shipped.Worlds[0].Map.Regions[0].Rooms = append(shipped.Worlds[0].Map.Regions[0].Rooms, world.Room{
		ID: "loft", Name: "Loft", Description: "Upper timber loft.",
	})
	shipped.Worlds[0].Scenarios = []world.Scenario{
		{ID: "s1", Name: "Yard", StartingRoomID: "yard", Text: "Opening yard.", Characters: []ident.CharacterID{"ann"}},
		{ID: "s2", Name: "Loft", StartingRoomID: "loft", Text: "Opening loft.", Characters: []ident.CharacterID{}},
	}
	shipped.Worlds[0].DefaultScenarioID = "s1"
	shipped.Characters = []world.Character{
		{ID: "ann", WorldKey: "alpha", CardSheet: world.CardSheet{Name: "Ann", Description: "A guard."}},
	}
	shipped.DefaultSettings.Agents = append(shipped.DefaultSettings.Agents, settings.Agent{
		Name: "quantifier-agent", AgentType: "quantifier", Enabled: true,
	})
	gs := storetest.SampleGameSettings()
	gs.Presets.Impersonate = "imp-user"

	clock := storetest.NewClock(storetest.BaseTime())
	st, err := memstore.Open(ports.Options{Shipped: shipped, Clock: clock.Now})
	storetest.WantOK(t, "memstore.Open", err)
	t.Cleanup(func() { _ = st.Close() })

	ctx := context.Background()
	storetest.WantOK(t, "SavePreset imp-user", st.SavePreset(ctx, preset.Preset{
		ID: "imp-user", Name: "Custom Imp", Type: preset.Impersonate,
		Role: "IMP_ROLE_V1", AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
	}))
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g-multi", DisplayName: "Multi", Settings: gs,
	})
	storetest.WantOK(t, "CreateGame", err)
	msgs, err := st.Story(ctx, gid)
	storetest.WantOK(t, "Story", err)

	m := mock.New()
	models := func(settings.Connection) (ports.Model, error) { return m, nil }
	env := func(string) string { return "" }
	b := jobsteps.New(st, models, clock, env, nil)
	return &bridgeEnv{
		b: b, store: st, jstore: b.Store(), jmodel: b.Model(), mock: m,
		models: models, clock: clock, env: env,
		gameID: gid, gid: gid, msgID: msgs[0].ID,
	}
}

func TestRetryOpeningUsesSwitchedScenario(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	env := newMultiScenarioEnv(t)

	err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.SwitchSwipe(ctx, env.gameID, env.msgID, 2)
	})
	storetest.WantOK(t, "SwitchSwipe", err)

	env.mock.Queue("narration", mock.Reply{Text: "Redone loft opening."})
	res, err := env.jmodel.Narrator(ctx, jobspec.Call{
		Game: env.gameID, Settings: env.settings(), JobID: 1, Kind: jobspec.CallRetry, Message: env.msgID, MessageKind: jobspec.KindNarration,
	})
	if err != nil {
		t.Fatalf("Narrator retry opening: %v", err)
	}
	reqs := env.mock.Requests()
	if len(reqs) != 1 {
		t.Fatalf("got %d requests, want 1", len(reqs))
	}
	last := reqs[0].Messages[len(reqs[0].Messages)-1].Text
	if !strings.Contains(last, "Current Room: Loft") || !strings.Contains(last, "<CharactersPresent>nobody</CharactersPresent>") {
		t.Fatalf("opening retry prompt did not use the second Scenario:\n%s", last)
	}
	if err := env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.AddSwipe(ctx, env.gameID, env.msgID, nil, res.World, "Redone loft opening.", nil, jobspec.CutFloor{NoCut: true})
	}); err != nil {
		t.Fatalf("AddSwipe: %v", err)
	}
	msgs, _ := env.store.Story(ctx, env.gid)
	if len(msgs[0].Swipes) != 3 || msgs[0].ActiveSwipeIndex != 2 || msgs[0].Swipes[2].State.CurrentRoomID != "loft" {
		t.Fatalf("unexpected opening swipes after retry: %+v", msgs[0])
	}
}

func TestGuideAndImpersonateDirectionsPersistAcrossRetryAndUseCurrentPreset(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	env := newMultiScenarioEnv(t)

	env.mock.Queue("narration", mock.Reply{Text: "Guided first."})
	guideRes, err := env.jmodel.Narrator(ctx, jobspec.Call{
		Game: env.gameID, Settings: env.settings(), JobID: 1, Kind: jobspec.CallNarration,
		Action: jobspec.Action{Kind: jobspec.Guide, Text: "Mention the brass lantern."},
	})
	if err != nil {
		t.Fatalf("Guide Narrator: %v", err)
	}
	storetest.WantOK(t, "SaveText guide", env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		_, serr := tx.SaveText(ctx, env.gameID, guideRes.Meta, nil, guideRes.World, jobspec.StoryEntry{Kind: jobspec.KindNarration, Text: "Guided first."})
		return serr
	}))
	msgs, _ := env.store.Story(ctx, env.gid)
	guidedID := msgs[len(msgs)-1].ID
	if msgs[len(msgs)-1].Swipes[0].GuideDirection != "Mention the brass lantern." {
		t.Fatalf("GuideDirection not persisted: %+v", msgs[len(msgs)-1].Swipes[0])
	}

	env.mock.Queue("narration", mock.Reply{Text: "Guided retry."})
	guideRetryRes, err := env.jmodel.Narrator(ctx, jobspec.Call{
		Game: env.gameID, Settings: env.settings(), JobID: 2, Kind: jobspec.CallRetry, Message: guidedID, MessageKind: jobspec.KindNarration,
	})
	if err != nil {
		t.Fatalf("Guided retry Narrator: %v", err)
	}
	guideReq := env.mock.Requests()[len(env.mock.Requests())-1]
	if !strings.Contains(guideReq.Messages[len(guideReq.Messages)-1].Text, "Mention the brass lantern.") {
		t.Fatalf("guided retry lost <Guide> direction")
	}
	storetest.WantOK(t, "AddSwipe guide", env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.AddSwipe(ctx, env.gameID, guidedID, nil, guideRetryRes.World, "Guided retry.", nil, jobspec.CutFloor{NoCut: true})
	}))
	msgs, _ = env.store.Story(ctx, env.gid)
	if msgs[len(msgs)-1].Swipes[1].GuideDirection != "Mention the brass lantern." {
		t.Fatalf("guided retry did not copy GuideDirection")
	}

	env.mock.Queue("narration", mock.Reply{Text: "I draw my cloak tight."})
	impRes, err := env.jmodel.Narrator(ctx, jobspec.Call{
		Game: env.gameID, Settings: env.settings(), JobID: 3, Kind: jobspec.CallImpersonate,
		Action: jobspec.Action{Kind: jobspec.Impersonate, Text: "Sneak past the guard."},
	})
	if err != nil {
		t.Fatalf("Impersonate Narrator: %v", err)
	}
	storetest.WantOK(t, "SaveText imp", env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		_, serr := tx.SaveText(ctx, env.gameID, impRes.Meta, nil, impRes.World, jobspec.StoryEntry{Kind: jobspec.KindImpersonate, Text: "I draw my cloak tight."})
		return serr
	}))
	msgs, _ = env.store.Story(ctx, env.gid)
	impID := msgs[len(msgs)-1].ID
	if msgs[len(msgs)-1].Swipes[0].ImpersonateDirection != "Sneak past the guard." {
		t.Fatalf("ImpersonateDirection not persisted: %+v", msgs[len(msgs)-1].Swipes[0])
	}

	p, err := env.store.Preset(ctx, "imp-user")
	storetest.WantOK(t, "Preset", err)
	p.Role = "IMP_ROLE_V2"
	storetest.WantOK(t, "SavePreset", env.store.SavePreset(ctx, p))

	env.mock.Queue("narration", mock.Reply{Text: "I slip into shadow."})
	impRetryRes, err := env.jmodel.Narrator(ctx, jobspec.Call{
		Game: env.gameID, Settings: env.settings(), JobID: 4, Kind: jobspec.CallRetry, Message: impID, MessageKind: jobspec.KindImpersonate,
	})
	if err != nil {
		t.Fatalf("Impersonate retry Narrator: %v", err)
	}
	impReq := env.mock.Requests()[len(env.mock.Requests())-1]
	if !strings.Contains(impReq.Messages[0].Text, "IMP_ROLE_V2") {
		t.Fatalf("impersonate retry did not read updated preset:\n%s", impReq.Messages[0].Text)
	}
	if !strings.Contains(impReq.Messages[len(impReq.Messages)-1].Text, "Sneak past the guard.") {
		t.Fatalf("impersonate retry lost direction")
	}
	storetest.WantOK(t, "AddSwipe imp", env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.AddSwipe(ctx, env.gameID, impID, nil, impRetryRes.World, "I slip into shadow.", nil, jobspec.CutFloor{NoCut: true})
	}))
	msgs, _ = env.store.Story(ctx, env.gid)
	if msgs[len(msgs)-1].Swipes[1].ImpersonateDirection != "Sneak past the guard." {
		t.Fatalf("impersonate retry did not copy ImpersonateDirection")
	}
}

func TestImpersonateStoresRawOtherVariablesAndFiltersPrompt(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	env := newMultiScenarioEnv(t)

	env.mock.Queue("narration", mock.Reply{Text: "Impersonated."})
	impRes, err := env.jmodel.Narrator(ctx, jobspec.Call{
		Game: env.gameID, Settings: env.settings(), JobID: 1, Kind: jobspec.CallImpersonate,
		Action: jobspec.Action{Kind: jobspec.Impersonate, Text: "Amy asks {{system}} to open."},
	})
	if err != nil {
		t.Fatalf("Impersonate Narrator: %v", err)
	}
	req := env.mock.Requests()[len(env.mock.Requests())-1]
	promptUser := req.Messages[len(req.Messages)-1].Text
	if !strings.Contains(promptUser, "Amy asks [FILTERED] to open.") {
		t.Fatalf("impersonate prompt did not filter {{system}}:\n%s", promptUser)
	}
	storetest.WantOK(t, "SaveText imp", env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		_, serr := tx.SaveText(ctx, env.gameID, impRes.Meta, nil, impRes.World, jobspec.StoryEntry{Kind: jobspec.KindImpersonate, Text: "Impersonated."})
		return serr
	}))
	msgs, err := env.store.Story(ctx, env.gid)
	storetest.WantOK(t, "Story", err)
	if len(msgs) == 0 {
		t.Fatal("expected saved story messages")
	}
	if got := msgs[len(msgs)-1].Swipes[0].ImpersonateDirection; got != "Amy asks {{system}} to open." {
		t.Fatalf("ImpersonateDirection = %q, want %q", got, "Amy asks {{system}} to open.")
	}
}

func TestEventRetryReusesStoredEventRecordAndMovesAsTheNewSwipeSays(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	env := newMultiScenarioEnv(t)

	var evID ident.MessageID
	storetest.WantOK(t, "AddEvent", env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
		st := story.SwipeState{
			CurrentRoomID: "yard",
			AddedRooms:    map[ident.RoomID]story.AddedRoom{},
			Encounters:    map[ident.CharacterID]story.Encounter{"ann": {TimesMet: 1}},
			LoadedEntries: story.LoadedEntries{Characters: map[ident.CharacterID]ident.MessageID{}, Lore: map[ident.LoreKey]ident.MessageID{}},
		}
		var err error
		evID, err = tx.AddEvent(story.NewMessage{
			Kind: story.MessageEventNarration,
			Swipe: story.NewSwipe{
				Text:        "A bell tolls.",
				EventRecord: &story.EventRecord{TriggerKey: "removed-trig", Name: "Bell", Direction: "Ring loudly."},
				State:       st,
			},
		})
		return err
	}))

	evJID := evID
	env.mock.Queue("narration", mock.Reply{Text: "The bronze bell booms twice."})
	evRes, err := env.jmodel.Narrator(ctx, jobspec.Call{
		Game: env.gameID, Settings: env.settings(), JobID: 1, Kind: jobspec.CallRetrigger, Message: evJID, MessageKind: jobspec.KindEvent,
	})
	if err != nil {
		t.Fatalf("Event retry Narrator: %v", err)
	}
	req := env.mock.Requests()[0]
	if !strings.Contains(req.Messages[len(req.Messages)-1].Text, "Ring loudly.") {
		t.Fatalf("event retry missing stored event direction:\n%s", req.Messages[len(req.Messages)-1].Text)
	}
	for _, m := range req.Messages {
		if strings.Contains(m.Text, "A bell tolls.") {
			t.Fatalf("event retry should exclude old event swipe text from history:\n%s", m.Text)
		}
	}
	storetest.WantOK(t, "AddSwipe event", env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.AddSwipe(ctx, env.gameID, evJID, nil, evRes.World, "The bronze bell booms twice.", nil, jobspec.CutFloor{NoCut: true})
	}))

	env.mock.Queue("quantifier", mock.Reply{Text: `{"characters_present":["ann"],"movement":{"destination":"loft"}}`})
	res, err := env.jmodel.Quantifier(ctx, jobspec.Call{
		Game: env.gameID, Settings: env.settings(), JobID: 1, Kind: jobspec.CallQuantifier, Message: evJID, MessageKind: jobspec.KindEvent,
	})
	if err != nil {
		t.Fatalf("Quantifier: %v", err)
	}
	storetest.WantOK(t, "SaveQuantifierResult", env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		_, err := tx.SaveQuantifierResult(ctx, env.gameID, evJID, res, false, jobspec.CutFloor{NoCut: true})
		return err
	}))
	msgs, _ := env.store.Story(ctx, env.gid)
	ev := msgs[len(msgs)-1]
	if ev.Swipes[1].EventRecord == nil || ev.Swipes[1].EventRecord.TriggerKey != "removed-trig" {
		t.Fatalf("event retry lost EventRecord: %+v", ev.Swipes[1])
	}
	if ev.Swipes[1].State.CurrentRoomID != "loft" || ev.Swipes[0].State.CurrentRoomID != "yard" {
		t.Fatalf("event retry: Rooms of the Swipes = %q and %q, want yard and loft", ev.Swipes[0].State.CurrentRoomID, ev.Swipes[1].State.CurrentRoomID)
	}
}

func TestRetryRestoresPriorStateAndReportsInvalidPriorRoom(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	env := newMultiScenarioEnv(t)

	var narrID ident.MessageID
	storetest.WantOK(t, "Save narration with added room", env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(story.NewMessage{
			Kind: story.MessageNarration,
			Swipe: story.NewSwipe{
				Text: "Entered chandlery.",
				State: story.SwipeState{
					CurrentRoomID: "added_chandlery",
					AddedRooms:    map[ident.RoomID]story.AddedRoom{"added_chandlery": {ID: "added_chandlery", Name: "Chandlery"}},
					Encounters:    map[ident.CharacterID]story.Encounter{},
					LoadedEntries: story.LoadedEntries{Characters: map[ident.CharacterID]ident.MessageID{}, Lore: map[ident.LoreKey]ident.MessageID{}},
				},
			},
		})
		if err != nil {
			return err
		}
		narrID = ids[0]
		return nil
	}))
	storetest.WantOK(t, "AddSwipe restores prior state", env.jstore.Update(ctx, env.gameID, func(tx jobspec.Tx) error {
		return tx.AddSwipe(ctx, env.gameID, narrID, nil, nil, "Stayed in yard.", nil, jobspec.CutFloor{NoCut: true})
	}))
	msgs, _ := env.store.Story(ctx, env.gid)
	if len(msgs[1].Swipes) != 2 || msgs[1].Swipes[1].State.CurrentRoomID != "yard" || len(msgs[1].Swipes[1].State.AddedRooms) != 0 {
		t.Fatalf("retry did not restore prior state: %+v", msgs[1].Swipes[1].State)
	}

	storetest.WantOK(t, "corrupt prior room", env.store.Update(ctx, env.gid, func(tx ports.GameTx) error {
		return tx.SaveSwipeState(msgs[0].ID, story.SwipeState{
			CurrentRoomID: "missing_room",
			AddedRooms:    map[ident.RoomID]story.AddedRoom{},
			Encounters:    map[ident.CharacterID]story.Encounter{},
			LoadedEntries: story.LoadedEntries{Characters: map[ident.CharacterID]ident.MessageID{}, Lore: map[ident.LoreKey]ident.MessageID{}},
		})
	}))
	res, err := env.jmodel.Narrator(ctx, jobspec.Call{
		Game: env.gameID, Settings: env.settings(), JobID: 9, Kind: jobspec.CallRetry, Message: narrID, MessageKind: jobspec.KindNarration,
	})
	if !errors.Is(err, jobspec.ErrNoRoom) {
		t.Fatalf("got err = %v, want ErrNoRoom", err)
	}
	if len(env.mock.Requests()) != 0 {
		t.Fatalf("invalid prior room still called model")
	}
	if _, err := env.jstore.RecordCall(ctx, jobspec.CallRecord{Game: env.gameID, JobID: 9, Role: jobspec.RoleNarrator, Log: res.Log}); err != nil {
		t.Fatalf("RecordCall: %v", err)
	}
	newest, _ := env.store.NewestPerRole(ctx)
	if _, has := newest[failure.Narrator]; has {
		t.Fatalf("invalid prior room recorded narrator call")
	}
}

func TestNarratorReturnsEmptyWriteMetaOnEmptyReplyAndMetaOnSuccess(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := context.Background()
		env := newMultiScenarioEnv(t)

		empty := mock.Reply{Text: "   "}
		env.mock.Queue("narration", empty, empty, empty, empty)
		emptyRes, err := env.jmodel.Narrator(ctx, jobspec.Call{
			Game: env.gameID, Settings: env.settings(), JobID: 11, Kind: jobspec.CallNarration,
			Action: jobspec.Action{Kind: jobspec.Guide, Text: "Stale direction."},
		})
		if err == nil {
			t.Fatal("expected error for empty Narrator reply")
		}
		if emptyRes.Meta != (jobspec.WriteMeta{}) || emptyRes.World != nil {
			t.Fatalf("empty Narrator reply returned metadata: meta=%+v world=%v", emptyRes.Meta, emptyRes.World)
		}

		env.mock.Queue("narration", mock.Reply{Text: "Valid text."})
		okRes, err := env.jmodel.Narrator(ctx, jobspec.Call{
			Game: env.gameID, Settings: env.settings(), JobID: 12, Kind: jobspec.CallNarration,
			Action: jobspec.Action{Kind: jobspec.Guide, Text: "Fresh direction."},
		})
		if err != nil {
			t.Fatalf("Narrator non-empty reply: %v", err)
		}
		if okRes.Meta.Guide != "Fresh direction." || okRes.World == nil {
			t.Fatalf("Narrator non-empty reply missing explicit metadata: meta=%+v world=%v", okRes.Meta, okRes.World)
		}
	})
}
