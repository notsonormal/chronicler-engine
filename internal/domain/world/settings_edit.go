package world

import "github.com/notsonormal/chronicler-engine/internal/domain/ident"

// SettingsEdit changes the fields of the World settings that are not nil.
type SettingsEdit struct {
	Name             *string
	Description      *string
	StoryFrame       *string
	WritingStyle     *string
	DefaultRoomImage *string
	NarratorMode     *NarratorMode
	Perspective      *Perspective
	Tense            *Tense
	OptionsAlwaysOn  *bool
	SystemPreset     *ident.PresetID
}

// EditSettings puts the fields of edit into the World. A World needs a name.
func (w *World) EditSettings(edit SettingsEdit) error {
	if err := setName(&w.Name, edit.Name, "World"); err != nil {
		return err
	}
	setText(&w.Description, edit.Description)
	setText(&w.StoryFrame, edit.StoryFrame)
	setText(&w.WritingStyle, edit.WritingStyle)
	setText(&w.DefaultRoomImage, edit.DefaultRoomImage)
	set(&w.NarratorMode, edit.NarratorMode)
	set(&w.Perspective, edit.Perspective)
	set(&w.Tense, edit.Tense)
	set(&w.OptionsAlwaysOn, edit.OptionsAlwaysOn)
	set(&w.SystemPreset, edit.SystemPreset)
	return nil
}

// set puts the new value into field, if there is one.
func set[T any](field, value *T) {
	if value != nil {
		*field = *value
	}
}
