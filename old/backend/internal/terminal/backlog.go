package terminal

import (
	"bytes"
	"unicode/utf8"
)

const scrollback = 256 * 1024

// tail cuts the backlog on a line where it can, so what a returning pane replays does not open mid-line.
func tail(backlog []byte) []byte {
	if len(backlog) <= scrollback {
		return backlog
	}
	cut := len(backlog) - scrollback
	line := bytes.IndexByte(backlog[cut:], '\n')
	if line == -1 || line > 4096 {
		return backlog[boundary(backlog, cut):]
	}
	return backlog[cut+line+1:]
}

// characters splits off a trailing incomplete character. A trailing byte that can begin nothing valid counts as whole, so it cannot stall everything behind it.
func characters(data []byte) (whole, partial []byte) {
	for at := len(data) - 1; at >= 0 && len(data)-at < utf8.UTFMax; at-- {
		if !utf8.RuneStart(data[at]) {
			continue
		}
		if utf8.FullRune(data[at:]) {
			break
		}
		return data[:at], data[at:]
	}
	return data, nil
}

func boundary(backlog []byte, cut int) int {
	for at := cut; at < len(backlog) && at-cut < utf8.UTFMax; at++ {
		if utf8.RuneStart(backlog[at]) {
			return at
		}
	}
	return cut
}
