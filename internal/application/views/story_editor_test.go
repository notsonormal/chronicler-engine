package views_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestStoryEditorLinesPictureAndObjectiveForm(t *testing.T) {
	t.Parallel()

	w := world.World{
		WorldMeta: world.WorldMeta{
			Key:  "w1",
			Name: "Tower",
			Map: world.Map{
				ID:   "ow",
				Name: "OW",
				Regions: []world.Region{{
					ID:    "reg_north",
					Name:  "North Wing",
					Rooms: []world.Room{{ID: "yard", Name: "Yard"}},
				}},
			},
			Scenarios: []world.Scenario{{
				ID:         "sc1",
				Name:       "Arrival",
				Objectives: []ident.ObjectiveKey{"root"},
			}},
		},
		Lorebook: world.Lorebook{
			Entries: []world.LoreEntry{
				{Key: "iron_key", Name: "", Text: "Opens gate"},
				{Key: "old_map", Name: "Old Map", Text: "Shows paths"},
			},
		},
		Objectives: []world.Objective{
			{
				Key:       "root",
				Name:      "Enter Gate",
				Direction: "Pass the gate.",
				Place:     "reg_north",
				DoneBy:    "ev_cross_obj",
				DoneWhen:  "ShouldNotAppearInFindText",
				Material:  []ident.LoreKey{"iron_key"},
			},
			{
				Key:       "b1",
				Name:      "Check Shed",
				Direction: "Look inside.",
				DoneWhen:  "Found tool.",
				Needs:     []ident.ObjectiveKey{"root"},
			},
			{
				Key:       "b2a",
				Name:      "Climb Roof",
				Direction: "Reach roof.",
				DoneWhen:  "At top.",
				Needs:     []ident.ObjectiveKey{"root"},
			},
			{
				Key:       "b2b",
				Name:      "Ring Bell",
				Direction: "Sound alarm.",
				DoneWhen:  "Bell rings.",
				Needs:     []ident.ObjectiveKey{"b2a"},
			},
			{
				Key:       "join",
				Name:      "Escape",
				Direction: "Leave tower.",
				DoneWhen:  "Outside.",
				Needs:     []ident.ObjectiveKey{"b1", "b2b"},
			},
			{
				Key:       "l2_start",
				Name:      "Side Start",
				Direction: "Begin side.",
				DoneWhen:  "Started.",
			},
			{
				Key:       "l2_end",
				Name:      "Side End",
				Direction: "Finish side.",
				DoneWhen:  "Ended.",
				Needs:     []ident.ObjectiveKey{"l2_start"},
			},
			{
				Key:       "solo_one",
				Name:      "Solo One",
				Direction: "Alone.",
				DoneWhen:  "Done.",
			},
		},
		Triggers: []world.Trigger{
			{
				Key:         "ev_main",
				Objective:   "root",
				After:       storetest.IntPtr(2),
				RoomID:      "yard",
				CharacterID: "ann",
				Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
				Narration:   &world.TriggerNarration{Name: "Gate Watch", Direction: "Guard speaks."},
			},
			{
				Key:       "ev_empty_name",
				Objective: "root",
				After:     storetest.IntPtr(0),
				Narration: &world.TriggerNarration{Name: "", Direction: "Quiet wind."},
			},
			{
				Key:       "nudge_root",
				Objective: "root",
				Nudge:     "Hurry inside.",
				Every:     storetest.IntPtr(3),
			},
			{
				Key:       "nudge_zero",
				Objective: "b1",
				Nudge:     "Check corner.",
				Every:     storetest.IntPtr(0),
			},
			{
				Key:       "ev_cross_obj",
				Objective: "b1",
				Narration: &world.TriggerNarration{Name: "Cross Trigger", Direction: "Other obj event."},
			},
		},
	}

	details := []catalogue.WorldDetails{{
		World:      w,
		Characters: []world.Character{{WorldKey: "w1", ID: "ann", CardSheet: world.CardSheet{Name: "Ann"}}},
	}}

	selRoot := views.WorldsSelection{Kind: views.SelectObjective, WorldKey: "w1", Objective: "root"}
	ed := views.BuildWorldsPanel(details, nil, nil, &selRoot).Story
	if ed == nil || ed.Form == nil {
		t.Fatalf("expected StoryEditor and Form")
	}

	t.Run("lines", func(t *testing.T) {
		t.Parallel()
		if len(ed.Lines) != 3 {
			t.Fatalf("Lines len = %d, want 3", len(ed.Lines))
		}
		if ed.Lines[0].Title != "Enter Gate to Escape" || ed.Lines[1].Title != "Side Start to Side End" || ed.Lines[2].Title != "On its own" {
			t.Fatalf("line titles = %q, %q, %q", ed.Lines[0].Title, ed.Lines[1].Title, ed.Lines[2].Title)
		}

		steps0 := ed.Lines[0].Steps
		if steps0[0].Heading != "" || !steps0[0].Objective.Selected {
			t.Fatalf("root step = (%q, %+v)", steps0[0].Heading, steps0[0].Objective)
		}
		for _, part := range []string{"North Wing", "2 Events", "1 Nudge"} {
			if !strings.Contains(steps0[0].Objective.Facts, part) {
				t.Errorf("root Facts %q missing %q", steps0[0].Objective.Facts, part)
			}
		}
		if strings.Contains(steps0[0].Objective.FindText, "shouldnotappear") ||
			strings.Contains(steps0[0].Objective.FindText, "other obj event") ||
			!strings.Contains(steps0[0].Objective.FindText, "guard speaks.") {
			t.Fatalf("root FindText = %q", steps0[0].Objective.FindText)
		}
		if len(steps0[1].Branches) != 2 || steps0[1].Branches[0].Long || !steps0[1].Branches[1].Long {
			t.Fatalf("fork branches Long flags = %+v", steps0[1].Branches)
		}
		if !strings.HasPrefix(steps0[2].Heading, "Once ") || !strings.HasSuffix(steps0[2].Heading, " are over") {
			t.Fatalf("join Heading = %q", steps0[2].Heading)
		}
		if steps0[2].Objective.Selected || steps0[2].Objective.Facts != "" {
			t.Fatalf("join objective = (selected:%t, facts:%q)", steps0[2].Objective.Selected, steps0[2].Objective.Facts)
		}
	})

	t.Run("picture", func(t *testing.T) {
		t.Parallel()
		var rootBox views.StoryBox
		for _, b := range ed.Picture.Boxes {
			if b.Key == "root" {
				rootBox = b
			}
		}
		if rootBox.Events != 2 || rootBox.Nudges != 1 || !rootBox.Selected {
			t.Fatalf("rootBox = %+v", rootBox)
		}
		var nearCount, farCount int
		for _, l := range ed.Picture.Links {
			if l.Near {
				nearCount++
			} else {
				farCount++
			}
		}
		if nearCount == 0 || farCount == 0 {
			t.Fatalf("expected both near and far links, got near=%d far=%d", nearCount, farCount)
		}
	})

	t.Run("form_and_triggers", func(t *testing.T) {
		t.Parallel()
		form := ed.Form
		if !form.HasMap || form.NoPlace || form.EndsByStory {
			t.Fatalf("form flags = (HasMap:%t, NoPlace:%t, EndsByStory:%t)", form.HasMap, form.NoPlace, form.EndsByStory)
		}
		if form.Endings[0].Selected {
			t.Fatalf("Endings[0] should not be selected when DoneBy matches a trigger")
		}
		if len(form.Endings) != 4 {
			t.Fatalf("Endings = %+v, want 4", form.Endings)
		}
		var sawCrossSelected bool
		for _, opt := range form.Endings {
			if opt.Value == "ev_cross_obj" && opt.Selected {
				sawCrossSelected = true
			}
		}
		if !sawCrossSelected {
			t.Fatalf("expected ev_cross_obj selected in Endings: %+v", form.Endings)
		}
		if !form.Places[0].Options[0].Selected || form.Places[0].Options[1].Selected {
			t.Fatalf("place region selection = %+v", form.Places[0].Options)
		}
		if form.Material[0].Label != "Iron key" || form.MaterialOptions[0].Label != "Old Map" {
			t.Fatalf("material labels = %+v / %+v", form.Material, form.MaterialOptions)
		}
		if len(form.Triggers) != 3 {
			t.Fatalf("form.Triggers len = %d, want 3", len(form.Triggers))
		}
		if form.Triggers[0].Name != "Gate Watch" || form.Triggers[0].Text != "Guard speaks." ||
			!strings.Contains(form.Triggers[0].When, "After 2 Narrations") {
			t.Fatalf("Triggers[0] = %+v", form.Triggers[0])
		}
		if form.Triggers[1].Name != "Ev empty name" || strings.Contains(form.Triggers[1].When, "After") {
			t.Fatalf("Triggers[1] = %+v", form.Triggers[1])
		}
		if form.Triggers[2].Kind != "Nudge" || form.Triggers[2].Text != "Hurry inside." ||
			!strings.Contains(form.Triggers[2].When, "every 3 Narrations") {
			t.Fatalf("Triggers[2] = %+v", form.Triggers[2])
		}
	})

	t.Run("b1_fallback", func(t *testing.T) {
		t.Parallel()
		selB1 := views.WorldsSelection{Kind: views.SelectObjective, WorldKey: "w1", Objective: "b1"}
		b1Ed := views.BuildWorldsPanel(details, nil, nil, &selB1).Story
		if !strings.Contains(b1Ed.Lines[0].Steps[1].Branches[0].Steps[0].Objective.FindText, "found tool.") {
			t.Fatalf("expected DoneWhen in FindText when no ending trigger")
		}
		if !b1Ed.Form.NoPlace || !b1Ed.Form.Endings[0].Selected || !b1Ed.Form.EndsByStory {
			t.Fatalf("b1 form flags = %+v", b1Ed.Form)
		}
		if strings.Contains(b1Ed.Form.Triggers[0].When, "every") || b1Ed.Form.Triggers[1].Ends {
			t.Fatalf("b1 triggers = %+v", b1Ed.Form.Triggers)
		}
	})
}

func TestStoryEditorLineTitlesAndUnfinishedStates(t *testing.T) {
	t.Parallel()

	t.Run("line_title_variants", func(t *testing.T) {
		t.Parallel()

		oneLine := world.World{
			WorldMeta: world.WorldMeta{Key: "w"},
			Objectives: []world.Objective{
				{Key: "a", Name: "A", Direction: "D", DoneWhen: "W"},
				{Key: "b", Name: "B", Direction: "D", DoneWhen: "W", Needs: []ident.ObjectiveKey{"a"}},
			},
		}
		pOne := views.BuildWorldsPanel([]catalogue.WorldDetails{{World: oneLine}}, nil, nil,
			&views.WorldsSelection{Kind: views.SelectStory, WorldKey: "w"}).Story
		if len(pOne.Lines) != 1 || pOne.Lines[0].Title != "" {
			t.Fatalf("oneLine = %+v", pOne.Lines)
		}

		twoSinglesPlusLine := oneLine
		twoSinglesPlusLine.Objectives = append(twoSinglesPlusLine.Objectives,
			world.Objective{Key: "s1", Name: "S1", Direction: "D", DoneWhen: "W"},
			world.Objective{Key: "s2", Name: "S2", Direction: "D", DoneWhen: "W"},
		)
		pTwoSingles := views.BuildWorldsPanel([]catalogue.WorldDetails{{World: twoSinglesPlusLine}}, nil, nil,
			&views.WorldsSelection{Kind: views.SelectStory, WorldKey: "w"}).Story
		if len(pTwoSingles.Lines) != 2 || pTwoSingles.Lines[1].Title != "On their own" {
			t.Fatalf("twoSinglesPlusLine = %+v", pTwoSingles.Lines)
		}

		onlySingles := world.World{
			WorldMeta: world.WorldMeta{Key: "w"},
			Objectives: []world.Objective{
				{Key: "s1", Name: "S1", Direction: "D", DoneWhen: "W"},
				{Key: "s2", Name: "S2", Direction: "D", DoneWhen: "W"},
			},
		}
		pOnlySingles := views.BuildWorldsPanel([]catalogue.WorldDetails{{World: onlySingles}}, nil, nil,
			&views.WorldsSelection{Kind: views.SelectStory, WorldKey: "w"}).Story
		if len(pOnlySingles.Lines) != 1 || pOnlySingles.Lines[0].Title != "" {
			t.Fatalf("onlySingles = %+v", pOnlySingles.Lines)
		}
	})

	t.Run("unfinished_and_stale_done_by", func(t *testing.T) {
		t.Parallel()
		w := world.World{
			WorldMeta: world.WorldMeta{Key: "w"},
			Objectives: []world.Objective{
				{Key: "both_missing"},
				{Key: "no_dir", DoneWhen: "Done"},
				{Key: "no_end", Direction: "Do"},
				{Key: "complete", Direction: "Do", DoneBy: "ev_ok"},
				{Key: "stale_done_by", Direction: "Do", DoneBy: "ev_missing"},
			},
			Triggers: []world.Trigger{{Key: "ev_ok", Objective: "complete"}},
		}
		sel := views.WorldsSelection{Kind: views.SelectObjective, WorldKey: "w", Objective: "stale_done_by"}
		ed := views.BuildWorldsPanel([]catalogue.WorldDetails{{World: w}}, nil, nil, &sel).Story
		if ed.Form.HasMap || !ed.Form.EndsByStory {
			t.Fatalf("form = (HasMap:%t, EndsByStory:%t), want (false, true)", ed.Form.HasMap, ed.Form.EndsByStory)
		}
		got := make(map[string]string, len(ed.Picture.Boxes))
		for _, b := range ed.Picture.Boxes {
			got[b.Key] = b.Unfinished
		}
		want := map[string]string{
			"both_missing":  "needs its text and its ending",
			"no_dir":        "needs its text",
			"no_end":        "needs its ending",
			"complete":      "",
			"stale_done_by": "needs its ending",
		}
		for k, wMsg := range want {
			if got[k] != wMsg {
				t.Errorf("Unfinished[%s] = %q, want %q", k, got[k], wMsg)
			}
		}
	})
}

func TestNewObjectiveFormAndStoryEditNotes(t *testing.T) {
	t.Parallel()

	w := world.World{
		WorldMeta: world.WorldMeta{
			Key:  "w",
			Name: "Tower",
			Scenarios: []world.Scenario{
				{ID: "sc_with", Name: "Opening", Objectives: []ident.ObjectiveKey{"a", "b"}},
			},
		},
		Objectives: []world.Objective{
			{Key: "a", Name: "Alpha"},
			{Key: "b", Name: "Beta", Needs: []ident.ObjectiveKey{"a"}},
			{Key: "c", Name: "Gamma", Needs: []ident.ObjectiveKey{"a"}},
			{Key: "d", Name: "Delta", Needs: []ident.ObjectiveKey{"c"}},
		},
	}

	t.Run("build_new_objective_form", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name         string
			ref          ident.ObjectiveKey
			spot         string
			wantSelected bool
			wantParts    []string
			omitPart     string
		}{
			{
				name:         "no_dependents_selected",
				ref:          "d",
				spot:         views.SpotAfter,
				wantSelected: true,
				wantParts:    []string{"It opens when", "Delta"},
				omitPart:     "wait",
			},
			{
				name:         "one_dependent_unselected",
				ref:          "c",
				spot:         "",
				wantSelected: false,
				wantParts:    []string{"It opens when", "Gamma", "Delta", "waits for it"},
			},
			{
				name:         "two_dependents_selected",
				ref:          "a",
				spot:         views.SpotAfter,
				wantSelected: true,
				wantParts:    []string{"Beta", "Gamma", "wait for it"},
			},
		}
		for _, tc := range cases {
			form := views.BuildNewObjectiveForm(w, tc.ref, tc.spot)
			opt := form.Spots[0]
			if opt.Selected != tc.wantSelected {
				t.Errorf("%s Selected = %t, want %t", tc.name, opt.Selected, tc.wantSelected)
			}
			for _, part := range tc.wantParts {
				if !strings.Contains(opt.Description, part) {
					t.Errorf("%s Description %q missing %q", tc.name, opt.Description, part)
				}
			}
			if tc.omitPart != "" && strings.Contains(opt.Description, tc.omitPart) {
				t.Errorf("%s Description %q unexpectedly contains %q", tc.name, opt.Description, tc.omitPart)
			}
		}
	})

	t.Run("added_edited_deleted_notes", func(t *testing.T) {
		t.Parallel()
		plainAdded := views.AddedNote(w, "a", world.StoryChanges{})
		if !strings.Contains(plainAdded, "Alpha") || !strings.Contains(plainAdded, "is added") || strings.Contains(plainAdded, "waits for") {
			t.Errorf("AddedNote plain = %q", plainAdded)
		}
		fullAdded := views.AddedNote(w, "a", world.StoryChanges{
			Needs:     []ident.ObjectiveKey{"b"},
			Scenarios: []ident.ScenarioID{"sc_with"},
		})
		for _, part := range []string{"Alpha", "Beta", "waits for it", "Opening", "now starts with"} {
			if !strings.Contains(fullAdded, part) {
				t.Errorf("AddedNote full %q missing %q", fullAdded, part)
			}
		}

		noObjs := world.World{WorldMeta: world.WorldMeta{Key: "w", Scenarios: []world.Scenario{{ID: "sc", Name: "Opening"}}}}
		if got := views.EditedNote(noObjs, world.StoryChanges{Scenarios: []ident.ScenarioID{"sc"}}); got != "" {
			t.Errorf("EditedNote with 0 starting objectives = %q, want empty", got)
		}
		edited := views.EditedNote(w, world.StoryChanges{Needs: []ident.ObjectiveKey{"b", "a"}})
		for _, part := range []string{"Beta", "Alpha", "waits for nothing"} {
			if !strings.Contains(edited, part) {
				t.Errorf("EditedNote %q missing %q", edited, part)
			}
		}

		plainDel := views.DeletedNote(w, world.Objective{Key: "x", Name: "X"}, world.StoryChanges{})
		if !strings.Contains(plainDel, "X") || !strings.Contains(plainDel, "is deleted") || strings.Contains(plainDel, "and so is") {
			t.Errorf("DeletedNote plain = %q", plainDel)
		}
		trigDel := views.DeletedNote(w, world.Objective{Key: "x", Name: "X"}, world.StoryChanges{
			Triggers: []world.Trigger{{Key: "t1", Narration: &world.TriggerNarration{Name: "Boom"}}},
			Needs:    []ident.ObjectiveKey{"a"},
		})
		for _, part := range []string{"X", "Boom", "Alpha", "waits for nothing"} {
			if !strings.Contains(trigDel, part) {
				t.Errorf("DeletedNote with trigger %q missing %q", trigDel, part)
			}
		}
	})

	t.Run("undone_note", func(t *testing.T) {
		t.Parallel()
		base := world.World{Objectives: []world.Objective{{Key: "a", Name: "Alpha", Direction: "One"}}}
		added := world.World{Objectives: []world.Objective{{Key: "a", Name: "Alpha", Direction: "One"}, {Key: "b", Name: "Beta"}}}
		modified := world.World{Objectives: []world.Objective{{Key: "a", Name: "Alpha", Direction: "Two"}}}

		cases := []struct {
			name           string
			edited, rest   world.World
			wantSubstrings []string
		}{
			{"back", base, added, []string{"Undone:", "Beta", "is back"}},
			{"gone", added, base, []string{"Undone:", "Beta", "is gone again"}},
			{"changed", modified, base, []string{"Undone:", "Alpha", "as it was"}},
			{"outside", base, base, []string{"Undone:", "outside the Objectives"}},
		}
		for _, tc := range cases {
			got := views.UndoneNote(tc.edited, tc.rest)
			for _, sub := range tc.wantSubstrings {
				if !strings.Contains(got, sub) {
					t.Errorf("UndoneNote(%s) = %q, missing %q", tc.name, got, sub)
				}
			}
		}
	})
}
