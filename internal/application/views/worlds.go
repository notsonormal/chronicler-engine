package views

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type TreeThumb struct {
	Src      string
	Initials string
}

type WorldForm struct {
	Key              string
	Name             string
	Description      string
	StoryFrame       string
	WritingStyle     string
	DefaultRoomImage string
	MapJSON          string
	ScenariosJSON    string
	NarratorModes    []ChoiceOption
	Perspectives     []ChoiceOption
	Tenses           []ChoiceOption
	OptionsAlwaysOn  bool
}

type preparedWorld struct {
	world      world.World
	characters []world.Character
	personas   []world.Persona
}

func BuildWorldForm(val world.World) (WorldForm, error) {
	mapJSON, err := world.FormatMapJSON(val.Map)
	if err != nil {
		return WorldForm{}, err
	}
	scenariosJSON, err := world.FormatScenariosJSON(val.Scenarios)
	if err != nil {
		return WorldForm{}, err
	}
	return WorldForm{
		Key:              string(val.Key),
		Name:             val.Name,
		Description:      val.Description,
		StoryFrame:       val.StoryFrame,
		WritingStyle:     val.WritingStyle,
		DefaultRoomImage: val.DefaultRoomImage,
		MapJSON:          mapJSON,
		ScenariosJSON:    scenariosJSON,
		NarratorModes:    choices(story.NarratorModes, val.NarratorMode, story.NarratorModeLabel, nil),
		Perspectives:     choices(story.Perspectives, val.Perspective, story.PerspectiveLabel, nil),
		Tenses:           choices(story.Tenses, val.Tense, story.TenseLabel, nil),
		OptionsAlwaysOn:  val.OptionsAlwaysOn,
	}, nil
}

func prepareWorld(entry catalogue.WorldDetails, personas []world.Persona) preparedWorld {
	chars := append([]world.Character(nil), entry.Characters...)
	world.SortByNameThenKey(chars, func(c world.Character) (string, string) { return c.Name, string(c.ID) })
	var worldPersonas []world.Persona
	for _, p := range personas {
		if p.BelongsToWorld(entry.World.Key) {
			worldPersonas = append(worldPersonas, p)
		}
	}
	world.SortByNameThenKey(worldPersonas, func(p world.Persona) (string, string) { return p.Name, string(p.Key) })
	return preparedWorld{world: entry.World, characters: chars, personas: worldPersonas}
}

func PreviewURLFor(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "/") || strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	return "/" + path
}

func Initials(name string) string {
	fields := strings.Fields(name)
	var b strings.Builder
	for i := 0; i < len(fields) && i < 2; i++ {
		r, _ := utf8.DecodeRuneInString(fields[i])
		if r != utf8.RuneError {
			b.WriteRune(unicode.ToUpper(r))
		}
	}
	if b.Len() == 0 {
		return "?"
	}
	return b.String()
}

func pluralWord(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

func pluralCount(count int, singular, plural string) string {
	return strconv.Itoa(count) + " " + pluralWord(count, singular, plural)
}
