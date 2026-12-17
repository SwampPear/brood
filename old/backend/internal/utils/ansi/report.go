package ansi

import "regexp"

// What a terminal sends without a key being pressed: focus changes, mouse reports, and its answers to a program's queries (cursor position, device attributes, modes, colours, capabilities).
var terminalReport = regexp.MustCompile(`^(?:` +
	`\x1b\[[IO]` +
	`|\x1b\[<\d+;\d+;\d+[Mm]` +
	`|\x1b\[M[\x20-\xff]{3}` +
	`|\x1b\[\d+;\d+R` +
	`|\x1b\[[?>][\d;]*c` +
	`|\x1b\[\?[\d;]*\$y` +
	`|\x1b\[\?\d*u` +
	`|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)` +
	`|\x1bP[^\x1b]*\x1b\\` +
	`)+$`)

// IsTerminalReport is whether data is only what a terminal sends on its own, never a key.
func IsTerminalReport(data string) bool {
	return terminalReport.MatchString(data)
}
