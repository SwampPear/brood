// Package markdown reads the parts of a markdown file that are not prose.
package markdown

import (
	"errors"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var frontmatter = regexp.MustCompile(`(?s)\A---\r?\n(.*?)\r?\n---[ \t]*(?:\r?\n|\z)`)

// ErrNoFrontmatter is ReadFrontmatter's answer for a text that does not start with --- lines.
var ErrNoFrontmatter = errors.New("no frontmatter")

// ReadFrontmatter reads the YAML between a text's opening --- lines into header and answers the body after them, trimmed; with no frontmatter it answers the whole text, trimmed, and ErrNoFrontmatter.
func ReadFrontmatter(text string, header any) (string, error) {
	found := frontmatter.FindStringSubmatch(text)
	if found == nil {
		return strings.TrimSpace(text), ErrNoFrontmatter
	}
	body := strings.TrimSpace(text[len(found[0]):])
	if err := yaml.Unmarshal([]byte(found[1]), header); err != nil {
		return body, errors.New("Its frontmatter does not read: " + err.Error())
	}
	return body, nil
}
