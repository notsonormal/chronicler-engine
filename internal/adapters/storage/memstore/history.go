package memstore

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func (s *memStore) WorldHistory(_ context.Context, key ident.WorldKey) (world.Contents, world.History, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	contents, err := s.contentsLocked(key)
	if err != nil {
		return world.Contents{}, world.History{}, err
	}
	return contents, s.histories[key].Clone(), nil
}

func (s *memStore) HasUndo(_ context.Context, key ident.WorldKey) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.histories[key].Undo) > 0, nil
}

func (s *memStore) contentsLocked(key ident.WorldKey) (world.Contents, error) {
	w, err := s.worldLocked(key)
	if err != nil {
		return world.Contents{}, err
	}
	personas := visible(s.shippedPersonas, s.personas, func(k ident.PersonaKey) bool { return s.tombstones[tombKey{"persona", "", string(k)}] })
	return world.NewContents(w, s.charactersLocked(key), personas), nil
}

func historiesBytes(histories map[ident.WorldKey]world.History) int64 {
	var n int64
	for key, h := range histories {
		n += int64(len(key)) + h.Bytes()
	}
	return n
}

func refSet(histories map[ident.WorldKey]world.History, refs ...[]string) map[string]bool {
	out := map[string]bool{}
	for _, h := range histories {
		for _, ref := range h.UploadedImageRefs() {
			out[ref] = true
		}
	}
	for _, list := range refs {
		for _, ref := range list {
			out[ref] = true
		}
	}
	return out
}

// liveImageRefsLocked gives the uploaded images that the Worlds and cards name now, without those of
// the World except.
func (s *memStore) liveImageRefsLocked(except ident.WorldKey) []string {
	var refs []string
	for key, w := range s.worlds {
		if key != except {
			refs = append(refs, world.UploadedImageRefs(w)...)
		}
	}
	for ck, ch := range s.chars {
		if ck.world != except {
			refs = append(refs, ch.UploadedImageRefs()...)
		}
	}
	for _, p := range s.personas {
		if p.IsFree() || p.WorldKey != except {
			refs = append(refs, p.UploadedImageRefs()...)
		}
	}
	return refs
}

// fitLocked finds the history that stays when the other records take add more bytes: the oldest
// records go, in the order of world.DropOldest, until the store is inside its limit. live names the
// uploaded images that those records name before the write does, and written the ones that the write
// makes them name. It changes nothing. ErrStorageLimit says that even without history there is no
// room, so that a refused write drops nothing.
func (s *memStore) fitLocked(add int64, histories map[ident.WorldKey]world.History, live, written []string) (map[ident.WorldKey]world.History, error) {
	used := s.usedBytesLocked()
	others := used - s.historyBytes + add
	if s.maxBytes <= 0 || others+historiesBytes(histories) <= max(s.maxBytes, used) {
		return histories, nil
	}
	held := refSet(s.histories, s.liveImageRefsLocked(""))
	trimmed := maps.Clone(histories)
	for {
		kept := refSet(trimmed, live, written)
		total := others + historiesBytes(trimmed)
		for ref := range held {
			hash := strings.TrimPrefix(ref, world.UploadedImagePrefix)
			if img, ok := s.images[hash]; ok && !kept[ref] {
				total -= imageBytes(img)
			}
		}
		if total <= s.maxBytes {
			return trimmed, nil
		}
		if !world.DropOldest(trimmed) {
			return nil, fmt.Errorf("%w: visitor storage limit reached", ports.ErrStorageLimit)
		}
	}
}

// setHistoriesLocked takes the histories and deletes the images that nothing names any more. keep
// names images that a write in progress is about to name, and dropped ones that it stopped naming.
func (s *memStore) setHistoriesLocked(histories map[ident.WorldKey]world.History, keep, dropped []string) {
	before := refSet(s.histories)
	s.histories = histories
	s.historyBytes = historiesBytes(histories)
	for _, ref := range keep {
		delete(before, ref)
	}
	s.gcImagesLocked(append(slices.Collect(maps.Keys(before)), dropped...))
}

// checkLimitLocked refuses a write that does not fit, and drops history to make it fit. written
// names the uploaded images that the write makes the records name.
func (s *memStore) checkLimitLocked(delta int64, written ...string) error {
	if s.maxBytes <= 0 || delta <= 0 || s.usedBytesLocked()+delta <= s.maxBytes {
		return nil
	}
	histories, err := s.fitLocked(delta, s.histories, s.liveImageRefsLocked(""), written)
	if err != nil {
		return err
	}
	s.setHistoriesLocked(histories, written, nil)
	return nil
}

func (s *memStore) UpdateWorld(_ context.Context, key ident.WorldKey, edit func(*world.Contents, *world.History) error) error {
	return s.updateWorld(key, false, edit)
}

func (s *memStore) RevertWorld(_ context.Context, key ident.WorldKey, edit func(*world.Contents, *world.History) error) error {
	return s.updateWorld(key, true, edit)
}

func (s *memStore) updateWorld(key ident.WorldKey, revert bool, edit func(*world.Contents, *world.History) error) error {
	return s.commit(func() (bool, bool, error) {
		if s.tombstones[tombKey{"world", "", string(key)}] {
			return false, false, fmt.Errorf("%w: world %q", errtext.ErrKeyReserved, key)
		}
		before, err := s.contentsLocked(key)
		if err != nil {
			return false, false, err
		}
		after, history := before.Clone(), s.histories[key].Clone()
		if err := edit(&after, &history); err != nil {
			return false, false, err
		}
		if after.World.Key != key {
			return false, false, bad("an edit cannot change the world key")
		}
		if err := s.checkRoomsLocked(before, after); err != nil {
			return false, false, err
		}
		change := before.ChangeTo(after)
		if change.Empty() && reflect.DeepEqual(history, s.histories[key].Clone()) {
			return false, false, nil
		}
		if err := s.checkContentsChangeLocked(before, after, change, revert); err != nil {
			return false, false, err
		}
		if err := s.putContentsChangeLocked(before, after, change, history); err != nil {
			return false, false, err
		}
		return true, change.ShownInStoryLog, nil
	})
}
