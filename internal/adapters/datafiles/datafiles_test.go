package datafiles_test

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestLoadsTheShippedData(t *testing.T) {
	t.Parallel()
	data, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Worlds) != 3 || len(data.Presets) != 9 || len(data.Personas) != 4 {
		t.Fatalf("worlds %d, presets %d, personas %d", len(data.Worlds), len(data.Presets), len(data.Personas))
	}
	deathFlag := data.Worlds[0]
	chars := 0
	for _, c := range data.Characters {
		if c.WorldKey == deathFlag.Key {
			chars++
		}
	}
	if deathFlag.Key != "death_flag" || chars != 8 {
		t.Fatalf("first world %q with %d characters", deathFlag.Key, chars)
	}
	if deathFlag.NarratorMode != world.ModeNovel || deathFlag.Perspective != world.PerspectiveSecond || deathFlag.Tense != world.TensePast {
		t.Fatalf("defaults not filled: %+v", deathFlag)
	}
	if _, ok := deathFlag.Map.Room("dungeon"); !ok {
		t.Fatal("the dungeon Room is missing from the map")
	}
	scenario, ok := deathFlag.DefaultScenario()
	if !ok || scenario.ID != "dungeon" || len(scenario.Characters) != 1 {
		t.Fatalf("scenario: %+v", scenario)
	}
}

func TestEveryShippedTriggerPassesTheChecksOfASave(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, w := range shipped.Worlds {
		for _, tr := range w.Triggers {
			if err := world.ValidateTriggerFields(tr); err != nil {
				t.Errorf("World %s, Trigger %s: %v", w.Key, tr.Key, err)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("the shipped Worlds hold no Trigger")
	}
}

func TestLoadShippedLoadsAllSections(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	if len(shipped.Worlds) != 3 || len(shipped.Characters) != 25 || len(shipped.Personas) != 4 || len(shipped.Presets) != 9 {
		t.Fatalf("worlds=%d chars=%d personas=%d presets=%d",
			len(shipped.Worlds), len(shipped.Characters), len(shipped.Personas), len(shipped.Presets))
	}
	if shipped.DefaultSettings.TextCheck.Mode != settings.TextCheckDisabled {
		t.Fatalf("TextCheck.Mode = %q, want %q", shipped.DefaultSettings.TextCheck.Mode, settings.TextCheckDisabled)
	}
	if len(shipped.DefaultSettings.ModeDefaults) != 2 {
		t.Fatalf("ModeDefaults len = %d, want 2", len(shipped.DefaultSettings.ModeDefaults))
	}
	var pkGirl world.World
	for _, w := range shipped.Worlds {
		if w.Key == "the_pk_girl" {
			pkGirl = w
		}
		if len(w.Characters) != 0 {
			t.Fatalf("world %q kept inline Characters; expected them only in shipped.Characters", w.Key)
		}
	}
	if len(pkGirl.Triggers) == 0 || len(pkGirl.Lorebook.Entries) == 0 || len(pkGirl.Objectives) == 0 {
		t.Fatalf("the_pk_girl missing sections: triggers=%d lore=%d objectives=%d",
			len(pkGirl.Triggers), len(pkGirl.Lorebook.Entries), len(pkGirl.Objectives))
	}
	event := slices.IndexFunc(pkGirl.Triggers, func(tr world.Trigger) bool { return tr.Narration != nil })
	if event < 0 || pkGirl.Triggers[event].Narration.Direction == "" {
		t.Fatalf("expected trigger narration_prompt to map to Direction: %+v", pkGirl.Triggers)
	}
	// An unknown field is dropped in silence, so the new ones are read by name.
	second := pkGirl.Objectives[1]
	if second.Key != "the_helicopter" || !slices.Equal(second.Needs, []ident.ObjectiveKey{"an_evening_at_the_mall"}) {
		t.Errorf("second Objective = %+v", second)
	}
	var starts []ident.ObjectiveKey
	for _, s := range pkGirl.Scenarios {
		starts = append(starts, s.Objectives...)
	}
	want := []ident.ObjectiveKey{"an_evening_at_the_mall", "ethan_and_rosa", "the_plaza", "where_is_the_base"}
	if !slices.Equal(starts, want) {
		t.Errorf("Objectives of the Scenarios = %v, want %v", starts, want)
	}
	for _, s := range pkGirl.Scenarios {
		if strings.TrimSpace(s.StartPremise) == "" {
			t.Errorf("Scenario %q has empty StartPremise", s.ID)
		}
	}
	if strings.Contains(pkGirl.Objectives[0].Direction, "golden-haired girl") {
		t.Errorf("Chapter 1 Objective still contains moved name-boundary sentence: %q", pkGirl.Objectives[0].Direction)
	}
}

func TestLoadsNudgeAndEveryOfATrigger(t *testing.T) {
	t.Parallel()
	fsys := fstest.MapFS{
		"worlds/a/world.json":     {Data: []byte(`{"id":"a","name":"A"}`)},
		"worlds/a/triggers.json":  {Data: []byte(`[{"key":"t","nudge":"Mention the bell.","every":3}]`)},
		"settings.json":           {Data: []byte(`{}`)},
		"prompt_presets/x/p.json": {Data: []byte(`{"id":"p","name":"P","preset_type":"System"}`)},
	}
	shipped, err := datafiles.LoadShipped(fsys)
	if err != nil {
		t.Fatal(err)
	}
	tr := shipped.Worlds[0].Triggers[0]
	if tr.Nudge != "Mention the bell." || tr.Every == nil || *tr.Every != 3 {
		t.Errorf("trigger = %+v, want Nudge and Every=3", tr)
	}
}

// A misspelled field in a shipped file is dropped in silence, so its settings are asserted by value.
func TestLoadsTheSettingsAndThePresetOfTheObjectiveCheck(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction} {
		if got := shipped.DefaultSettings.ModeDefaults[mode].ObjectiveCheck; got != "objective_check_default" {
			t.Errorf("%s: Objective check preset = %q", mode, got)
		}
	}
	agent := settings.Agent{Name: "objective_check", AgentType: "objective_check", Enabled: true}
	if !slices.Contains(shipped.DefaultSettings.Agents, agent) {
		t.Errorf("Agents = %+v, want %+v", shipped.DefaultSettings.Agents, agent)
	}
	i := slices.IndexFunc(shipped.Presets, func(p preset.Preset) bool { return p.ID == "objective_check_default" })
	if i < 0 {
		t.Fatalf("no shipped Objective check preset")
	}
	p := shipped.Presets[i]
	both := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
	if p.Type != preset.ObjectiveCheck || p.Name != "Default" || !slices.Equal(p.AllowedModes, both) || !p.IsDefault ||
		p.Role == "" || !strings.Contains(p.Instructions, "<ObjectiveCheck>") || p.WritingStyle == "" ||
		!strings.Contains(p.OutputFormat, `"done"`) {
		t.Errorf("preset = %+v", p)
	}

	withSlot := fstest.MapFS{
		"worlds/a/world.json":     {Data: []byte(`{"id":"a","name":"A"}`)},
		"settings.json":           {Data: []byte(`{"objective_check_connection_id":"checker"}`)},
		"prompt_presets/x/p.json": {Data: []byte(`{"id":"p","name":"P","preset_type":"System"}`)},
	}
	shipped, err = datafiles.LoadShipped(withSlot)
	if err != nil {
		t.Fatal(err)
	}
	if got := shipped.DefaultSettings.Slots.ObjectiveCheck; got != "checker" {
		t.Errorf("Objective check slot = %q, want checker", got)
	}
}

func TestShippedQuantifierPresetForbidsGuessingStrangers(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range shipped.Presets {
		if p.Type != preset.Quantifier {
			continue
		}
		for _, required := range []string{
			"<PreviousCharactersPresent>", "<AvailableCharacterIds>",
			"an unnamed stranger has no id", `"characters_present": []`,
		} {
			if !strings.Contains(p.Instructions, required) {
				t.Errorf("%s instructions must carry %q", p.ID, required)
			}
		}
		return
	}
	t.Fatal("no shipped Quantifier preset found")
}

// No shipped World has material yet.
func TestLoadShippedReadsTheMaterialOfAnObjective(t *testing.T) {
	t.Parallel()
	fsys := fstest.MapFS{
		"worlds/a/world.json":      {Data: []byte(`{"id":"a","name":"A"}`)},
		"worlds/a/objectives.json": {Data: []byte(`[{"key":"o","direction":"D.","material":["note"]}]`)},
		"settings.json":            {Data: []byte(`{}`)},
		"prompt_presets/x.txt":     {Data: []byte(``)},
	}
	shipped, err := datafiles.LoadShipped(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if got := shipped.Worlds[0].Objectives[0].Material; !slices.Equal(got, []ident.LoreKey{"note"}) {
		t.Errorf("material = %v", got)
	}
}

func TestAWorldWhoseIDIsNotItsFolderIsRefused(t *testing.T) {
	t.Parallel()
	fsys := fstest.MapFS{
		"worlds/a/world.json": {Data: []byte(`{"id":"b","name":"B"}`)},
		"settings.json":       {Data: []byte(`{}`)},
	}
	if _, err := datafiles.LoadShipped(fsys); err == nil {
		t.Fatal("want an error")
	}
}

func TestAMissingFolderIsEmpty(t *testing.T) {
	t.Parallel()
	fsys := fstest.MapFS{
		"worlds/a/world.json":     {Data: []byte(`{"id":"a","name":"A","characters_dir":"nowhere"}`)},
		"prompt_presets/x/p.json": {Data: []byte(`{"id":"p","name":"P","preset_type":"System"}`)},
		"settings.json":           {Data: []byte(`{"connections":[{"id":"c"}],"narration_connection_id":"c","quantifier_connection_id":"c"}`)},
	}
	data, err := datafiles.LoadShipped(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Characters) != 0 || len(data.Personas) != 0 {
		t.Fatalf("%+v", data)
	}
}

const movedTwistLine = "Proactively introduce new challenges, dangers, conflicts, twists, or events that fit the narrative's causality."

func TestShippedWorldsParseStoryFrameAndWritingStyle(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	byKey := map[string]world.World{}
	for _, w := range shipped.Worlds {
		byKey[string(w.Key)] = w
	}
	for _, key := range []string{"death_flag", "redmist_estate"} {
		w := byKey[key]
		if w.StoryFrame != movedTwistLine || w.WritingStyle != "" {
			t.Errorf("%s = (%q, %q), want the shipped Story frame and no Writing style", key, w.StoryFrame, w.WritingStyle)
		}
	}
	if pk := byKey["the_pk_girl"]; !strings.Contains(pk.StoryFrame, "R.O.S.A.") || pk.WritingStyle != "" {
		t.Errorf("the_pk_girl = (%q, %q), want its own Story frame and no Writing style", pk.StoryFrame, pk.WritingStyle)
	}
}

func TestShippedPresetsCarryTheKnowledgeBoundaryRule(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	vars := preset.NewVars("Julian")
	var count int
	for _, p := range shipped.Presets {
		if p.Type != preset.Options && p.Type != preset.Impersonate {
			continue
		}
		count++
		instructions := vars.Render(p.Instructions)
		for _, required := range []string{
			"narrator reference only", "Persona card", "established relationships with Julian",
			"unintroduced people", "unseen places", "unrevealed facts",
		} {
			if !strings.Contains(instructions, required) {
				t.Errorf("%s instructions must carry %q:\n%s", p.ID, required, instructions)
			}
		}
		for _, tag := range []string{"<WorldLore>", "<LoadedLore>", "<GameState>", "<Objective>"} {
			if strings.Contains(instructions, tag) {
				t.Errorf("%s instructions name the tag %q:\n%s", p.ID, tag, instructions)
			}
		}
		if strings.Contains(instructions, "Do not act on information") {
			t.Errorf("%s instructions duplicate the old knowledge-boundary bullet:\n%s", p.ID, instructions)
		}
	}
	if count == 0 {
		t.Fatal("no shipped Options or Impersonate presets found")
	}
}

func TestShippedPresetsRenderStoryFrameAndWritingStyle(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	var redmist world.World
	for _, w := range shipped.Worlds {
		if w.Key == "redmist_estate" {
			redmist = w
		}
	}
	if redmist.StoryFrame == "" {
		t.Fatal("redmist_estate lacks its Story frame")
	}
	const worldStyle = "Slow, heavy sentences full of dread."

	base := preset.NewVars("Julian")
	base.NarrativePerspective = "second"
	base.NarrativeTense = "present"
	blank := base
	blank.StoryFrame, blank.WritingStyle = "   \n\t ", "  "
	filled := base
	filled.StoryFrame, filled.WritingStyle = redmist.StoryFrame, worldStyle

	var count int
	for _, p := range shipped.Presets {
		if p.Type == preset.Quantifier {
			continue
		}
		count++
		if p.Type == preset.System {
			if strings.Contains(p.Instructions, "Proactively introduce new challenges") {
				t.Errorf("%s still hardcodes the moved twist line", p.ID)
			}
			if strings.Contains(p.OutputFormat, "subverted turns of phrase") {
				t.Errorf("%s still hardcodes the moved voice line", p.ID)
			}
		}

		for _, tc := range []struct {
			label string
			vars  preset.Vars
		}{{"empty", base}, {"whitespace", blank}} {
			instructions := tc.vars.Render(p.Instructions)
			writingStyle := tc.vars.Render(p.WritingStyle)
			if strings.Contains(instructions, "<StoryFrame>") ||
				strings.Contains(instructions, preset.StoryFrameLeadIn) ||
				strings.Contains(instructions, "{{story_frame}}") {
				t.Errorf("%s (%s) instructions keep a Story frame marker:\n%s", p.ID, tc.label, instructions)
			}
			if strings.Contains(instructions, "\n    -\n") || strings.Contains(instructions, "\n-\n") {
				t.Errorf("%s (%s) instructions leave a dangling bullet:\n%s", p.ID, tc.label, instructions)
			}
			if strings.Contains(instructions, "\n\n\n") {
				t.Errorf("%s (%s) instructions leave a triple blank line:\n%s", p.ID, tc.label, instructions)
			}
			if strings.Contains(writingStyle, "<WorldWritingStyle>") ||
				strings.Contains(writingStyle, "{{writing_style}}") ||
				strings.HasSuffix(writingStyle, "\n\n") {
				t.Errorf("%s (%s) writing style leaves a tag or trailing blank line:\n%q", p.ID, tc.label, writingStyle)
			}
		}

		instructions := filled.Render(p.Instructions)
		wantFrame := preset.StoryFrameLeadIn + "\n<StoryFrame>\n" + redmist.StoryFrame + "\n</StoryFrame>"
		if !strings.Contains(instructions, wantFrame) {
			t.Errorf("%s instructions lack Redmist Story frame:\n%s", p.ID, instructions)
		}
		writingStyle := filled.Render(p.WritingStyle)
		wantStyle := "<WorldWritingStyle>\n" + worldStyle + "\n</WorldWritingStyle>"
		// The Objective check judges what happened, so it does not read how the prose must sound.
		if got, want := strings.Contains(writingStyle, wantStyle), p.Type != preset.ObjectiveCheck; got != want {
			t.Errorf("%s writing style holds the World's Writing style = %v, want %v:\n%s", p.ID, got, want, writingStyle)
		}

		if p.Type == preset.System {
			tensePos := strings.Index(writingStyle, "tense narrative prose.")
			plainPos := strings.Index(writingStyle, "The narrator is plain")
			worldPos := strings.Index(writingStyle, "<WorldWritingStyle>")
			if tensePos < 0 || plainPos < tensePos || worldPos < plainPos {
				t.Errorf("%s must place the World's Writing style after the plain narrator that it overrides:\n%s", p.ID, writingStyle)
			}
		}
	}
	if count != 8 {
		t.Fatalf("checked %d shipped system, impersonate, options, and Objective check presets, want 8", count)
	}
}

func TestTheShippedQuantifierPresetNamesTheRoadAsTheRulesDo(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range shipped.Presets {
		if p.Type == preset.Quantifier && strings.Contains(p.AssembledText(nil, nil), `"`+story.OnTheRoad().Name+`"`) {
			return
		}
	}
	t.Errorf("no shipped Quantifier preset holds %q", story.OnTheRoad().Name)
}
