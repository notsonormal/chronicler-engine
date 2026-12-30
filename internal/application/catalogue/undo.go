package catalogue

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const pastVersionsKept = 50

// errImagesToKeep stops an edit that drops uploaded images which its version does not hold yet.
var errImagesToKeep = errors.New("the edit drops images that Undo must keep")

// pastVersion is a World before an edit. The store deletes an uploaded image that nothing shows
// any more, so the version holds the images that the edit took out of the World.
type pastVersion struct {
	world  world.World
	images []world.Image
}

// pastVersions holds what each World was before its last edits, oldest first. It lives in memory,
// so a restart empties it.
type pastVersions struct {
	// editing is held for a whole edit, so that the versions are in the order of the writes.
	editing sync.Mutex
	mu      sync.Mutex
	of      map[ident.WorldKey][]pastVersion
}

func newPastVersions() *pastVersions {
	return &pastVersions{of: map[ident.WorldKey][]pastVersion{}}
}

func (p *pastVersions) add(key ident.WorldKey, before pastVersion) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.of[key] = append(p.of[key], before)
	if extra := len(p.of[key]) - pastVersionsKept; extra > 0 {
		p.of[key] = slices.Delete(p.of[key], 0, extra)
	}
}

func (p *pastVersions) has(key ident.WorldKey) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.of[key]) > 0
}

func (p *pastVersions) take(key ident.WorldKey) (pastVersion, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	versions := p.of[key]
	if len(versions) == 0 {
		return pastVersion{}, false
	}
	last := len(versions) - 1
	p.of[key] = versions[:last]
	return versions[last], true
}

func (p *pastVersions) forget(key ident.WorldKey) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.of, key)
}

// edit runs change on the stored World and saves the result as one write. A World that is not
// there, or that was deleted, is "not found".
func (s *Worlds) edit(ctx context.Context, key ident.WorldKey, change func(*world.World) error) error {
	s.past.editing.Lock()
	defer s.past.editing.Unlock()
	var images []world.Image
	for {
		var dropped []string
		kept := false
		err := s.write(ctx, key, func(w *world.World) error {
			before := w.Clone()
			if err := change(w); err != nil {
				return err
			}
			if images == nil {
				if dropped = droppedImages(before, *w); len(dropped) > 0 {
					return errImagesToKeep
				}
			}
			// The version is there before the write is, so a screen that shows the write can undo it.
			if !reflect.DeepEqual(before, w.Clone()) {
				s.past.add(key, pastVersion{world: before, images: images})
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

func droppedImages(before, after world.World) []string {
	still := world.UploadedImageRefs(after)
	var hashes []string
	for _, ref := range world.UploadedImageRefs(before) {
		if !slices.Contains(still, ref) {
			hashes = append(hashes, strings.TrimPrefix(ref, world.UploadedImagePrefix))
		}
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

// Undo takes back the last edit of the World, from whichever form it came. It returns the World
// with that edit and the World without it.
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
			s.past.add(key, before)
			gcImages(context.WithoutCancel(ctx), s.store, hashesOf(before.images))
		}
	}()
	for _, img := range before.images {
		if err := s.store.PutImage(ctx, img); err != nil {
			return world.World{}, world.World{}, err
		}
	}
	err = s.write(ctx, key, func(w *world.World) error {
		edited = w.Clone()
		*w = before.world.Clone()
		return nil
	})
	return edited, before.world.Clone(), err
}

func hashesOf(images []world.Image) []string {
	hashes := make([]string, len(images))
	for i, img := range images {
		hashes[i] = img.Hash
	}
	return hashes
}

func (s *Worlds) write(ctx context.Context, key ident.WorldKey, change func(*world.World) error) error {
	found := false
	err := s.store.UpdateWorld(ctx, key, func(w *world.World) error {
		found = true
		return change(w)
	})
	if !found && (errors.Is(err, errtext.ErrNotFound) || errors.Is(err, errtext.ErrKeyReserved)) {
		return worldNotFound(key)
	}
	return err
}
