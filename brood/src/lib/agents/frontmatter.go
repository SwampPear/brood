package agents

import (
	"strings"
	"unicode"
)

// The line that opens a file's frontmatter, and the one that closes it.
const frontmatterFence = "---"

// Returns the keys a markdown file opens with, between two --- lines, the text under them, and whether it opens with any. Only flat keys are read: an indented line or a list's item belongs to the key above it and is passed over.
func frontmatterOf(text string) (map[string]string, string, bool) {
	// find the lines between the fences
	lines := strings.Split(text, "\n")
	if !isFence(lines[0]) {
		return nil, "", false
	}
	closing := -1
	for i, line := range lines[1:] {
		if isFence(line) {
			closing = i + 1
			break
		}
	}
	if closing < 0 {
		return nil, "", false
	}

	// read each flat key
	keys := map[string]string{}
	for _, line := range lines[1:closing] {
		key, value, isKey := strings.Cut(line, ":")
		if !isKey || strings.ContainsAny(line[:1], " \t-#") {
			continue
		}
		keys[strings.TrimSpace(key)] = unquoted(strings.TrimSpace(value))
	}

	return keys, strings.Join(lines[closing+1:], "\n"), true
}

// Reports whether a line is one that opens or closes a frontmatter.
func isFence(line string) bool {
	return strings.TrimRightFunc(line, unicode.IsSpace) == frontmatterFence
}

// Returns a value without the quotes around it, when it has a pair of them.
func unquoted(value string) string {
	for _, quote := range []string{`"`, `'`} {
		if len(value) >= 2 && strings.HasPrefix(value, quote) && strings.HasSuffix(value, quote) {
			return value[1 : len(value)-1]
		}
	}

	return value
}
