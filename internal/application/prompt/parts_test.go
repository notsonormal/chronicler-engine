package prompt_test

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func assertPartsJoinAndSum(t *testing.T, name string, built prompt.Built) {
	t.Helper()
	if len(built.Messages) == 0 {
		t.Fatalf("%s: expected at least one message", name)
	}
	if len(built.Parts) == 0 {
		t.Fatalf("%s: expected non-empty Parts", name)
	}
	joined := make([]strings.Builder, len(built.Messages))
	partRunesByMsg := make([]int, len(built.Messages))
	prevMsg := 0
	for i, p := range built.Parts {
		if p.Message < 0 || p.Message >= len(built.Messages) {
			t.Fatalf("%s: part %d (%s) has out-of-range Message=%d (len=%d)", name, i, p.Kind, p.Message, len(built.Messages))
		}
		if p.Message < prevMsg {
			t.Fatalf("%s: part %d (%s) Message=%d out of order after %d", name, i, p.Kind, p.Message, prevMsg)
		}
		prevMsg = p.Message
		joined[p.Message].WriteString(p.Text)
		partRunesByMsg[p.Message] += utf8.RuneCountInString(p.Text)
	}
	for i, msg := range built.Messages {
		got := joined[i].String()
		if got != msg.Text {
			t.Fatalf("%s: message %d (%s) joined parts != Built.Messages[%d].Text\ngot:\n%q\nwant:\n%q", name, i, msg.Role, i, got, msg.Text)
		}
		wantRunes := utf8.RuneCountInString(msg.Text)
		if partRunesByMsg[i] != wantRunes {
			t.Fatalf("%s: message %d rune sum = %d, want %d", name, i, partRunesByMsg[i], wantRunes)
		}
	}
}

func TestJoiningPartsReproducesMessagesOfEveryCallKind(t *testing.T) {
	t.Parallel()

	baseWorld := sample().World
	baseWorld.StoryFrame = "Keep stakes grounded."
	baseWorld.WritingStyle = "Plain, direct prose."
	baseWorld.Lorebook = world.Lorebook{
		CharacterModes: []world.CharacterLoadRule{
			{CharacterID: "bob", Mode: world.LoadKeyed, Keys: []string{"bob"}},
		},
		Entries: []world.LoreEntry{
			{Key: "tower_lore", Name: "Tower Lore", Mode: world.LoadAlwaysOn, Text: "Built of ironstone."},
			{Key: "lantern", Name: "Silver Lantern", Mode: world.LoadKeyed, Keys: []string{"lantern"}, Text: "Burns without oil."},
			{Key: "vault_key", Name: "Vault Key", Mode: world.LoadKeyed, Keys: []string{"vault_key"}, Text: "Opens the lower vault."},
		},
	}
	baseWorld.Objectives = []world.Objective{
		{Key: "climb", Direction: "Reach the bell.", Material: []ident.LoreKey{"vault_key"}},
	}
	basePreset := preset.Preset{
		ID:           "sys_test",
		Name:         "Sys",
		Type:         preset.System,
		Role:         "Narrator for {{user}}.",
		Instructions: "Rule 1.\n\n{{story_frame}}\n\nRule 2.",
		WritingStyle: "Style.\n\n{{writing_style}}",
		OutputFormat: "Prose only.",
		AllowedModes: []world.NarratorMode{world.ModeNovel},
	}

	startedAt := ident.MessageID(2)
	endedAt := ident.MessageID(3)
	loaded := story.LoadedEntries{
		Characters: map[ident.CharacterID]ident.MessageID{"bob": 0},
		Lore:       map[ident.LoreKey]ident.MessageID{"lantern": 2},
	}

	makeBase := func() prompt.Narration {
		n := sample()
		n.World = baseWorld
		n.Preset = basePreset
		n.StartPremise = "Amy climbed the stairs before dawn."
		n.AuthorsNote = "Keep the wind loud."
		n.Nudges = []string{"The bell rope sways."}
		n.LoadedEntries = loaded
		n.ObjectiveProgress = story.ObjectiveProgress{
			"climb": {Status: story.ObjectiveDone, StartedAt: &startedAt, EndedAt: &endedAt},
		}
		n.History = []prompt.HistoryMessage{
			{ID: 1, Role: ports.RoleAssistant, Text: "You stand on the roof."},
			{ID: 2, Role: ports.RoleUser, Text: "I light the lantern."},
			{ID: 3, Role: ports.RoleAssistant, Text: "The lantern catches."},
		}
		return n
	}

	cases := []struct {
		name   string
		budget prompt.Budget
		setup  func(*prompt.Narration)
	}{
		{
			name:   "narration_guided",
			budget: roomy,
			setup: func(n *prompt.Narration) {
				n.Action = "I look down."
				n.Guide = "Focus on the gale."
			},
		},
		{
			name:   "narration_input_in_history",
			budget: roomy,
			setup: func(n *prompt.Narration) {
				n.History = append(n.History, prompt.HistoryMessage{ID: 4, Role: ports.RoleUser, Text: "I step back."})
				n.Action = "I step back."
			},
		},
		{
			name:   "narration_empty_history_no_characters",
			budget: roomy,
			setup: func(n *prompt.Narration) {
				n.World.Characters = nil
				n.History = nil
				n.LoadedEntries = story.LoadedEntries{}
				n.ObjectiveProgress = nil
				n.Action = "Begin."
			},
		},
		{
			name:   "event_narration",
			budget: roomy,
			setup: func(n *prompt.Narration) {
				n.Event = &prompt.Event{Direction: "A bell tolls."}
			},
		},
		{
			name:   "impersonate",
			budget: roomy,
			setup: func(n *prompt.Narration) {
				n.Impersonate = true
				n.Persona.Secrets = "Hides a forged pass."
				n.Action = "Ask Ann about the gate."
			},
		},
		{
			name:   "draft_of_narration",
			budget: roomy,
			setup: func(n *prompt.Narration) {
				n.Rewrite = &prompt.Rewrite{
					Of:          story.DraftOfNarration,
					CurrentText: "The lantern catches.",
					Chat:        []story.ChatLine{{Text: "Make it colder."}, {IsDraft: true, Text: "Frost rims the lantern."}},
				}
			},
		},
		{
			name:   "draft_of_event_narration",
			budget: roomy,
			setup: func(n *prompt.Narration) {
				n.Rewrite = &prompt.Rewrite{
					Of:          story.DraftOfEvent,
					CurrentText: "A bell tolls.",
					Chat:        []story.ChatLine{{Text: "Make it louder."}},
				}
			},
		},
		{
			name:   "draft_of_input",
			budget: roomy,
			setup: func(n *prompt.Narration) {
				n.Rewrite = &prompt.Rewrite{
					Of:          story.DraftOfInput,
					CurrentText: "I light the lantern.",
					Chat:        []story.ChatLine{{Text: "Sound hesitant."}},
				}
			},
		},
		{
			name:   "options_fallback_system",
			budget: roomy,
			setup: func(n *prompt.Narration) {
				n.Preset = preset.Preset{ID: "opt", Type: preset.Options, WritingStyle: "{{writing_style}}"}
				n.Options = &prompt.Options{Direction: "Stay cautious.", Count: 3}
			},
		},
		{
			name:   "options_preset_system",
			budget: roomy,
			setup: func(n *prompt.Narration) {
				n.Preset = preset.Preset{
					ID:           "opt_full",
					Type:         preset.Options,
					Role:         "Offer {{option_count}} choices for {{user}}.",
					WritingStyle: "{{writing_style}}",
				}
				n.Options = &prompt.Options{Direction: "Stay cautious.", Count: 3}
			},
		},
		{
			name:   "objective_check",
			budget: roomy,
			setup: func(n *prompt.Narration) {
				n.ObjectiveCheck = "<ObjectiveCheck>\nObjectives to check:\n- key: \"climb\"\n</ObjectiveCheck>"
			},
		},
		{
			name:   "cut_with_memory_and_truncated_history",
			budget: prompt.Budget{MaxContext: 4096, MaxHistory: 400, MaxOutput: 256},
			setup: func(n *prompt.Narration) {
				n.History = []prompt.HistoryMessage{
					{ID: 1, Role: ports.RoleAssistant, Text: "Opening on the tower roof."},
					{ID: 2, Role: ports.RoleUser, Text: strings.Repeat("walk ", 180)},
					{ID: 3, Role: ports.RoleAssistant, Text: strings.Repeat("wind ", 180)},
					{ID: 4, Role: ports.RoleUser, Text: "I hold the lantern up."},
				}
				n.MemoryEntries = []story.MemoryEntry{
					{ID: 10, FirstMessageID: 1, LastMessageID: 2, StoryTime: "Day 1", Place: "Roof", WhatHappened: "Amy lit the lantern with Bob."},
				}
			},
		},
		{
			name:   "cut_with_unsaved_memory_entry",
			budget: prompt.Budget{MaxContext: 4096, MaxHistory: 400, MaxOutput: 256},
			setup: func(n *prompt.Narration) {
				n.History = []prompt.HistoryMessage{
					{ID: 1, Role: ports.RoleAssistant, Text: "Opening on the tower roof."},
					{ID: 2, Role: ports.RoleUser, Text: strings.Repeat("walk ", 180)},
					{ID: 3, Role: ports.RoleAssistant, Text: strings.Repeat("wind ", 180)},
					{ID: 4, Role: ports.RoleUser, Text: "I hold the lantern up."},
				}
				n.MemoryEntries = []story.MemoryEntry{
					{ID: 0, FirstMessageID: 1, LastMessageID: 2, StoryTime: "Day 1", Place: "Roof", WhatHappened: "Unsaved staged memory entry."},
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n := makeBase()
			tc.setup(&n)
			built, err := assemble(n, tc.budget)
			if err != nil {
				t.Fatalf("assemble: %v", err)
			}
			assertPartsJoinAndSum(t, tc.name, built)
			switch tc.name {
			case "event_narration", "draft_of_event_narration":
				for _, p := range built.Parts {
					if p.Kind == prompt.PartNudge {
						t.Fatalf("%s unexpectedly included PartNudge: %+v", tc.name, p)
					}
				}
			case "options_preset_system":
				if built.Parts[0].Kind != prompt.PartPresetRole || built.Parts[0].Item != "opt_full" ||
					!strings.Contains(built.Parts[0].Text, "Offer 3 choices for Amy.") {
					t.Fatalf("expected non-empty options preset role part, got %+v", built.Parts[0])
				}
			case "cut_with_unsaved_memory_entry":
				found := false
				for _, p := range built.Parts {
					if p.Kind == prompt.PartMemoryEntry && p.Item == "1-2" {
						found = true
						break
					}
				}
				if !found {
					t.Fatalf("expected unsaved PartMemoryEntry with Item=\"1-2\", got %+v", built.Parts)
				}
			}
		})
	}
}

func TestFullPromptNamesEveryPartAndSumsCharacters(t *testing.T) {
	t.Parallel()

	alice := world.Character{
		ID: "alice",
		CardSheet: world.CardSheet{
			Name:        "Alice",
			Description: "Gatekeeper.",
			Personality: "Watchful.",
			Scenario:    "Waits by the arch.",
			Secrets:     "Knows the password.",
			Relationships: []world.Relationship{
				{With: "bob", Static: "Distrusts Bob."},
				{With: "charlie", Static: "Owes Charlie a debt."},
			},
		},
	}
	bob := world.Character{
		ID: "bob",
		CardSheet: world.CardSheet{
			Name:        "Bob",
			Description: "Courier.",
			Personality: "Brisk.",
		},
	}
	charlie := world.Character{
		ID: "charlie",
		CardSheet: world.CardSheet{
			Name:        "Charlie",
			Description: "Archivist.",
			Personality: "Exact.",
		},
	}
	w := world.World{
		WorldMeta: world.WorldMeta{
			Key:          "amber_keep",
			Name:         "Amber Keep",
			Description:  "A windswept fortress above the bay.",
			StoryFrame:   "Low-magic intrigue where secrets matter.",
			WritingStyle: "Taut sentences with sensory detail.",
			Map: world.Map{
				ID:   "keep_map",
				Name: "Keep",
				Regions: []world.Region{{
					ID:    "courtyard_region",
					Name:  "Outer Ward",
					Rooms: []world.Room{{ID: "tavern", Name: "The Lantern Tavern", Description: "Smoky and warm."}},
				}},
			},
		},
		Characters: []world.Character{alice, bob, charlie},
		Objectives: []world.Objective{
			{Key: "obj_ended", Direction: "Find the messenger."},
			{Key: "obj_active", Direction: "Search the archive for the ledger.", Material: []ident.LoreKey{"clue"}},
		},
		Lorebook: world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{
				{CharacterID: "charlie", Mode: world.LoadKeyed, Keys: []string{"charlie"}},
			},
			Entries: []world.LoreEntry{
				{Key: "realm", Name: "The Realm", Mode: world.LoadAlwaysOn, Text: "Ruled by the salt council."},
				{Key: "relic", Name: "Amber Seal", Mode: world.LoadKeyed, Keys: []string{"amber seal"}, Text: "Stamped in wax."},
				{Key: "clue", Name: "Ledger Page", Mode: world.LoadKeyed, Keys: []string{"ledger"}, Text: "Half-burned shipping list."},
			},
		},
	}
	room, _ := w.Map.Room("tavern")
	persona := world.Persona{
		Key:       "hero",
		WorldKey:  "amber_keep",
		CardSheet: world.CardSheet{Name: "Julian", Description: "An envoy.", Personality: "Calm.", Scenario: "Just arrived."},
	}
	sysPreset := preset.Preset{
		ID:           "sys_full",
		Name:         "Full",
		Type:         preset.System,
		Role:         "Write the story for {{user}}.",
		Instructions: "Follow the rules.\n\n{{story_frame}}\n\nStay consistent.",
		WritingStyle: "Keep prose clear.\n\n{{writing_style}}",
		OutputFormat: "Write prose only.",
		AllowedModes: []world.NarratorMode{world.ModeNovel},
	}

	history := []prompt.HistoryMessage{
		{ID: 1, Role: ports.RoleAssistant, Text: "Julian stepped off the ferry at dusk."},
		{ID: 2, Role: ports.RoleUser, Text: strings.Repeat("walk along the pier ", 140)},
		{ID: 3, Role: ports.RoleAssistant, Text: strings.Repeat("fog drifts over the stones ", 140)},
		{ID: 4, Role: ports.RoleUser, Text: "I examine the amber seal at the tavern door."},
		{ID: 5, Role: ports.RoleAssistant, Text: "Charlie glances up from the corner booth."},
	}
	startedEnded := ident.MessageID(2)
	endedAt := ident.MessageID(4)
	startedActive := ident.MessageID(5)

	n := prompt.Narration{
		World:        w,
		Persona:      persona,
		Perspective:  "third",
		Tense:        "past",
		Room:         room,
		Present:      []world.Character{alice, charlie},
		Action:       "I ask Charlie about the ledger.",
		StartPremise: "Julian carries a sealed writ from the council.",
		History:      history,
		AuthorsNote:  "Keep dialogue sharp.",
		ObjectiveProgress: story.ObjectiveProgress{
			"obj_ended":  {Status: story.ObjectiveDone, StartedAt: &startedEnded, EndedAt: &endedAt},
			"obj_active": {Status: story.ObjectiveCurrent, StartedAt: &startedActive},
		},
		Nudges: []string{"Someone outside knocks twice on the shutter."},
		Guide:  "Highlight Charlie's hesitation.",
		MemoryEntries: []story.MemoryEntry{
			{ID: 101, FirstMessageID: 1, LastMessageID: 2, StoryTime: "Day 1, dusk", Place: "Pier", TookPart: []string{"Julian"}, WhatHappened: "Julian walked past the amber seal."},
			{ID: 102, FirstMessageID: 3, LastMessageID: 3, StoryTime: "Day 1, dusk", Place: "Gate", TookPart: []string{"Julian", "Alice"}, WhatHappened: "Alice checked Julian's pass."},
		},
		CardChanges: []story.CardChange{
			{
				SourceMessageID: 2,
				TargetKind:      story.CardCharacter,
				TargetID:        "alice",
				Field:           story.FieldScenario,
				ReplacedText:    "Waits by the arch.",
				NewText:         "Left the arch to follow Julian.",
			},
		},
		LoadedEntries: story.LoadedEntries{
			Characters: map[ident.CharacterID]ident.MessageID{"charlie": 5},
			Lore:       map[ident.LoreKey]ident.MessageID{"relic": 1},
		},
		Preset: sysPreset,
	}

	type kindItem struct {
		kind prompt.PartKind
		item string
	}
	seqOf := func(parts []prompt.Part) []kindItem {
		out := make([]kindItem, len(parts))
		for i, p := range parts {
			out[i] = kindItem{p.Kind, p.Item}
		}
		return out
	}

	t.Run("post_cut", func(t *testing.T) {
		budget := prompt.Budget{MaxContext: 4096, MaxHistory: 550, MaxOutput: 256}
		built, err := assemble(n, budget)
		if err != nil {
			t.Fatalf("assemble: %v", err)
		}
		assertPartsJoinAndSum(t, "full_prompt_post_cut", built)

		foundAliceUpdated := false
		for _, p := range built.Parts {
			if p.Kind == prompt.PartCharacter && p.Item == "alice" {
				if !strings.Contains(p.Text, "Left the arch to follow Julian.") {
					t.Fatalf("Alice card change missing from PartCharacter:\n%s", p.Text)
				}
				foundAliceUpdated = true
			}
		}
		if !foundAliceUpdated {
			t.Fatal("missing PartCharacter for alice")
		}

		wantSeq := []kindItem{
			{prompt.PartPresetRole, "sys_full"},
			{prompt.PartPresetInstructions, "sys_full"},
			{prompt.PartStoryFrame, "amber_keep"},
			{prompt.PartPresetInstructions, "sys_full"},
			{prompt.PartCharacter, "alice"},
			{prompt.PartCharacter, "bob"},
			{prompt.PartPersona, "hero"},
			{prompt.PartWorld, "amber_keep"},
			{prompt.PartWorldLore, "realm"},
			{prompt.PartStartPremise, ""},
			{prompt.PartOpening, "1"},
			{prompt.PartMemoryEntry, "101"},
			{prompt.PartMemoryEntry, "102"},
			{prompt.PartLoadedLore, "relic"},
			{prompt.PartMessage, "4"},
			{prompt.PartObjectiveEnded, "obj_ended"},
			{prompt.PartMessage, "5"},
			{prompt.PartLoadedCharacter, "charlie"},
			{prompt.PartObjectiveStarted, "obj_active"},
			{prompt.PartObjectiveLore, "clue"},
			{prompt.PartGameState, "tavern"},
			{prompt.PartCharactersPresent, ""},
			{prompt.PartAuthorsNote, ""},
			{prompt.PartObjective, "obj_active"},
			{prompt.PartNudge, ""},
			{prompt.PartPresetWritingStyle, "sys_full"},
			{prompt.PartWorldWritingStyle, "amber_keep"},
			{prompt.PartPresetWritingStyle, "sys_full"},
			{prompt.PartPresetOutputFormat, "sys_full"},
			{prompt.PartPlayerInput, ""},
			{prompt.PartGuide, ""},
			{prompt.PartClosing, ""},
		}
		if gotSeq := seqOf(built.Parts); !slices.Equal(gotSeq, wantSeq) {
			t.Fatalf("parts sequence mismatch:\ngot:  %v\nwant: %v", gotSeq, wantSeq)
		}
	})

	t.Run("pre_cut_at_opening", func(t *testing.T) {
		pre := n
		pre.LoadedEntries = story.LoadedEntries{
			Characters: map[ident.CharacterID]ident.MessageID{"charlie": 5},
			Lore:       map[ident.LoreKey]ident.MessageID{"relic": 0},
		}
		built, err := assemble(pre, roomy)
		if err != nil {
			t.Fatalf("assemble: %v", err)
		}
		assertPartsJoinAndSum(t, "full_prompt_pre_cut", built)

		wantSeq := []kindItem{
			{prompt.PartPresetRole, "sys_full"},
			{prompt.PartPresetInstructions, "sys_full"},
			{prompt.PartStoryFrame, "amber_keep"},
			{prompt.PartPresetInstructions, "sys_full"},
			{prompt.PartCharacter, "alice"},
			{prompt.PartCharacter, "bob"},
			{prompt.PartPersona, "hero"},
			{prompt.PartWorld, "amber_keep"},
			{prompt.PartWorldLore, "realm"},
			{prompt.PartLoadedLore, "relic"},
			{prompt.PartStartPremise, ""},
			{prompt.PartMessage, "1"},
			{prompt.PartMessage, "2"},
			{prompt.PartObjectiveStarted, "obj_ended"},
			{prompt.PartMessage, "3"},
			{prompt.PartMessage, "4"},
			{prompt.PartObjectiveEnded, "obj_ended"},
			{prompt.PartMessage, "5"},
			{prompt.PartLoadedCharacter, "charlie"},
			{prompt.PartObjectiveStarted, "obj_active"},
			{prompt.PartObjectiveLore, "clue"},
			{prompt.PartGameState, "tavern"},
			{prompt.PartCharactersPresent, ""},
			{prompt.PartAuthorsNote, ""},
			{prompt.PartObjective, "obj_active"},
			{prompt.PartNudge, ""},
			{prompt.PartPresetWritingStyle, "sys_full"},
			{prompt.PartWorldWritingStyle, "amber_keep"},
			{prompt.PartPresetWritingStyle, "sys_full"},
			{prompt.PartPresetOutputFormat, "sys_full"},
			{prompt.PartPlayerInput, ""},
			{prompt.PartGuide, ""},
			{prompt.PartClosing, ""},
		}
		if gotSeq := seqOf(built.Parts); !slices.Equal(gotSeq, wantSeq) {
			t.Fatalf("parts sequence mismatch:\ngot:  %v\nwant: %v", gotSeq, wantSeq)
		}
	})
}

func TestStripPartFraming(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		kind prompt.PartKind
		in   string
		want string
	}{
		{
			name: "objective_lore_with_trailing_close",
			kind: prompt.PartObjectiveLore,
			in:   "\n\n--- Iron Key ---\nThe iron key opens the cellar.\n</ObjectiveStarted>\n",
			want: "--- Iron Key ---\nThe iron key opens the cellar.",
		},
		{
			name: "objective_lore_without_trailing_close",
			kind: prompt.PartObjectiveLore,
			in:   "--- Iron Key ---\nThe iron key opens the cellar.",
			want: "--- Iron Key ---\nThe iron key opens the cellar.",
		},
		{
			name: "nudge_with_lead_in",
			kind: prompt.PartNudge,
			in:   "<Nudge>\nThe narrator may let the Characters or the world bring this up, and the player may decline it.\nAsk about the lantern.\n</Nudge>\n",
			want: "Ask about the lantern.",
		},
		{
			name: "objective_with_lead_in",
			kind: prompt.PartObjective,
			in:   "<Objective>\nWhere the author wants the story to go next. It has not happened unless the story above shows it.\nFind the cellar.\n</Objective>\n",
			want: "Find the cellar.",
		},
		{
			name: "loaded_lore_with_header",
			kind: prompt.PartLoadedLore,
			in:   "<LoadedLore>\nAdded to the story here:\n--- Relic ---\nOld relic.\n</LoadedLore>\n",
			want: "--- Relic ---\nOld relic.",
		},
		{
			name: "event_with_direction",
			kind: prompt.PartEvent,
			in:   "<Event>\nTrigger direction: A bell tolls.\n\nContinue the scene naturally.\n</Event>\n",
			want: "Trigger direction: A bell tolls.\n\nContinue the scene naturally.",
		},
		{
			name: "memory_entry_with_wrappers",
			kind: prompt.PartMemoryEntry,
			in:   "<StoryMemory>\n<MemoryEntries>\nPast scenes, oldest first. Each entry records what happened then. A state that an entry describes (a place, a mood, an object, a plan) may have changed since.\n\n[#1-#2] Dawn. Hall. Took part: Amy.\nEntry body.\n</MemoryEntries>\n</StoryMemory>\n",
			want: "[#1-#2] Dawn. Hall. Took part: Amy.\nEntry body.",
		},
		{
			name: "characters_present",
			kind: prompt.PartCharactersPresent,
			in:   "<CharactersPresent>Ann, Bob</CharactersPresent>\n",
			want: "Ann, Bob",
		},
		{
			name: "preset_role",
			kind: prompt.PartPresetRole,
			in:   "<Role>\nWrite the story.\n</Role>\n",
			want: "Write the story.",
		},
		{
			name: "preset_instructions",
			kind: prompt.PartPresetInstructions,
			in:   "<Instructions>\nStay in scene.\n</Instructions>\n",
			want: "Stay in scene.",
		},
		{
			name: "preset_writing_style",
			kind: prompt.PartPresetWritingStyle,
			in:   "<WritingStyle>\nSpare prose.\n</WritingStyle>\n",
			want: "Spare prose.",
		},
		{
			name: "preset_output_format",
			kind: prompt.PartPresetOutputFormat,
			in:   "<OutputFormat>\nTwo paragraphs.\n</OutputFormat>\n",
			want: "Two paragraphs.",
		},
		{
			name: "rewrite",
			kind: prompt.PartRewrite,
			in:   "<Rewrite>\nRevise the passage.\n</Rewrite>\n",
			want: "Revise the passage.",
		},
		{
			name: "options_direction",
			kind: prompt.PartOptionsDirection,
			in:   "<Direction>\nStay cautious.\n</Direction>\n",
			want: "Stay cautious.",
		},
		{
			name: "history_empty",
			kind: prompt.PartHistoryEmpty,
			in:   "<ConversationHistory>\nNo Messages yet.\n</ConversationHistory>\n",
			want: "No Messages yet.",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := prompt.StripPartFraming(tc.kind, tc.in); got != tc.want {
				t.Fatalf("StripPartFraming(%q) = %q, want %q", tc.kind, got, tc.want)
			}
		})
	}
	withClose := prompt.StripPartFraming(prompt.PartObjectiveLore, "--- Iron Key ---\nThe iron key opens the cellar.\n</ObjectiveStarted>\n")
	withoutClose := prompt.StripPartFraming(prompt.PartObjectiveLore, "--- Iron Key ---\nThe iron key opens the cellar.")
	if withClose != withoutClose {
		t.Fatalf("PartObjectiveLore with/without close mismatch: %q != %q", withClose, withoutClose)
	}
}
