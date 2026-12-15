// Package apperr is a refusal worth showing the person who asked: what went wrong, in their words, and which kind of wrong it was.
package apperr

import "fmt"

type Kind int

const (
	Invalid Kind = iota
	NotFound
	Taken
)

type Error struct {
	Kind    Kind
	Message string
}

func (err *Error) Error() string { return err.Message }

func Invalidf(format string, args ...any) error {
	return &Error{Kind: Invalid, Message: fmt.Sprintf(format, args...)}
}

func NotFoundf(format string, args ...any) error {
	return &Error{Kind: NotFound, Message: fmt.Sprintf(format, args...)}
}

func Takenf(format string, args ...any) error {
	return &Error{Kind: Taken, Message: fmt.Sprintf(format, args...)}
}
