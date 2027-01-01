package worldeditor

import (
	"context"
	"errors"
	"slices"
	"strconv"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// VersionList is the versions of a World, the newest first. The newest is the World as it is now.
type VersionList struct {
	Key      ident.WorldKey
	Versions []VersionEntry
}

// VersionEntry is one version. Changed says in one line which parts its edits changed, and is empty
// when they left the World as the version before it holds it. Oldest is set for the oldest version,
// which has none before it.
type VersionEntry struct {
	world.VersionMark
	Changed string
	Oldest  bool
}

// Versions lists the versions of a World, newest first, each with what it changed.
func (r *Reader) Versions(ctx context.Context, key ident.WorldKey) (VersionList, error) {
	list := VersionList{Key: key}
	err := r.worlds.EachVersion(ctx, key, func(mark world.VersionMark, before, after world.Contents) {
		list.Versions = append(list.Versions, VersionEntry{VersionMark: mark, Changed: changedNames(before, after)})
	})
	if err != nil {
		return VersionList{}, err
	}
	if n := len(list.Versions); n > 0 {
		list.Versions[n-1].Oldest = true
	}
	return list, nil
}

// changedNames names the parts that differ, up to mostNamed, and counts the rest.
func changedNames(before, after world.Contents) string {
	var names []string
	for _, c := range world.ChangedParts(before, after) {
		if c.Kind == world.PartSettings {
			c.Name = "World settings"
		}
		names = append(names, c.Name)
	}
	if n := len(names) - mostNamed; n > 0 {
		names = append(names[:mostNamed], strconv.Itoa(n)+" more")
	}
	return AndList(names)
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
