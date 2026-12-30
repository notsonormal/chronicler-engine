package catalogue

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const pastVersionsKept = 50

// pastVersions holds what each World was before its last edits, oldest first. It lives in memory,
// so a restart empties it.
type pastVersions struct {
	// editing is held for a whole edit, so that the versions are in the order of the writes.
	editing sync.Mutex
	mu      sync.Mutex
	of      map[ident.WorldKey][]world.World
}

func newPastVersions() *pastVersions {
	return &pastVersions{of: map[ident.WorldKey][]world.World{}}
}

func (p *pastVersions) add(key ident.WorldKey, before world.World) {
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

func (p *pastVersions) take(key ident.WorldKey) (world.World, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	versions := p.of[key]
	if len(versions) == 0 {
		return world.World{}, false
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
	kept := false
	err := s.write(ctx, key, func(w *world.World) error {
		before := w.Clone()
		if err := change(w); err != nil {
			return err
		}
		// The version is there before the write is, so a screen that shows the write can undo it.
		if !reflect.DeepEqual(before, w.Clone()) {
			s.past.add(key, before)
			kept = true
		}
		return nil
	})
	if err != nil && kept {
		s.past.take(key)
	}
	return err
}

// CanUndo reports whether Undo has an edit to take back.
func (s *Worlds) CanUndo(key ident.WorldKey) bool {
	return s.past.has(key)
}

// Undo takes back the last edit of the World, from whichever form it came.
func (s *Worlds) Undo(ctx context.Context, key ident.WorldKey) error {
	s.past.editing.Lock()
	defer s.past.editing.Unlock()
	// The version is gone before the write is there, so a screen that shows the write cannot undo it again.
	before, ok := s.past.take(key)
	if !ok {
		return errtext.Wrap(errtext.ErrInvalidInput, "There is nothing to undo.")
	}
	err := s.write(ctx, key, func(w *world.World) error {
		*w = before.Clone()
		return nil
	})
	if err != nil {
		s.past.add(key, before)
	}
	return err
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
