package config

import "sync"

type Profile struct {
	Name  string `json:"name"`
	Color string `json:"color"`
	Theme string `json:"theme"`
	// TerminalAgentCommands holds only the lines this profile has written; an agent missing from it runs its default.
	TerminalAgentCommands map[string]string `json:"agentCommands"`
	// Nudges holds only the agents this profile has switched nudges off for, each as false; brood types a nudge into every other agent's terminal when it has mail.
	Nudges map[string]bool `json:"nudges"`
	Mother *Mother         `json:"mother"`
	// SleepAfterDays is how many days a worktree goes without activity before the sweep puts it to sleep; 0 turns the sweep off.
	SleepAfterDays *int `json:"sleepAfterDays"`
}

// Mother is the agent that settles the others' disputes, and the hash of the passphrase it proves its role with; the passphrase itself is never written down, and the page is shown neither.
type Mother struct {
	TerminalAgent  string `json:"agent"`
	PassphraseHash string `json:"passphraseHash"`
	PassphraseSalt string `json:"passphraseSalt"`
}

type Config struct {
	Profile  *string   `json:"profile"`
	Profiles []Profile `json:"profiles"`
	// OpenProject is the open project's folder; projects belong to no profile, so it stays open when another profile opens.
	OpenProject *string `json:"openProject"`
	// ProjectFolders is every project folder brood has opened, most recently opened first.
	ProjectFolders []string `json:"projectFolders"`
	// OpenWorktrees is the branches opened in brood for each repo, in the order they were opened, keyed <project folder>#<repo>. The tree shows every checkout git has and only puts these first.
	OpenWorktrees map[string][]string `json:"openWorktrees"`
	// Repos is what each repo's settings set, keyed as OpenWorktrees is.
	Repos map[string]RepoSettings `json:"repos"`
}

type RepoSettings struct {
	// DefaultBranch is the branch new branches are cut from and whose checkout leads its repo; empty leaves it to origin.
	DefaultBranch string `json:"defaultBranch,omitempty"`
}

type Store struct {
	File string
	// SetAside is where a config.json that would not parse was moved, so the app can start on the defaults without the next save destroying it; empty when nothing was.
	SetAside string

	mutex   sync.Mutex
	current Config
}

type UserDataDir struct {
	Dir          string
	SettingsFile string
	ConfigFile   string
}
