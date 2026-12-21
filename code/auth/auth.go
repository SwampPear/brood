package auth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	introductionPrefix = "caller: "
	longestName        = 64
	owner              = "owner"
)

type callerKey struct{}

func isValidName(name string) bool {
	if name == "" || len(name) > longestName {
		return false
	}
	for _, character := range name {
		isLetterOrDigit := character < 128 && (character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9')
		if !isLetterOrDigit && !strings.ContainsRune("-_.", character) {
			return false
		}
	}
	return true
}

type Caller struct {
	name string
}

func Owner() Caller {
	return Caller{name: owner}
}

func Named(name string) (Caller, error) {
	if !isValidName(name) {
		return Caller{}, fmt.Errorf("%q is not a caller name: use 1 to %d letters, digits, '-', '_' or '.'", name, longestName)
	}
	return Caller{name: name}, nil
}

func (c Caller) Name() string {
	return c.name
}

func WithCaller(ctx context.Context, caller Caller) context.Context {
	return context.WithValue(ctx, callerKey{}, caller)
}

func CallerFrom(ctx context.Context) (Caller, bool) {
	caller, ok := ctx.Value(callerKey{}).(Caller)
	return caller, ok
}

func Introduce(connection io.Writer, caller Caller) error {
	_, err := io.WriteString(connection, introductionPrefix+caller.name+"\n")
	return err
}

func ReadIntroduction(connection io.Reader) (Caller, error) {
	longestLine := len(introductionPrefix) + longestName
	line := make([]byte, 0, longestLine)
	next := make([]byte, 1)
	for {
		if _, err := io.ReadFull(connection, next); err != nil {
			return Caller{}, err
		}
		if next[0] == '\n' {
			break
		}
		if len(line) == longestLine {
			return Caller{}, errors.New("the introduction is too long")
		}
		line = append(line, next[0])
	}
	name, found := strings.CutPrefix(string(line), introductionPrefix)
	if !found {
		return Caller{}, errors.New("the connection did not say who is calling")
	}
	return Named(name)
}
