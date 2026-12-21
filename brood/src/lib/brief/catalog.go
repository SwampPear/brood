package brief

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Where a project keeps what it carries for its agents.
const (
	SkillsFolder   = ".tools/.skills" // each skill a folder with a SKILL.md
	PersonasFolder = ".personas"      // each persona a folder with a PERSONA.md
)

// What a markdown file opens with, between its --- lines.
var frontmatter = regexp.MustCompile(`(?s)\A---\r?\n(.*?)\r?\n---`)

// A skill or a persona, by its folder and what its file says of it.
type Carried struct {
	Name        string // its folder, from the folder all of them are in
	Description string
}

// Returns the skills a project carries, which are workflows, by name. A skill's own folders are its scripts and references, so none of them is looked in for more.
func Skills(projectFolder string) []Carried {
	return carriedIn(filepath.Join(projectFolder, SkillsFolder), "SKILL.md", false)
}

// Returns the personas a project carries, which are voices, by name. A persona may hold more personas.
func Personas(projectFolder string) []Carried {
	return carriedIn(filepath.Join(projectFolder, PersonasFolder), "PERSONA.md", true)
}

// Returns every folder under one that holds a marker file, by name.
func carriedIn(folder, marker string, lookInsideFound bool) []Carried {
	found := scan(folder, "", marker, lookInsideFound)
	slices.SortFunc(found, func(a, b Carried) int { return strings.Compare(a.Name, b.Name) })

	return found
}

// Returns every folder under one that holds a marker file, each named with the prefix before its path. A folder that cannot be read holds none, and neither does a hidden one.
func scan(folder, prefix, marker string, lookInsideFound bool) []Carried {
	items, err := os.ReadDir(folder)
	if err != nil {
		return nil
	}

	found := []Carried{}
	for _, item := range items {
		if strings.HasPrefix(item.Name(), ".") || !item.IsDir() {
			continue
		}

		// keep a folder that holds the marker
		name := prefix + item.Name()
		inside := filepath.Join(folder, item.Name())
		text, err := os.ReadFile(filepath.Join(inside, marker))
		holdsMarker := err == nil
		if holdsMarker {
			found = append(found, Carried{Name: name, Description: descriptionIn(string(text), marker)})
		}

		// look for more inside it
		if !holdsMarker || lookInsideFound {
			found = append(found, scan(inside, name+"/", marker, lookInsideFound)...)
		}
	}

	return found
}

// Returns the description a marker file's frontmatter gives, or where to read one when it gives none.
func descriptionIn(text, marker string) string {
	opened := frontmatter.FindStringSubmatch(text)
	if opened != nil {
		for _, line := range strings.Split(opened[1], "\n") {
			said, isDescription := strings.CutPrefix(line, "description:")
			if said = strings.TrimSpace(said); isDescription && said != "" {
				return said
			}
		}
	}

	return "no description — read its " + marker
}
