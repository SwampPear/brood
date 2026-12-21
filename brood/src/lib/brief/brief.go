package brief

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/SwampPear/brood/brood/src/lib/project"
)

// What ends the brief for an agent given it as its first message, which would otherwise start working on the brief itself.
const firstMessageClosing = "That is the whole brief, given as your first message because this agent has no system prompt to hold it. Read it, say nothing about it, and wait for the person to tell you what they want."

// How the one reading a brief reaches brood.
type Surface string

const (
	OverHTTP Surface = "http" // from a shell, with curl
	OverMCP  Surface = "mcp"  // through brood's MCP tools, which also reach the other agents
)

// What an agent opened in a terminal is told about where it stands, before anybody tells it anything else.
type Brief struct {
	Surface    Surface
	URL        string         // brood's own
	Home       string         // the person's home folder, written as ~ wherever a path is in it, or empty when there is none
	Profile    string         // the open profile, or empty when none is
	Project    string         // the project's folder
	Folder     string         // where the shell starts
	Unattended bool           // it is for an agent's run, which nobody watches
	roots      []project.Root // the notes, then each repo's primary checkout
	skills     []Carried
	personas   []Carried
}

// Returns the brief for a shell that starts in the folder, with what the project holds read from disk.
func Of(surface Surface, url, profile, projectFolder, folder string) (Brief, error) {
	// read the notes and each repo's primary checkout
	roots, err := project.Roots(projectFolder)
	if err != nil {
		return Brief{}, err
	}
	roots = slices.DeleteFunc(roots, func(root project.Root) bool {
		return root.Name != project.ProjectRoot && root.Name != project.RepoRoot(root.Label)
	})

	// find the home, without which every path is written in full
	home, _ := os.UserHomeDir()

	return Brief{Surface: surface, URL: url, Home: home, Profile: profile, Project: projectFolder, Folder: folder, roots: roots, skills: Skills(projectFolder), personas: Personas(projectFolder)}, nil
}

// Returns the brief as the agent reads it: each section that has something to say, in order.
func (b Brief) Write() string {
	sections := []string{opening, b.place(), b.trees(), b.skillsCarried(), b.personasCarried(), b.asking(), b.branching()}
	if b.Surface == OverMCP {
		sections = append(sections, agents+"\n\n"+askingThePerson)
	}
	sections = append(sections, b.answering(), here)
	sections = slices.DeleteFunc(sections, func(section string) bool { return section == "" })

	return strings.Join(sections, "\n\n")
}

// Returns the brief as a first message, for an agent with no system prompt to put it in.
func AsFirstMessage(brief string) string {
	return brief + "\n\n" + firstMessageClosing
}

// Returns the brief as a TOML basic string, for Codex's -c flag, which parses its value as TOML. JSON's string escapes are a subset of TOML's, so a JSON string is one, once DEL, which JSON leaves bare and TOML refuses, is escaped too.
func AsTOMLString(brief string) string {
	// a string always marshals
	quoted, _ := json.Marshal(brief)

	return strings.ReplaceAll(string(quoted), "\x7f", `\u007f`)
}

// Returns the path with the person's home written as ~.
func (b Brief) tilde(path string) string {
	if b.Home == "" {
		return path
	}
	if path == b.Home {
		return "~"
	}
	if inside, within := strings.CutPrefix(path, b.Home+string(filepath.Separator)); within {
		return filepath.Join("~", inside)
	}

	return path
}

// Returns the rows as indented lines, with what each says lined up after the longest name.
func table(rows [][2]string) string {
	// find the longest name
	width := 0
	for _, row := range rows {
		width = max(width, utf8.RuneCountInString(row[0]))
	}

	// write each row
	lines := []string{}
	for _, row := range rows {
		padding := strings.Repeat(" ", width-utf8.RuneCountInString(row[0]))
		lines = append(lines, "  "+row[0]+padding+"  "+row[1])
	}

	return strings.Join(lines, "\n")
}

// Returns the path as one word of a shell's line.
func shellQuoted(path string) string {
	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}
