package render_test

import (
	"encoding/json"
	"flag"
	"html"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/markdown"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/storylines"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func newRenderer(t *testing.T) *render.Renderer {
	t.Helper()
	r, err := render.New()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

var at = time.Date(2026, 5, 17, 9, 30, 0, 0, time.UTC)

func populatedLog() views.StoryLog {
	return views.StoryLog{
		GameID: 7, WorldDescription: "A **tall** tower.",
		Pending: &views.PendingInput{Time: "09:31", Text: "open <the> door"},
		Entries: []views.Entry{
			{ID: 1, Time: "09:30", LogType: "narration", Text: "You stand \"here\".\n\n![x](a.png)", ShowsImages: true, RoomHeader: "Roof"},
			{ID: 2, Time: "09:31", LogType: "input", Text: "go", EventHeader: "Event"},
			{ID: 3, Time: "09:32", LogType: "narration", Text: "Wind."},
			{ID: 4, Time: "09:33", LogType: "narration", Text: "A bell.", RoomHeader: "Hall", EventHeader: "Alarm"},
		},
	}
}

func populatedNewGameForm() views.NewGameForm {
	settings := views.GameSettingsValues{NarratorMode: "novel", Perspective: "second", Tense: "past", System: "s", OptionsAlwaysOn: true}
	return views.NewGameForm{
		Worlds:                []views.WorldChoice{{Key: "w", Name: "W <1>", Description: "A \"world\"", Settings: settings, ModeDefaults: map[string]views.ModeDefaults{"novel": {Perspective: "third", System: "s"}}}},
		FirstWorldDescription: "A \"world\"",
		Mode:                  []views.ChoiceOption{{Value: "novel", Label: "Novel", Selected: true}},
		Perspectives:          []views.ChoiceOption{{Value: "second", Label: "Second person", Selected: true}},
		Tenses:                []views.ChoiceOption{{Value: "past", Label: "Past", Selected: true}},
		OptionsAlwaysOn:       true,
		System:                []views.PresetOption{{Value: "s", Label: "S", Modes: "novel", Selected: true}, {Value: "t", Label: "T", Hidden: true}},
		Personas: views.PersonaPicker{
			WorldGroup: []views.PersonaChoice{{Key: "p", FitsWorlds: []string{"w"}, Name: "P", Selected: true}}, HasAny: true, HasVisible: true,
			FreeGroup: []views.PersonaChoice{{Key: "f", FitsWorlds: []string{"w"}, Name: "F"}},
		},
	}
}

func partOutputs(t *testing.T, r *render.Renderer) map[string]string {
	t.Helper()
	out := map[string]string{}
	add := func(name string, html string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out[name] = html
	}
	html, err := r.Header(views.Header{Line: "The Tower"})
	add("header populated", html, err)
	html, err = r.Header(views.Header{})
	add("header empty", html, err)
	html, err = r.StoryLog(populatedLog())
	add("story-log populated", html, err)
	html, err = r.StoryLog(views.StoryLog{})
	add("story-log empty", html, err)
	html, err = r.Sidebar(views.Sidebar{RoomImage: "data/x.png", RoomName: "Roof", Characters: []views.Portrait{{ID: "ann", Image: "data/a.png", Name: "Ann"}}})
	add("visual-sidebar populated", html, err)
	html, err = r.Sidebar(views.Sidebar{})
	add("visual-sidebar empty", html, err)
	prevDraft, nextDraft := ident.DraftID(10), ident.DraftID(12)
	html, err = r.RewritePanel(views.RewritePanel{
		Found: true, MessageID: 5, CurrentText: "Old <text>.", Swipe: 2, SwipeCount: 3, Busy: false,
		Requests: []views.RequestView{
			{
				ID:   2,
				Text: "Make it longer",
				Draft: &views.DraftView{
					ID: 9, Text: "First draft.", Used: true,
					Changes: []views.WordRun{{Change: views.WordCut, Words: "Old", SpaceAfter: " "}, {Change: views.WordAdded, Words: "First", SpaceAfter: " "}, {Change: views.WordKept, Words: "draft."}},
				},
			},
			{
				ID:   3,
				Text: "Refine <it>",
				Draft: &views.DraftView{
					ID: 11, Text: "Second draft.",
					Changes: []views.WordRun{{Change: views.WordAdded, Words: "Second", SpaceAfter: " "}, {Change: views.WordKept, Words: "draft."}},
				},
				Arrows: &views.DraftArrows{Previous: &prevDraft, Next: &nextDraft, Counter: "2 / 3"},
			},
			{ID: 4, Text: "Pending request", Writing: true},
			{ID: 5, Text: "Failed request", NoDraft: true, TryAgain: true},
		},
	})
	add("rewrite-panel populated", html, err)
	html, err = r.RewritePanel(views.RewritePanel{})
	add("rewrite-panel empty", html, err)
	html, err = r.OptionsDock(views.OptionsDock{Options: []string{"Examine **the** gate", "Wait"}})
	add("options-dock populated", html, err)
	html, err = r.OptionsDock(views.OptionsDock{Failure: &failure.Failure{Line: "Options failed", Raw: "bad <x>"}})
	add("options-dock failure", html, err)
	html, err = r.OptionsDock(views.OptionsDock{})
	add("options-dock empty", html, err)
	for name, status := range map[string]views.Status{
		"status idle":     {Kind: views.Idle},
		"status thinking": {Kind: views.Thinking, Label: "Quantifying…"},
		"status autoplay": {Kind: views.Autoplay, Label: "Autoplay: cycle 1/2 Generating narration…"},
		"status failed":   {Kind: views.Failed, Failure: failure.Failure{Line: "Narrator failed", Raw: "<raw>"}},
	} {
		html, err = r.Status(status)
		add(name, html, err)
	}
	for _, mode := range []views.SendMode{views.SendIdle, views.SendStop, views.SendBoth, views.SendAutoplay} {
		html, err = r.SendControl(mode)
		add("send "+string(rune('0'+mode)), html, err)
	}
	for _, disabled := range []bool{true, false} {
		html, err = r.MoreActions(disabled)
		add("more actions "+map[bool]string{true: "disabled", false: "enabled"}[disabled], html, err)
		html, err = r.AutoplayStart(disabled)
		add("autoplay start "+map[bool]string{true: "disabled", false: "enabled"}[disabled], html, err)
	}
	for _, shown := range []bool{true, false} {
		html, err = r.AutoplayControls(shown)
		add("autoplay controls "+map[bool]string{true: "shown", false: "empty"}[shown], html, err)
	}
	html, err = r.FailureBanner([]views.RoleHealth{
		{Role: failure.Narrator, FailureID: 4, BackendModel: "m", LastError: "boom <x>"},
		{Role: failure.Quantifier, BackendModel: "m"},
		{Role: failure.Options},
	})
	add("failure-banner populated", html, err)
	html, err = r.FailureBanner(nil)
	add("failure-banner empty", html, err)
	html, err = r.NewGameForm(populatedNewGameForm())
	add("new-game-form populated", html, err)
	html, err = r.NewGameForm(views.NewGameForm{})
	add("new-game-form empty", html, err)
	html, err = r.Games(views.GamesPanel{
		ActiveGame: &views.GameRow{ID: 1, DisplayName: "One <script>", WorldName: "W", PersonaName: "Amy", RunHeld: true, SettingsHeld: true},
		SavedGames: []views.GameRow{{ID: 2, DisplayName: "Two", WorldName: "W2", PersonaName: "Bob"}},
		Pager:      views.GamesPager{Page: 1, PageCount: 2, Show: true, HasNext: true, PreviousPage: 1, NextPage: 2},
		HasWorlds:  true,
	})
	add("games populated", html, err)
	html, err = r.Games(views.GamesPanel{})
	add("games empty", html, err)
	html, err = r.GameSettingsForm(views.GameSettingsForm{
		GameID: 2, DisplayName: "Two", WorldName: "W2", PersonaName: "Bob", SettingsHeld: true,
		Mode:            []views.ChoiceOption{{Value: "novel", Label: "Novel", Selected: true, Description: "Desc"}},
		ModeDescription: "Desc",
		Perspectives:    []views.ChoiceOption{{Value: "second", Label: "Second person", Selected: true}},
		Tenses:          []views.ChoiceOption{{Value: "past", Label: "Past", Selected: true}},
		OptionsAlwaysOn: true,
		AuthorsNote:     "  keep me\n  ",
		System:          []views.PresetOption{{Value: "missing_s", Label: "(missing) missing_s", Modes: "novel", Selected: true}},
		ModeDefaults:    map[string]views.ModeDefaults{"novel": {Perspective: "third", System: "s"}},
	})
	add("game-settings-form populated", html, err)
	html, err = r.GameSettingsForm(views.GameSettingsForm{})
	add("game-settings-form empty", html, err)
	html, err = r.Settings(views.SettingsPanel{
		Degraded: true,
		Roles: []views.SettingsRoleRow{
			{Role: "narrator", Label: "Narrator", HealthCellID: "role-health-narrator", SavedFlagID: "role-saved-narrator", SetRoute: "/connections/set-narrator",
				Options: []views.ChoiceOption{{Value: "c1", Label: "Default", Selected: true}},
				Health:  views.RoleHealth{Role: failure.Narrator, HasCalls: true, BackendModel: "Mock m", LastError: "boom", At: at}},
			{Role: "quantifier", Label: "Quantifier", HealthCellID: "role-health-quantifier", SavedFlagID: "role-saved-quantifier", SetRoute: "/connections/set-quantifier",
				Options: []views.ChoiceOption{{Value: "c1", Label: "Default", Selected: true}},
				Health:  views.RoleHealth{Role: failure.Quantifier}},
		},
		Connections: []views.ConnectionRow{
			{ID: "c1", Name: "Default", ProviderLabel: "Mock", Model: "m", UsedByNarrator: true, LacksAPIKey: true, DeleteTitle: "Cannot delete"},
		},
		TextCheckOptions: []views.ChoiceOption{{Value: "disabled", Label: "Disabled", Selected: true}},
	})
	add("settings populated", html, err)
	html, err = r.Settings(views.SettingsPanel{})
	add("settings empty", html, err)
	html, err = r.ConnectionForm(views.ConnectionForm{Editing: true, Name: "Alpha", FormAction: "/connections/c1/edit", SingleUserMessage: true, PinProviderOrder: true})
	add("connection-form populated", html, err)
	html, err = r.ConnectionForm(views.ConnectionForm{})
	add("connection-form empty", html, err)
	html, err = r.ConnectionTestDialog(render.ConnectionTestDialog{ConnectionName: "Alpha", Result: render.ConnectionTestResult{BackendName: "Mock", ModelName: "m", ElapsedMs: 4}})
	add("connection-test-dialog ok", html, err)
	html, err = r.ConnectionTestDialog(render.ConnectionTestDialog{ConnectionName: "Alpha", Result: render.ConnectionTestResult{Error: "failed", PopoverID: "p1"}})
	add("connection-test-dialog err", html, err)
	html, err = r.ConnectionTestResult(render.ConnectionTestResult{})
	add("connection-test-result empty", html, err)
	html, err = r.LLMMessages(views.LLMMessagesPanel{
		GameOptions: []views.ChoiceOption{{Value: "all", Label: "All Games", Selected: true}},
		Messages: []views.LLMMessageRow{{
			ID: 1, RoleName: "Narrator", CallKind: "Narration", BackendName: "Mock", ModelName: "m", Timestamp: "09:30:00",
			ErrorSummary: "boom", UnpromptedEntries: []views.UnpromptedEntry{{Kind: "lore", KindLabel: "Lore entry", Key: "k", Name: "N"}},
		}},
	})
	add("llm-messages populated", html, err)
	html, err = r.LLMMessages(views.LLMMessagesPanel{})
	add("llm-messages empty", html, err)
	html, err = r.LLMMessageRecord(views.LLMMessageRecord{
		RoleName: "Narrator", CallKind: "Narration", BackendName: "Mock", ModelName: "m", Timestamp: "09:30:00",
		SentParts: []views.SentPart{{RoleLabel: "System", Text: "sys"}}, ParsedResponse: "ok", ErrorMessage: "err",
		UnpromptedEntries: []views.UnpromptedEntry{{Kind: "character", KindLabel: "Character", Key: "ann", Name: "Ann"}},
		RawRequestJSON:    "{}", RawResponseJSON: "{}",
	})
	add("llm-message-record populated", html, err)
	html, err = r.LLMMessageRecord(views.LLMMessageRecord{})
	add("llm-message-record empty", html, err)
	html, err = r.RoomDialog(views.RoomDialog{
		MessageID:           2,
		MapRooms:            []views.RoomOption{{ID: "room_1", Name: "Room room_1", Description: "First.", Selected: true}},
		AddedRooms:          []views.RoomOption{{ID: "added_cafe", Name: "Café", Description: ""}},
		SelectedDescription: "First.", NewRoomValue: views.NewRoomOptionValue, EmptyDescription: "No description.",
		NameMaxChars: 120, DescriptionMaxChars: 2000,
	})
	add("room-dialog populated", html, err)
	html, err = r.RoomDialog(views.RoomDialog{})
	add("room-dialog empty", html, err)
	html, err = r.PromptPresets(views.PromptPresetsPanel{
		Sections: []views.PromptPresetSection{{
			Type: "system", Heading: "System Prompts", Description: "Desc", AddLabel: "Add System Prompt Preset",
			Cards: []views.PromptPresetCard{{
				ID: "s1", Name: "Default", IsDefault: true, Preview: "Role...", UsedByGame: true,
				ModeDefaultBadges:  []views.PromptPresetBadge{{Label: "Novel default", Tooltip: "Tip"}},
				ModeDefaultButtons: []views.PromptPresetModeButton{{Label: "Make IF default", ModeQuery: "?mode=interactive_fiction"}},
			}, {
				ID: "s2", Name: "Custom", Preview: "Text",
			}},
		}},
	})
	add("prompt-presets populated", html, err)
	html, err = r.PromptPresets(views.PromptPresetsPanel{})
	add("prompt-presets empty", html, err)
	html, err = r.PromptPresetAddForm(views.PromptPresetAddForm{
		PresetType: "system", Title: "System Prompt", HasWritingStyle: true, HasResponseLength: true,
		ResponseLengthOptions:   []views.ChoiceOption{{Value: "flexible", Label: "Flexible", Selected: true}},
		NovelLabel:              "Novel",
		InteractiveFictionLabel: "Interactive Fiction",
	})
	add("prompt-preset-add-form populated", html, err)
	html, err = r.PromptPresetAddForm(views.PromptPresetAddForm{})
	add("prompt-preset-add-form empty", html, err)
	html, err = r.PromptPresetEditForm(views.PromptPresetEditForm{
		ID: "s2", Name: "Custom", PresetType: "system", Role: "R", Instructions: "I", WritingStyle: "W", OutputFormat: "O",
		HasResponseLength:     true,
		ResponseLengthOptions: []views.ChoiceOption{{Value: "short", Label: "Short (under 150 words)", Selected: true}},
		NovelChecked:          true, InteractiveFictionChecked: false, NovelLabel: "Novel", InteractiveFictionLabel: "Interactive Fiction",
	})
	add("prompt-preset-edit-form populated", html, err)
	html, err = r.PromptPresetEditForm(views.PromptPresetEditForm{})
	add("prompt-preset-edit-form empty", html, err)
	html, err = r.PromptPresetViewForm(views.PromptPresetViewForm{
		Name: "Default", Role: "R", Instructions: "I", WritingStyle: "W", OutputFormat: "O",
		HasResponseLength: true, ResponseLengthLabel: "Flexible",
	})
	add("prompt-preset-view-form populated", html, err)
	html, err = r.PromptPresetViewForm(views.PromptPresetViewForm{})
	add("prompt-preset-view-form empty", html, err)
	html, err = r.GameCharacterPreview(views.GameCharacterPreview{
		Name:        "Ann",
		ImageURL:    "/data/images/ann_profile.png",
		Description: "Tower guard.",
		Personality: "Steady.",
		Inventory:   "Lantern\nKey",
	})
	add("game-character-preview populated", html, err)
	html, err = r.GameCharacterPreview(views.GameCharacterPreview{})
	add("game-character-preview empty", html, err)
	html, err = r.GameCharacterCard(views.GameCharacterCard{
		GameID: 1, GameDisplayName: "Tower", WorldName: "W", TargetKind: story.CardCharacter, TargetID: "ann", Name: "Ann",
		Fields: []views.GameCardFieldView{{
			Field: story.FieldScenario, DraftText: "Draft", StartingText: "Start", WorldText: "World", LastEditor: story.EditorPlayer,
			PriorText: "World", ShowPrior: true, WorldChanged: true, CanResetToWorld: true,
			HasConflict: true, ConflictCurrentText: "Current", ConflictLastEditor: story.EditorWorld,
		}},
		Relationships: []views.GameCardFieldView{{
			Field: story.FieldRelationship, PartnerKind: story.CardPersona,
			PartnerName: "Amy", DraftText: "Friends", StartingText: "Friends",
		}},
	})
	add("game-character-form populated", html, err)
	html, err = r.GameCharacterCard(views.GameCharacterCard{})
	add("game-character-form empty", html, err)
	html, err = r.StoryHistory(views.StoryHistory{
		GameID:          7,
		GameDisplayName: "Tower",
		WorldName:       "Tower World",
		PersonaName:     "Amy",
		Page:            1,
		TotalPages:      2,
		PageSize:        50,
		TotalMessages:   55,
		FirstIndex:      1,
		LastIndex:       50,
		HasNext:         true,
		PreviousPage:    1,
		NextPage:        2,
		Timeline: views.StoryHistoryTimeline{
			TotalMessages: 55,
			PageFirst:     1,
			PageLast:      50,
			RoomBands: []views.StoryHistoryRoomBand{
				{RoomID: "roof", RoomName: "Roof", RegionName: "Upper", StartIndex: 1, EndIndex: 25},
				{RoomID: "added_loft", RoomName: "Loft", AddedRoom: true, StartIndex: 26, EndIndex: 55},
			},
			EventMarkers: []views.StoryHistoryEventMarker{
				{Index: 3, MessageID: 3, EventName: "The Bell", RoomName: "Roof"},
			},
			MemoryMarkers: []views.StoryHistoryMemoryMarker{
				{Index: 4, MessageID: 4, EntryCount: 1, FirstIndex: 1, LastIndex: 2, HasCardChanges: true, HasHistoryCut: true},
			},
		},
		Entries: []views.StoryHistoryEntry{
			{
				Index: 1, ID: 1, Time: "09:30", Kind: story.MessageOpeningNarration, LogType: "narration",
				KindLabel: "Opening Narration", Text: "You stand on the roof.\n\n![x](a.png)", ShowsImages: true,
				SwipeCount: 2, ActiveSwipeIndex: 1,
				StateHeader: &views.StoryHistoryStateHeader{
					RoomID: "roof", RoomName: "Roof", RegionName: "Upper",
					CharactersPresent: []views.StoryHistoryCharacterTag{{ID: "bob", Name: "Bob", ColorSlot: 1}},
				},
			},
			{
				Index: 2, ID: 2, Time: "09:31", Kind: story.MessageTypedInput, LogType: "input",
				KindLabel: "Player Input", SpeakerName: "Amy", Text: "Wave to Bob.",
				StartsHistorySpace: true,
				StateHeader: &views.StoryHistoryStateHeader{
					RoomID: "hall", RoomName: "Main Hall", RegionName: "Upper", AddedRoom: true,
					CharactersPresent: []views.StoryHistoryCharacterTag{{ID: "bob", Name: "Bob", ColorSlot: 1}},
				},
			},
			{
				Index: 3, ID: 3, Time: "09:32", Kind: story.MessageEventNarration, LogType: "narration",
				KindLabel: "Event Narration", EventHeader: "The Bell", Text: "A bell rings. <script>alert(1)</script>",
			},
			{
				Index: 4, ID: 4, Time: "09:33", Kind: story.MessageNarration, LogType: "narration",
				KindLabel: "Narration", Text: "Silence.",
				MemoryWrite: &views.StoryHistoryMemoryWrite{
					OwningIndex: 4, OwningMessageID: 4,
					Entries: []views.StoryHistoryMemoryEntry{{
						ID: 1, FirstIndex: 1, LastIndex: 1, StoryTime: "Dawn", Place: "Roof",
						TookPart: []string{"Amy"}, Others: []string{"Bob"}, WhatHappened: "Met on the roof.",
					}},
					CardChanges: []views.StoryHistoryCardChange{{
						ID: 1, SourceIndex: 2, TargetKind: story.CardCharacter, TargetName: "Bob",
						Field: story.FieldScenario, ReplacedText: "old", NewText: "new",
					}},
					HistoryCut: &views.StoryHistoryCutDetails{
						FirstLeftIndex: 1, LastLeftIndex: 1, LeftCount: 1,
						DroppedLore:       []views.StoryHistoryDroppedItem{{ID: "sigil", Name: "Tower Sigil"}},
						DroppedCharacters: []views.StoryHistoryDroppedItem{{ID: "bob", Name: "Bob"}},
					},
				},
			},
		},
	})
	add("story-history populated", html, err)
	html, err = r.StoryHistory(views.StoryHistory{})
	add("story-history empty", html, err)
	return out
}

func TestEveryTemplateParsesAndRunsOnAPopulatedAndAnEmptyModel(t *testing.T) {
	t.Parallel()
	outputs := partOutputs(t, newRenderer(t))
	for name, html := range outputs {
		if strings.Contains(html, "<no value>") || strings.Contains(html, "ZgotmplZ") {
			t.Errorf("%s: %s", name, html)
		}
	}
	if outputs["failure-banner empty"] != "" {
		t.Errorf("a healthy banner is empty: %q", outputs["failure-banner empty"])
	}
	if outputs["options-dock empty"] != "" {
		t.Errorf("an empty options dock is empty: %q", outputs["options-dock empty"])
	}
	if !strings.Contains(outputs["options-dock populated"], `<div class="options-strip">`) ||
		!strings.Contains(outputs["options-dock populated"], `Examine <strong>the</strong> gate`) {
		t.Errorf("options-dock populated: %s", outputs["options-dock populated"])
	}
	if !strings.Contains(outputs["options-dock failure"], `<div class="options-notice" role="status">`) ||
		!strings.Contains(outputs["options-dock failure"], `<pre>bad &lt;x&gt;</pre>`) {
		t.Errorf("options-dock failure: %s", outputs["options-dock failure"])
	}
	if outputs["autoplay controls empty"] != "" {
		t.Errorf("idle autoplay controls are empty: %q", outputs["autoplay controls empty"])
	}
	if got := outputs["rewrite-panel empty"]; got != "" {
		t.Errorf("rewrite-panel empty: %q", got)
	}
	for _, want := range []string{
		`<div class="rewrite-body" data-message="5" data-swipe="2" data-busy="false">`,
		`<h2 class="rewrite-title" id="rewrite-title">Rewrite · Swipe 2 of 3</h2>`,
		`<button type="button" class="rewrite-clear" hx-post="/rewrite/remove" hx-vals='{"message": 5, "request": 2}' hx-swap="none" hx-sync="this:drop" title="Clear the requests and Drafts of this Swipe">Clear chat</button>`,
		`<li class="rewrite-turn" id="rewrite-turn-2">`,
		`<div class="rewrite-request">Make it longer</div>`,
		`<button type="button" class="rewrite-remove" hx-post="/rewrite/remove" hx-vals='{"message": 5, "request": 2}' hx-swap="none" hx-sync="this:drop" title="Remove this request and everything after it" aria-label="Remove this request and everything after it">`,
		`<div class="rewrite-current">Old &lt;text&gt;.</div>`,
		`<div class="rewrite-draft rewrite-used" data-draft="9">`,
		`<div class="rewrite-draft-label">Draft</div>`,
		`<div class="rewrite-draft-text">First draft.</div>`,
		`<div class="rewrite-draft" data-draft="11">`,
		`<div class="rewrite-draft-text">Second draft.</div>`,
		`<del>Old</del> <ins>First</ins> draft.`,
		`<span class="rewrite-used-label">Used</span>`,
		`hx-post="/rewrite/show" hx-vals='{"message": 5, "draft": 10}'`,
		`<span class="rewrite-draft-counter">2 / 3</span>`,
		`hx-post="/rewrite/show" hx-vals='{"message": 5, "draft": 12}'`,
		`hx-post="/rewrite/use" hx-vals='{"message": 5, "draft": 11}'`,
		`<div class="rewrite-pending" role="status">Writing a Draft…</div>`,
		`<div class="rewrite-failed">No Draft was written. <button type="button" class="rewrite-try-again" hx-post="/rewrite/new-draft" hx-vals='{"message": 5}' hx-swap="none">Try again</button></div>`,
	} {
		if !strings.Contains(outputs["rewrite-panel populated"], want) {
			t.Errorf("rewrite-panel populated missing %s\nin %s", want, outputs["rewrite-panel populated"])
		}
	}
	if !strings.Contains(outputs["story-history empty"], `No Messages in this Game yet.`) {
		t.Errorf("story-history empty: %s", outputs["story-history empty"])
	}
	sh := outputs["story-history populated"]
	for _, want := range []string{
		`class="story-history-scrubber"`,
		`class="story-history-cutoff"`,
		`class="story-history-char-dot story-history-char-dot-1"`,
		`id="history-mw-4" data-mw-index="4" data-keep="open"`,
		`&lt;script&gt;alert(1)&lt;/script&gt;`,
		`<img src="a.png" alt="x" />`,
		`<span>#1</span><span>#14</span><span>#28</span><span>#41</span><span>#55</span>`,
		`← Previous 50`,
		`Next 50 →`,
		`Player Input`,
		`· Story start`,
		`Added Room`,
	} {
		if !strings.Contains(sh, want) {
			t.Errorf("story-history populated missing %s\nin %s", want, sh)
		}
	}
	for _, forbid := range []string{`lore-diff-strip`, `Persona Input`, `Room changed`} {
		if strings.Contains(sh, forbid) {
			t.Errorf("story-history must not render %q: %s", forbid, sh)
		}
	}
}

func TestNewGameFormEscapesFittingWorldKeysInDataWorlds(t *testing.T) {
	t.Parallel()
	form := populatedNewGameForm()
	oddKey := `world "one" & <two>`
	form.Personas = views.PersonaPicker{
		WorldGroup: []views.PersonaChoice{
			{Key: `persona "one"`, Name: "One", FitsWorlds: []string{oddKey, "second world"}, Selected: true},
		},
		FreeGroup:  []views.PersonaChoice{{Key: "free", Name: "Free"}},
		HasAny:     true,
		HasVisible: true,
	}
	out, err := newRenderer(t).NewGameForm(form)
	if err != nil {
		t.Fatal(err)
	}
	matches := regexp.MustCompile(`<option value="[^"]*" data-worlds="([^"]*)"`).FindAllStringSubmatch(out, -1)
	if len(matches) != 2 {
		t.Fatalf("data-worlds options = %d in %s", len(matches), out)
	}
	for i, want := range [][]string{{oddKey, "second world"}, {}} {
		raw := html.UnescapeString(matches[i][1])
		if i == 1 && raw != "[]" {
			t.Errorf("empty fits list = %q, want []", raw)
		}
		var got []string
		if err := json.Unmarshal([]byte(raw), &got); err != nil {
			t.Fatalf("option %d data-worlds %q: %v", i, raw, err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("option %d fits = %v, want %v", i, got, want)
		}
	}
}

func TestKnownPartsRecognizesEveryPartAndRejectsUnknown(t *testing.T) {
	t.Parallel()
	if len(render.KnownParts) == 0 {
		t.Fatal("render.KnownParts is empty")
	}
	seen := map[string]bool{}
	for _, part := range render.KnownParts {
		if seen[part] {
			t.Errorf("duplicate part %q", part)
		}
		seen[part] = true
		if !render.IsKnownPart(part) {
			t.Errorf("IsKnownPart(%q) = false", part)
		}
	}
	if render.IsKnownPart("nonsense") {
		t.Error("an unknown name is known")
	}
}

func TestStoryLogMarkup(t *testing.T) {
	t.Parallel()
	html, err := newRenderer(t).StoryLog(populatedLog())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<details class="world-description" id="world-description-7" open data-keep="open">`,
		`<div class="world-description-text"><p>A <strong>tall</strong> tower.</p>`,
		`<div class="log-entry narration location" id="entry-1" data-id="1" data-raw-text="`,
		`<span class="location-header">Roof</span><span class="location-timestamp">- 09:30</span>`,
		`<span class="header-end"><span class="event-header"><span class="visually-hidden">Event: </span>Event</span><span class="event-timestamp">- 09:31</span></span>`,
		`<span class="location-header">Hall</span><span class="header-end"><span class="event-header"><span class="visually-hidden">Event: </span>Alarm</span><span class="location-timestamp">- 09:33</span></span>`,
		`<span class="text"><p>You stand <q>here</q>.</p>`,
		`<img src="a.png" alt="x" />`,
		`<div class="log-entry input" data-pending="input">`,
		`<span class="text">open &lt;the&gt; door</span>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s\nin %s", want, html)
		}
	}
	if strings.Contains(html, "</div>\n<") {
		t.Error("the templates leave no line breaks between tags")
	}
	if strings.Contains(html, "load-earlier-btn") {
		t.Error("load-earlier-btn rendered when HasEarlier is false")
	}
	earlier := populatedLog()
	earlier.HasEarlier = true
	earlier.EarlierFrom = 12
	earlierHTML, err := newRenderer(t).StoryLog(earlier)
	if err != nil {
		t.Fatal(err)
	}
	wantBtn := `<button type="button" class="load-earlier-btn" data-earlier-from="12">Load earlier Messages</button>`
	if !strings.Contains(earlierHTML, wantBtn) {
		t.Errorf("missing %s\nin %s", wantBtn, earlierHTML)
	}
}

func TestStoryLogEntryControlsMarkup(t *testing.T) {
	t.Parallel()
	r := newRenderer(t)
	log := views.StoryLog{
		GameID: 7, CurrentRoomName: "Room room_1", AllowRoomChange: true,
		Entries: []views.Entry{
			{ID: 1, Time: "09:30", LogType: "narration", Text: "Opening"},
			{
				ID: 2, Time: "09:31", LogType: "narration", Text: "Second",
				SwipeCount: 2, ActiveSwipeIndex: 1,
				Controls: &views.LastControls{
					CanDelete: true, CanRetrigger: true,
					CanRetry: true, ShowsSwipeArrows: true,
					HasPrevious: true, PreviousSwipe: 0,
				},
			},
		},
	}
	html, err := r.StoryLog(log)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`id="edit-entry-1"`,
		`hx-post="/history/1"`,
		`data-error-slot="edit-1"`,
		`class="action-btn delete-btn" hx-post="/history/delete" hx-vals='{"message": 2}'`,
		`class="action-btn retrigger-btn" hx-post="/retrigger" hx-vals='{"message": 2}'`,
		`hx-confirm="Delete this message?"`,
		`hx-post="/message/2/swipe/0"`,
		`<span class="swipe-counter">2 / 2</span>`,
		`hx-post="/swipe/new" hx-vals='{"message": 2}'`,
		`id="room-btn-2" hx-get="/fragment/message/2/room"`,
		`<span class="room-btn-label">Room room_1</span>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s\nin %s", want, html)
		}
	}

	log.AllowRoomChange = false
	plainHTML, err := r.StoryLog(log)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<span class="room-name"`,
		`<svg class="icon" aria-hidden="true"><use href="#i-map-pin"/></svg>`,
		`<span class="room-name-label">Room room_1</span>`,
	} {
		if !strings.Contains(plainHTML, want) {
			t.Errorf("plain Room name missing %s\nin %s", want, plainHTML)
		}
	}
	for _, forbidden := range []string{`room-btn`, `Change Room`, `hx-get="/fragment/message/2/room`} {
		if strings.Contains(plainHTML, forbidden) {
			t.Errorf("plain Room name unexpectedly contains %s\nin %s", forbidden, plainHTML)
		}
	}

	typedTwo := views.StoryLog{
		GameID: 7,
		Entries: []views.Entry{{
			ID: 3, Time: "09:32", LogType: "input", Text: "hi",
			SwipeCount: 2, ActiveSwipeIndex: 1,
			Controls: &views.LastControls{
				CanDelete: true, CanRetry: false, ShowsSwipeArrows: true,
				HasPrevious: true, PreviousSwipe: 0,
			},
		}},
	}
	typedHTML, err := r.StoryLog(typedTwo)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(typedHTML, "/swipe/new") || !strings.Contains(typedHTML, `disabled title="Next swipe"`) {
		t.Errorf("typed input 2-swipe markup: %s", typedHTML)
	}
}

func TestSendControlShowsSendOrStop(t *testing.T) {
	t.Parallel()
	r := newRenderer(t)
	idle, _ := r.SendControl(views.SendIdle)
	stop, _ := r.SendControl(views.SendStop)
	has := func(html, id string) bool { return strings.Contains(html, `id="`+id+`"`) }
	if !has(idle, "submit-btn") || has(idle, "stop-btn") ||
		has(stop, "submit-btn") || !has(stop, "stop-btn") {
		t.Fatalf("idle %s\nstop %s", idle, stop)
	}
	if !strings.Contains(stop, `hx-post="/status/reset-busy"`) {
		t.Fatal(stop)
	}
}

func TestStatusMarkup(t *testing.T) {
	t.Parallel()
	r := newRenderer(t)
	idle, _ := r.Status(views.Status{})
	if idle != `<span class="status ready" data-status="idle">Ready</span>` {
		t.Error(idle)
	}
	thinking, _ := r.Status(views.Status{Kind: views.Thinking, Label: jobspec.LabelNarration})
	if thinking != `<span class="status thinking" data-status="thinking">Generating narration…</span>` {
		t.Error(thinking)
	}
	autoplay, _ := r.Status(views.Status{Kind: views.Autoplay, Label: "Autoplay: cycle 1/2 Generating narration…"})
	if autoplay != `<span class="status thinking autoplay" data-status="autoplay">Autoplay: cycle 1/2 Generating narration…</span>` {
		t.Error(autoplay)
	}
	failed, _ := r.Status(views.Status{Kind: views.Failed, Failure: failure.Failure{Line: "Narrator failed — no narration was written", Raw: "x & y"}})
	if !strings.HasPrefix(failed, `<div data-status="failed"><div class="error-disclosure">`) ||
		!strings.Contains(failed, `<pre class="error-detail-raw">x &amp; y</pre>`) {
		t.Error(failed)
	}
}

func TestTheMoreActionsButtonIsDisabledOnRequest(t *testing.T) {
	t.Parallel()
	r := newRenderer(t)
	off, _ := r.MoreActions(true)
	on, _ := r.MoreActions(false)
	if !strings.Contains(off, `id="more-actions-btn"`) || !strings.Contains(off, " disabled>") || strings.Contains(on, " disabled>") {
		t.Fatalf("%s\n%s", off, on)
	}
}

func TestFailureBannerNamesTheDegradedRolesAndDetailsAll(t *testing.T) {
	t.Parallel()
	html, err := newRenderer(t).FailureBanner([]views.RoleHealth{
		{Role: failure.Narrator, FailureID: 4, BackendModel: "m", LastError: "boom <x>"},
		{Role: failure.Quantifier, BackendModel: "m"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`id="failure-banner-role-narrator" data-role="narrator" data-failure-id="4"`,
		`Narrator failed — no narration was written`,
		`<pre class="error-detail-raw">boom &lt;x&gt;</pre>`,
		`<span class="error-role-ok">last call succeeded</span>`,
		`(engine-wide role health)`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s\nin %s", want, html)
		}
	}
	if strings.Contains(html, "failure-banner-role-quantifier") {
		t.Error("a healthy Role has no banner line")
	}
}

func TestDeathFlagOpeningMarkdownGolden(t *testing.T) {
	t.Parallel()
	data, err := datafiles.LoadShipped(os.DirFS("../../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	w := data.Worlds[0]
	for _, c := range data.Characters {
		if c.WorldKey == w.Key {
			w.Characters = append(w.Characters, c)
		}
	}
	opening, _ := story.NewOpening(w, world.Persona{CardSheet: world.CardSheet{Name: "Leon"}}, w.Perspective, w.Tense)
	got := markdown.ToHTML(opening[0].Text, markdown.AllImages)
	if images := strings.Count(got, "<img "); images != 12 {
		t.Errorf("the opening shows %d images, want 12", images)
	}
	if hidden := markdown.ToHTML(opening[0].Text, markdown.NoImages); strings.Contains(hidden, "<img") {
		t.Error("an image shows in text that is not the author's")
	}
	const golden = "testdata/death_flag_opening.golden.html"
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("the HTML differs from %s (run `go test ./internal/adapters/http/render -update` to rewrite it)\n got: %.600s\nwant: %.600s", golden, got, want)
	}
}

func TestRenderersRenderConcurrently(t *testing.T) {
	t.Parallel()
	const workers = 8
	results := make([]string, workers)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := render.New()
			if err != nil {
				results[i] = "error: " + err.Error()
				return
			}
			results[i], err = r.StoryLog(populatedLog())
			if err != nil {
				results[i] = "error: " + err.Error()
			}
		}()
	}
	wg.Wait()
	for i, got := range results {
		if strings.HasPrefix(got, "error: ") || got == "" || got != results[0] {
			t.Errorf("renderer %d gave %q, the first gave %q", i, got, results[0])
		}
	}
}

func TestContextMarkup(t *testing.T) {
	t.Parallel()
	r := newRenderer(t)
	full, err := r.Context(views.ContextView{
		GameID:          1,
		GameDisplayName: "Tower Game (1)",
		IsBusy:          true,
		BusyNotice:      "A Job is running.",
		ForecastNotice:  "Forecast notice: sizes are estimates.",
		Window: views.ContextWindow{
			ConnectionName:         "Mock",
			MaxContextTokens:       8192,
			InputLimitTokens:       6000,
			UsedTokens:             1432,
			FreeTokens:             4568,
			ReservedForReplyTokens: 2192,
			Overflow:               true,
			OverflowByTokens:       120,
			OverflowLine:           "Prompt too long. Too large: Messages.",
		},
		HistorySpace: views.ContextMeter{UsedTokens: 700, BudgetTokens: 1500, LeftTokens: 800, Active: true},
		StoryMemory:  views.ContextMeter{UsedTokens: 250, BudgetTokens: 750, LeftTokens: 500, Active: true},
		Slices: []views.ContextSlice{
			{
				Kind: views.SliceCharactersAndPersona, Label: "Characters & Persona", Tokens: 400, Count: 1,
				Items: []views.ContextItem{{
					Kind: "character", ID: "ann", Name: "Ann", StatusNote: "Always on · Engine Card change · Edited",
					EditTargetKind: story.CardCharacter, EditTargetID: "ann",
					HasCardChange: true, HasPlayerChange: true, Tokens: 400,
					Fields: []views.ContextField{{
						Label: "Scenario / Background", Value: "Ann guards the gate.",
						CardChange: true, CardChangeNote: "Engine Card change (from Message #1)",
						PlayerChange: true,
					}},
				}},
			},
			{Kind: views.SliceLore, Label: "Lore", Tokens: 100, Count: 0},
			{Kind: views.SliceObjectives, Label: "Objectives", Tokens: 0, Count: 0},
			{Kind: views.SliceStoryMemory, Label: "Story memory", Tokens: 250, Count: 1},
			{Kind: views.SliceMessages, Label: "Messages", Tokens: 500, Count: 1, TooLarge: true},
			{Kind: views.SliceNotes, Label: "World & State", Tokens: 82, Count: 1},
			{Kind: views.SliceInstructions, Label: "Instructions", Tokens: 100, Count: 1},
		},
		NotInPrompt: views.ContextNotInPrompt{
			TotalCount: 1,
			Groups: []views.ContextExcludedGroup{{
				Kind: "lore", Label: "Lore entries that have not loaded", Count: 1,
				Items: []views.ContextExcludedItem{{
					ID: "vault", Name: "Secret Vault", Reason: "Key word did not match",
					Fields: []views.ContextField{{Label: "Key words", Value: "vault"}},
				}},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(full, "ZgotmplZ") {
		t.Fatalf("unexpected ZgotmplZ in rendered HTML:\n%s", full)
	}
	for _, want := range []string{
		`id="context-busy-notice"`,
		`id="context-forecast-notice"`,
		`id="context-overflow-notice"`,
		`data-context-slice="characters"`,
		`data-context-slice="not-in-prompt"`,
		`id="context-history-meter"`,
		`id="context-memory-meter"`,
		`1,432`,
		`2,192`,
		`reserved for reply`,
		`Reserved for reply`,
		`World &amp; State`,
		`Recent Messages sent verbatim`,
		`Summaries of older Messages`,
		`Engine Card change (from Message #1)`,
		`Too large`,
		`Key word did not match`,
		`id="context-edit-character-ann"`,
		`hx-get="/fragment/game/characters/ann"`,
	} {
		if !strings.Contains(full, want) {
			t.Errorf("missing %s\nin %s", want, full)
		}
	}

	missing, err := r.Context(views.ContextView{
		GameID:          1,
		GameDisplayName: "Tower Game (1)",
		Missing:         &failure.Failure{Line: "Room not found.", Raw: "missing room"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(missing, `id="context-missing-failure"`) || !strings.Contains(missing, "Room not found.") {
		t.Fatalf("unexpected missing markup: %s", missing)
	}
	if strings.Contains(missing, `id="context-slices"`) {
		t.Fatalf("missing without Slices should not render context-slices: %s", missing)
	}

	missingWithCards, err := r.Context(views.ContextView{
		GameID:          1,
		GameDisplayName: "Tower Game (1)",
		Missing:         &failure.Failure{Line: "Room not found.", Raw: "missing room"},
		Slices: []views.ContextSlice{{
			Kind: views.SliceCharactersAndPersona, Label: "Characters & Persona", Count: 2,
			Items: []views.ContextItem{
				{Kind: "character", ID: "ann", Name: "Ann", StatusNote: "Always on", EditTargetKind: story.CardCharacter, EditTargetID: "ann"},
				{Kind: "persona", ID: "amy", Name: "Amy", StatusNote: "Always on", EditTargetKind: story.CardPersona},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`id="context-mode-next" data-context-mode="next" aria-pressed="true"`,
		`id="context-missing-failure"`,
		`id="context-slices"`,
		`id="context-edit-character-ann"`,
		`id="context-edit-persona"`,
	} {
		if !strings.Contains(missingWithCards, want) {
			t.Errorf("missing %s in missingWithCards:\n%s", want, missingWithCards)
		}
	}
	if strings.Contains(missingWithCards, "est. tok") {
		t.Errorf("missingWithCards should not show token estimates:\n%s", missingWithCards)
	}

	empty, err := r.ContextEmpty(true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(empty, "Game not found.") {
		t.Fatalf("unexpected empty markup: %s", empty)
	}
}

func TestContextSentMarkup(t *testing.T) {
	t.Parallel()
	r := newRenderer(t)
	inTok := int64(412)
	outTok := int64(73)
	at := time.Date(2026, 12, 30, 16, 5, 4, 0, time.UTC)

	sliced, err := r.ContextSent(views.ContextSentView{
		GameID:               1,
		GameDisplayName:      "Tower Game (1)",
		Mode:                 views.SentModeSliced,
		Edited:               true,
		EditedNotice:         "The reply text was edited after this call ran; the prompt shown here made the original reply.",
		CallKind:             "Narration",
		Provider:             "OpenRouter",
		Model:                "anthropic/claude-sonnet",
		At:                   at,
		ProviderInputTokens:  &inTok,
		ProviderOutputTokens: &outTok,
		TotalPartTokens:      350,
		Slices: []views.ContextSlice{
			{
				Kind: views.SliceCharactersAndPersona, Label: "Characters & Persona", Tokens: 200, Count: 1, ChangedSinceCall: true,
				Items: []views.ContextItem{{
					Kind: "character", ID: "ann", Name: "Ann", StatusNote: "80 B",
					ChangedSinceCall: true, ChangedSinceCallNote: "Changed since call", Tokens: 200,
					Fields: []views.ContextField{{Label: "Sent text", Value: "Old Ann card."}},
				}},
			},
			{Kind: views.SliceLore, Label: "Lore", Tokens: 0, Count: 0},
			{Kind: views.SliceObjectives, Label: "Objectives", Tokens: 0, Count: 0},
			{Kind: views.SliceStoryMemory, Label: "Story memory", Tokens: 0, Count: 0},
			{Kind: views.SliceMessages, Label: "Messages", Tokens: 150, Count: 1},
			{Kind: views.SliceNotes, Label: "World & State", Tokens: 0, Count: 0},
			{Kind: views.SliceInstructions, Label: "Instructions", Tokens: 0, Count: 0},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sliced, "ZgotmplZ") {
		t.Fatalf("unexpected ZgotmplZ:\n%s", sliced)
	}
	if strings.Contains(sliced, "context-item-edit-btn") {
		t.Fatalf("Last prompt sent must not render Edit buttons:\n%s", sliced)
	}
	for _, want := range []string{
		`id="context-mode-next"`,
		`id="context-mode-sent" data-context-mode="sent" aria-pressed="true"`,
		`id="context-sent-edited-notice"`,
		`OpenRouter`,
		`anthropic/claude-sonnet`,
		`2026-12-30 16:05:04 UTC`,
		`412 input`,
		`73 output`,
		`Changed since call`,
		`Old Ann card.`,
	} {
		if !strings.Contains(sliced, want) {
			t.Errorf("missing %s in sent markup:\n%s", want, sliced)
		}
	}

	older, err := r.ContextSent(views.ContextSentView{
		GameID:          1,
		GameDisplayName: "Tower Game (1)",
		Mode:            views.SentModeOlderRecord,
		Notice:          "Older record notice.",
		Provider:        "Mock",
		Model:           "m1",
		At:              at,
		RawMessages:     []views.ContextSentRawMessage{{RoleLabel: "System", Text: "Old sys prompt."}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(older, `id="context-sent-raw-section"`) || !strings.Contains(older, "Old sys prompt.") || strings.Contains(older, `id="context-window-bar"`) {
		t.Fatalf("unexpected older record markup:\n%s", older)
	}

	unavail, err := r.ContextSent(views.ContextSentView{
		GameID:            1,
		GameDisplayName:   "Tower Game (1)",
		Mode:              views.SentModeUnavailable,
		Unavailable:       true,
		UnavailableReason: "Model call #9 was pruned.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(unavail, `id="context-sent-unavailable"`) || !strings.Contains(unavail, "Model call #9 was pruned.") {
		t.Fatalf("unexpected unavailable markup:\n%s", unavail)
	}
}

func TestStoryHistoryPagerUsesConfiguredPageSize(t *testing.T) {
	t.Parallel()
	r := newRenderer(t)
	out, err := r.StoryHistory(views.StoryHistory{
		GameID:        1,
		Page:          2,
		TotalPages:    3,
		PageSize:      25,
		TotalMessages: 60,
		FirstIndex:    26,
		LastIndex:     50,
		HasPrevious:   true,
		HasNext:       true,
		PreviousPage:  1,
		NextPage:      3,
		Entries: []views.StoryHistoryEntry{{
			Index: 26, ID: 26, KindLabel: "Narration", LogType: "narration", Text: `"Hello," she said.`,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`← Previous 25`, `Next 25 →`, `<q>Hello,</q>`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in story-history output:\n%s", want, out)
		}
	}
}

func TestDemoModeMarkup(t *testing.T) {
	t.Parallel()
	r := newRenderer(t)

	nonDemoHeader, err := r.Header(views.Header{Line: "Game (1)"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(nonDemoHeader, "demo-state") {
		t.Fatalf("non-demo header rendered demo-state: %s", nonDemoHeader)
	}

	demoHeader, err := r.Header(views.Header{
		Line:            "Game (1)",
		NeedsPrivacyAck: true,
		Demo: views.DemoInfo{
			Enabled:            true,
			ProviderLabel:      "OpenRouter",
			TermsURL:           "https://openrouter.ai/terms",
			PrivacyURL:         "https://openrouter.ai/privacy",
			LockedConnectionID: "demo",
			BudgetExhausted:    true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`id="demo-state"`,
		`data-provider-label="OpenRouter"`,
		`data-terms-url="https://openrouter.ai/terms"`,
		`data-privacy-url="https://openrouter.ai/privacy"`,
		`data-needs-privacy-ack="true"`,
		`data-budget-exhausted="true"`,
	} {
		if !strings.Contains(demoHeader, want) {
			t.Errorf("demo header missing %q: %s", want, demoHeader)
		}
	}

	demoFailedStatus, err := r.Status(views.Status{
		Kind:                views.Failed,
		Failure:             failure.Failure{Line: failure.LineDemoLimitReached, Raw: "402"},
		DemoBudgetExhausted: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(demoFailedStatus, `data-demo-budget-exhausted="true"`) {
		t.Errorf("demo failed status missing data-demo-budget-exhausted: %s", demoFailedStatus)
	}

	visitorFailedStatus, err := r.Status(views.Status{
		Kind:                views.Failed,
		Failure:             failure.Failure{Line: failure.LineNoCredit, Raw: "402"},
		DemoBudgetExhausted: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(visitorFailedStatus, "data-demo-budget-exhausted") {
		t.Errorf("visitor failed status unexpectedly marked demo budget exhausted: %s", visitorFailedStatus)
	}

	settingsHTML, err := r.Settings(views.SettingsPanel{
		DemoMode:           true,
		BrowserStorageMode: true,
		Connections: []views.ConnectionRow{{
			ID: "demo", Name: "Demo OpenRouter", ProviderLabel: "OpenRouter", Model: "deepseek/deepseek-v4.1-flash", Locked: true,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`badge demo-locked`, `Demo &middot; Locked`, `connection-test-open-demo`} {
		if !strings.Contains(settingsHTML, want) {
			t.Errorf("demo settings missing %q: %s", want, settingsHTML)
		}
	}
	for _, forbidden := range []string{`subtab-text-check`, `settings-text-check`, `connection-edit-open-demo`, `/connections/demo/delete`} {
		if strings.Contains(settingsHTML, forbidden) {
			t.Errorf("demo settings unexpectedly contains %q: %s", forbidden, settingsHTML)
		}
	}

	browserSettingsHTML, err := r.Settings(views.SettingsPanel{
		BrowserStorageMode: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{`subtab-text-check`, `settings-text-check`} {
		if strings.Contains(browserSettingsHTML, forbidden) {
			t.Errorf("browser storage settings unexpectedly contains %q: %s", forbidden, browserSettingsHTML)
		}
	}

	connFormHTML, err := r.ConnectionForm(views.ConnectionForm{
		DemoMode:           true,
		BrowserStorageMode: true,
		FormAction:         "/connections/add",
		Providers: []views.ChoiceOption{
			{Value: "openrouter", Label: "OpenRouter", Selected: true},
			{Value: "opencode-go", Label: "OpenCode Go"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(connFormHTML, `id="conn_api_key"`) || !strings.Contains(connFormHTML, " required") {
		t.Errorf("demo connection form API key should be required: %s", connFormHTML)
	}
	if strings.Contains(connFormHTML, `id="conn_base_url"`) || !strings.Contains(connFormHTML, `id="conn_demo_base_url_note"`) {
		t.Errorf("demo connection form should hide conn_base_url and show note: %s", connFormHTML)
	}
}

func TestReadyEventsMarkup(t *testing.T) {
	t.Parallel()
	r := newRenderer(t)

	emptyHTML, err := r.ReadyEvents(views.ReadyEvents{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(emptyHTML) != "" {
		t.Fatalf("empty ReadyEvents = %q, want empty", emptyHTML)
	}

	idleHTML, err := r.ReadyEvents(views.ReadyEvents{
		LastMessageID: 9,
		Events: []views.ReadyEvent{
			{Key: "ev_first", Name: "Bell <Tolls>"},
			{Key: "ev_second", Name: "Gate Creaks"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`class="ready-events-label">Events</span>`,
		`class="ready-event-btn"`,
		`data-trigger="ev_first"`,
		`hx-post="/events/trigger"`,
		`&#34;message&#34;:9`,
		`&#34;trigger&#34;:&#34;ev_first&#34;`,
		`Bell &lt;Tolls&gt;`,
		`data-trigger="ev_second"`,
		`Gate Creaks`,
	} {
		if !strings.Contains(idleHTML, want) {
			t.Errorf("idle ReadyEvents missing %q:\n%s", want, idleHTML)
		}
	}
	if strings.Contains(idleHTML, " disabled") {
		t.Errorf("idle ReadyEvents unexpectedly disabled:\n%s", idleHTML)
	}

	busyHTML, err := r.ReadyEvents(views.ReadyEvents{
		LastMessageID: 9,
		Events:        []views.ReadyEvent{{Key: "ev_first", Name: "Bell Tolls"}},
		IsBusy:        true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(busyHTML, " disabled>") {
		t.Errorf("busy ReadyEvents button not disabled:\n%s", busyHTML)
	}
}

func TestStoryLinesGeometryRoutesAndSVGWires(t *testing.T) {
	t.Parallel()
	r := newRenderer(t)
	box := func(key ident.ObjectiveKey, row int) worldeditor.StoryBox {
		return worldeditor.StoryBox{Box: storylines.Box{Objective: key, Row: row}, Name: string(key)}
	}
	html, err := r.StoryLines(worldeditor.StoryLines{
		Key: "tower", Name: "The Tower", CanUndo: true,
		Columns: 2, Rows: 2,
		Boxes:   []worldeditor.StoryBox{box("first", 0), box("second", 1)},
		Links:   []storylines.Link{{From: "first", To: "second"}},
		Current: "first", Fields: &worldeditor.ObjectiveFields{Name: "First", Direction: "Go."},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`hx-post="/worlds/tower/undo"`,
		`hx-get="/fragment/worlds/tower/objectives/new?objective=first&amp;where=after"`,
		`hx-post="/worlds/tower/objectives/first"`,
		`href="#world/tower/edit/objective/first"`,
		`style="--width:200px;--height:232px;--phone-width:200px;--phone-height:232px"`,
		`id="story-box-first" style="--left:16px;--top:16px;--phone-left:16px;--phone-top:16px"`,
		`id="story-box-second" style="--left:16px;--top:116px;--phone-left:16px;--phone-top:116px"`,
		`<path class="story-wire is-near" d="M100 80C100 107 100 87 100 114"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Story lines miss %s\nin %s", want, html)
		}
	}

	roomy := worldeditor.StoryBox{Box: storylines.Box{Objective: "first"}, Name: "First", Direction: "Go.", Events: 1, Nudges: 2}
	wide, err := r.StoryLines(worldeditor.StoryLines{Key: "tower", Columns: 2, Rows: 1, Wide: true, Boxes: []worldeditor.StoryBox{roomy}})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`class="story-canvas is-wide" style="--width:296px;--height:180px;--phone-width:200px;`,
		`<span class="story-box-direction">Go.</span>`,
		`<span class="story-box-holds">1 Event, 2 Nudges</span>`,
	} {
		if !strings.Contains(wide, want) {
			t.Errorf("wide Story lines miss %s\nin %s", want, wide)
		}
	}

	newForm, err := r.NewObjectiveForm(worldeditor.NewObjective{Key: "tower", Name: "The Tower", Reference: "first"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(newForm, `hx-post="/worlds/tower/objectives"`) {
		t.Errorf("new-objective-form missing form action:\n%s", newForm)
	}
}

func TestGameCharacterCardBuildsHTMLAndHxVals(t *testing.T) {
	t.Parallel()
	r := newRenderer(t)
	html, err := r.GameCharacterCard(views.GameCharacterCard{
		GameID:          1,
		GameDisplayName: "Tower",
		WorldName:       "The Tower",
		TargetKind:      story.CardCharacter,
		TargetID:        "ann",
		Name:            "Ann",
		Fields: []views.GameCardFieldView{{
			Field:              story.FieldExampleDialogue,
			DraftText:          "Hello",
			StartingText:       "Hello",
			WorldText:          "Hi",
			LastEditor:         story.EditorStory,
			PriorText:          "Hi",
			ShowPrior:          true,
			CanResetToWorld:    true,
			LatestAppliedID:    9,
			UndoneStoryChanges: []views.GameCardStoryChange{{ID: 8, ReplacedText: "A", NewText: "B"}},
		}},
		PartnerOptions: []views.GameCardPartnerOption{
			{Kind: story.CardPersona, Name: "Amy"},
			{Kind: story.CardCharacter, ID: "bob", Name: "Bob"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`hx-get="/fragment/game/characters/ann"`,
		`hx-post="/game/characters/save"`,
		`id="game-card-example-dialogue"`,
		`name="example_dialogue"`,
		`rows="3"`,
		`Example dialogue`,
		`Changed by the story`,
		`hx-post="/game/characters/card-change"`,
		`hx-post="/game/characters/reset"`,
		`<option value="persona">Amy (Persona)</option>`,
		`<option value="character:bob">Bob</option>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("game-character-form missing %s\nin %s", want, html)
		}
	}
}

func TestStatusRendersLastJobEndAttribute(t *testing.T) {
	t.Parallel()
	r := newRenderer(t)

	idleClear, err := r.Status(views.Status{Kind: views.Idle})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(idleClear, "data-last-job-end") {
		t.Errorf("cleared idle status unexpectedly included data-last-job-end: %s", idleClear)
	}

	for _, tc := range []struct {
		name string
		st   views.Status
		want string
	}{
		{"idle done", views.Status{Kind: views.Idle, LastJobEnd: jobspec.LastJobEndDone}, `data-status="idle" data-last-job-end="done"`},
		{"idle failed", views.Status{Kind: views.Idle, LastJobEnd: jobspec.LastJobEndFailed}, `data-status="idle" data-last-job-end="failed"`},
		{"idle stopped", views.Status{Kind: views.Idle, LastJobEnd: jobspec.LastJobEndStopped}, `data-status="idle" data-last-job-end="stopped"`},
		{"failed", views.Status{Kind: views.Failed, LastJobEnd: jobspec.LastJobEndFailed, Failure: failure.Failure{Line: "Bad"}}, `data-status="failed" data-last-job-end="failed"`},
		{"thinking", views.Status{Kind: views.Thinking, Label: "Quantifying…", LastJobEnd: jobspec.LastJobEndFailed}, `data-status="thinking" data-last-job-end="failed"`},
		{"autoplay", views.Status{Kind: views.Autoplay, Label: "Autoplay: cycle 1/2", LastJobEnd: jobspec.LastJobEndDone}, `data-status="autoplay" data-last-job-end="done"`},
	} {
		got, err := r.Status(tc.st)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if !strings.Contains(got, tc.want) {
			t.Errorf("%s: got %s, want substring %s", tc.name, got, tc.want)
		}
	}
}
