// Reads and writes a file as a list of lines.

package fs

import (
	"os"
	"strings"
)

// Returns the file's lines.
func ReadLines(path string) ([]string, error) {
	// read file
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// trim space on each line
	lines := strings.Split(string(content), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}

	return lines, nil
}

// Replaces the file with the lines.
func WriteLines(path string, lines []string) error {
	// build file content from lines
	var content strings.Builder
	for _, line := range lines {
		content.WriteString(line + "\n")
	}

	// write file
	return os.WriteFile(path, []byte(content.String()), 0o644)
}
