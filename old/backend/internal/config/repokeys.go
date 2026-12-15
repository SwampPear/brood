package config

import "strings"

func RepoKey(projectDir, repo string) string { return projectDir + "#" + repo }

// MoveProjectRepos files what is saved for each repo under one project folder under another, or forgets it when toProjectDir is empty.
func (config *Config) MoveProjectRepos(fromProjectDir, toProjectDir string) {
	moveKeys(config.OpenWorktrees, fromProjectDir, toProjectDir)
	moveKeys(config.Repos, fromProjectDir, toProjectDir)
}

// RenameRepo files what is saved for one repo under another key, or forgets it when toKey is empty.
func (config *Config) RenameRepo(fromKey, toKey string) {
	renameKey(config.OpenWorktrees, fromKey, toKey)
	renameKey(config.Repos, fromKey, toKey)
}

func moveKeys[Saved any](byRepo map[string]Saved, fromProjectDir, toProjectDir string) {
	for key := range byRepo {
		if repo, under := strings.CutPrefix(key, RepoKey(fromProjectDir, "")); under && toProjectDir != "" {
			renameKey(byRepo, key, RepoKey(toProjectDir, repo))
		} else if under {
			delete(byRepo, key)
		}
	}
}

func renameKey[Saved any](byRepo map[string]Saved, fromKey, toKey string) {
	saved, isSaved := byRepo[fromKey]
	delete(byRepo, fromKey)
	if isSaved && toKey != "" {
		byRepo[toKey] = saved
	}
}
