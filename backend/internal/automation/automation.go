// Package automation is a project's automations, each a markdown file under automations/ whose frontmatter says which agent runs it, and whose body is what the agent is told; and the runs brood has made of them.
package automation

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/file"
	"github.com/SwampPear/brood/backend/internal/terminalagent"
)

const Dir = "automations"

var store = file.Named[Automation]{Dir: Dir, Noun: "automation", NounWithArticle: "an automation", Parse: Parse}

type Automation struct {
	Name          string `json:"name"`
	TerminalAgent string `json:"agent"`
	// Model is the model the agent starts on, as its --model takes it, and empty for the agent's own.
	Model        string `json:"model,omitempty"`
	Instructions string `json:"instructions"`
	// Problem is why the file cannot run as it stands, and empty when it can.
	Problem string `json:"problem"`
}

// header is an automation's frontmatter. Triggers and Every are how a file from before procedures held every schedule said its own, read to say so and never written.
type header struct {
	TerminalAgent string      `yaml:"agent"`
	Model         string      `yaml:"model,omitempty"`
	Triggers      []yaml.Node `yaml:"triggers,omitempty"`
	Every         string      `yaml:"every,omitempty"`
}

const scheduledProblem = "Its file gives it a schedule, which only a procedure has now: make a procedure whose trigger starts it, then save it here to take the schedule out of its file."

func (read header) isScheduled() bool {
	return read.Every != "" || slices.ContainsFunc(read.Triggers, func(trigger yaml.Node) bool {
		return trigger.Kind != yaml.ScalarNode || trigger.Value != ManualKind
	})
}

func Parse(name, text string) Automation {
	automation := Automation{Name: name}
	found := file.Frontmatter.FindStringSubmatch(text)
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
	automation.TerminalAgent, automation.Model = read.TerminalAgent, read.Model
	automation.Problem = problemOf(automation)
	if automation.Problem == "" && read.isScheduled() {
		automation.Problem = scheduledProblem
	}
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
	return ""
}

func Format(automation Automation) (string, error) {
	var written strings.Builder
	encoder := yaml.NewEncoder(&written)
	encoder.SetIndent(2)
	if err := encoder.Encode(header{TerminalAgent: automation.TerminalAgent, Model: automation.Model}); err != nil {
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

// Write saves an automation as its file, refusing one that could not run.
func Write(projectDir string, automation Automation) (Automation, error) {
	if err := store.CheckName(automation.Name); err != nil {
		return Automation{}, err
	}
	automation.Instructions = strings.TrimSpace(automation.Instructions)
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
