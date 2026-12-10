// Package automation is a project's automations, each a markdown file under automations/ whose frontmatter says where an agent runs and how often, and whose body is what the agent is told; and the runs brood has made of them.
package automation

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
)

const Dir = "automations"

const fileSuffix = ".md"

// Shortest is the least time between scheduled runs: the schedule is checked once a minute.
const Shortest = CheckEvery

type Automation struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
	Agent  string `json:"agent"`
	// Every is how long after its last run an active automation runs again, as Go writes a duration (30m, 24h); empty runs it only when asked.
	Every        string `json:"every"`
	Instructions string `json:"instructions"`
	// Problem is why the file cannot run as it stands, and empty when it can.
	Problem string `json:"problem"`
}

var frontmatter = regexp.MustCompile(`(?s)\A---\r?\n(.*?)\r?\n---[ \t]*(?:\r?\n|\z)`)

func Parse(name, text string) Automation {
	automation := Automation{Name: name}
	header := frontmatter.FindStringSubmatch(text)
	if header == nil {
		automation.Problem = "It has no frontmatter: start it with --- lines naming its agent."
		automation.Instructions = strings.TrimSpace(text)
		return automation
	}
	automation.Instructions = strings.TrimSpace(text[len(header[0]):])
	for line := range strings.SplitSeq(header[1], "\n") {
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(key) {
		case "active":
			automation.Active = value == "true"
		case "agent":
			automation.Agent = value
		case "every":
			automation.Every = value
		}
	}
	automation.Problem = problemOf(automation)
	return automation
}

func problemOf(automation Automation) string {
	if strings.ContainsAny(automation.Agent+automation.Every, "\r\n") {
		return "Its agent and every each take one line."
	}
	if _, known := config.AgentByID(automation.Agent); !known {
		return "Its agent " + strconv.Quote(automation.Agent) + " is not one brood runs."
	}
	if automation.Instructions == "" {
		return "It has no instructions."
	}
	if _, err := Interval(automation.Every); err != nil {
		return err.Error()
	}
	return ""
}

// Interval is how long an automation waits between scheduled runs, and 0 for one that runs only when asked.
func Interval(every string) (time.Duration, error) {
	if every == "" {
		return 0, nil
	}
	interval, err := time.ParseDuration(every)
	if err != nil || interval < Shortest {
		return 0, apperr.Invalidf("Every %q is not a duration of a minute or more, such as 30m or 24h.", every)
	}
	return interval, nil
}

func Format(automation Automation) string {
	lines := []string{
		"---",
		"active: " + strconv.FormatBool(automation.Active),
		"agent: " + automation.Agent,
		"every: " + automation.Every,
		"---",
		"",
		strings.TrimSpace(automation.Instructions),
		"",
	}
	return strings.Join(lines, "\n")
}

func fileOf(projectDir, name string) (string, error) {
	if name == "" || strings.ContainsAny(name, `/\:`) || strings.HasPrefix(name, ".") || strings.TrimSpace(name) != name {
		return "", apperr.Invalidf("%q cannot name an automation: use no slash, colon or leading dot.", name)
	}
	return filepath.Join(projectDir, Dir, name+fileSuffix), nil
}

func Read(projectDir, name string) (Automation, error) {
	file, err := fileOf(projectDir, name)
	if err != nil {
		return Automation{}, err
	}
	text, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return Automation{}, apperr.NotFoundf("There is no automation named %s.", name)
	}
	if err != nil {
		return Automation{}, err
	}
	return Parse(name, string(text)), nil
}

func List(projectDir string) ([]Automation, error) {
	items, err := os.ReadDir(filepath.Join(projectDir, Dir))
	if errors.Is(err, fs.ErrNotExist) {
		return []Automation{}, nil
	}
	if err != nil {
		return nil, err
	}
	automations := []Automation{}
	for _, item := range items {
		name, isOne := strings.CutSuffix(item.Name(), fileSuffix)
		if !isOne || item.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		automation, err := Read(projectDir, name)
		if err != nil {
			return nil, err
		}
		automations = append(automations, automation)
	}
	slices.SortFunc(automations, func(a, b Automation) int { return strings.Compare(a.Name, b.Name) })
	return automations, nil
}

// Write saves an automation as its file, refusing one that could not run, so the page cannot write what the schedule would skip.
func Write(projectDir string, automation Automation) (Automation, error) {
	file, err := fileOf(projectDir, automation.Name)
	if err != nil {
		return Automation{}, err
	}
	automation.Instructions = strings.TrimSpace(automation.Instructions)
	if problem := problemOf(automation); problem != "" {
		return Automation{}, apperr.Invalidf("%s", problem)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return Automation{}, err
	}
	if err := os.WriteFile(file, []byte(Format(automation)), 0o644); err != nil {
		return Automation{}, err
	}
	return automation, nil
}

func Delete(projectDir, name string) error {
	file, err := fileOf(projectDir, name)
	if err != nil {
		return err
	}
	if err := os.Remove(file); errors.Is(err, fs.ErrNotExist) {
		return apperr.NotFoundf("There is no automation named %s.", name)
	} else {
		return err
	}
}
