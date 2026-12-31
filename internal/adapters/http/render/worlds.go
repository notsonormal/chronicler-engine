package render

import "github.com/notsonormal/chronicler-engine/internal/application/views"

type worldsPanelData struct {
	views.WorldsPanel
	Story *storyEditorData
}

func (r *Renderer) Worlds(v views.WorldsPanel) (string, error) {
	data := worldsPanelData{WorldsPanel: v}
	if v.Story != nil {
		data.Story = buildStoryEditorData(v.Story)
	}
	return r.run("worlds", data)
}

func (r *Renderer) WorldForm(v views.WorldForm) (string, error) {
	return r.run("world-form", v)
}

func (r *Renderer) WorldImportForm() (string, error) {
	return r.run("world-import-form", nil)
}

func (r *Renderer) CharacterForm(v views.CharacterForm) (string, error) {
	return r.run("character-form", v)
}

func (r *Renderer) CharacterDeleteConfirm(v views.CharacterDeleteConfirm) (string, error) {
	return r.run("character-delete-confirm", v)
}

func (r *Renderer) CopyDialog(v views.CopyDialog) (string, error) {
	return r.run("copy-dialog", v)
}

func (r *Renderer) PersonaForm(v views.PersonaForm) (string, error) {
	return r.run("persona-form", v)
}

func (r *Renderer) TriggerForm(v views.TriggerForm) (string, error) {
	return r.run("trigger-form", v)
}
