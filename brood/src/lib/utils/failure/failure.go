package failure

import (
	"errors"
	"fmt"
)

// What went wrong, which decides how the one who asked is answered.
type Kind int

const (
	KindRefused  Kind = iota // what was asked for is not allowed: every error not made here
	KindNotFound             // what was asked for does not exist
	KindTaken                // the name asked for is in use
	KindInternal             // brood itself failed, whatever was asked
)

// An error of a kind other than refused.
type failure struct {
	kind Kind
	err  error
}

// Returns the message.
func (f failure) Error() string {
	return f.err.Error()
}

// Returns the error inside.
func (f failure) Unwrap() error {
	return f.err
}

// Returns an error for something that does not exist.
func NotFound(format string, values ...any) error {
	return failure{kind: KindNotFound, err: fmt.Errorf(format, values...)}
}

// Returns an error for a name already in use.
func Taken(format string, values ...any) error {
	return failure{kind: KindTaken, err: fmt.Errorf(format, values...)}
}

// Returns an error for a failure of brood's own, such as a file it could not write.
func Internal(format string, values ...any) error {
	return failure{kind: KindInternal, err: fmt.Errorf(format, values...)}
}

// Returns the kind of an error.
func KindOf(err error) Kind {
	var known failure
	if errors.As(err, &known) {
		return known.kind
	}

	return KindRefused
}
