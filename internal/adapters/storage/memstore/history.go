package memstore

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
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

func (s *memStore) HistorySteps(_ context.Context, key ident.WorldKey) (undo, redo bool, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.histories[key].Undo) > 0, len(s.histories[key].Redo) > 0, nil
}

func (s *memStore) contentsLocked(key ident.WorldKey) (world.Contents, error) {
	w, err := s.worldLocked(key)
	if err != nil {
		return world.Contents{}, err
	}
	personas := visible(s.shippedPersonas, s.personas, func(k ident.PersonaKey) bool { return s.tombstones[tombKey{"persona", "", string(k)}] })
	return world.NewContents(w, s.charactersLocked(key), personas), nil
}

// patchID tells patches apart without reading them. The values of a Patch are never changed, so two
// patches with the same ID hold the same.
type patchID struct {
	details              *world.WorldMeta
	worldMap             *world.Map
	scenarios            *[]world.Scenario
	triggers             *[]world.Trigger
	lorebook             *world.Lorebook
	objectives           *[]world.Objective
	characters, personas uintptr
}

func idOf(p world.Patch) patchID {
	return patchID{
		p.Details, p.Map, p.Scenarios, p.Triggers, p.Lorebook, p.Objectives,
		reflect.ValueOf(p.Characters).Pointer(), reflect.ValueOf(p.Personas).Pointer(),
	}
}

type rowCost struct {
	bytes int64
	refs  []string
}

// historyMeter is what the history of a World takes, kept so that a write measures only the rows
// that it adds.
type historyMeter struct {
	rows  map[patchID]rowCost
	bytes int64
}

func backs(h world.History, fn func(world.Patch)) {
	for _, v := range h.Older {
		fn(v.Back)
	}
	for _, steps := range [][]world.Step{h.Undo, h.Redo} {
		for _, st := range steps {
			fn(st.Back)
		}
	}
}

func (s *memStore) metersFor(histories map[ident.WorldKey]world.History) map[ident.WorldKey]historyMeter {
	out := make(map[ident.WorldKey]historyMeter, len(histories))
	for key, h := range histories {
		had := s.meters[key].rows
		m := historyMeter{rows: map[patchID]rowCost{}, bytes: world.HistoryBytes(key)}
		backs(h, func(back world.Patch) {
			id := idOf(back)
			cost, ok := had[id]
			if !ok {
				cost = rowCost{bytes: world.RowBytes(back), refs: back.UploadedImageRefs()}
			}
			m.rows[id] = cost
			m.bytes += cost.bytes
		})
		out[key] = m
	}
	return out
}

func meterBytes(meters map[ident.WorldKey]historyMeter) int64 {
	var n int64
	for _, m := range meters {
		n += m.bytes
	}
	return n
}

func refSet(meters map[ident.WorldKey]historyMeter, refs ...[]string) map[string]bool {
	out := map[string]bool{}
	for _, m := range meters {
		for _, cost := range m.rows {
			for _, ref := range cost.refs {
				out[ref] = true
			}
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

// fit is what stays of the history and of the LLM message log when a write takes its room.
type fit struct {
	histories map[ident.WorldKey]world.History
	meters    map[ident.WorldKey]historyMeter
	// log is nil when no LLM message goes.
	log []story.LLMMessage
}

// fitLocked finds what stays when the other records take add more bytes. To bring the store inside
// its limit, the oldest LLM messages go first, but for the newest of each role, and then history in
// the order of world.DropOldest. live names the uploaded images that the records name before the
// write does, and written the ones that the write makes them name. It changes nothing.
// ErrStorageLimit says that there is no room even without all that could go, so that a refused
// write drops nothing.
func (s *memStore) fitLocked(add int64, histories map[ident.WorldKey]world.History, live, written []string) (fit, error) {
	out := fit{histories: histories, meters: s.metersFor(histories)}
	used := s.usedBytesLocked()
	total := used - s.historyBytes + add + meterBytes(out.meters)
	if s.maxBytes <= 0 || total <= max(s.maxBytes, used) {
		return out, nil
	}
	kept := refSet(nil, live, written)
	// named counts the rows of history that name an image which only history would keep.
	named := map[string]int{}
	var rowsBytes int64
	for key, h := range histories {
		backs(h, func(back world.Patch) {
			cost := out.meters[key].rows[idOf(back)]
			rowsBytes += cost.bytes
			for _, ref := range cost.refs {
				if !kept[ref] {
					named[ref]++
				}
			}
		})
	}
	imageSize := func(ref string) int64 {
		img, ok := s.images[strings.TrimPrefix(ref, world.UploadedImagePrefix)]
		if !ok {
			return 0
		}
		return imageBytes(img)
	}
	for ref := range refSet(s.meters, s.liveImageRefsLocked("")) {
		if !kept[ref] && named[ref] == 0 {
			total -= imageSize(ref)
		}
	}
	newest := map[failure.Role]int64{}
	for _, m := range s.llmMessages {
		newest[m.Role] = m.ID
	}
	floor := total - rowsBytes
	for ref := range named {
		floor -= imageSize(ref)
	}
	for _, m := range s.llmMessages {
		if newest[m.Role] != m.ID {
			floor -= llmMessageBytes(m)
		}
	}
	if floor > s.maxBytes {
		return fit{}, fmt.Errorf("%w: visitor storage limit reached", ports.ErrStorageLimit)
	}
	var log []story.LLMMessage
	for i, m := range s.llmMessages {
		if total <= s.maxBytes {
			if log != nil {
				log = append(log, s.llmMessages[i:]...)
			}
			break
		}
		if newest[m.Role] != m.ID {
			total -= llmMessageBytes(m)
			if log == nil {
				log = append([]story.LLMMessage{}, s.llmMessages[:i]...)
			}
			continue
		}
		if log != nil {
			log = append(log, m)
		}
	}
	out.log = log
	if total <= s.maxBytes {
		return out, nil
	}
	out.histories = maps.Clone(histories)
	for total > s.maxBytes {
		back, ok := world.DropOldest(out.histories)
		if !ok {
			break
		}
		total -= world.RowBytes(back)
		for _, ref := range back.UploadedImageRefs() {
			if !kept[ref] {
				if named[ref]--; named[ref] == 0 {
					total -= imageSize(ref)
				}
			}
		}
	}
	out.meters = s.metersFor(out.histories)
	return out, nil
}

// applyLocked takes what stays and deletes the images that nothing names any more. keep names
// images that a write in progress is about to name, and dropped ones that it stopped naming.
func (s *memStore) applyLocked(f fit, keep, dropped []string) {
	if f.log != nil {
		s.llmMessages = f.log
		s.llmBytes = allLLMBytes(s.llmMessages)
	}
	before := refSet(s.meters)
	s.histories, s.meters = f.histories, f.meters
	s.historyBytes = meterBytes(f.meters)
	for _, ref := range keep {
		delete(before, ref)
	}
	for ref := range before {
		dropped = append(dropped, ref)
	}
	s.gcImagesLocked(dropped)
}

// checkLimitLocked refuses a write that does not fit, and drops old records to make it fit. written
// names the uploaded images that the write makes the records name.
func (s *memStore) checkLimitLocked(delta int64, written ...string) error {
	if s.maxBytes <= 0 || delta <= 0 || s.usedBytesLocked()+delta <= s.maxBytes {
		return nil
	}
	f, err := s.fitLocked(delta, s.histories, s.liveImageRefsLocked(""), written)
	if err != nil {
		return err
	}
	s.applyLocked(f, written, nil)
	return nil
}

func (s *memStore) UpdateWorld(_ context.Context, key ident.WorldKey, edit func(*world.Contents) error) error {
	return s.updateWorld(key, func(before world.Contents, history world.History) (world.Write, error) {
		return world.EditWrite(before, history, s.now(), edit)
	})
}

func (s *memStore) RevertWorld(
	_ context.Context, key ident.WorldKey, revert func(*world.Contents, *world.History, time.Time) error,
) error {
	return s.updateWorld(key, func(before world.Contents, history world.History) (world.Write, error) {
		return world.RevertWrite(before, history, s.now(), revert)
	})
}

func (s *memStore) updateWorld(key ident.WorldKey, decide func(world.Contents, world.History) (world.Write, error)) error {
	return s.commit(func() (bool, bool, error) {
		if s.tombstones[tombKey{"world", "", string(key)}] {
			return false, false, fmt.Errorf("%w: world %q", errtext.ErrKeyReserved, key)
		}
		before, err := s.contentsLocked(key)
		if err != nil {
			return false, false, err
		}
		w, err := decide(before, s.histories[key])
		if err != nil {
			return false, false, err
		}
		if err := s.checkRoomsLocked(before, w.After); err != nil {
			return false, false, err
		}
		if err := s.checkWriteLocked(w); err != nil {
			return false, false, err
		}
		images := s.newImagesLocked(w.Images)
		if w.Empty() && len(images) == 0 {
			return false, false, nil
		}
		if err := s.putWriteLocked(before, w, images); err != nil {
			return false, false, err
		}
		// An image that was missing and came with the edit shows in the log as a change does.
		return true, w.Change.ShownInStoryLog || len(images) > 0 && w.Change.Empty(), nil
	})
}
