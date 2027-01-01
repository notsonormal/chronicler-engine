package guardrails_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func TestImageImportIntakeGuardrailFindsUncheckedImportImageLists(t *testing.T) {
	t.Parallel()
	root := writeModule(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		"internal/domain/world/world.go": `package world

type Image struct{ Data []byte }

type Contents struct{ NewImages []Image }
`,
		"internal/application/ports/ports.go": `package ports

import "example.com/m/internal/domain/world"

type WorldImport struct {
	Images []world.Image
}

type GameImport struct {
	World       WorldImport
	ExtraImages []world.Image
}

type Store interface {
	SavePersona(key string, card string, images ...world.Image) error
}
`,
		"internal/application/catalogue/intake.go": `package catalogue

import (
	"example.com/m/internal/application/ports"
	"example.com/m/internal/domain/world"
)

func IntakeImage(data []byte, label string) (world.Image, error) { return world.Image{}, nil }

func Good(data []byte) ports.WorldImport {
	img, _ := IntakeImage(data, "x")
	return ports.WorldImport{Images: []world.Image{img}}
}

func Bad(data []byte) ports.WorldImport {
	return ports.WorldImport{Images: []world.Image{{Data: data}}}
}

func BadAssign(imp *ports.WorldImport, imgs []world.Image) {
	imp.Images = imgs
}

func Copy(imp ports.WorldImport) ports.WorldImport {
	return ports.WorldImport{Images: imp.Images}
}

func Filter(images []world.Image, keep bool) []world.Image {
	var out []world.Image
	if keep {
		out = append(out, images...)
	}
	return out
}

func Filtered(imp ports.WorldImport) ports.WorldImport {
	return ports.WorldImport{Images: Filter(imp.Images, true)}
}

func BadGame(imgs []world.Image) ports.GameImport {
	return ports.GameImport{ExtraImages: imgs}
}

func BadEdit(c *world.Contents, imgs []world.Image) {
	c.NewImages = imgs
}

func BadPersona(store ports.Store, imgs []world.Image) error {
	return store.SavePersona("k", "c", imgs...)
}

func GoodPersona(store ports.Store, data []byte) error {
	img, _ := IntakeImage(data, "x")
	return store.SavePersona("k", "c", img)
}
`,
	})
	problems, err := guardrails.CheckImageImportIntake(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 5 {
		t.Fatalf("problems = %v, want 5 findings (Bad, BadAssign, BadGame, BadEdit, BadPersona)", problems)
	}
	for _, name := range []string{"BadEdit fills", "BadPersona passes"} {
		if !slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, name) }) {
			t.Errorf("findings lack %q: %v", name, problems)
		}
	}
	var foundBad, foundBadAssign, foundBadGame bool
	for _, problem := range problems {
		if strings.Contains(problem, "Bad fills") {
			foundBad = true
		}
		if strings.Contains(problem, "BadAssign") {
			foundBadAssign = true
		}
		if strings.Contains(problem, "BadGame") {
			foundBadGame = true
		}
		if strings.Contains(problem, "Good") || strings.Contains(problem, "Copy") || strings.Contains(problem, "Filtered") {
			t.Errorf("allowed function reported: %s", problem)
		}
		if !strings.Contains(problem, "IntakeImage") {
			t.Errorf("problem does not name IntakeImage: %s", problem)
		}
	}
	if !foundBad || !foundBadAssign || !foundBadGame {
		t.Fatalf("findings did not name Bad, BadAssign and BadGame: %v", problems)
	}
}
