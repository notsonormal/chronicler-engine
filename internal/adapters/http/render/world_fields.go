package render

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// A page with fields is a list of blocks, each of which saves on its own. This file makes them for
// the World settings and for the parts.

// block is one of the things that a page with fields holds. One field of it is set.
type block struct {
	Warning *warningBlock
	Exit    *exitBlock
	Excerpt *excerptBlock
	Field   *fieldBlock
	Choice  *choiceBlock
	Chips   *chipsBlock
	Rel     *relBlock
	NewRel  *relBlock
	Images  []imageBlock
	// Row holds choices that stand beside each other, with one hint for all of them.
	Row  []choiceBlock
	Hint string
	// Check is a setting that is on or off.
	Check   *checkBlock
	Heading string
	// Sentences are what the engine does with the fields above them.
	Sentences []string
	// Offer is a condition that has no value yet. It saves when a value is chosen.
	Offer *offerBlock
	// Events are parts that belong to this one, each a link, with the buttons that add one.
	Events *eventList
}

// warningBlock is what the author has to put right. Focus is the field where that is done.
type warningBlock struct {
	Text, Focus, Link string
}

type eventList struct {
	Label, Empty string
	Items        []link
	Actions      []partAction
}

// offerBlock offers a condition that the part does not have. Open says that its field is shown,
// with nothing chosen.
type offerBlock struct {
	ID, Label string
	Choice    *choiceBlock
}

// blockForm is the form of a block: its id, where it saves and where a refusal shows.
type blockForm struct {
	ID      string
	SaveURL string
	Slot    string
}

// fieldBlock is a text field. Rows is 0 for a field of one line.
type fieldBlock struct {
	blockForm
	Name, Input, Label, Hint, Value string
	Rows                            int
	// Placeholder shows in an empty box.
	Placeholder string
	// Number marks a count. Suffix says what is counted.
	Number bool
	Suffix string
}

type choiceBlock struct {
	blockForm
	Name, Input, Label, Hint string
	Options                  []views.ChoiceOption
	// Groups stand after Options. Prompt is shown while nothing is chosen.
	Groups []optionGroup
	Prompt string
	// Adds marks a choice that adds an entry to a list, and holds no stored value.
	Adds bool
}

type optionGroup struct {
	Label   string
	Options []views.ChoiceOption
}

// chipsBlock is a list of which each entry has a remove button, and a field that adds one: a box
// for any text, or a choice among Options.
type chipsBlock struct {
	blockForm
	Input, Label, Hint string
	Lines              []lineItem
	Items              []chip
	AddName            string
	Text               bool
	Prompt             string
	Options            []views.ChoiceOption
}

type chip struct {
	Name string
	Href string
	// Remove is what the remove button posts, as the JSON of hx-vals.
	Remove string
}

// excerptBlock is a text to read, cut after a few lines.
type excerptBlock struct{ Label, Text string }

// relBlock is one Relationship, or the form that adds one.
type relBlock struct {
	blockForm
	Input, Partner, With, Text, Remove string
	Missing                            bool
	Options                            []views.ChoiceOption
}

type imageBlock struct {
	blockForm
	Picture views.CardPortraitTab
}

type checkBlock struct {
	blockForm
	Name, Label string
	Hint        string
	On          bool
}

// lineItem is one item of a list of texts, edited in place.
type lineItem struct {
	blockForm
	At                  int
	Label, Text, Remove string
}

// fieldSet makes the blocks of one page. part is what the ids of its forms end with.
type fieldSet struct {
	part, saveURL, slot string
	blocks              []block
}

func (f *fieldSet) form(name string) blockForm {
	word := strings.ReplaceAll(name, "_", "-")
	return blockForm{ID: f.slot + "-" + word + "-" + f.part, SaveURL: f.saveURL, Slot: f.slot + "-" + word}
}

func (f *fieldSet) input(name string) string {
	return f.slot + "-field-" + strings.ReplaceAll(name, "_", "-")
}

func (f *fieldSet) text(name, label, hint, value string, rows int) {
	f.blocks = append(f.blocks, block{Field: &fieldBlock{
		blockForm: f.form(name), Name: name, Input: f.input(name), Label: label, Hint: hint, Value: value, Rows: rows,
	}})
}

func (f *fieldSet) warnings(warnings []worldeditor.Warning) {
	for _, w := range warnings {
		warning := &warningBlock{Text: w.Text, Link: w.Link}
		if w.Field != "" {
			warning.Focus = f.input(w.Field)
		}
		f.blocks = append(f.blocks, block{Warning: warning})
	}
}

func (f *fieldSet) name(hint, value, placeholder string) {
	f.text("name", "Name", hint, value, 0)
	f.blocks[len(f.blocks)-1].Field.Placeholder = placeholder
}

func (f *fieldSet) choiceOf(name, label, hint string, options []views.ChoiceOption) choiceBlock {
	return choiceBlock{blockForm: f.form(name), Name: name, Input: f.input(name), Label: label, Hint: hint, Options: options}
}

func (f *fieldSet) choice(name, label, hint string, options []views.ChoiceOption) {
	c := f.choiceOf(name, label, hint, options)
	f.blocks = append(f.blocks, block{Choice: &c})
}

// removeVals is what a remove button posts.
func removeVals(name, key string) string {
	raw, err := json.Marshal(map[string]string{name: key})
	if err != nil {
		return "{}"
	}
	return string(raw)
}

// keys is a list of words that a person types, such as key words.
func (f *fieldSet) keys(add, remove, label, hint, prompt string, words []string) {
	chips := &chipsBlock{blockForm: f.form(add), Input: f.input(add), Label: label, Hint: hint, AddName: add, Text: true, Prompt: prompt}
	for _, word := range words {
		chips.Items = append(chips.Items, chip{Name: word, Remove: removeVals(remove, word)})
	}
	f.blocks = append(f.blocks, block{Chips: chips})
}

// inventory is the items of a card, each edited in place, and the form that adds one.
func (f *fieldSet) inventory(items []string) {
	f.keys("add_item", "", "Inventory", "", "Add an item", nil)
	chips := f.blocks[len(f.blocks)-1].Chips
	for i, text := range items {
		n := strconv.Itoa(i + 1)
		form := f.form("item")
		form.ID, form.Slot = form.ID+"-"+n, form.Slot+"-"+n
		chips.Lines = append(chips.Lines, lineItem{
			blockForm: form, At: i, Label: "Item " + n, Text: text, Remove: removeVals("remove_item", strconv.Itoa(i)),
		})
	}
}

// parts is a list of parts of the World, chosen among those that are not in it yet.
func (f *fieldSet) parts(
	add, remove, label, hint, prompt string, held, other []worldeditor.Option, href func(string) string,
) {
	chips := &chipsBlock{blockForm: f.form(add), Input: f.input(add), Label: label, Hint: hint, AddName: add, Prompt: prompt}
	for _, o := range held {
		chips.Items = append(chips.Items, chip{Name: o.Name, Href: href(o.Key), Remove: removeVals(remove, o.Key)})
	}
	chips.Options = optionList(other, "")
	f.blocks = append(f.blocks, block{Chips: chips})
}

func optionList(options []worldeditor.Option, selected string) []views.ChoiceOption {
	out := make([]views.ChoiceOption, len(options))
	for i, o := range options {
		out[i] = views.ChoiceOption{Value: o.Key, Label: o.Name, Selected: o.Key == selected}
	}
	return out
}

func (f *fieldSet) loading(noun string, loading worldeditor.Loading) {
	loadedBy := "a starting scenario or an Event"
	if noun == "Lore entry" {
		loadedBy = "an Event or an Objective"
	}
	f.choice("mode", "Loading mode", "Always on: the narrator gets this "+noun+" on every Narration. Keyed: only after one of its "+
		"key words appears in the story, or after "+loadedBy+" loads it.", []views.ChoiceOption{
		{Value: string(world.LoadAlwaysOn), Label: "Always on", Selected: loading.Mode == world.LoadAlwaysOn},
		{Value: string(world.LoadKeyed), Label: "Keyed", Selected: loading.Mode == world.LoadKeyed},
	})
	f.keys("add_key", "remove_key", "Key words", "", "Add a key word", loading.Keys)
}

func settingsBlocks(key ident.WorldKey, s worldeditor.Settings, images []views.PickableImage) []block {
	base := "/worlds/" + url.PathEscape(string(key)) + "/settings"
	f := &fieldSet{part: string(key), saveURL: base, slot: "world"}
	f.text("name", "Name", "", s.Name, 0)
	f.text("description", "Description",
		"The player sees it on the World page and when they start a new Game. The narrator reads it too.", s.Description, 4)
	f.text("story_frame", "Story frame",
		"The narrator is told to follow it: the kind of story, where its conflict comes from, and what does not belong. "+
			"For example: “A mystery in one country house. The conflict comes from the family. No magic and no monsters.”", s.StoryFrame, 8)
	f.text("writing_style", "Writing style",
		"Added to the Writing style of the Prompt Preset. Leave empty to add nothing.", s.WritingStyle, 4)
	f.blocks = append(f.blocks, block{
		Row: []choiceBlock{
			f.choiceOf("narrator_mode", "Narrator Mode", "", choiceOptions(story.NarratorModes, s.NarratorMode, story.NarratorModeLabel)),
			f.choiceOf("narrative_perspective", "Perspective", "", choiceOptions(story.Perspectives, s.Perspective, story.PerspectiveLabel)),
			f.choiceOf("narrative_tense", "Tense", "", choiceOptions(story.Tenses, s.Tense, story.TenseLabel)),
		},
	})
	f.choice("system_preset", "System preset", "", optionList(s.SystemPresets, s.SystemPreset))
	f.blocks = append(f.blocks, block{Hint: "New Games in this World start with these settings. Mode default uses the Narrator Mode's own System preset."})
	f.blocks = append(f.blocks, block{Check: &checkBlock{
		blockForm: f.form("options_always_on"), Name: "options_always_on",
		Label: "Generate options after each narration", On: s.OptionsAlwaysOn,
	}})
	image := f.form("image")
	image.SaveURL = base + "/room-image"
	f.blocks = append(f.blocks, block{Images: []imageBlock{{blockForm: image, Picture: views.RoomImageSlot(s.DefaultRoomImage, images)}}})
	return f.blocks
}

// partBlocks are the fields of a part, and nil for a part that has no page with fields.
func partBlocks(key ident.WorldKey, page worldeditor.PartPage, images []views.PickableImage, screen WorldScreen) []block {
	base := "/worlds/" + url.PathEscape(string(key)) + "/" + partPaths[page.Ref.Kind] + "/" + url.PathEscape(page.Ref.Key)
	f := &fieldSet{part: string(key) + "-" + page.Ref.Key, saveURL: base, slot: partWords[page.Ref.Kind]}
	href := func(kind world.PartKind) func(string) string {
		return func(part string) string {
			return "#" + PartAddress(key, world.PartRef{Kind: kind, Key: part}).String()
		}
	}
	switch {
	case page.Room != nil:
		roomBlocks(f, key, page, images, href, screen)
	case page.Region != nil:
		if screen == ScreenMap {
			href = func(kind world.PartKind) func(string) string {
				return func(part string) string {
					return "#" + MapAddress(key, world.PartRef{Kind: kind, Key: part}).String()
				}
			}
		}
		regionBlocks(f, key, page, href, screen)
	case page.Objective != nil:
		objectiveBlocks(f, key, page.Ref.Key, page.Objective, href)
	case page.Scenario != nil:
		s := page.Scenario
		f.text("name", "Name", "", s.Name, 0)
		f.text("description", "Description", "A short note that tells this starting scenario from the others.", s.Description, 2)
		f.text("text", "Opening text", "The first thing that the player reads.", s.Text, 10)
		f.text("start_premise", "Start premise", "What is already true when the story starts. Only the narrator reads this.", s.Premise, 4)
		f.choice("starting_room_id", "Starting Room", "", optionList(s.Rooms, s.Room))
		f.parts("add_character", "remove_character", "Characters present", "", "+ Character",
			s.Characters, s.OtherCharacters, href(world.PartCharacter))
		f.parts("add_objective", "remove_objective", "Starting Objectives", "", "+ Objective",
			s.Objectives, s.OtherObjectives, href(world.PartObjective))
		f.parts("add_fired", "remove_fired", "Events and Nudges that already happened", "", "+ Event or Nudge",
			s.Fired, s.OtherFired, href(world.PartTrigger))
	case page.Card != nil:
		cardBlocks(f, page, images)
	case page.Event != nil:
		eventBlocks(f, page, href)
	case page.Lore != nil:
		f.text("name", "Name", "", page.Lore.Name, 0)
		f.text("text", "Text", "Background facts for the narrator.", page.Lore.Text, 10)
		f.loading(page.Noun, page.Lore.Loading)
	}
	return f.blocks
}

func cardBlocks(f *fieldSet, page worldeditor.PartPage, images []views.PickableImage) {
	c := page.Card
	sheet := world.CardSheet{ProfileImage: c.ProfileImage, HeadshotImage: c.HeadshotImage}
	var pictures []imageBlock
	tab := views.BuildCardPortraitTab(sheet, images)
	for _, slot := range tab.Slots {
		form := f.form(slot.FieldName)
		form.SaveURL += "/images"
		pictures = append(pictures, imageBlock{blockForm: form, Picture: views.CardPortraitTab{
			Slots: []views.CardPortraitSlot{slot}, PickableImages: tab.PickableImages,
		}})
	}
	f.text("name", "Name", "", c.Name, 0)
	f.text("description", "Description", "", c.Description, 5)
	f.text("personality", "Personality", "", c.Personality, 5)
	f.text("scenario", "Scenario", "", c.Scenario, 3)
	f.text("example_dialogue", "Example dialogue", "", c.ExampleDialogue, 4)
	f.text("secrets", "Secrets", "The narrator hides these from the player until the story shows them.", c.Secrets, 3)
	if ch := c.Character; ch != nil {
		f.relationships(ch)
		f.loading(page.Noun, ch.Loading)
	}
	f.inventory(c.Inventory)
	f.blocks = append(f.blocks, block{Images: pictures}, block{Hint: tab.Hint})
}

func (f *fieldSet) relationships(ch *worldeditor.CharacterFields) {
	f.blocks = append(f.blocks, block{Heading: "Relationships"})
	for _, r := range ch.Relationships {
		form := f.form("relationship")
		form.ID += "-" + r.Partner
		form.Slot += "-" + strings.TrimPrefix(r.Partner, worldeditor.CharacterPartner)
		name := r.With
		rel := &relBlock{
			blockForm: form, Input: f.input("relationship") + "-" + r.Partner, Partner: r.Partner, With: name, Text: r.Text,
			Missing: r.Missing, Remove: removeVals("remove_partner", r.Partner),
		}
		f.blocks = append(f.blocks, block{Rel: rel})
	}
	if len(ch.OtherPartners) > 0 {
		f.blocks = append(f.blocks, block{NewRel: &relBlock{
			blockForm: f.form("new_relationship"), Input: f.input("new-relationship"), Options: optionList(ch.OtherPartners, ""),
		}})
	}
}

// partPaths is the word of the route of each kind of part that has a page with fields.
var partPaths = map[world.PartKind]string{
	world.PartScenario:  "scenarios",
	world.PartObjective: "objectives",
	world.PartCharacter: "characters",
	world.PartPersona:   "personas",
	world.PartLoreEntry: "lore",
	world.PartTrigger:   "events",
	world.PartRoom:      "rooms",
	world.PartRegion:    "regions",
}
