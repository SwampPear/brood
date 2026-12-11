// Package automation is a project's automations, each a markdown file under automations/ whose frontmatter says which agent runs it and what triggers it, and whose body is what the agent is told; and the runs brood has made of them.
package automation

import (
	"strconv"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/files"
	"github.com/SwampPear/brood/backend/internal/terminalagent"
)

const Dir = "automations"

var store = files.Named[Automation]{Dir: Dir, Noun: "automation", NounWithArticle: "an automation", Parse: Parse}

type Automation struct {
	Name          string `json:"name"`
	Active        bool   `json:"active"`
	TerminalAgent string `json:"agent"`
	// Model is the model the agent starts on, as its --model takes it, and empty for the agent's own.
	Model string `json:"model,omitempty"`
	// Triggers are the ways an active automation starts on its own, any one of which starts it; none runs it only when asked.
	Triggers     []Trigger `json:"triggers"`
	Instructions string    `json:"instructions"`
	// Problem is why the file cannot run as it stands, and empty when it can.
	Problem string `json:"problem"`
}

// header is an automation's frontmatter. Every is how a file from before triggers said its one schedule, read as an every trigger and never written.
type header struct {
	Active        bool      `yaml:"active"`
	TerminalAgent string    `yaml:"agent"`
	Model         string    `yaml:"model,omitempty"`
	Triggers      []Trigger `yaml:"triggers"`
	Every         string    `yaml:"every,omitempty"`
}

func Parse(name, text string) Automation {
	automation := Automation{Name: name, Triggers: []Trigger{}}
	found := files.Frontmatter.FindStringSubmatch(text)
	if found == nil {
		automation.Problem = "It has no frontmatter: start it with --- lines naming its agent."
		automation.Instructions = strings.TrimSpace(text)
		return automation
	}
	automation.Instructions = strings.TrimSpace(text[len(found[0]):])
	var read header
	if err := yaml.Unmarshal([]byte(found[1]), &read); err != nil {
		automation.Problem = "Its frontmatter does not read: " + err.Error()
		return automation
	}
	automation.Active, automation.TerminalAgent, automation.Model = read.Active, read.TerminalAgent, read.Model
	if read.Triggers != nil {
		automation.Triggers = read.Triggers
	} else if read.Every != "" {
		automation.Triggers = []Trigger{{Kind: EveryKind, Config: read.Every}}
	}
	automation.Problem = problemOf(automation)
	return automation
}

func problemOf(automation Automation) string {
	if _, known := terminalagent.ByID(automation.TerminalAgent); !known {
		return "Its agent " + strconv.Quote(automation.TerminalAgent) + " is not one brood runs."
	}
	if strings.ContainsFunc(automation.Model, unicode.IsSpace) {
		return "Its model " + strconv.Quote(automation.Model) + " has a space in it: name one model."
	}
	if automation.Instructions == "" {
		return "It has no instructions."
	}
	for _, trigger := range automation.Triggers {
		if err := CheckTrigger(trigger); err != nil {
			return err.Error()
		}
	}
	return ""
}

func Format(automation Automation) (string, error) {
	var written strings.Builder
	encoder := yaml.NewEncoder(&written)
	encoder.SetIndent(2)
	triggers := automation.Triggers
	if triggers == nil {
		triggers = []Trigger{}
	}
	if err := encoder.Encode(header{Active: automation.Active, TerminalAgent: automation.TerminalAgent, Model: automation.Model, Triggers: triggers}); err != nil {
		return "", err
	}
	return "---\n" + written.String() + "---\n\n" + strings.TrimSpace(automation.Instructions) + "\n", nil
}

func Read(projectDir, name string) (Automation, error) {
	return store.Read(projectDir, name)
}

func List(projectDir string) ([]Automation, error) {
	return store.List(projectDir)
}

// Create saves a new automation, refusing a name whose file is there already, so a draft cannot overwrite one saved. On a disk that ignores case, a name that differs only in case finds the same file and is refused as well.
func Create(projectDir string, automation Automation) (Automation, error) {
	if err := store.RefuseTaken(projectDir, automation.Name); err != nil {
		return Automation{}, err
	}
	return Write(projectDir, automation)
}

// Write saves an automation as its file, refusing one that could not run, so the page cannot write what the schedule would skip.
func Write(projectDir string, automation Automation) (Automation, error) {
	if err := store.CheckName(automation.Name); err != nil {
		return Automation{}, err
	}
	automation.Instructions = strings.TrimSpace(automation.Instructions)
	if automation.Triggers == nil {
		automation.Triggers = []Trigger{}
	}
	if problem := problemOf(automation); problem != "" {
		return Automation{}, apperr.Invalidf("%s", problem)
	}
	text, err := Format(automation)
	if err != nil {
		return Automation{}, err
	}
	if err := store.Write(projectDir, automation.Name, text); err != nil {
		return Automation{}, err
	}
	return automation, nil
}

func Delete(projectDir, name string) error {
	return store.Delete(projectDir, name)
}
