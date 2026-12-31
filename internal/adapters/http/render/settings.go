package render

import "github.com/notsonormal/chronicler-engine/internal/application/views"

type ConnectionTestResult struct {
	BackendName string
	ModelName   string
	ElapsedMs   int64
	Error       string
	PopoverID   string
}

type ConnectionTestDialog struct {
	ConnectionName string
	Result         ConnectionTestResult
}

func (r *Renderer) Settings(v views.SettingsPanel) (string, error) { return r.run("settings", v) }

func (r *Renderer) PromptStorageEnableDialog() (string, error) {
	return r.run("prompt-storage-enable-dialog", nil)
}

func (r *Renderer) PromptStoragePurgeDialog() (string, error) {
	return r.run("prompt-storage-purge-dialog", nil)
}

func (r *Renderer) ConnectionForm(v views.ConnectionForm) (string, error) {
	return r.run("connection-form", v)
}

func (r *Renderer) ConnectionTestResult(v ConnectionTestResult) (string, error) {
	return r.run("connection-test-result", v)
}

func (r *Renderer) ConnectionTestDialog(v ConnectionTestDialog) (string, error) {
	return r.run("connection-test-dialog", v)
}

func (r *Renderer) LLMMessages(v views.LLMMessagesPanel) (string, error) {
	return r.run("llm-messages", v)
}

func (r *Renderer) LLMMessageRecord(v views.LLMMessageRecord) (string, error) {
	return r.run("llm-message-record", v)
}

func (r *Renderer) PromptPresets(v views.PromptPresetsPanel) (string, error) {
	return r.run("prompt-presets", v)
}

func (r *Renderer) PromptPresetAddForm(v views.PromptPresetAddForm) (string, error) {
	return r.run("prompt-preset-add-form", v)
}

func (r *Renderer) PromptPresetEditForm(v views.PromptPresetEditForm) (string, error) {
	return r.run("prompt-preset-edit-form", v)
}

func (r *Renderer) PromptPresetViewForm(v views.PromptPresetViewForm) (string, error) {
	return r.run("prompt-preset-view-form", v)
}
