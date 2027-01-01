package views

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type TreeThumb struct {
	Src      string
	Initials string
}

type preparedWorld struct {
	world      world.World
	characters []world.Character
	personas   []world.Persona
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
