package errtext

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound             = errors.New("record not found")
	ErrInUse                = errors.New("record is in use")
	ErrReadOnly             = errors.New("built-in preset is read-only")
	ErrKeyReserved          = errors.New("shipped key is reserved by deletion")
	ErrDuplicateName        = errors.New("name already exists")
	ErrPresetModeNotAllowed = errors.New("preset does not allow this narrator mode")
	ErrInvalidInput         = errors.New("invalid input")
	ErrStorageLimit         = errors.New("in-memory storage limit reached")
	ErrDraftUsed            = errors.New("draft is already used")
)

type Error struct {
	msg     string
	wrapped error
	cause   error
}

func (e Error) Error() string {
	switch {
	case e.wrapped != nil:
		return e.wrapped.Error() + ": " + e.msg
	case e.cause != nil:
		return e.msg + ": " + e.cause.Error()
	default:
		return e.msg
	}
}

func (e Error) Unwrap() error {
	if e.wrapped != nil {
		return e.wrapped
	}
	return e.cause
}

func New(msg string) error {
	return Error{msg: msg}
}

func Errorf(format string, args ...any) error {
	return Error{msg: fmt.Sprintf(format, args...)}
}

func Wrap(sentinel error, msg string) error {
	return Error{msg: msg, wrapped: sentinel}
}

func Wrapf(sentinel error, format string, args ...any) error {
	return Error{msg: fmt.Sprintf(format, args...), wrapped: sentinel}
}

func WithCause(prefix string, cause error) error {
	return Error{msg: prefix, cause: cause}
}

func Message(err error) string {
	var e Error
	if errors.As(err, &e) {
		return e.msg
	}
	if err == nil {
		return ""
	}
	return err.Error()
}
