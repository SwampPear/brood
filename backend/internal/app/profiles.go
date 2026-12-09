package app

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/home"
)

var (
	hexColor  = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	themeName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

func assertLooks(profile config.Profile) error {
	if !hexColor.MatchString(profile.Color) {
		return apperr.Invalidf("%q is not a colour written as #rrggbb.", profile.Color)
	}
	if !themeName.MatchString(profile.Theme) {
		return apperr.Invalidf("%q is not a theme name.", profile.Theme)
	}
	return nil
}

// savedProfile is what profile.json holds: a profile without its name, which is its folder's.
type savedProfile struct {
	Color         string            `json:"color"`
	Theme         string            `json:"theme"`
	AgentCommands map[string]string `json:"agentCommands"`
	Nudges        map[string]bool   `json:"nudges,omitempty"`
	Mother        *savedMother      `json:"mother,omitempty"`
}

type savedMother struct {
	Agent          string `json:"agent"`
	PassphraseHash string `json:"passphraseHash"`
	PassphraseSalt string `json:"passphraseSalt"`
}

func writeProfile(dir string, profile config.Profile) error {
	saved := savedProfile{Color: profile.Color, Theme: profile.Theme, AgentCommands: profile.AgentCommands, Nudges: profile.Nudges}
	if mother := profile.Mother; mother != nil {
		saved.Mother = &savedMother{Agent: mother.Agent, PassphraseHash: mother.PassphraseHash, PassphraseSalt: mother.PassphraseSalt}
	}
	return config.WriteJSON(filepath.Join(dir, home.ProfileFile), saved)
}

// profileDir is a profile's folder, refused when the home has no folder of that name holding a profile.json.
func (workspace *Workspace) profileDir(name string) (string, error) {
	dir, err := home.Find("profile", workspace.Home, name)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(filepath.Join(dir, home.ProfileFile))
	if errors.Is(err, fs.ErrNotExist) || err == nil && info.IsDir() {
		return "", apperr.NotFoundf("There is no profile named %s.", name)
	}
	return dir, err
}

func (workspace *Workspace) readProfile(name string) (config.Profile, error) {
	dir, err := workspace.profileDir(name)
	if err != nil {
		return config.Profile{}, err
	}
	body, err := os.ReadFile(filepath.Join(dir, home.ProfileFile))
	if err != nil {
		return config.Profile{}, err
	}
	var saved savedProfile
	if err := json.Unmarshal(body, &saved); err != nil {
		return config.Profile{}, apperr.Invalidf("%s does not parse: %s", filepath.Join(dir, home.ProfileFile), err)
	}
	profile := config.Profile{Name: name, Color: saved.Color, Theme: saved.Theme, AgentCommands: saved.AgentCommands, Nudges: saved.Nudges}
	if mother := saved.Mother; mother != nil {
		_, unlocked := workspace.passphrases.held(name)
		profile.Mother = &config.Mother{Agent: mother.Agent, PassphraseHash: mother.PassphraseHash, PassphraseSalt: mother.PassphraseSalt, Unlocked: unlocked}
	}
	return profile.WithDefaults(), nil
}

// Profiles is every folder of the home holding a profile.json.
func (workspace *Workspace) Profiles() ([]config.Profile, error) {
	names, err := home.Profiles(workspace.Home)
	if err != nil {
		return nil, err
	}
	profiles := []config.Profile{}
	for _, name := range names {
		profile, err := workspace.readProfile(name)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, nil
}

// CreateProfile makes a profile's folder in the home, with its profile.json, and opens it.
func (workspace *Workspace) CreateProfile(profile config.Profile) (config.Config, error) {
	profile = profile.WithDefaults()
	if err := assertLooks(profile); err != nil {
		return config.Config{}, err
	}
	return workspace.Store.Update(func(next *config.Config) error {
		dir, err := home.Create("profile", workspace.Home, profile.Name)
		if err != nil {
			return err
		}
		if err := writeProfile(dir, profile); err != nil {
			return joinRemoving(err, dir)
		}
		next.Profile = &profile.Name
		return nil
	})
}

type ProfileChanges struct {
	Name  *string `json:"name"`
	Color *string `json:"color"`
	Theme *string `json:"theme"`
	// An empty line puts that agent back on its default.
	AgentCommands map[string]string `json:"agentCommands"`
	Nudges        map[string]bool   `json:"nudges"`
	Mother        *MotherChanges    `json:"mother"`
}

func apply(field *string, change *string) {
	if change != nil {
		*field = *change
	}
}

func applyAgentCommands(commands map[string]string, changes map[string]string) error {
	for id, line := range changes {
		if _, known := config.AgentByID(id); !known {
			return apperr.Invalidf("There is no agent named %s.", id)
		}
		if line = strings.TrimSpace(line); line == "" {
			delete(commands, id)
		} else {
			commands[id] = line
		}
	}
	return nil
}

// UpdateProfile changes a profile's settings, and a new name renames its folder, its projects in it.
func (workspace *Workspace) UpdateProfile(from string, changes ProfileChanges) (config.Config, error) {
	given := ""
	name := from
	updated, err := workspace.Store.Update(func(next *config.Config) error {
		profile, err := workspace.readProfile(from)
		if err != nil {
			return err
		}
		apply(&profile.Name, changes.Name)
		apply(&profile.Color, changes.Color)
		apply(&profile.Theme, changes.Theme)
		if err := applyAgentCommands(profile.AgentCommands, changes.AgentCommands); err != nil {
			return err
		}
		if err := applyNudges(profile.Nudges, changes.Nudges); err != nil {
			return err
		}
		if given, err = applyMother(&profile, changes.Mother); err != nil {
			return err
		}
		if err := assertLooks(profile); err != nil {
			return err
		}
		dir, err := workspace.profileDir(from)
		if err != nil {
			return err
		}
		if profile.Name != from {
			if dir, err = workspace.renameProfile(next, dir, from, profile.Name); err != nil {
				return err
			}
		}
		name = profile.Name
		return writeProfile(dir, profile)
	})
	if err != nil {
		return updated, err
	}
	workspace.passphrases.rename(from, name)
	if given != "" {
		workspace.passphrases.hold(name, given)
	}
	return updated, nil
}

func (workspace *Workspace) renameProfile(next *config.Config, dir, from, to string) (string, error) {
	if err := home.AssertName("profile", to); err != nil {
		return "", err
	}
	target, err := folderFree("profile", workspace.Home, to)
	if err != nil {
		return "", err
	}
	projects, err := home.Projects(dir)
	if err != nil {
		return "", err
	}
	if err := moveFolder(next, dir, target, projects); err != nil {
		return "", err
	}
	if open, isOpen := next.OpenProjects[from]; isOpen {
		delete(next.OpenProjects, from)
		next.OpenProjects[to] = open
	}
	if next.Profile != nil && *next.Profile == from {
		next.Profile = &to
	}
	return target, nil
}

// DeleteProfile removes a profile's folder, the projects in it with it, and opens the next profile, or none when it was the last.
func (workspace *Workspace) DeleteProfile(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		dir, err := workspace.profileDir(name)
		if err != nil {
			return err
		}
		projects, err := home.Projects(dir)
		if err != nil {
			return err
		}
		for _, project := range projects {
			moveRepoKeys(next, filepath.Join(dir, project), "")
		}
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
		workspace.passphrases.forget(name)
		delete(next.OpenProjects, name)
		if next.Profile != nil && *next.Profile == name {
			next.Profile = nil
			if remaining, err := home.Profiles(workspace.Home); err == nil && len(remaining) > 0 {
				next.Profile = &remaining[0]
			}
		}
		return nil
	})
}

func (workspace *Workspace) OpenProfile(name string) (config.Config, error) {
	return workspace.Store.Update(func(next *config.Config) error {
		if _, err := workspace.profileDir(name); err != nil {
			return err
		}
		next.Profile = &name
		return nil
	})
}

// AgentCommand is the line a new shell of this agent is handed, the open profile's own or the default; an empty agent is a plain shell and is handed nothing.
func (workspace *Workspace) AgentCommand(agentID string) (string, error) {
	if agentID == "" {
		return "", nil
	}
	agent, known := config.AgentByID(agentID)
	if !known {
		return "", apperr.NotFoundf("There is no agent named %s.", agentID)
	}
	held := workspace.Store.Config()
	if held.Profile == nil {
		return agent.DefaultCommand, nil
	}
	profile, err := workspace.readProfile(*held.Profile)
	if err != nil {
		return "", err
	}
	if line, written := profile.AgentCommands[agentID]; written {
		return line, nil
	}
	return agent.DefaultCommand, nil
}
