package world

import (
	"fmt"
	"reflect"
	"slices"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// Edit rules are already applied; the store only checks that the named records exist.
type Write struct {
	After          Contents
	History        History
	Change         ContentsChange
	HistoryChanged bool
	// Images are the new images of the edit that the World or a card names.
	Images []Image
	// NeedImages are the references that the edit adds: each must name a stored image or one of Images.
	NeedImages []string
	// FreeCharacters and FreePersonas are keys that the deletion of a shipped card must not have
	// reserved.
	FreeCharacters []ident.CharacterID
	FreePersonas   []ident.PersonaKey
}

// Empty says that there is nothing to write but, perhaps, an image that is not stored.
func (w Write) Empty() bool { return w.Change.Empty() && !w.HistoryChanged }

// Runs edit on a copy of before and returns any error from edit unwrapped.
func EditWrite(before Contents, history History, at time.Time, edit func(*Contents) error) (Write, error) {
	after := before.Clone()
	if err := edit(&after); err != nil {
		return Write{}, err
	}
	next := history.Clone()
	next.Record(before, after, at)
	w, err := newWrite(before, after, history, next)
	if err != nil {
		return Write{}, err
	}
	w.NeedImages = MissingRefs(before.UploadedImageRefs(), after.UploadedImageRefs())
	for _, ch := range w.Change.SavedCharacters {
		w.FreeCharacters = append(w.FreeCharacters, ch.ID)
	}
	for _, p := range w.Change.SavedPersonas {
		w.FreePersonas = append(w.FreePersonas, p.Key)
	}
	return w, nil
}

// Unlike EditWrite, leaves Free* and NeedImages empty so deleted shipped cards and prior states with missing images can be restored.
func RevertWrite(before Contents, history History, at time.Time, revert func(*Contents, *History, time.Time) error) (Write, error) {
	after, next := before.Clone(), history.Clone()
	if err := revert(&after, &next, at); err != nil {
		return Write{}, err
	}
	return newWrite(before, after, history, next)
}

func newWrite(before, after Contents, had, history History) (Write, error) {
	if after.World.Key != before.World.Key {
		return Write{}, errtext.Wrap(errtext.ErrInvalidInput, "an edit cannot change the world key")
	}
	w := Write{
		After: after, History: history, Change: before.ChangeTo(after),
		HistoryChanged: !reflect.DeepEqual(had.Clone(), history.Clone()),
	}
	for _, ch := range w.Change.SavedCharacters {
		if ch.ID == "" {
			return Write{}, errtext.Wrap(errtext.ErrInvalidInput, "character needs an id")
		}
		if _, err := ParseCardColour(ch.Colour); err != nil {
			return Write{}, errtext.Wrap(errtext.ErrInvalidInput, err.Error())
		}
	}
	for _, p := range w.Change.SavedPersonas {
		if p.Key == "" {
			return Write{}, errtext.Wrap(errtext.ErrInvalidInput, "persona key is empty")
		}
		if _, err := ParseCardColour(p.Colour); err != nil {
			return Write{}, errtext.Wrap(errtext.ErrInvalidInput, err.Error())
		}
	}
	var err error
	w.Images, err = namedImages(after.NewImages, after.UploadedImageRefs())
	return w, err
}

func namedImages(images []Image, refs []string) ([]Image, error) {
	var out []Image
	for _, img := range images {
		if err := img.Validate(); err != nil {
			return nil, errtext.Wrap(errtext.ErrInvalidInput, err.Error())
		}
		if slices.Contains(refs, UploadedImagePrefix+img.Hash) &&
			!slices.ContainsFunc(out, func(o Image) bool { return o.Hash == img.Hash }) {
			out = append(out, img)
		}
	}
	return out, nil
}

type PersonaWrite struct {
	Persona    Persona
	Images     []Image
	NeedImages []string
}

// had is the current stored Persona with p.Key, or nil; existing missing image references in had are not re-checked.
func NewPersonaWrite(had *Persona, p Persona, images []Image) (PersonaWrite, error) {
	if p.Key == "" {
		return PersonaWrite{}, errtext.Wrap(errtext.ErrInvalidInput, "persona key is empty")
	}
	if !p.IsFree() {
		return PersonaWrite{}, errtext.Wrap(errtext.ErrInvalidInput, "a World Persona is written with its World")
	}
	colour, err := ParseCardColour(p.Colour)
	if err != nil {
		return PersonaWrite{}, errtext.Wrap(errtext.ErrInvalidInput, err.Error())
	}
	var held []string
	if had != nil {
		if !had.IsFree() {
			return PersonaWrite{}, fmt.Errorf("%w: A Persona with key '%s' already exists", errtext.ErrDuplicateName, p.Key)
		}
		held = had.UploadedImageRefs()
	}
	named, err := namedImages(images, p.UploadedImageRefs())
	if err != nil {
		return PersonaWrite{}, err
	}
	cp := p.Clone()
	cp.Colour = colour
	return PersonaWrite{Persona: cp, Images: named, NeedImages: MissingRefs(held, p.UploadedImageRefs())}, nil
}
