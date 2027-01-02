package datafiles_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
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
	if len(data.Worlds) != 3 || len(data.Presets) != 10 || len(data.Personas) != 4 {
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

func TestEveryShippedWorldSystemPresetExistsIsSystemAndAllowsItsMode(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[ident.PresetID]preset.Preset, len(shipped.Presets))
	for _, p := range shipped.Presets {
		byID[p.ID] = p
	}
	named := 0
	for _, w := range shipped.Worlds {
		if w.SystemPreset == "" {
			continue
		}
		named++
		p, ok := byID[w.SystemPreset]
		if !ok {
			t.Errorf("World %s names System preset %q, which shipped data does not hold", w.Key, w.SystemPreset)
			continue
		}
		if err := p.CheckSlot(preset.System, w.NarratorMode); err != nil {
			t.Errorf("World %s System preset %q: %v", w.Key, w.SystemPreset, err)
		}
	}
	if named == 0 {
		t.Fatal("no shipped World names a System preset")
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
	if len(shipped.Worlds) != 3 || len(shipped.Characters) != 21 || len(shipped.Personas) != 4 || len(shipped.Presets) != 10 {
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
		if !world.IsValidCardKey(string(w.Key)) {
			t.Errorf("shipped world key %q is not a valid URL-safe key", w.Key)
		}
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
	second := pkGirl.Objectives[1]
	if second.Key != "the_helicopter" || !slices.Equal(second.Needs, []ident.ObjectiveKey{"an_evening_at_the_mall"}) {
		t.Errorf("second Objective = %+v", second)
	}
	var starts []ident.ObjectiveKey
	for _, s := range pkGirl.Scenarios {
		starts = append(starts, s.Objectives...)
	}
	want := []ident.ObjectiveKey{"an_evening_at_the_mall", "a_name_at_breakfast", "where_is_the_base"}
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

func loadPKGirl(t *testing.T) world.World {
	t.Helper()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(shipped.Worlds, func(w world.World) bool { return w.Key == "the_pk_girl" })
	if i < 0 {
		t.Fatal("the_pk_girl not loaded")
	}
	return shipped.Worlds[i]
}

func TestASavedGameOnTheSecondDaySkipsTheTalkObjectivesThatItWentPast(t *testing.T) {
	t.Parallel()
	objectives := loadPKGirl(t).Objectives
	at := ident.MessageID(0)
	progress := story.ObjectiveProgress{
		"monikas_house":   {Status: story.ObjectiveDone},
		"ethan_and_rosa":  {Status: story.ObjectiveCurrent, StartedAt: &at},
		"the_plaza":       {Status: story.ObjectiveCurrent, StartedAt: &at},
		"home_for_dinner": {Status: story.ObjectiveWaiting},
	}
	progress.Join(objectives)
	for key, want := range map[ident.ObjectiveKey]story.ObjectiveStatus{
		"a_name_at_breakfast": story.ObjectiveSkipped,
		"word_of_a_silo":      story.ObjectiveSkipped,
		"ethan_and_rosa":      story.ObjectiveCurrent,
		"the_plaza":           story.ObjectiveCurrent,
		"home_for_dinner":     story.ObjectiveWaiting,
	} {
		if got := progress[key].Status; got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestThePKGirlPlaysTheCardBeforeTheDrunksWithoutAnEarlierMeeting(t *testing.T) {
	t.Parallel()
	w := loadPKGirl(t)
	state := story.SwipeState{
		CurrentRoomID: "east_plaza",
		Objectives:    story.StartingObjectives(w.Objectives, []ident.ObjectiveKey{"the_plaza"}),
	}
	var fired []ident.TriggerKey
	for i := range 2 {
		out, err := rules.Apply(rules.KindNarration, state, rules.Keeping(state), nil, "", w,
			world.Persona{CardSheet: world.CardSheet{Name: "Jake"}}, w.Perspective, w.Tense,
			story.NudgesNormal, story.EventsNormal,
			ident.MessageID(i+1), 0)
		if err != nil {
			t.Fatal(err)
		}
		state = out.State
		if out.Fired != nil {
			fired = append(fired, out.Fired.TriggerKey)
			rules.MarkEventFired(&state, out.Fired)
		}
	}
	want := []ident.TriggerKey{"card_in_the_crowd", "saffy_and_the_drunks"}
	if !slices.Equal(fired, want) {
		t.Errorf("fired = %v, want %v", fired, want)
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
		"settings.json":           {Data: []byte(`{}`)},
		"connections.json":        {Data: []byte(`{"connections":[{"id":"c","name":"C","provider":"mock","model":"m"},{"id":"checker","name":"Checker","provider":"mock","model":"m"}],"narration_connection_id":"c","quantifier_connection_id":"c","objective_check_connection_id":"checker"}`)},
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
			"one of the tags in <AvailableCharacterIds>", "New people have no id", `"characters_present": []`,
		} {
			if !strings.Contains(p.Instructions, required) {
				t.Errorf("%s instructions must carry %q", p.ID, required)
			}
		}
		return
	}
	t.Fatal("no shipped Quantifier preset found")
}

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
		"settings.json":           {Data: []byte(`{}`)},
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
			"narrator reference only", "what <StartPremise> says Julian knows", "Persona card", "established relationships with Julian",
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
		if got, want := strings.Contains(instructions, wantFrame), p.Type != preset.Options && p.Type != preset.Impersonate; got != want {
			t.Errorf("%s instructions hold Redmist Story frame = %v, want %v:\n%s", p.ID, got, want, instructions)
		}
		writingStyle := filled.Render(p.WritingStyle)
		wantStyle := "<WorldWritingStyle>\n" + worldStyle + "\n</WorldWritingStyle>"
		if got, want := strings.Contains(writingStyle, wantStyle), p.Type != preset.ObjectiveCheck; got != want {
			t.Errorf("%s writing style holds the World's Writing style = %v, want %v:\n%s", p.ID, got, want, writingStyle)
		}

		if p.Type == preset.System {
			tensePos := strings.Index(writingStyle, " tense")
			plainPos := strings.Index(writingStyle, "The narrator is plain")
			worldPos := strings.Index(writingStyle, "<WorldWritingStyle>")
			if tensePos < 0 || plainPos < tensePos || worldPos < plainPos {
				t.Errorf("%s must place the World's Writing style after the plain narrator that it overrides:\n%s", p.ID, writingStyle)
			}
		}
	}
	if count != 9 {
		t.Fatalf("checked %d shipped system, impersonate, options, and Objective check presets, want 9", count)
	}
}

func TestTheShippedQuantifierPresetNamesTheRoadAsTheRulesDo(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range shipped.Presets {
		if p.Type == preset.Quantifier && strings.Contains(p.AssembledText(nil), `"`+story.OnTheRoad().Name+`"`) {
			return
		}
	}
	t.Errorf("no shipped Quantifier preset holds %q", story.OnTheRoad().Name)
}

func writeTestDataFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadShippedDirsMergesWorldsWithoutExtraSettingsOrPresets(t *testing.T) {
	t.Parallel()
	dirA := t.TempDir()
	dirB := t.TempDir()

	writeTestDataFile(t, dirA, "worlds/alpha/world.json", `{"id":"alpha","name":"Alpha"}`)
	writeTestDataFile(t, dirA, "personas/traveler.json", `{"name":"Traveler"}`)
	writeTestDataFile(t, dirA, "prompt_presets/system/sys.json", `{"id":"sys_default","name":"Default","preset_type":"System","allowed_modes":["novel"]}`)
	writeTestDataFile(t, dirA, "connections.json", `{"connections":[{"id":"c","name":"C","provider":"mock","model":"m"}],"narration_connection_id":"c","quantifier_connection_id":"c"}`)

	writeTestDataFile(t, dirB, "worlds/beta/world.json", `{"id":"beta","name":"Beta","characters_dir":"beta"}`)
	writeTestDataFile(t, dirB, "characters/beta/warden.json", `{"id":"warden","name":"Warden"}`)
	writeTestDataFile(t, dirB, "personas/beta/scout.json", `{"name":"Scout"}`)

	shipped, err := datafiles.LoadShippedDirs([]string{dirA, dirB})
	if err != nil {
		t.Fatalf("LoadShippedDirs: %v", err)
	}
	if len(shipped.Worlds) != 2 || shipped.Worlds[0].Key != "alpha" || shipped.Worlds[1].Key != "beta" {
		t.Fatalf("worlds = %+v", shipped.Worlds)
	}
	if len(shipped.Characters) != 1 || shipped.Characters[0].ID != "warden" || shipped.Characters[0].WorldKey != "beta" {
		t.Fatalf("characters = %+v", shipped.Characters)
	}
	if len(shipped.Personas) != 2 {
		t.Fatalf("personas = %+v", shipped.Personas)
	}
	if len(shipped.Presets) != 1 || shipped.Presets[0].ID != "sys_default" {
		t.Fatalf("presets = %+v", shipped.Presets)
	}
	if len(shipped.DefaultSettings.Connections) != 1 {
		t.Fatalf("settings = %+v", shipped.DefaultSettings)
	}
}

func TestLoadShippedDirsRejectsDuplicatesNamingBothPaths(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		prep func(t *testing.T, dirA, dirB string) (wantA, wantB string)
	}{
		{
			name: "duplicate_world",
			prep: func(t *testing.T, dirA, dirB string) (string, string) {
				writeTestDataFile(t, dirA, "worlds/shared/world.json", `{"id":"shared","name":"A"}`)
				writeTestDataFile(t, dirB, "worlds/shared/world.json", `{"id":"shared","name":"B"}`)
				return filepath.Join(dirA, "worlds", "shared"), filepath.Join(dirB, "worlds", "shared")
			},
		},
		{
			name: "duplicate_persona",
			prep: func(t *testing.T, dirA, dirB string) (string, string) {
				writeTestDataFile(t, dirA, "worlds/alpha/world.json", `{"id":"alpha","name":"Alpha"}`)
				writeTestDataFile(t, dirB, "worlds/beta/world.json", `{"id":"beta","name":"Beta"}`)
				writeTestDataFile(t, dirA, "personas/hero.json", `{"name":"Hero A"}`)
				writeTestDataFile(t, dirB, "personas/beta/hero.json", `{"name":"Hero B"}`)
				return filepath.Join(dirA, "personas", "hero.json"), filepath.Join(dirB, "personas", "beta", "hero.json")
			},
		},
		{
			name: "duplicate_preset",
			prep: func(t *testing.T, dirA, dirB string) (string, string) {
				writeTestDataFile(t, dirA, "prompt_presets/system/a.json", `{"id":"dup_preset","name":"A","preset_type":"System"}`)
				writeTestDataFile(t, dirB, "prompt_presets/system/b.json", `{"id":"dup_preset","name":"B","preset_type":"System"}`)
				return filepath.Join(dirA, "prompt_presets", "system", "a.json"), filepath.Join(dirB, "prompt_presets", "system", "b.json")
			},
		},
		{
			name: "duplicate_settings",
			prep: func(t *testing.T, dirA, dirB string) (string, string) {
				writeTestDataFile(t, dirA, "settings.json", `{}`)
				writeTestDataFile(t, dirB, "settings.json", `{}`)
				return filepath.Join(dirA, "settings.json"), filepath.Join(dirB, "settings.json")
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dirA := t.TempDir()
			dirB := t.TempDir()
			wantA, wantB := tc.prep(t, dirA, dirB)
			_, err := datafiles.LoadShippedDirs([]string{dirA, dirB})
			if err == nil {
				t.Fatal("expected duplicate error, got nil")
			}
			msg := err.Error()
			if !strings.Contains(msg, wantA) || !strings.Contains(msg, wantB) {
				t.Fatalf("error %q must name both %q and %q", msg, wantA, wantB)
			}
		})
	}
}

func TestLoadShippedDirsRejectsMissingOrNonDirectoryPath(t *testing.T) {
	t.Parallel()
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	if _, err := datafiles.LoadShippedDirs([]string{missing}); err == nil || !strings.Contains(err.Error(), missing) {
		t.Fatalf("missing folder error = %v, want path %q", err, missing)
	}
	filePath := filepath.Join(t.TempDir(), "not-a-dir.txt")
	if err := os.WriteFile(filePath, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := datafiles.LoadShippedDirs([]string{filePath}); err == nil || !strings.Contains(err.Error(), filePath) {
		t.Fatalf("file path error = %v, want path %q", err, filePath)
	}
}

func TestLoadsHiddenPlacesAndObjectivePlace(t *testing.T) {
	t.Parallel()
	fsys := fstest.MapFS{
		"worlds/a/world.json": {Data: []byte(`{"id":"a","name":"A","map_file":"map.json"}`)},
		"worlds/a/map.json": {Data: []byte(`{"overworld":{"id":"m","name":"M","regions":[
			{"id":"r","name":"R","hidden":true,"travel_room":"a","travel_directions":{"s":"west"},"rooms":[
				{"id":"a","name":"A","description":"A.","exits":{}},
				{"id":"b","name":"B","description":"B.","exits":{},"hidden":true}
			]}
		]}}`)},
		"worlds/a/objectives.json": {Data: []byte(`[{"key":"o","direction":"D.","place":"r","shows":["a"]}]`)},
		"settings.json":            {Data: []byte(`{}`)},
		"prompt_presets/x/p.json":  {Data: []byte(`{"id":"p","name":"P","preset_type":"System"}`)},
	}
	shipped, err := datafiles.LoadShipped(fsys)
	if err != nil {
		t.Fatal(err)
	}
	region := shipped.Worlds[0].Map.Regions[0]
	if !region.Hidden || !region.Rooms[1].Hidden || region.Rooms[0].Hidden {
		t.Fatalf("region = %+v", region)
	}
	if region.TravelRoom != "a" || region.TravelDirections["s"] != "west" {
		t.Fatalf("region = %+v", region)
	}
	if got := shipped.Worlds[0].Objectives[0]; got.Place != "r" || !slices.Equal(got.Shows, []ident.RoomID{"a"}) {
		t.Fatalf("Objective = %+v", got)
	}
}

func TestShippedPlacesAndTravelRoomsExistAndRegionsShareNoIdWithRooms(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range shipped.Worlds {
		regions := map[string]bool{}
		rooms := map[string]bool{}
		for _, r := range w.Map.Regions {
			regions[string(r.ID)] = true
			for _, rm := range r.Rooms {
				rooms[string(rm.ID)] = true
			}
		}
		for id := range rooms {
			if regions[id] {
				t.Errorf("World %s names both a Region and a Room %q", w.Key, id)
			}
		}
		for _, r := range w.Map.Regions {
			if r.TravelRoom != "" && !rooms[string(r.TravelRoom)] {
				t.Errorf("World %s Region %s travel Room %q does not exist", w.Key, r.ID, r.TravelRoom)
			}
			for to := range r.TravelDirections {
				if !regions[string(to)] {
					t.Errorf("World %s Region %s has a direction to %q, which is not a Region", w.Key, r.ID, to)
				}
			}
		}
		for _, o := range w.Objectives {
			if o.Place != "" && !regions[o.Place] && !rooms[o.Place] {
				t.Errorf("World %s Objective %s place %q is not a Room or Region", w.Key, o.Key, o.Place)
			}
			for _, id := range o.Shows {
				if !rooms[string(id)] {
					t.Errorf("World %s Objective %s shows %q, which is not a Room", w.Key, o.Key, id)
				}
			}
		}
	}
}

func TestThePKGirlHidesPlacesAndNamesThePlacesOfItsObjectives(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	pk := loadPKGirl(t)
	for _, r := range pk.Map.Regions {
		wantRegionHidden := r.ID != "majesty_mall"
		if r.Hidden != wantRegionHidden {
			t.Errorf("Region %s hidden = %v, want %v", r.ID, r.Hidden, wantRegionHidden)
		}
		for _, rm := range r.Rooms {
			wantRoomHidden := rm.ID == "womens_clothing" || rm.ID == "game_center" || rm.ID == "front_entrance"
			if rm.Hidden != wantRoomHidden {
				t.Errorf("Room %s hidden = %v, want %v", rm.ID, rm.Hidden, wantRoomHidden)
			}
		}
	}
	wantPlaces := map[ident.ObjectiveKey]string{
		"the_helicopter": "mall_front", "the_chase": "langston_bridge",
		"away_from_the_grey_building": "monikas_house", "ethan_and_rosa": "ethans_building",
		"word_of_a_silo": "monikas_house", "the_plaza": "plaza_district",
		"home_for_dinner": "monikas_house", "the_empty_chair": "ethans_building",
		"where_is_the_base": "plaza_district",
		"the_valley_road":   "wautomec_valley", "the_roof": "top_of_the_silo",
	}
	for _, o := range pk.Objectives {
		if o.Place != wantPlaces[o.Key] {
			t.Errorf("Objective %s place = %q, want %q", o.Key, o.Place, wantPlaces[o.Key])
		}
		delete(wantPlaces, o.Key)
	}
	if len(wantPlaces) != 0 {
		t.Errorf("missing Objectives: %v", wantPlaces)
	}
	for _, key := range []string{"death_flag", "redmist_estate"} {
		for _, w := range shipped.Worlds {
			if w.Key != ident.WorldKey(key) {
				continue
			}
			for _, r := range w.Map.Regions {
				if r.Hidden {
					t.Errorf("%s Region %s is hidden", key, r.ID)
				}
				for _, rm := range r.Rooms {
					if rm.Hidden {
						t.Errorf("%s Room %s is hidden", key, rm.ID)
					}
				}
			}
		}
	}
}

func TestLoadConnectionsJoinsFoldersAndFillsMissingSlots(t *testing.T) {
	t.Parallel()
	dirA := t.TempDir()
	dirB := t.TempDir()
	writeTestDataFile(t, dirA, "settings.json", `{"text_check":{"mode":"spell"}}`)
	writeTestDataFile(t, dirA, "connections.json", `{"connections":[{"id":"a","name":"A","provider":"mock","model":"m"}]}`)
	writeTestDataFile(t, dirB, "connections.json", `{"connections":[{"id":"b","name":"B","provider":"mock","model":"m"}],"impersonate_connection_id":"b"}`)

	shipped, err := datafiles.LoadShippedDirs([]string{dirA, dirB})
	if err != nil {
		t.Fatal(err)
	}
	cfg := shipped.DefaultSettings
	if len(cfg.Connections) != 2 || cfg.Connections[0].ID != "a" || cfg.Connections[1].ID != "b" {
		t.Fatalf("Connections = %+v", cfg.Connections)
	}
	if cfg.Slots.Narration != "a" || cfg.Slots.Quantifier != "a" || cfg.Slots.Impersonate != "b" {
		t.Fatalf("Slots = %+v", cfg.Slots)
	}
	if cfg.TextCheck.Mode != settings.TextCheckSpell {
		t.Fatalf("TextCheck = %+v", cfg.TextCheck)
	}
}

func TestLoadConnectionsRefusesDuplicatesAndDoubleSetSlotsWithBothPaths(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		b    string
	}{
		{"id", `{"connections":[{"id":"a","name":"Other","provider":"mock","model":"m"}]}`},
		{"name", `{"connections":[{"id":"other","name":" a ","provider":"mock","model":"m"}]}`},
		{"slot", `{"connections":[{"id":"b","name":"B","provider":"mock","model":"m"}],"narration_connection_id":"b"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dirA := t.TempDir()
			dirB := t.TempDir()
			writeTestDataFile(t, dirA, "connections.json", `{"connections":[{"id":"a","name":"A","provider":"mock","model":"m"}],"narration_connection_id":"a"}`)
			writeTestDataFile(t, dirB, "connections.json", tc.b)
			_, err := datafiles.LoadShippedDirs([]string{dirA, dirB})
			if err == nil {
				t.Fatal("expected error")
			}
			pathA := filepath.Join(dirA, "connections.json")
			pathB := filepath.Join(dirB, "connections.json")
			if !strings.Contains(err.Error(), pathA) || !strings.Contains(err.Error(), pathB) {
				t.Fatalf("error %q must name both %q and %q", err, pathA, pathB)
			}
		})
	}
}

func TestAConnectionSlotNamingNoConnectionAndBadJSONStopTheStartWithThePath(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTestDataFile(t, dir, "connections.json", `{"connections":[{"id":"a","name":"A","provider":"mock","model":"m"}],"quantifier_connection_id":"ghost"}`)
	if _, err := datafiles.LoadShippedDirs([]string{dir}); err == nil || !strings.Contains(err.Error(), filepath.Join(dir, "connections.json")) || !strings.Contains(err.Error(), "ghost") {
		t.Fatalf("slot error = %v", err)
	}
	bad := t.TempDir()
	writeTestDataFile(t, bad, "connections.json", `{"connections":[`)
	if _, err := datafiles.LoadShippedDirs([]string{bad}); err == nil || !strings.Contains(err.Error(), filepath.Join(bad, "connections.json")) {
		t.Fatalf("bad JSON error = %v", err)
	}
}

func TestSettingsJsonRefusesConnectionFieldsAndNamesConnectionsJson(t *testing.T) {
	t.Parallel()
	for _, field := range []string{"connections", "narration_connection_id", "quantifier_connection_id", "objective_check_connection_id", "impersonate_connection_id", "options_connection_id"} {
		fsys := fstest.MapFS{
			"worlds/a/world.json": {Data: []byte(`{"id":"a","name":"A"}`)},
			"settings.json":       {Data: []byte(`{"` + field + `":null}`)},
		}
		_, err := datafiles.LoadShipped(fsys)
		if err == nil || !strings.Contains(err.Error(), "connections.json") || !strings.Contains(err.Error(), field) {
			t.Errorf("%s: error = %v, want connections.json", field, err)
		}
	}
}

func TestLoadShippedValidatesAndNormalizesCardColour(t *testing.T) {
	t.Parallel()
	validFS := fstest.MapFS{
		"worlds/a/world.json": {Data: []byte(`{"id":"a","name":"A","characters_dir":"a"}`)},
		"characters/a/c.json": {Data: []byte(`{"id":"c","name":"Char","colour":" #FF9ECB "}`)},
		"personas/a/p.json":   {Data: []byte(`{"name":"Pers","colour":" #7FD9FF "}`)},
	}
	got, err := datafiles.LoadShipped(validFS)
	if err != nil {
		t.Fatalf("LoadShipped valid colour: %v", err)
	}
	if len(got.Characters) != 1 || got.Characters[0].Colour != "#ff9ecb" {
		t.Fatalf("character colour = %+v, want #ff9ecb", got.Characters)
	}
	if len(got.Personas) != 1 || got.Personas[0].Colour != "#7fd9ff" {
		t.Fatalf("persona colour = %+v, want #7fd9ff", got.Personas)
	}

	for _, tc := range []struct {
		name string
		fsys fstest.MapFS
	}{
		{
			name: "bad character colour",
			fsys: fstest.MapFS{
				"worlds/a/world.json": {Data: []byte(`{"id":"a","name":"A","characters_dir":"a"}`)},
				"characters/a/c.json": {Data: []byte(`{"id":"c","name":"Char","colour":"red"}`)},
			},
		},
		{
			name: "bad persona colour",
			fsys: fstest.MapFS{
				"worlds/a/world.json": {Data: []byte(`{"id":"a","name":"A"}`)},
				"personas/a/p.json":   {Data: []byte(`{"name":"Pers","colour":"#12345g"}`)},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := datafiles.LoadShipped(tc.fsys); err == nil {
				t.Fatalf("LoadShipped(%s) succeeded, want error", tc.name)
			}
		})
	}
}
