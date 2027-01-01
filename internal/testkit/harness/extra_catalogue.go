package harness

import (
	"context"
	"fmt"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func SelectedChoiceValue(opts []views.ChoiceOption) string {
	for _, o := range opts {
		if o.Selected {
			return o.Value
		}
	}
	return ""
}

func SelectedPresetValue(opts []views.PresetOption) string {
	for _, o := range opts {
		if o.Selected {
			return o.Value
		}
	}
	return ""
}

func UpdateCharacter(t *testing.T, a *App, worldKey ident.WorldKey, id ident.CharacterID, edit func(*world.Character)) {
	t.Helper()
	if err := a.Store.UpdateWorld(context.Background(), worldKey, func(c *world.Contents) error {
		sheet, ok := c.Characters[id]
		if !ok {
			return fmt.Errorf("%w: character %q in world %q", errtext.ErrNotFound, id, worldKey)
		}
		ch := world.Character{WorldKey: worldKey, ID: id, CardSheet: sheet.Clone()}
		edit(&ch)
		c.Characters[ch.ID] = ch.Clone().CardSheet
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
