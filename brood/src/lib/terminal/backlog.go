package terminal

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// How much of what a shell has said is kept.
const scrollback = 256 * 1024

// A line longer than this is cut, not dropped.
const longestLine = 4096

// What a shell has said, kept so a page coming back can be shown it.
type backlog struct {
	said string
}

// Adds what the shell said. The backlog is trimmed only at twice the size kept, so a flood does not move the whole of it on every read.
func (b *backlog) push(said string) {
	b.said += said
	if len(b.said) > 2*scrollback {
		b.said = strings.Clone(b.replay())
	}
}

// Returns the last scrollback of what was said, cut on a line where it can be, so a replay does not open mid-line.
func (b *backlog) replay() string {
	if len(b.said) <= scrollback {
		return b.said
	}

	// cut on a whole character
	start := len(b.said) - scrollback
	for !utf8.RuneStart(b.said[start]) {
		start++
	}
	kept := b.said[start:]

	// cut on a line
	if line := strings.IndexByte(kept, '\n'); line >= 0 && line <= longestLine {
		return kept[line+1:]
	}

	return kept
}

// Returns the whole characters in what was read, and the bytes of a trailing incomplete one for the next read: a read ends wherever the kernel had bytes. Bytes that can begin nothing valid are replaced, so they cannot stall everything behind them.
func takeCharacters(read []byte) (string, []byte) {
	// find a character cut short at the end
	whole := len(read)
	for start := len(read) - 1; start >= 0 && start >= len(read)-utf8.UTFMax; start-- {
		if utf8.RuneStart(read[start]) {
			if !utf8.FullRune(read[start:]) {
				whole = start
			}
			break
		}
	}

	return strings.ToValidUTF8(string(read[:whole]), "\uFFFD"), slices.Clone(read[whole:])
}
