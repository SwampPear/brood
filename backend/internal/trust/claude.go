// Package trust answers, ahead of an unattended run, the question an agent would stop to ask about the folder it starts in, since nobody is there to answer it.
package trust

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/SwampPear/brood/backend/internal/git"
	"github.com/SwampPear/brood/backend/internal/jsonfile"
)

const accepted = "hasTrustDialogAccepted"

// Claude marks a folder as trusted in Claude Code's state file, as its docs say to do by hand: projects["<path>"].hasTrustDialogAccepted, where the path is the repository's root, or the folder itself outside one. Claude Code has no flag or setting that skips its trust dialog in a terminal, and a run nobody watches would wait at it until its time limit. Everything else in the file is kept as it was read. A state file that is not there is left alone: Claude Code has not been set up, and brood does not make its state for it.
func Claude(stateFile, dir string) error {
	// A state file that is a link is written where it points, so the link is kept.
	stateFile, err := filepath.EvalSymlinks(stateFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	body, err := os.ReadFile(stateFile)
	if err != nil {
		return err
	}
	state := map[string]json.RawMessage{}
	if err := json.Unmarshal(body, &state); err != nil {
		return fmt.Errorf("%s does not read, so %s could not be trusted for Claude: %w", stateFile, dir, err)
	}
	projects := map[string]json.RawMessage{}
	if written, there := state["projects"]; there {
		if err := json.Unmarshal(written, &projects); err != nil {
			return fmt.Errorf("the projects of %s do not read, so %s could not be trusted for Claude: %w", stateFile, dir, err)
		}
	}
	changed := false
	for _, folder := range foldersOf(dir) {
		project := map[string]json.RawMessage{}
		if written, there := projects[folder]; there {
			if err := json.Unmarshal(written, &project); err != nil {
				return fmt.Errorf("the project %s of %s does not read: %w", folder, stateFile, err)
			}
		}
		if string(project[accepted]) == "true" {
			continue
		}
		project[accepted] = json.RawMessage("true")
		if projects[folder], err = json.Marshal(project); err != nil {
			return err
		}
		changed = true
	}
	if !changed {
		return nil
	}
	if state["projects"], err = json.Marshal(projects); err != nil {
		return err
	}
	return jsonfile.Write(stateFile, state)
}

// foldersOf is the paths Claude Code may file a folder's trust under: its repository's root, or the folder itself outside one, each as it is named and as it is once its links are followed.
func foldersOf(dir string) []string {
	folder := dir
	if result, err := git.Run(dir, "rev-parse", "--show-toplevel"); err == nil && strings.TrimSpace(result.Stdout) != "" {
		folder = strings.TrimSpace(result.Stdout)
	}
	folders := []string{folder}
	if followed, err := filepath.EvalSymlinks(folder); err == nil && followed != folder {
		folders = append(folders, followed)
	}
	return folders
}
