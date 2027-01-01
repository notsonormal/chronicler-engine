package world

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// LoreEdit holds the fields to change of a Lore entry. A nil or empty field changes nothing, and
// so does a value that it already has. An edit of the key words names one that comes or goes.
type LoreEdit struct {
	Name *string
	Text *string
	Mode *LoadingMode

	AddKey    string
	RemoveKey string
}

// AddLoreEntry puts a new Lore entry, without a text and always on, at the end of the Lorebook.
func (w *World) AddLoreEntry(name, tag string) (ident.LoreKey, error) {
	name, key, err := newNamed(name, "Lore entry", tag)
	if err != nil {
		return "", err
	}
	added := LoreEntry{Key: ident.LoreKey(key), Name: name, Mode: LoadAlwaysOn}
	if _, ok := w.Lorebook.Entry(added.Key); ok {
		return "", keyTaken("Lore entry", key)
	}
	w.Lorebook.Entries = append(slices.Clone(w.Lorebook.Entries), added)
	return added.Key, nil
}

// EditLoreEntry changes the fields that edit names.
func (w *World) EditLoreEntry(key ident.LoreKey, edit LoreEdit) (AlsoChanged, error) {
	i := w.loreIndex(key)
	if i < 0 {
		return AlsoChanged{}, partMissing("Lore entry", string(key))
	}
	entry := w.Lorebook.Entries[i]
	if err := setName(&entry.Name, edit.Name, "Lore entry"); err != nil {
		return AlsoChanged{}, err
	}
	setText(&entry.Text, edit.Text)
	if mode := edit.Mode; mode != nil && *mode != entry.Mode {
		if err := checkLoadingMode(*mode); err != nil {
			return AlsoChanged{}, err
		}
		entry.Mode = *mode
	}
	entry.Keys = editKeys(entry.Keys, edit.AddKey, edit.RemoveKey)
	entries := slices.Clone(w.Lorebook.Entries)
	entries[i] = entry
	w.Lorebook.Entries = entries
	return AlsoChanged{}, nil
}

// DeleteLoreEntry takes a Lore entry out of the Lorebook, and out of each Objective and Trigger
// that names it.
func (w *World) DeleteLoreEntry(key ident.LoreKey) (AlsoChanged, error) {
	i := w.loreIndex(key)
	if i < 0 {
		return AlsoChanged{}, partMissing("Lore entry", string(key))
	}
	var changes AlsoChanged
	w.Lorebook.Entries = slices.Delete(slices.Clone(w.Lorebook.Entries), i, i+1)
	objectives := slices.Clone(w.Objectives)
	for i, o := range objectives {
		if slices.Contains(o.Material, key) {
			objectives[i].Material = without(o.Material, key)
			changes.Objectives = append(changes.Objectives, o.Key)
		}
	}
	w.Objectives = objectives
	w.unload(func(l *TriggerLoads) { l.Lore = without(l.Lore, key) }, &changes)
	return changes, nil
}

func (w World) loreIndex(key ident.LoreKey) int {
	return slices.IndexFunc(w.Lorebook.Entries, func(e LoreEntry) bool { return e.Key == key })
}

func checkLoadingMode(mode LoadingMode) error {
	if mode != LoadAlwaysOn && mode != LoadKeyed {
		return errtext.Errorf("A loading mode is always on or keyed, not “%s”.", mode)
	}
	return nil
}

func editKeys(keys []string, add, remove string) []string {
	if add = strings.TrimSpace(add); add != "" && !slices.Contains(keys, add) {
		keys = with(keys, add)
	}
	if slices.Contains(keys, remove) {
		keys = without(keys, remove)
	}
	return keys
}
