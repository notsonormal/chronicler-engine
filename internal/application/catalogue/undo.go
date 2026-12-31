package catalogue

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	pastVersionsKept = 50
	// A public demo keeps one history for each visitor, so the whole history has a limit of its own.
	pastBytesKept = 8 << 20
)

// errImagesToKeep stops an edit that drops uploaded images which its version does not hold yet.
var errImagesToKeep = errors.New("the edit drops images that Undo must keep")

// pastVersion is a World with its cards before an edit. The store deletes an uploaded image that
// nothing shows any more, so the version holds the images that the edit took out.
type pastVersion struct {
	key      ident.WorldKey
	contents world.Contents
	images   []world.Image
}

func (v pastVersion) bytes() int64 {
	n := v.contents.Bytes()
	for _, img := range v.images {
		n += int64(len(img.Data))
	}
	return n
}

// pastVersions holds what the Worlds were before their last edits, oldest first. It lives in memory,
// so a restart empties it.
type pastVersions struct {
	// editing is held for a whole edit, so that the versions are in the order of the writes.
	editing sync.Mutex
	mu      sync.Mutex
	all     []pastVersion
	bytes   int64
}

func newPastVersions() *pastVersions {
	return &pastVersions{}
}

// add keeps the version. The oldest ones go when a World has too many of them, or when all of them
// together are too large. The newest one always stays.
func (p *pastVersions) add(version pastVersion) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.all = append(p.all, version)
	p.bytes += version.bytes()
	if p.countOf(version.key) > pastVersionsKept {
		p.remove(slices.IndexFunc(p.all, isOf(version.key)))
	}
	for p.bytes > pastBytesKept && len(p.all) > 1 {
		p.remove(0)
	}
}

func (p *pastVersions) countOf(key ident.WorldKey) int {
	n := 0
	for _, v := range p.all {
		if v.key == key {
			n++
		}
	}
	return n
}

func isOf(key ident.WorldKey) func(pastVersion) bool {
	return func(v pastVersion) bool { return v.key == key }
}

func (p *pastVersions) remove(i int) pastVersion {
	version := p.all[i]
	p.bytes -= version.bytes()
	p.all = slices.Delete(p.all, i, i+1)
	return version
}

func (p *pastVersions) has(key ident.WorldKey) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.ContainsFunc(p.all, isOf(key))
}

func (p *pastVersions) take(key ident.WorldKey) (pastVersion, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := len(p.all) - 1; i >= 0; i-- {
		if p.all[i].key == key {
			return p.remove(i), true
		}
	}
	return pastVersion{}, false
}

func (p *pastVersions) forget(key ident.WorldKey) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := slices.IndexFunc(p.all, isOf(key)); i >= 0; i = slices.IndexFunc(p.all, isOf(key)) {
		p.remove(i)
	}
}

// edit runs change on the stored World, without its cards, as editContents does.
func (s *Worlds) edit(ctx context.Context, key ident.WorldKey, change func(*world.World) error) error {
	return s.editContents(ctx, key, func(c *world.Contents) error { return change(&c.World) })
}

// editContents runs change on the stored World with its cards and saves the result as one write. A
// World that is not there, or that was deleted, is "not found". change can run more than once, each
// time on the stored contents.
func (s *Worlds) editContents(ctx context.Context, key ident.WorldKey, change func(*world.Contents) error) error {
	s.past.editing.Lock()
	defer s.past.editing.Unlock()
	var images []world.Image
	for {
		var dropped []string
		kept := false
		err := s.write(ctx, key, func(c *world.Contents) error {
			before := c.Clone()
			if err := change(c); err != nil {
				return err
			}
			if images == nil {
				if dropped = droppedImages(before, *c); len(dropped) > 0 {
					return errImagesToKeep
				}
			}
			// The version is there before the write is, so a screen that shows the write can undo it.
			if !before.ChangeTo(*c).Empty() {
				s.past.add(pastVersion{key: key, contents: before, images: images})
				kept = true
			}
			return nil
		})
		if !errors.Is(err, errImagesToKeep) {
			if err != nil && kept {
				s.past.take(key)
			}
			return err
		}
		// An edit must not call the store, so the images are read between two runs of it.
		if images, err = s.storedImages(ctx, dropped); err != nil {
			return err
		}
	}
}

func droppedImages(before, after world.Contents) []string {
	var hashes []string
	for _, ref := range world.MissingRefs(after.UploadedImageRefs(), before.UploadedImageRefs()) {
		hashes = append(hashes, strings.TrimPrefix(ref, world.UploadedImagePrefix))
	}
	return hashes
}

// storedImages reads the images that the store has. Its answer is never nil.
func (s *Worlds) storedImages(ctx context.Context, hashes []string) ([]world.Image, error) {
	images := []world.Image{}
	for _, hash := range hashes {
		img, err := s.store.Image(ctx, hash)
		if errors.Is(err, errtext.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		images = append(images, img)
	}
	return images, nil
}

// CanUndo reports whether Undo has an edit to take back.
func (s *Worlds) CanUndo(key ident.WorldKey) bool {
	return s.past.has(key)
}

// Undo takes back the last edit of the World or of its cards, from whichever form it came. It
// returns the World with that edit and the World without it. A refused Undo keeps the version.
func (s *Worlds) Undo(ctx context.Context, key ident.WorldKey) (edited, restored world.World, err error) {
	s.past.editing.Lock()
	defer s.past.editing.Unlock()
	// The version is gone before the write is there, so a screen that shows the write cannot undo it again.
	before, ok := s.past.take(key)
	if !ok {
		return world.World{}, world.World{}, errtext.Wrap(errtext.ErrInvalidInput, "There is nothing to undo.")
	}
	defer func() {
		if err != nil {
			s.past.add(before)
			gcImages(context.WithoutCancel(ctx), s.store, hashesOf(before.images))
		}
	}()
	for _, img := range before.images {
		if err := s.store.PutImage(ctx, img); err != nil {
			return world.World{}, world.World{}, err
		}
	}
	var current world.Contents
	err = s.write(ctx, key, func(c *world.Contents) error {
		current = c.Clone()
		*c = before.contents.Clone()
		return nil
	})
	if err != nil {
		return world.World{}, world.World{}, s.undoRefusal(ctx, current, before.contents, err)
	}
	return current.World, before.contents.World.Clone(), nil
}

// undoRefusal says why the store did not take the World and its cards back.
func (s *Worlds) undoRefusal(ctx context.Context, current, past world.Contents, err error) error {
	change := current.ChangeTo(past)
	switch {
	case errors.Is(err, errtext.ErrKeyReserved):
		var names []string
		for _, ch := range change.SavedCharacters {
			if _, ok := current.Characters[ch.ID]; !ok {
				names = append(names, fmt.Sprintf("the Character %q", ch.Name))
			}
		}
		for _, p := range change.SavedPersonas {
			if _, ok := current.Personas[p.Key]; !ok {
				names = append(names, fmt.Sprintf("the Persona %q", p.Name))
			}
		}
		return errtext.Wrapf(errtext.ErrKeyReserved,
			"Undo cannot bring back %s: a deleted card that came with Chronicler cannot be restored.", strings.Join(names, " and "))
	case errors.Is(err, errtext.ErrInUse):
		for _, key := range change.DeletedPersonas {
			return personaInUse(ctx, s.store, key, err)
		}
	case errors.Is(err, ports.ErrUnknownImage):
		return errtext.Wrap(errtext.ErrInvalidInput, "Undo cannot bring back an image that is no longer stored.")
	}
	return err
}

func hashesOf(images []world.Image) []string {
	hashes := make([]string, len(images))
	for i, img := range images {
		hashes[i] = img.Hash
	}
	return hashes
}

func (s *Worlds) write(ctx context.Context, key ident.WorldKey, change func(*world.Contents) error) error {
	found := false
	err := s.store.UpdateWorld(ctx, key, func(c *world.Contents) error {
		found = true
		return change(c)
	})
	if !found && (errors.Is(err, errtext.ErrNotFound) || errors.Is(err, errtext.ErrKeyReserved)) {
		return worldNotFound(key)
	}
	return err
}
