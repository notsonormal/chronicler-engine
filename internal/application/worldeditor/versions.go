package worldeditor

import (
	"context"
	"errors"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// VersionList is the versions of a World, the newest first. The newest is the World as it is now.
type VersionList struct {
	Key      ident.WorldKey
	Versions []world.VersionMark
}

// Versions reads the list of the versions of a World.
func (r *Reader) Versions(ctx context.Context, key ident.WorldKey) (VersionList, error) {
	marks, err := r.worlds.Versions(ctx, key)
	if err != nil {
		return VersionList{}, err
	}
	slices.Reverse(marks)
	return VersionList{Key: key, Versions: marks}, nil
}

// VersionPage reads the page of a World as an earlier version holds it. found is false when there
// is no such World or no such version.
func (r *Reader) VersionPage(ctx context.Context, key ident.WorldKey, number int, spoilers bool) (page Page, found bool, err error) {
	marks, err := r.worlds.Versions(ctx, key)
	if errors.Is(err, errtext.ErrNotFound) {
		return Page{}, false, nil
	}
	if err != nil {
		return Page{}, false, err
	}
	i := slices.IndexFunc(marks, func(m world.VersionMark) bool { return m.Number == number })
	if i < 0 || i == len(marks)-1 {
		return Page{}, false, nil
	}
	contents, err := r.worlds.Version(ctx, key, number)
	if err != nil {
		return Page{}, false, err
	}
	page = buildPage(contents, spoilers)
	page.Version = &marks[i]
	return page, true, nil
}
