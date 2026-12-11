package file

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

const namedFileSuffix = ".md"

var frontmatter = regexp.MustCompile(`(?s)\A---\r?\n(.*?)\r?\n---[ \t]*(?:\r?\n|\z)`)

// ErrNoFrontmatter is ReadFrontmatter's answer for a text that does not start with --- lines.
var ErrNoFrontmatter = errors.New("no frontmatter")

// Named is a project's markdown files in one folder, each an Item read by the name of its file.
type Named[Item any] struct {
	Dir string
	// Noun and NounWithArticle name one item in errors, such as "agent" and "an agent".
	Noun            string
	NounWithArticle string
	Parse           func(name, text string) Item
}

func (named Named[Item]) fileOf(projectDir, name string) (string, error) {
	if err := named.CheckName(name); err != nil {
		return "", err
	}
	return filepath.Join(projectDir, named.Dir, name+namedFileSuffix), nil
}

func (named Named[Item]) CheckName(name string) error {
	if name == "" || strings.ContainsAny(name, `/\:`) || strings.HasPrefix(name, ".") || strings.TrimSpace(name) != name {
		return apperr.Invalidf("%q cannot name %s: use no slash, colon or leading dot.", name, named.NounWithArticle)
	}
	return nil
}

func (named Named[Item]) Read(projectDir, name string) (Item, error) {
	var none Item
	file, err := named.fileOf(projectDir, name)
	if err != nil {
		return none, err
	}
	text, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return none, apperr.NotFoundf("There is no %s named %s.", named.Noun, name)
	}
	if err != nil {
		return none, err
	}
	return named.Parse(name, string(text)), nil
}

// List is every item in the folder, sorted by name.
func (named Named[Item]) List(projectDir string) ([]Item, error) {
	entries, err := os.ReadDir(filepath.Join(projectDir, named.Dir))
	if errors.Is(err, fs.ErrNotExist) {
		return []Item{}, nil
	}
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, entry := range entries {
		name, isOne := strings.CutSuffix(entry.Name(), namedFileSuffix)
		if isOne && !entry.IsDir() && !strings.HasPrefix(name, ".") {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	items := []Item{}
	for _, name := range names {
		item, err := named.Read(projectDir, name)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// RefuseTaken refuses a name whose file is there already, in any case on a disk that ignores case, so a new item cannot overwrite one saved.
func (named Named[Item]) RefuseTaken(projectDir, name string) error {
	file, err := named.fileOf(projectDir, name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(file); err == nil {
		return apperr.Takenf("%s is taken.", name)
	}
	return nil
}

func (named Named[Item]) Write(projectDir, name, text string) error {
	file, err := named.fileOf(projectDir, name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(text), 0o644)
}

func (named Named[Item]) Delete(projectDir, name string) error {
	file, err := named.fileOf(projectDir, name)
	if err != nil {
		return err
	}
	if err := os.Remove(file); errors.Is(err, fs.ErrNotExist) {
		return apperr.NotFoundf("There is no %s named %s.", named.Noun, name)
	} else {
		return err
	}
}

// RenameFiles are the files an item moves from and to, refusing a missing item or a name taken by another file. On a disk that ignores case, a new name that differs only in case is the same file and is not refused.
func (named Named[Item]) RenameFiles(projectDir, from, to string) (fromFile, toFile string, err error) {
	if fromFile, err = named.fileOf(projectDir, from); err != nil {
		return "", "", err
	}
	if toFile, err = named.fileOf(projectDir, to); err != nil || from == to {
		return fromFile, toFile, err
	}
	fromInfo, err := os.Stat(fromFile)
	if errors.Is(err, fs.ErrNotExist) {
		return "", "", apperr.NotFoundf("There is no %s named %s.", named.Noun, from)
	}
	if err != nil {
		return "", "", err
	}
	if toInfo, err := os.Stat(toFile); err == nil && !os.SameFile(fromInfo, toInfo) {
		return "", "", apperr.Takenf("%s is taken.", to)
	}
	return fromFile, toFile, nil
}

// ReadFrontmatter reads the YAML between a text's opening --- lines into header and answers the body after them, trimmed; with no frontmatter it answers the whole text, trimmed, and ErrNoFrontmatter.
func ReadFrontmatter(text string, header any) (string, error) {
	found := frontmatter.FindStringSubmatch(text)
	if found == nil {
		return strings.TrimSpace(text), ErrNoFrontmatter
	}
	body := strings.TrimSpace(text[len(found[0]):])
	if err := yaml.Unmarshal([]byte(found[1]), header); err != nil {
		return body, errors.New("Its frontmatter does not read: " + err.Error())
	}
	return body, nil
}
