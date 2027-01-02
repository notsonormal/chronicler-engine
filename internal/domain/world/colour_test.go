package world_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestParseCardColour(t *testing.T) {
	t.Parallel()
	valid := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"   \t\n ", ""},
		{"#ff9ecb", "#ff9ecb"},
		{"  #FF9ECB  ", "#ff9ecb"},
		{"#00aB12", "#00ab12"},
	}
	for _, tc := range valid {
		got, err := world.ParseCardColour(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("ParseCardColour(%q) = (%q, %v), want (%q, nil)", tc.in, got, err, tc.want)
		}
	}

	invalid := []string{"red", "#fff", "#12345g", "#zzzzzz", "ff9ecb", "#12345", "#1234567", "rgb(1,2,3)"}
	for _, bad := range invalid {
		if got, err := world.ParseCardColour(bad); err == nil {
			t.Errorf("ParseCardColour(%q) = (%q, nil), want error", bad, got)
		}
	}
}

func TestPrepareCardSheetValidatesAndNormalizesColour(t *testing.T) {
	t.Parallel()
	got, err := world.PrepareCardSheet("", world.CardSheet{Name: "Aria", Colour: "  #AABBCC "}, nil, "Character", "in Keep")
	if err != nil || got.Colour != "#aabbcc" {
		t.Fatalf("PrepareCardSheet valid colour = (%+v, %v)", got, err)
	}

	for _, bad := range []string{"red", "#fff", "#zzzzzz"} {
		_, err := world.PrepareCardSheet("", world.CardSheet{Name: "Aria", Colour: bad}, nil, "Character", "in Keep")
		var prep *world.CardPrepareError
		if !errors.As(err, &prep) || prep.Kind != world.CardPrepareInvalid || !strings.Contains(prep.Message, "hex") {
			t.Fatalf("PrepareCardSheet(%q) err = %v, want CardPrepareInvalid", bad, err)
		}
	}
}

func TestCharacterEditColour(t *testing.T) {
	t.Parallel()
	c := world.Contents{
		World: world.World{WorldMeta: world.WorldMeta{Key: "w", Name: "W"}},
		Characters: map[ident.CharacterID]world.CardSheet{
			"ann": {Name: "Ann", Colour: "#ff9ecb"},
		},
		Personas: map[ident.PersonaKey]world.CardSheet{},
	}

	// Nil leaves colour untouched.
	desc := "Updated"
	if _, err := c.EditCharacter("ann", world.CharacterEdit{Description: &desc}); err != nil {
		t.Fatalf("nil colour edit: %v", err)
	}
	if c.Characters["ann"].Colour != "#ff9ecb" {
		t.Fatalf("colour changed on nil edit: %q", c.Characters["ann"].Colour)
	}

	// Uppercase and whitespace normalize.
	upper := "  #7FD9FF "
	if _, err := c.EditCharacter("ann", world.CharacterEdit{Colour: &upper}); err != nil {
		t.Fatalf("valid colour edit: %v", err)
	}
	if c.Characters["ann"].Colour != "#7fd9ff" {
		t.Fatalf("colour = %q, want #7fd9ff", c.Characters["ann"].Colour)
	}

	// Invalid colour is refused without changing stored card.
	bad := "#zzzzzz"
	if _, err := c.EditCharacter("ann", world.CharacterEdit{Colour: &bad}); err == nil {
		t.Fatal("expected error for invalid colour")
	}
	if c.Characters["ann"].Colour != "#7fd9ff" {
		t.Fatalf("colour mutated on invalid edit: %q", c.Characters["ann"].Colour)
	}

	// Empty clears back to "".
	empty := "  "
	if _, err := c.EditCharacter("ann", world.CharacterEdit{Colour: &empty}); err != nil {
		t.Fatalf("clear colour edit: %v", err)
	}
	if c.Characters["ann"].Colour != "" {
		t.Fatalf("colour = %q, want empty", c.Characters["ann"].Colour)
	}
}

func TestHasReadableDarkContrast(t *testing.T) {
	t.Parallel()
	pass := []string{"#ffffff", "#ff9ecb", "#8ee6a8", "#7fd9ff", "#c9a7ff", "#ffd17a", "#888888", " #FF9ECB "}
	for _, hex := range pass {
		if !world.HasReadableDarkContrast(hex) {
			t.Errorf("HasReadableDarkContrast(%q) = false, want true", hex)
		}
	}

	fail := []string{"", "red", "#fff", "#000000", "#1f1f1f", "#333333", "#666666", "#757575", "#112266"}
	for _, hex := range fail {
		if world.HasReadableDarkContrast(hex) {
			t.Errorf("HasReadableDarkContrast(%q) = true, want false", hex)
		}
	}
}

func TestCardSheetBytesIncludesColour(t *testing.T) {
	t.Parallel()
	base := world.CardSheet{Name: "Ann"}
	withColour := world.CardSheet{Name: "Ann", Colour: "#ff9ecb"}
	if got, want := withColour.Bytes()-base.Bytes(), int64(len("#ff9ecb")); got != want {
		t.Fatalf("Bytes() delta = %d, want %d", got, want)
	}
}

func TestEditWriteRejectsInvalidCharacterOrPersonaColour(t *testing.T) {
	t.Parallel()
	before := world.Contents{
		World:      world.World{WorldMeta: world.WorldMeta{Key: "w", Name: "W"}},
		Characters: map[ident.CharacterID]world.CardSheet{},
		Personas:   map[ident.PersonaKey]world.CardSheet{},
	}
	now := time.Unix(1_700_000_000, 0).UTC()

	_, err := world.EditWrite(before, world.History{}, now, func(c *world.Contents) error {
		c.Characters["ann"] = world.CardSheet{Name: "Ann", Colour: "red"}
		return nil
	})
	if !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("invalid character colour err = %v, want ErrInvalidInput", err)
	}

	_, err = world.EditWrite(before, world.History{}, now, func(c *world.Contents) error {
		c.Personas["rowan"] = world.CardSheet{Name: "Rowan", Colour: "#12345g"}
		return nil
	})
	if !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("invalid persona colour err = %v, want ErrInvalidInput", err)
	}

	if _, err := world.EditWrite(before, world.History{}, now, func(c *world.Contents) error {
		c.Characters["ann"] = world.CardSheet{Name: "Ann", Colour: "#ff9ecb"}
		c.Personas["rowan"] = world.CardSheet{Name: "Rowan", Colour: "#7fd9ff"}
		return nil
	}); err != nil {
		t.Fatalf("valid colours rejected: %v", err)
	}
}
