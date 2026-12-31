package guardrails_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func TestImageIntakeGuardrailFindsDirectPutImageOutsideAllowedPlaces(t *testing.T) {
	t.Parallel()
	files := []guardrails.GoFile{
		{Path: "internal/application/catalogue/images.go", Source: []byte("package catalogue\nfunc verifyAndStorePortraits() { store.PutImage(nil) }\n")},
		{Path: "internal/application/catalogue/undo.go", Source: []byte("package catalogue\nfunc Undo() { store.PutImage(nil) }\n")},
		{Path: "internal/application/games/upload.go", Source: []byte("package games\nfunc Upload() { store.PutImage(nil) }\n")},
		{Path: "internal/application/catalogue/images_test.go", Source: []byte("package catalogue\nfunc TestX() { store.PutImage(nil) }\n")},
		{Path: "internal/testkit/harness/faults.go", Source: []byte("package harness\nfunc PutImage() { store.PutImage(nil) }\n")},
	}
	problems, err := guardrails.CheckImageIntake(files)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || !strings.Contains(problems[0], "internal/application/games/upload.go") ||
		!strings.Contains(problems[0], "IntakeImage") {
		t.Fatalf("problems = %v, want one finding in games/upload.go", problems)
	}
}

func TestImageImportIntakeGuardrailFindsUncheckedImportImageLists(t *testing.T) {
	t.Parallel()
	root := writeModule(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		"internal/domain/world/world.go": `package world

type Image struct{ Data []byte }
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
`,
	})
	problems, err := guardrails.CheckImageImportIntake(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 3 {
		t.Fatalf("problems = %v, want 3 findings (Bad, BadAssign, BadGame)", problems)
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
