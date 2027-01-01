package ports

import (
	"errors"
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
)

var (
	ErrNotLastMessage      = errors.New("message is not the last message")
	ErrCannotDeleteOpening = errors.New("cannot delete the opening message")
	ErrInvalidDraftIndex   = errors.New("draft index out of range")
	ErrUnknownImage        = errors.New("referenced uploaded image does not exist")
	ErrMissingSettings     = errors.New("settings record is missing")
	ErrSchemaTooNew        = errors.New("database schema version is newer than this binary")
	ErrDatabaseLocked      = errors.New("database file is already locked")
	ErrPersonaMismatch     = errors.New("persona cannot play in the selected world")
	ErrStorageLimit        = errtext.ErrStorageLimit
)

type ReadError struct {
	Record failure.Record
	Err    error
}

func (e *ReadError) Error() string {
	return "cannot read the " + string(e.Record) + ": " + e.Err.Error()
}

func (e *ReadError) Unwrap() error { return e.Err }

type PresetInUseError struct {
	ModeDefault bool
	WorldCount  int
	GameCount   int
}

func (e *PresetInUseError) Error() string {
	switch {
	case e.ModeDefault:
		return "Preset is a mode default; change the default before deleting"
	case e.WorldCount == 1:
		return "Cannot delete preset used by 1 World"
	case e.WorldCount > 1:
		return fmt.Sprintf("Cannot delete preset used by %d Worlds", e.WorldCount)
	case e.GameCount == 1:
		return "Cannot delete preset used by 1 game"
	default:
		return fmt.Sprintf("Cannot delete preset used by %d games", e.GameCount)
	}
}

func (e *PresetInUseError) Unwrap() error { return errtext.ErrInUse }

type ImportCollisionError struct {
	Record failure.Record
	Key    string
	Err    error
}

func (e *ImportCollisionError) Error() string {
	return fmt.Sprintf("%s: %s %q", e.Err.Error(), e.Record, e.Key)
}

func (e *ImportCollisionError) Unwrap() error { return e.Err }
