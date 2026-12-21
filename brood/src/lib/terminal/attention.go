package terminal

import (
	"bytes"
	"regexp"
)

// The start of an OSC payload is enough to tell a notification from a title or a progress report.
const oscKept = 16

// What a terminal sends without a key being pressed: focus changes, mouse reports, and its answers to a program's queries (cursor position, device attributes, modes, colours, capabilities).
var terminalReport = regexp.MustCompile(`^(?:` +
	`\x1b\[[IO]` +
	`|\x1b\[<\d+;\d+;\d+[Mm]` +
	`|\x1b\[M[\x20-\x{ff}]{3}` +
	`|\x1b\[\d+;\d+R` +
	`|\x1b\[[?>][\d;]*c` +
	`|\x1b\[\?[\d;]*\$y` +
	`|\x1b\[\?\d*u` +
	`|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)` +
	`|\x1bP[^\x1b]*\x1b\\` +
	`)+$`)

// Where a scan stands in an escape sequence.
type escape int

const (
	escapePlain     escape = iota // in none
	escapeBegun                   // after an ESC
	escapeOSC                     // in an OSC's payload
	escapeOSCEnding               // after an ESC in an OSC, which a backslash makes its end
)

// Finds where a program asks for the person: a bell, or an OSC 9 or OSC 777 notification. A bell that ends an OSC is its terminator. It reads a stream in pieces, so a sequence may span reads.
type attention struct {
	escape  escape
	payload []byte // the start of the OSC being read
}

// Reads the next piece of the stream, and reports whether it asked for the person.
func (a *attention) scan(data []byte) bool {
	called := false
	for _, char := range data {
		switch a.escape {
		case escapePlain:
			if char == 0x1b {
				a.escape = escapeBegun
			}
			called = called || char == 0x07
		case escapeBegun:
			a.escape = escapePlain
			if char == ']' {
				a.escape = escapeOSC
				a.payload = a.payload[:0]
			}
		case escapeOSC:
			called = a.scanOSC(char) || called
		case escapeOSCEnding:
			a.escape = escapePlain
			called = (char == '\\' && a.isNotification()) || called
		}
	}

	return called
}

// Reads the next byte of an OSC, and reports whether it ended a notification.
func (a *attention) scanOSC(char byte) bool {
	switch char {
	case 0x07:
		a.escape = escapePlain

		return a.isNotification()
	case 0x1b:
		a.escape = escapeOSCEnding
	default:
		if len(a.payload) < oscKept {
			a.payload = append(a.payload, char)
		}
	}

	return false
}

// Reports whether the OSC just read is a notification. ConEmu numbers its own OSC 9 extensions, progress (9;4) and the working folder (9;9) among them, and a notification is text.
func (a *attention) isNotification() bool {
	text, isOSC9 := bytes.CutPrefix(a.payload, []byte("9;"))
	if !isOSC9 {
		return bytes.HasPrefix(a.payload, []byte("777;notify"))
	}

	// tell ConEmu's numbered code from text
	digits := 0
	for digits < len(text) && text[digits] >= '0' && text[digits] <= '9' {
		digits++
	}
	isCode := digits > 0 && (digits == len(text) || text[digits] == ';')

	return !isCode
}

// Reports whether data is only what a terminal sends on its own, never a key.
func isTerminalReport(data string) bool {
	return terminalReport.MatchString(data)
}
