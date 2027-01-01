package catalogue

import (
	"context"
	"errors"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// edit runs change on the stored World, without its cards, as editContents does.
func (s *Worlds) edit(ctx context.Context, key ident.WorldKey, change func(*world.World) error) error {
	return s.editContents(ctx, key, func(c *world.Contents) error { return change(&c.World) })
}

// editContents runs change on the stored World with its cards, and saves the result, with its place
// in the history, as one write. A World that is not there, or that was deleted, is "not found".
func (s *Worlds) editContents(ctx context.Context, key ident.WorldKey, change func(*world.Contents) error) error {
	found := false
	err := s.store.UpdateWorld(ctx, key, func(c *world.Contents) error {
		found = true
		return change(c)
	})
	return editError(key, found, err)
}

// editError names the World when the store refused before the edit ran.
func editError(key ident.WorldKey, found bool, err error) error {
	if !found && (errors.Is(err, errtext.ErrNotFound) || errors.Is(err, errtext.ErrKeyReserved)) {
		return worldNotFound(key)
	}
	return err
}

func (s *Worlds) history(ctx context.Context, key ident.WorldKey) (world.Contents, world.History, error) {
	contents, history, err := s.store.WorldHistory(ctx, key)
	if errors.Is(err, errtext.ErrNotFound) {
		return world.Contents{}, world.History{}, worldNotFound(key)
	}
	return contents, history, err
}

// Steps reports whether Undo has an edit to take back, and whether Redo has one to make again.
func (s *Worlds) Steps(ctx context.Context, key ident.WorldKey) (undo, redo bool, err error) {
	return s.store.HistorySteps(ctx, key)
}

// Undo takes back the last edit of the World or of its cards, from whichever form it came. It
// returns the World with its cards, with that edit and without it. A refused Undo changes nothing.
func (s *Worlds) Undo(ctx context.Context, key ident.WorldKey) (edited, restored world.Contents, err error) {
	return s.revert(ctx, key, "Undo", func(c *world.Contents, h *world.History, at time.Time) error {
		if !h.UndoStep(c, at) {
			return errtext.Wrap(errtext.ErrInvalidInput, "There is nothing to undo.")
		}
		return nil
	})
}

// Redo makes the last edit that Undo took back again, and returns as Undo does.
func (s *Worlds) Redo(ctx context.Context, key ident.WorldKey) (before, after world.Contents, err error) {
	return s.revert(ctx, key, "Redo", func(c *world.Contents, h *world.History, at time.Time) error {
		if !h.RedoStep(c, at) {
			return errtext.Wrap(errtext.ErrInvalidInput, "There is nothing to redo.")
		}
		return nil
	})
}

const noSuchVersion = "There is no version %d of this World."

// Restore makes the World and its cards what the version holds, as a new version.
func (s *Worlds) Restore(ctx context.Context, key ident.WorldKey, number int) error {
	_, _, err := s.revert(ctx, key, "The restore", func(c *world.Contents, h *world.History, at time.Time) error {
		if !h.Restore(c, number, at) {
			return errtext.Wrapf(errtext.ErrNotFound, noSuchVersion, number)
		}
		return nil
	})
	return err
}

// Versions lists the versions of the World, oldest first. A World that was never edited has none.
func (s *Worlds) Versions(ctx context.Context, key ident.WorldKey) ([]world.VersionMark, error) {
	_, history, err := s.history(ctx, key)
	return history.Versions(), err
}

// EachVersion calls see for every version of the World, newest first, with the World before and
// after its edits. The first version has no earlier state, so before is the version itself.
func (s *Worlds) EachVersion(
	ctx context.Context, key ident.WorldKey, see func(mark world.VersionMark, before, after world.Contents),
) error {
	current, history, err := s.history(ctx, key)
	if err != nil {
		return err
	}
	history.Each(current, see)
	return nil
}

// Version reads the World with its cards as the version holds it.
func (s *Worlds) Version(ctx context.Context, key ident.WorldKey, number int) (world.Contents, error) {
	current, history, err := s.history(ctx, key)
	if err != nil {
		return world.Contents{}, err
	}
	version, ok := history.Version(current, number)
	if !ok {
		return world.Contents{}, errtext.Wrapf(errtext.ErrNotFound, noSuchVersion, number)
	}
	return version, nil
}

// revert writes an earlier state back, and returns the World before and after. action is the name
// that a refusal gives to the request.
func (s *Worlds) revert(
	ctx context.Context, key ident.WorldKey, action string, change func(*world.Contents, *world.History, time.Time) error,
) (was, now world.Contents, err error) {
	found := false
	err = s.store.RevertWorld(ctx, key, func(c *world.Contents, h *world.History, at time.Time) error {
		found = true
		was = c.Clone()
		if err := change(c, h, at); err != nil {
			return err
		}
		now = c.Clone()
		return nil
	})
	if err = editError(key, found, err); err != nil {
		return world.Contents{}, world.Contents{}, s.refusal(ctx, action, was, now, err)
	}
	return was, now, nil
}

// refusal says why the store did not take the earlier state.
func (s *Worlds) refusal(ctx context.Context, action string, was, wanted world.Contents, err error) error {
	change := was.ChangeTo(wanted)
	switch {
	case errors.Is(err, errtext.ErrDuplicateName):
		for _, p := range change.SavedPersonas {
			if _, ok := was.Personas[p.Key]; !ok {
				return errtext.Wrapf(errtext.ErrDuplicateName,
					"%s cannot bring back the Persona %q: another Persona has its key.", action, p.Name)
			}
		}
	case errors.Is(err, errtext.ErrInUse):
		for _, key := range change.DeletedPersonas {
			return personaInUse(ctx, s.store, key, err)
		}
	}
	return err
}
