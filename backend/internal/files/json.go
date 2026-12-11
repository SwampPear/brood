package files

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// WriteJSON goes through a temporary file renamed over the target, so a reader never finds it half written.
func WriteJSON(file string, value any) error {
	return writeJSON(file, value, true)
}

// WriteJSONWithoutSync writes as WriteJSON does without waiting for the disk, for a file rewritten often that a power cut may leave stale or empty.
func WriteJSONWithoutSync(file string, value any) error {
	return writeJSON(file, value, false)
}

func writeJSON(file string, value any, waitForTheDisk bool) error {
	var body bytes.Buffer
	encoder := json.NewEncoder(&body)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(file), ".write-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	_, err = temporary.Write(body.Bytes())
	if err == nil && waitForTheDisk {
		err = temporary.Sync()
	}
	if err := errors.Join(err, temporary.Close()); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), file)
}
