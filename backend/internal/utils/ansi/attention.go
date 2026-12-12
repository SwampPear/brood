// Package ansi reads the escape sequences that pass between a terminal and the program it runs.
package ansi

import "bytes"

type escape int

const (
	plain escape = iota
	afterEscape
	inOSC
	afterEscapeInOSC
)

// The start of an OSC payload is enough to tell a notification from a title or a progress report.
const oscKept = 16

// ConEmu numbers its own OSC 9 extensions, progress (9;4) and the working folder (9;9) among them; a notification is text.
func isConEmuCode(text []byte) bool {
	digits := 0
	for digits < len(text) && text[digits] >= '0' && text[digits] <= '9' {
		digits++
	}
	return digits > 0 && (digits == len(text) || text[digits] == ';')
}

func (seen *Attention) endOSC() bool {
	seen.escape = plain
	if text, isNine := bytes.CutPrefix(seen.payload, []byte("9;")); isNine {
		return !isConEmuCode(text)
	}
	return bytes.HasPrefix(seen.payload, []byte("777;notify"))
}

// Attention finds where a program asks for the person: a bell, or an OSC 9 or OSC 777 notification. ConEmu's numbered OSC 9 codes are reports, not calls, and a bell that ends an OSC is its terminator. It reads a stream in pieces, so a sequence may span reads.
type Attention struct {
	escape  escape
	payload []byte
}

// Scan reads the next piece of the stream and answers whether it asked for the person.
func (seen *Attention) Scan(data []byte) bool {
	called := false
	for _, char := range data {
		switch seen.escape {
		case plain:
			if char == 0x1b {
				seen.escape = afterEscape
			} else if char == 0x07 {
				called = true
			}
		case afterEscape:
			if char == ']' {
				seen.escape = inOSC
				seen.payload = seen.payload[:0]
			} else {
				seen.escape = plain
			}
		case inOSC:
			if char == 0x07 {
				called = seen.endOSC() || called
			} else if char == 0x1b {
				seen.escape = afterEscapeInOSC
			} else if len(seen.payload) < oscKept {
				seen.payload = append(seen.payload, char)
			}
		case afterEscapeInOSC:
			if char == '\\' {
				called = seen.endOSC() || called
			} else {
				seen.escape = plain
			}
		}
	}
	return called
}
