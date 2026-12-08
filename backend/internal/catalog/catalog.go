// Package catalog lists what a project carries for its agents: the skills under .tools/.skills and the personas under .personas, each named by its folder and described by its frontmatter.
package catalog

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	SkillsDir   = ".tools/.skills"
	PersonasDir = ".personas"
)

type Entry struct {
	Name        string
	Description string
}

var frontmatter = regexp.MustCompile(`(?s)\A---\r?\n(.*?)\r?\n---`)

func describedBy(file, fallback string) (string, bool) {
	body, err := os.ReadFile(file)
	if err != nil {
		return "", false
	}
	header := frontmatter.FindStringSubmatch(string(body))
	if header == nil {
		return fallback, true
	}
	for line := range strings.SplitSeq(header[1], "\n") {
		if said, found := strings.CutPrefix(line, "description:"); found && strings.TrimSpace(said) != "" {
			return strings.TrimSpace(said), true
		}
	}
	return fallback, true
}

// A skill's own folders are its scripts and references, so the walk stops at one; a persona may hold more personas whether or not it is one.
func scan(dir, marker, fallback string, descendIntoFound bool) []Entry {
	found := []Entry{}
	var walk func(dir, prefix string)
	walk = func(dir, prefix string) {
		items, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, item := range items {
			if !item.IsDir() || strings.HasPrefix(item.Name(), ".") {
				continue
			}
			full := filepath.Join(dir, item.Name())
			name := item.Name()
			if prefix != "" {
				name = prefix + "/" + name
			}
			description, isOne := describedBy(filepath.Join(full, marker), fallback)
			if isOne {
				found = append(found, Entry{Name: name, Description: description})
			}
			if !isOne || descendIntoFound {
				walk(full, name)
			}
		}
	}
	walk(dir, "")
	slices.SortFunc(found, func(a, b Entry) int { return strings.Compare(a.Name, b.Name) })
	return found
}

func Skills(project string) []Entry {
	return scan(filepath.Join(project, SkillsDir), "SKILL.md", "no description — read its SKILL.md", false)
}

func Personas(project string) []Entry {
	return scan(filepath.Join(project, PersonasDir), "PERSONA.md", "no description — read its PERSONA.md", true)
}
