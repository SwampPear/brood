package transport

import (
	"errors"
	"io"
	"strings"

	"github.com/SwampPear/brood/code/auth"
)

const (
	introductionPrefix  = "caller: "
	longestIntroduction = 128
)

// introduce writes the line that tells brood who is calling.
func introduce(connection io.Writer, caller auth.Caller) error {
	_, err := io.WriteString(connection, introductionPrefix+caller.Name()+"\n")
	return err
}

// readIntroduction reads the line that says who is calling, one byte at a time
// so the HTTP request after it stays unread.
func readIntroduction(connection io.Reader) (auth.Caller, error) {
	var line []byte
	next := make([]byte, 1)
	for {
		if _, err := io.ReadFull(connection, next); err != nil {
			return auth.Caller{}, err
		}
		if next[0] == '\n' {
			break
		}
		if len(line) == longestIntroduction {
			return auth.Caller{}, errors.New("the introduction is too long")
		}
		line = append(line, next[0])
	}
	name, found := strings.CutPrefix(string(line), introductionPrefix)
	if !found {
		return auth.Caller{}, errors.New("the connection did not say who is calling")
	}
	return auth.Named(name)
}
