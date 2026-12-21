package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// The most text a file holds. A larger one is refused, not opened in an editor.
const MaxTextBytes = 2 * 1024 * 1024

// Returns the text of a file in a root's folder. One too large, or not UTF-8, is refused.
func ReadText(rootFolder, path string) (string, error) {
	// find the file
	file, err := fileIn(rootFolder, path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(file)
	if err != nil {
		return "", err
	}
	if info.Size() > MaxTextBytes {
		return "", fmt.Errorf("%s is too large to open: the limit is %d MiB", path, MaxTextBytes/1024/1024)
	}

	// read its text
	content, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(content) {
		return "", fmt.Errorf("%s is not text", path)
	}

	return string(content), nil
}

// Replaces the text of a file that is there. The text is written beside the file and renamed over it, so a crash leaves the old text and no half file.
func WriteText(rootFolder, path, text string) error {
	// find the file
	file, err := fileIn(rootFolder, path)
	if err != nil {
		return err
	}
	if err := checkFits(path, text); err != nil {
		return err
	}
	info, err := os.Stat(file)
	if err != nil {
		return err
	}

	// write the text beside it
	beside, err := os.CreateTemp(filepath.Dir(file), ".brood-save-*")
	if err != nil {
		return err
	}
	_, err = beside.WriteString(text)
	err = errors.Join(err, beside.Chmod(info.Mode().Perm()), beside.Close())

	// rename it over the file, or leave nothing behind
	if err == nil {
		err = os.Rename(beside.Name(), file)
	}
	if err != nil {
		_ = os.Remove(beside.Name())
	}

	return err
}

// Makes a file that is not there yet, with the folders it goes in. A name taken is refused, not written over.
func CreateText(rootFolder, path, text string) error {
	// find its place
	if err := checkFits(path, text); err != nil {
		return err
	}
	place, err := newPlaceIn(rootFolder, path)
	if err != nil {
		return err
	}

	// make the file
	file, err := os.OpenFile(place, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return failure.Taken("%s is taken", path)
	}
	if err != nil {
		return err
	}
	_, err = file.WriteString(text)

	return errors.Join(err, file.Close())
}

// Makes a folder that is not there yet, with the folders it goes in. A name taken is refused.
func CreateFolder(rootFolder, path string) error {
	place, err := newPlaceIn(rootFolder, path)
	if err != nil {
		return err
	}
	if err := os.Mkdir(place, 0o755); errors.Is(err, os.ErrExist) {
		return failure.Taken("%s is taken", path)
	} else if err != nil {
		return err
	}

	return nil
}

// Moves a file or folder within its root, which is how one is renamed. A name taken is refused, and so is a folder's place in itself.
func MoveFile(rootFolder, from, to string) error {
	// find it and its new place
	if _, err := entryIn(rootFolder, from); err != nil {
		return err
	}
	if from = filepath.ToSlash(filepath.Clean(from)); from == "." {
		return errors.New("cannot move the root folder")
	}
	if strings.HasPrefix(filepath.ToSlash(filepath.Clean(to)), from+"/") {
		return fmt.Errorf("%s cannot go in itself", from)
	}
	place, err := newPlaceIn(rootFolder, to)
	if err != nil {
		return err
	}
	file := filepath.Join(rootFolder, filepath.FromSlash(from))

	// refuse a taken place. A disk that ignores case answers for the file itself under another spelling, which is free.
	if there, err := os.Lstat(place); err == nil {
		if here, err := os.Lstat(file); err != nil || !os.SameFile(here, there) {
			return failure.Taken("%s is taken", to)
		}
	}

	// move it
	return os.Rename(file, place)
}

// Deletes a file. A link is deleted, not what it leads to.
func DeleteFile(rootFolder, path string) error {
	if _, err := fileIn(rootFolder, path); err != nil {
		return err
	}

	return os.Remove(filepath.Join(rootFolder, filepath.FromSlash(path)))
}

// Deletes a folder and everything in it, refusing the root folder and any path outside it.
func DeleteFolder(rootFolder, path string) error {
	folder, err := localFolder(rootFolder, path)
	if err != nil {
		return err
	}
	if path == "" {
		return fmt.Errorf("cannot delete the root folder")
	}

	target := filepath.Join(folder, filepath.FromSlash(path))
	resolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		return err
	}
	if resolved == folder || !isWithin(folder, resolved) {
		return fmt.Errorf("%s is outside this folder", path)
	}
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a folder", path)
	}

	return os.RemoveAll(target)
}

// Returns an image's media type and its bytes. A file that is not an image is refused.
func ReadImage(rootFolder, path string) (string, []byte, error) {
	// find the image
	file, err := fileIn(rootFolder, path)
	if err != nil {
		return "", nil, err
	}
	mediaType := imageType(file)
	if mediaType == "" {
		return "", nil, fmt.Errorf("%s is not an image", path)
	}

	// read it
	content, err := os.ReadFile(file)

	return mediaType, content, err
}

// Refuses a text too large to save.
func checkFits(path, text string) error {
	if len(text) > MaxTextBytes {
		return fmt.Errorf("%s would be too large to save: the limit is %d MiB", path, MaxTextBytes/1024/1024)
	}

	return nil
}

// Returns the media type of an image, by the file's extension, or nothing for a file that is none.
func imageType(file string) string {
	switch strings.ToLower(filepath.Ext(file)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".avif":
		return "image/avif"
	case ".bmp":
		return "image/bmp"
	case ".svg":
		return "image/svg+xml"
	}

	return ""
}
