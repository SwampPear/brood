// Package screen draws what the brood command shows in the terminal.
package screen

import (
	"strings"
	"unicode/utf8"
)

const clear = "\x1b[H\x1b[2J"

func Starting() string {
	return clear + box([]string{"brood", "starting…"})
}

func Ready(site string) string {
	return clear + box([]string{"brood", site})
}

func box(lines []string) string {
	width := 0
	for _, line := range lines {
		width = max(width, utf8.RuneCountInString(line))
	}
	var drawn strings.Builder
	drawn.WriteString("\n  ╭" + strings.Repeat("─", width+4) + "╮\n")
	for _, line := range lines {
		drawn.WriteString("  │  " + line + strings.Repeat(" ", width-utf8.RuneCountInString(line)) + "  │\n")
	}
	drawn.WriteString("  ╰" + strings.Repeat("─", width+4) + "╯\n\n")
	return drawn.String()
}
