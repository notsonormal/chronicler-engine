package world

import (
	"fmt"
	"reflect"
	"slices"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// Write is what an edit of a World asks a store to write. The rules of the edit are already applied:
// a store only looks up whether the records that the Write names are there.
type Write struct {
	After   Contents
	History History
	Change  ContentsChange
	// HistoryChanged says that History differs from the one that the edit started from.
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

// EditWrite runs edit on a copy of before and takes what it changed into the history, as made at at.
// A key that a deletion reserved is not free, and a reference that the edit adds needs its image.
// An error of edit comes back unchanged.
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

// RevertWrite runs revert on copies of before and of its history, to bring an earlier state back.
// Unlike an edit it can take a reserved key, which brings a deleted shipped card back, and it needs
// no image: the history held the images of its states, and one that was missing then stays missing.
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

// namedImages gives each of images that refs names, once.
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

// PersonaWrite is what the write of a free Persona asks a store to write.
type PersonaWrite struct {
	Persona Persona
	// Images and NeedImages are as in Write.
	Images     []Image
	NeedImages []string
}

// NewPersonaWrite writes the free Persona p over had, the one with that key now, or nil when there
// is none. A reference that had already held is no reason to refuse.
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
