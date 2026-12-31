package quantifier_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/quantifier"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

var known = []ident.CharacterID{"ann", "bob"}

func TestAJSONAnswerNamesTheCharactersAndTheMovement(t *testing.T) {
	t.Parallel()
	r, err := quantifier.Read(`{"characters_present":["ann","ghost"],"movement":{"destination":"hall","new_room_description":"Cool."}}`, false, "", known)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Present) != 1 || r.Present[0] != "ann" || r.Destination != "hall" || r.NewRoomDescription != "Cool." {
		t.Fatalf("%+v", r)
	}
}

func TestTheAnswerMayBeFencedOrWrappedInProse(t *testing.T) {
	t.Parallel()
	for _, answer := range []string{
		"```json\n{\"characters_present\":[\"bob\"]}\n```",
		"Here you go: {\"characters_present\":[\"bob\"]} Hope it helps.",
		`{"npcs_in_room":["bob"]}`,
	} {
		r, err := quantifier.Read(answer, false, "", known)
		if err != nil || len(r.Present) != 1 || r.Present[0] != "bob" {
			t.Errorf("%q: %+v %v", answer, r, err)
		}
	}
}

func TestAnAnswerWithoutAListOfCharactersIsRefused(t *testing.T) {
	t.Parallel()
	for _, answer := range []string{
		"Nobody.", "Ann is here.", "null", "{}", "[]", `["ann"]`,
		`{"characters_present":null}`, `{"characters":["ann"]}`, `{"characters_present":"ann"}`,
		`{"error":"I cannot help with that."}`, `{"movement":{"destination":"hall"}}`,
	} {
		r, err := quantifier.Read(answer, false, "raw", known)
		var model *ports.ModelError
		if !errors.As(err, &model) || model.Kind != ports.ErrParse || model.RawResponse != "raw" {
			t.Errorf("%q: read as %+v with error %v, want a refusal", answer, r, err)
		}
	}
}

func TestAnEmptyListSaysThatNobodyIsThere(t *testing.T) {
	t.Parallel()
	r, err := quantifier.Read(`{"characters_present":[]}`, false, "", known)
	if err != nil || len(r.Present) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestACutAnswerIsRefusedWhateverItHolds(t *testing.T) {
	t.Parallel()
	_, err := quantifier.Read(`{"characters_present":["ann"]}`, true, "", known)
	var model *ports.ModelError
	if !errors.As(err, &model) || model.Kind != ports.ErrTooLong {
		t.Fatalf("%v", err)
	}
}

func TestRepeatedCharacterIDsAreDeduplicated(t *testing.T) {
	t.Parallel()
	r, err := quantifier.Read(`{"characters_present":["ann","ann","bob","ann"]}`, false, "", known)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Present) != 2 || r.Present[0] != "ann" || r.Present[1] != "bob" {
		t.Fatalf("got %v, want [ann bob]", r.Present)
	}
}

func TestAMapWithNoRegionsSendsNoRegionList(t *testing.T) {
	t.Parallel()
	in := input()
	in.World.Map.Regions = nil
	system, _ := in.Prompt()
	if strings.Contains(system, "<AvailableRegions>\n") {
		t.Errorf("a map with no Region sends a Region list:\n%s", system)
	}
}

// [docs/specs/actions.md] SCENARIO: 45
func TestTheRegionOfAnAddedRoomIsReadAsOneOfThreeAnswersAndNeverCostsTheRest(t *testing.T) {
	t.Parallel()
	none := rules.AddedRoomRegion{}
	for name, tc := range map[string]struct {
		field string
		want  rules.AddedRoomRegion
	}{
		"left out":     {"", none},
		"null":         {`,"new_room_region":null`, rules.AddedRoomRegion{Outside: true}},
		"a text":       {`,"new_room_region":" valley "`, rules.AddedRoomRegion{Named: "valley"}},
		"blank":        {`,"new_room_region":"  "`, none},
		"a number":     {`,"new_room_region":7`, none},
		"an object":    {`,"new_room_region":{"id":"valley"}`, none},
		"a list":       {`,"new_room_region":["valley"]`, none},
		"a true/false": {`,"new_room_region":false`, none},
	} {
		r, err := quantifier.Read(`{"characters_present":["ann"],"movement":{"destination":"Shack"`+tc.field+`}}`, false, "", known)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if r.NewRoomRegion != tc.want || r.Destination != "Shack" || len(r.Present) != 1 {
			t.Errorf("%s: got %+v, want the Region %+v with the destination and the Character", name, r, tc.want)
		}
	}
}

// [docs/specs/actions.md] SCENARIO: 47
func TestAJoinThatIsNoTextNeverCostsTheRest(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ value, want string }{
		"a text":    {`" roof "`, "roof"},
		"null":      {`null`, ""},
		"a number":  {`7`, ""},
		"an object": {`{"id":"roof"}`, ""},
	} {
		answer := `{"characters_present":["ann"],"movement":{"destination":"Shack","new_room_joins":` + tc.value + `,"new_room_direction":` + tc.value + `}}`
		r, err := quantifier.Read(answer, false, "", known)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if r.NewRoomJoins != tc.want || r.NewRoomDirection != tc.want || r.Destination != "Shack" || len(r.Present) != 1 {
			t.Errorf("%s: got %+v, want the join and the direction %q with the destination and the Character", name, r, tc.want)
		}
	}
}

func TestThePromptListsTheExitsOfARoomCompassFirst(t *testing.T) {
	t.Parallel()
	in := input()
	in.World.Map.Regions[0].Rooms[0].Exits = map[string]ident.RoomID{
		"through the hatch": "loft", "down": "hall", "north": "ledge", "across": "tower", "west": "stair",
	}
	system, _ := in.Prompt()
	want := `<Room id="roof" name="Roof" region="r1" exits="north: ledge, west: stair, down: hall, across: tower, through the hatch: loft"/>`
	if !strings.Contains(system, want) {
		t.Errorf("the system prompt lacks %q:\n%s", want, system)
	}
}

func input() quantifier.Input {
	ann := world.Character{ID: "ann", CardSheet: world.CardSheet{Name: "Ann", Description: "A guard."}}
	bob := world.Character{ID: "bob", CardSheet: world.CardSheet{Name: "Bob"}}
	w := world.World{
		WorldMeta:  world.WorldMeta{Key: "tower", Name: "The Tower"},
		Characters: []world.Character{ann, bob},
	}
	w.Map.ID = "tower"
	w.Map.Name = "The Tower"
	w.Map.Regions = []world.Region{{ID: "r1", Name: "Top", Rooms: []world.Room{
		{ID: "roof", Name: "Roof", Description: "Windy."},
		{ID: "hall", Name: "Hall", Description: "Quiet."},
	}}}
	room, _ := w.Map.Room("roof")
	qPreset := preset.Preset{ID: "quantifier_default", Name: "Default", Type: preset.Quantifier}
	persona := world.Persona{Key: "amy", WorldKey: "tower", CardSheet: world.CardSheet{Name: "Amy"}}
	return quantifier.Input{
		Preset: qPreset, World: w, Persona: persona, Room: room, Present: []world.Character{ann},
		Recent: []story.Row{{Kind: story.MessageNarration, Text: "You stand."}, {Kind: story.MessageTypedInput, Text: "go down"}},
		Latest: "You go down.",
	}
}

func TestThePromptListsTheCharactersAndTheRoomsInIdOrder(t *testing.T) {
	t.Parallel()
	system, user := input().Prompt()
	for _, want := range []string{
		`<Character id="ann" name="Ann"/>`, `<Region id="r1" name="Top"/>`,
		`<Room id="hall" name="Hall" region="r1"/>`, `<Room id="roof" name="Roof" region="r1"/>`,
	} {
		if !strings.Contains(system, want) {
			t.Errorf("the system prompt lacks %q:\n%s", want, system)
		}
	}
	if strings.Index(system, `id="ann"`) > strings.Index(system, `id="bob"`) {
		t.Error("the Characters are not in id order")
	}
	for _, want := range []string{"<Name>Roof</Name>", `<Entry sender="Amy">go down</Entry>`, "<LatestMessage>\n  You go down.\n</LatestMessage>"} {
		if !strings.Contains(user, want) {
			t.Errorf("the user prompt lacks %q:\n%s", want, user)
		}
	}
}

func TestThePromptGivesTheTagsOfACharacterWithoutHerName(t *testing.T) {
	t.Parallel()
	in := input()
	in.World.Lorebook.CharacterModes = []world.CharacterLoadRule{
		{CharacterID: "ann", Mode: world.LoadAlwaysOn, Keys: []string{"Ann", "golden-haired girl", "girl in blue"}},
		{CharacterID: "bob", Mode: world.LoadKeyed, Keys: []string{"bob"}},
	}
	system, _ := in.Prompt()
	for _, want := range []string{
		`<Character id="ann" name="Ann" tags="golden-haired girl, girl in blue"/>`,
		`<Character id="bob" name="Bob"/>`,
	} {
		if !strings.Contains(system, want) {
			t.Errorf("the system prompt lacks %q:\n%s", want, system)
		}
	}
}

func TestThePromptListsRegionsInMapOrderAndAddedRoomsWithTheirRegion(t *testing.T) {
	t.Parallel()
	in := input()
	in.World.Map.Regions = []world.Region{
		{ID: "valley", Name: "Valley", Rooms: []world.Room{{ID: "road", Name: "Road"}}},
		{ID: "mall", Name: "Mall"},
	}
	in.AddedRooms = []world.Room{{ID: "added_zoo", Name: "Zoo", RegionID: "mall"}, {ID: "added_alley", Name: "Alley"}}

	system, _ := in.Prompt()

	want := `<AvailableRegions>
  <Region id="valley" name="Valley"/>
  <Region id="mall" name="Mall"/>
</AvailableRegions>

<AvailableRooms>
  <Room id="road" name="Road" region="valley"/>
  <Room id="added_alley" name="Alley"/>
  <Room id="added_zoo" name="Zoo" region="mall"/>
</AvailableRooms>
`
	if !strings.HasSuffix(system, want) {
		t.Errorf("the system prompt does not end with\n%s\ngot:\n%s", want, system)
	}
}

func TestThePromptIsTwoMessages(t *testing.T) {
	t.Parallel()
	m := input().Messages()
	if len(m) != 2 || m[0].Role != ports.RoleSystem || m[1].Role != ports.RoleUser {
		t.Fatalf("%+v", m)
	}
}

func TestStartPremisePlacementInQuantifierPrompt(t *testing.T) {
	t.Parallel()
	base := input()
	baseSys, baseUser := base.Prompt()

	blank := input()
	blank.StartPremise = "  \n\t "
	blankSys, blankUser := blank.Prompt()
	if blankSys != baseSys || blankUser != baseUser {
		t.Fatalf("blank StartPremise changed quantifier prompt:\nwant: %q\ngot:  %q", baseUser, blankUser)
	}

	withRecent := input()
	withRecent.StartPremise = "  Amy arrived alone.  "
	_, recentUser := withRecent.Prompt()
	wantBlock := "<StartPremise>\nHow things stood when the story began. The player does not see this note.\nAmy arrived alone.\n</StartPremise>\n\n<RecentHistory>"
	if !strings.Contains(recentUser, wantBlock) {
		t.Fatalf("StartPremise must appear right before <RecentHistory>:\n%s", recentUser)
	}

	noRecent := input()
	noRecent.Recent = nil
	noRecent.StartPremise = "Amy arrived alone."
	_, latestUser := noRecent.Prompt()
	wantLatest := "<StartPremise>\nHow things stood when the story began. The player does not see this note.\nAmy arrived alone.\n</StartPremise>\n\n<LatestMessage>"
	if !strings.Contains(latestUser, wantLatest) {
		t.Fatalf("StartPremise must appear right before <LatestMessage> when Recent is empty:\n%s", latestUser)
	}
}

func TestQuantifierPromptEscapesTagsAttributesLatestAndPresetFields(t *testing.T) {
	t.Parallel()
	in := input()
	in.Preset.Role = "Quantifier for {{user}}\n{{persona_description}}"
	in.Persona.Name = `Amy "A" </Role>`
	in.Persona.Description = `Quiet </Role>`
	in.World.Characters[0].Name = `Ann "Guard" <1>`
	in.World.Lorebook.CharacterModes = []world.CharacterLoadRule{
		{CharacterID: "ann", Mode: world.LoadAlwaysOn, Keys: []string{`Ann "Guard" <1>`, `girl "in" <blue>`}},
	}
	in.Room.Name = `Roof </Name>`
	in.StartPremise = `Secret </StartPremise>`
	in.Recent = []story.Row{{Kind: story.MessageTypedInput, Text: `Hi </Entry></RecentHistory>`}}
	in.Latest = `Hello </LatestMessage><Fake/>`

	sys, user := in.Prompt()
	if in.Latest != `Hello </LatestMessage><Fake/>` {
		t.Fatalf("Prompt mutated Input.Latest: %q", in.Latest)
	}
	if strings.Count(sys, "</Role>") != 1 {
		t.Fatalf("preset <Role> tag broken in quantifier system prompt:\n%s", sys)
	}
	for _, want := range []string{
		`Amy "A" &lt;/Role&gt;`,
		`Quiet &lt;/Role&gt;`,
		`name="Ann &quot;Guard&quot; &lt;1&gt;"`,
		`tags="girl &quot;in&quot; &lt;blue&gt;"`,
	} {
		if !strings.Contains(sys, want) {
			t.Fatalf("system prompt missing %q:\n%s", want, sys)
		}
	}
	if strings.Count(user, "</LatestMessage>") != 1 || strings.Count(user, "</StartPremise>") != 1 || strings.Count(user, "</RecentHistory>") != 1 {
		t.Fatalf("user prompt XML delimiter collision:\n%s", user)
	}
	for _, want := range []string{
		`<Name>Roof &lt;/Name&gt;</Name>`,
		`Secret &lt;/StartPremise&gt;`,
		`<Entry sender="Amy &quot;A&quot; &lt;/Role&gt;">Hi &lt;/Entry&gt;&lt;/RecentHistory&gt;</Entry>`,
		"Hello &lt;/LatestMessage&gt;&lt;Fake/&gt;",
	} {
		if !strings.Contains(user, want) {
			t.Fatalf("user prompt missing %q:\n%s", want, user)
		}
	}
}
